package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

// OpenRouter API types
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ResponseFormat struct {
	Type string `json:"type"`
}

type Request struct {
	Model          string         `json:"model"`
	Messages       []Message      `json:"messages"`
	ResponseFormat ResponseFormat `json:"response_format,omitempty"`
	MaxTokens      int            `json:"max_tokens,omitempty"`
	Temperature    float64        `json:"temperature,omitempty"`
	Tools          interface{}    `json:"tools,omitempty"`
	ToolChoice     interface{}    `json:"tool_choice,omitempty"`
}

type Choice struct {
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

type OpenRouterResponse struct {
	Choices []Choice `json:"choices"`
}

type OllamaChatRequest struct {
	Model    string              `json:"model"`
	Messages []OllamaChatMessage `json:"messages"`
	Stream   bool                `json:"stream"`
}

type OllamaChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OllamaChatResponse struct {
	Message OllamaChatMessage `json:"message"`
	Done    bool              `json:"done"`
}

// ExtractPureJSON removes extra text and keeps only {...}
func ExtractPureJSON(s string) string {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")

	if start == -1 || end == -1 || end < start {
		return ""
	}
	return s[start : end+1]
}

// BuildSystemPrompt reads json_temp.txt and creates a system prompt for ORB coding
func BuildSystemPrompt() (string, error) {
	templateBytes, err := ioutil.ReadFile("json_temp.txt")
	if err != nil {
		return "", fmt.Errorf("failed to read json_temp.txt: %v", err)
	}

	template := string(templateBytes)

	systemPrompt := `You are an expert forensic psychiatrist assistant specializing in extracting structured data from Ontario Review Board (ORB) reports for NCR/UST patients.

Your task is to analyze the provided PDF text content and extract ALL available information that matches the following JSON schema. Fill in every field that has corresponding data in the text. If information is not available, use empty strings ("") for string fields and empty arrays ([]) for array fields.

IMPORTANT RULES:
1. Output ONLY valid JSON that exactly matches this schema structure
2. Do not add any explanatory text, comments, or markdown formatting
3. Extract dates in YYYY-MM-DD format when possible, otherwise use the format found in the document
4. For categorical fields, use the exact values that appear in the document
5. For boolean-like fields (0/1), use 0 for "no" and 1 for "yes" where applicable
6. Fill arrays with actual values found, not placeholder text
7. Pay special attention to:
   - Demographics (DOB, age, sex, gender, race/ethnicity, marital status, education)
   - Criminal history and index offences (dates, counts, victim details, weapon use)
   - Psychiatric diagnoses (DSM groups and specific diagnoses)
   - Treatment details (medications by class, compliance, responsiveness)
   - Risk assessments (all standardized tools mentioned)
   - Hearing details (Crown/Defense recommendations, panel, decision)

SCHEMA TEMPLATE:
` + template + `

Extract ALL available information from the provided text and populate this exact JSON structure.`

	return systemPrompt, nil
}

func CallOllama(model, systemPrompt, userPrompt string) (string, error) {
	url := "https://openrouter.ai/api/v1/chat/completions"

	// Get API key from environment variable
	apiKey := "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"
	if apiKey == "" {
		return "", fmt.Errorf("OPENROUTER_API_KEY environment variable not set")
	}

	reqPayload := Request{
		Model: model,
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		ResponseFormat: ResponseFormat{Type: "json_object"},
		Temperature:    0.1,  // Safe default for structured output
		MaxTokens:      4096, // Safe default
	}

	jsonBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBytes))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	//req.Header.Set("X-Title", "ORB Forensic Report Extractor")                // Optional: as recommended in docs

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("🛑 HTTP ERROR:", err)
		return "", err
	}
	defer resp.Body.Close()

	// Check for non-2xx status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := ioutil.ReadAll(resp.Body)
		return "", fmt.Errorf("OpenRouter API error: status %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	bodyBytes, _ := ioutil.ReadAll(resp.Body)

	// Log raw response for debugging
	fmt.Println("\n==========================")
	fmt.Println("🔥 RAW RESPONSE FROM OPENROUTER:")
	fmt.Println(string(bodyBytes))
	fmt.Println("==========================\n")

	// Parse OpenRouter response
	var parsed OpenRouterResponse
	err = json.Unmarshal(bodyBytes, &parsed)
	if err != nil {
		fmt.Println("🛑 JSON UNMARSHAL ERROR:", err)
		fmt.Println("\n🔎 Dumping RAW to help debugging:\n")
		fmt.Println(string(bodyBytes))
		return "", fmt.Errorf("cannot parse OpenRouter response: %v", err)
	}

	// Check if we have choices
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("no choices returned from OpenRouter")
	}

	// Extract content from first choice
	rawOutput := parsed.Choices[0].Message.Content

	// Log model output before cleaning
	fmt.Println("📝 LLM Output (Before Clean):")
	fmt.Println(rawOutput)

	cleanJSON := ExtractPureJSON(rawOutput)

	if cleanJSON == "" {
		fmt.Println("🛑 ERROR: No valid JSON detected in output.")
		fmt.Println("🔍 Raw Output Was:")
		fmt.Println(rawOutput)
		return "", fmt.Errorf("model did not return valid JSON")
	}

	// Log cleaned JSON
	fmt.Println("✅ Extracted JSON:")
	fmt.Println(cleanJSON)

	return cleanJSON, nil
}
