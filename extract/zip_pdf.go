package extract

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"

	pdf "github.com/ledongthuc/pdf"
)

type PDFEntry struct {
	Name  string
	Bytes []byte
	Hash  string
}

func ListPDFsFromZip(zipPath string) ([]PDFEntry, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	var out []PDFEntry
	for _, f := range r.File {
		ext := strings.ToLower(filepath.Ext(f.Name))
		if ext != ".pdf" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		var buf bytes.Buffer
		if _, err := io.Copy(&buf, rc); err != nil {
			rc.Close()
			return nil, err
		}
		rc.Close()
		sum := sha256.Sum256(buf.Bytes())
		out = append(out, PDFEntry{
			Name:  f.Name,
			Bytes: buf.Bytes(),
			Hash:  hex.EncodeToString(sum[:]),
		})
	}
	return out, nil
}

func ExtractTextFromPDFBytes(data []byte) (string, error) {
	tmp, err := os.CreateTemp("", "pdfanaliz-*.pdf")
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return "", err
	}
	tmp.Close()
	defer os.Remove(tmpPath)

	f, r, err := pdf.Open(tmpPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var buf bytes.Buffer
	rs, err := r.GetPlainText()
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(&buf, rs); err != nil {
		return "", err
	}
	return buf.String(), nil
}
