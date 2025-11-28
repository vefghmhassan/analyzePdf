package utils

import (
	"fmt"
	"log"
	"strings"

	"myapp/extract"
	"os"
	"path/filepath"
	"time"
)

const PromptSystem = `
You are an automated information extraction engine specializing in Ontario Review Board (ORB) reports.
Your output must ALWAYS be a single valid JSON object that matches the provided template EXACTLY.

Rules you must follow strictly:
- Output ONLY the JSON object. No comments, no explanation, no notes, no markdown.
- You MUST include every field from the template. Do not remove, rename, reorder, or add any fields.
- If the ORB text does not mention a field, fill it with "Not Mentioned".
- Never hallucinate or infer information that is not explicitly present.
- All strings must be in quotes.
- All arrays must be included even if empty.
- JSON MUST be syntactically valid.
`

func BuildUserPrompt(jsonTemplate, orbReport string) string {
	return fmt.Sprintf(`
Fill ONLY the following JSON template using information from the text.
RULES:
- Output ONLY the JSON. No text before or after.
- No markdown.
- No explanations.
- No comments.
- If missing → "Not Mentioned".
- Do not change field names or structure.
- JSON must be valid.

TEMPLATE:
%s

TEXT:
%s
`, jsonTemplate, orbReport)
}
func ChunkText(s string, max int) []string {
	var chunks []string
	for len(s) > max {
		cut := strings.LastIndex(s[:max], ".")
		if cut == -1 {
			cut = max
		}
		chunks = append(chunks, s[:cut])
		s = s[cut:]
	}
	chunks = append(chunks, s)
	return chunks
}

// RunExtractionJob executes the zip → PDF text → LLM → JSON → SPSS CSV/Excel pipeline
// for a single job. It updates the in-memory job store as it progresses and returns
// the final Excel path on success.
func RunExtractionJob(jobID, zipPath, jobDir string) (string, error) {
	UpdateJobStatus(jobID, JobStatusRunning)

	pdfs, err := extract.ListPDFsFromZip(zipPath)
	if err != nil {
		MarkJobFailed(jobID, fmt.Errorf("read zip: %w", err))
		return "", err
	}
	if len(pdfs) == 0 {
		err := fmt.Errorf("no PDFs found in zip")
		MarkJobFailed(jobID, err)
		return "", err
	}

	outDir := filepath.Join(jobDir, "output_json")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		MarkJobFailed(jobID, fmt.Errorf("create output dir: %w", err))
		return "", err
	}

	systemPrompt, err := BuildSystemPrompt()
	if err != nil {
		MarkJobFailed(jobID, fmt.Errorf("build system prompt: %w", err))
		return "", err
	}

	total := len(pdfs)
	for idx, pdfEntry := range pdfs {
		UpdateJobProgress(jobID, idx+1, total)

		log.Printf("[job %s] processing %s (%d/%d)", jobID, pdfEntry.Name, idx+1, total)

		text, err := extract.ExtractTextFromPDFBytes(pdfEntry.Bytes)
		if err != nil {
			log.Printf("[job %s] extract text error for %s: %v", jobID, pdfEntry.Name, err)
			continue
		}

		chunks := ChunkText(text, 150000)
		mergedResult := "{}"

		for i, chunk := range chunks {
			log.Printf("[job %s] chunk %d/%d for %s", jobID, i+1, len(chunks), pdfEntry.Name)

			jsonTemplateBytes, err := os.ReadFile("json_temp2.txt")
			if err != nil {
				log.Printf("[job %s] read json template error: %v", jobID, err)
				continue
			}
			userPrompt := BuildUserPrompt(string(jsonTemplateBytes), chunk)

			resultJSON, err := CallOllama("x-ai/grok-4.1-fast", systemPrompt, userPrompt)
			if err != nil {
				log.Printf("[job %s] LLM error: %v", jobID, err)
				continue
			}

			mergedResult = resultJSON
		}

		base := filepath.Base(pdfEntry.Name)
		name := base[:len(base)-len(filepath.Ext(base))]
		outFile := filepath.Join(outDir, name+"_extracted.json")

		if err := os.WriteFile(outFile, []byte(mergedResult), 0o644); err != nil {
			log.Printf("[job %s] write json error for %s: %v", jobID, outFile, err)
			continue
		}
	}

	UpdateJobProgress(jobID, total, total)

	// Build SPSS CSV
	csvPath := filepath.Join(outDir, "all_cases.csv")
	if err := BuildSPSSCSVFromJSONDir(outDir, csvPath); err != nil {
		log.Printf("[job %s] build SPSS CSV error: %v", jobID, err)
	}

	// Build Excel from all JSONs in this job's output dir
	jsonFiles, _, err := extract.FindJsonFilesInDirectory(outDir)
	if err != nil {
		err = fmt.Errorf("find json files: %w", err)
		MarkJobFailed(jobID, err)
		return "", err
	}
	excelPath := filepath.Join(jobDir, fmt.Sprintf("orb_cases_%d.xlsx", time.Now().Unix()))
	if err := extract.ConvertJsonListToExcel(jsonFiles, excelPath); err != nil {
		err = fmt.Errorf("convert json to excel: %w", err)
		MarkJobFailed(jobID, err)
		return "", err
	}

	MarkJobCompleted(jobID, excelPath)
	return excelPath, nil
}
