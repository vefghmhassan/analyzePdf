package extract

import (
	"fmt"
	"os"
	"path/filepath"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	AdminUser     string
	AdminPass     string
	JobStorageDir string
}

// LoadConfig reads configuration from environment variables and applies safe defaults.
func LoadConfig() (*Config, error) {
	adminUser := os.Getenv("ADMIN_USER")
	adminPass := os.Getenv("ADMIN_PASS")
	jobDir := os.Getenv("JOB_STORAGE_DIR")

	if adminUser == "" {
		adminUser = "admin"
	}
	if adminPass == "" {
		adminPass = "admin"
	}
	if jobDir == "" {
		jobDir = "jobs"
	}

	absJobDir, err := filepath.Abs(jobDir)
	if err != nil {
		return nil, fmt.Errorf("resolve JOB_STORAGE_DIR: %w", err)
	}

	if err := os.MkdirAll(absJobDir, 0o755); err != nil {
		return nil, fmt.Errorf("create JOB_STORAGE_DIR: %w", err)
	}

	return &Config{
		AdminUser:     adminUser,
		AdminPass:     adminPass,
		JobStorageDir: absJobDir,
	}, nil
}
