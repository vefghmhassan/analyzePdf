package utils

import (
	"sync"
	"time"
)

type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
)

type Job struct {
	ID               string    `json:"id"`
	Status           JobStatus `json:"status"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
	OriginalFilename string    `json:"originalFilename"`
	ZipPath          string    `json:"zipPath"`
	JobDir           string    `json:"jobDir"`

	TotalPDFs     int    `json:"totalPdfs"`
	ProcessedPDFs int    `json:"processedPdfs"`
	OutputExcel   string `json:"outputExcelPath"`
	ErrorMessage  string `json:"errorMessage,omitempty"`
}

var (
	jobsMu sync.RWMutex
	jobs   = make(map[string]*Job)
)

func CreateJob(id, originalFilename, zipPath, jobDir string) *Job {
	now := time.Now()
	job := &Job{
		ID:               id,
		Status:           JobStatusPending,
		CreatedAt:        now,
		UpdatedAt:        now,
		OriginalFilename: originalFilename,
		ZipPath:          zipPath,
		JobDir:           jobDir,
	}
	jobsMu.Lock()
	jobs[id] = job
	jobsMu.Unlock()
	return job
}

func GetJob(id string) (*Job, bool) {
	jobsMu.RLock()
	defer jobsMu.RUnlock()
	j, ok := jobs[id]
	return j, ok
}

func ListJobs() []*Job {
	jobsMu.RLock()
	defer jobsMu.RUnlock()
	out := make([]*Job, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, j)
	}
	return out
}

func UpdateJobStatus(id string, status JobStatus) {
	jobsMu.Lock()
	defer jobsMu.Unlock()
	if j, ok := jobs[id]; ok {
		j.Status = status
		j.UpdatedAt = time.Now()
	}
}

func UpdateJobProgress(id string, processed, total int) {
	jobsMu.Lock()
	defer jobsMu.Unlock()
	if j, ok := jobs[id]; ok {
		j.ProcessedPDFs = processed
		j.TotalPDFs = total
		j.UpdatedAt = time.Now()
	}
}

func MarkJobCompleted(id, excelPath string) {
	jobsMu.Lock()
	defer jobsMu.Unlock()
	if j, ok := jobs[id]; ok {
		j.Status = JobStatusCompleted
		j.OutputExcel = excelPath
		j.UpdatedAt = time.Now()
	}
}

func MarkJobFailed(id string, err error) {
	jobsMu.Lock()
	defer jobsMu.Unlock()
	if j, ok := jobs[id]; ok {
		j.Status = JobStatusFailed
		if err != nil {
			j.ErrorMessage = err.Error()
		}
		j.UpdatedAt = time.Now()
	}
}
