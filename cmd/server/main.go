package main

import (
	"fmt"
	"github.com/gofiber/fiber/v2"
	"log"
	"math/rand"
	"myapp/extract"
	"myapp/utils"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func generateJobID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), rand.Int63())
}

// authMiddleware protects routes other than /login.
func authMiddleware(c *fiber.Ctx) error {
	path := c.Path()
	if path == "/login" {
		return c.Next()
	}
	if c.Cookies("orb_auth") != "ok" {
		return c.Redirect("/login")
	}
	return c.Next()
}

func main() {
	rand.Seed(time.Now().UnixNano())

	cfg, err := extract.LoadConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	// Allow large uploads (up to ~200 MB)
	app := fiber.New(fiber.Config{
		BodyLimit: 200 * 1024 * 1024, // 200 MB
	})

	// Public routes
	app.Get("/login", func(c *fiber.Ctx) error {
		return c.Type("html").SendString(loginPageHTML(""))
	})

	app.Post("/login", func(c *fiber.Ctx) error {
		username := c.FormValue("username")
		password := c.FormValue("password")

		if username != cfg.AdminUser || password != cfg.AdminPass {
			return c.Type("html").Status(http.StatusUnauthorized).SendString(loginPageHTML("Invalid credentials"))
		}

		c.Cookie(&fiber.Cookie{
			Name:     "orb_auth",
			Value:    "ok",
			HTTPOnly: true,
			SameSite: "Lax",
			Path:     "/",
			MaxAge:   24 * 60 * 60,
		})
		return c.Redirect("/")
	})

	// Authenticated routes
	app.Use(authMiddleware)

	app.Get("/", func(c *fiber.Ctx) error {
		allJobs := utils.ListJobs()
		return c.Type("html").SendString(indexPageHTML(allJobs))
	})

	app.Post("/upload", func(c *fiber.Ctx) error {
		fileHeader, err := c.FormFile("file")
		if err != nil {
			return c.Status(http.StatusBadRequest).SendString("no file uploaded")
		}

		jobID := generateJobID()
		jobDir := filepath.Join(cfg.JobStorageDir, jobID)
		if err := os.MkdirAll(jobDir, 0o755); err != nil {
			log.Printf("create job dir error: %v", err)
			return c.Status(http.StatusInternalServerError).SendString("internal error")
		}

		zipPath := filepath.Join(jobDir, fileHeader.Filename)
		if err := c.SaveFile(fileHeader, zipPath); err != nil {
			log.Printf("save zip error: %v", err)
			return c.Status(http.StatusInternalServerError).SendString("failed to save file")
		}

		utils.CreateJob(jobID, fileHeader.Filename, zipPath, jobDir)

		// Start background processing
		go func() {
			if _, err := utils.RunExtractionJob(jobID, zipPath, jobDir); err != nil {
				log.Printf("[job %s] failed: %v", jobID, err)
			}
		}()

		return c.Redirect("/jobs/" + jobID)
	})

	app.Get("/jobs/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		job, ok := utils.GetJob(id)
		if !ok {
			return c.Status(http.StatusNotFound).SendString("job not found")
		}
		accept := c.Get("Accept")
		if accept == "application/json" {
			return c.JSON(job)
		}
		return c.Type("html").SendString(jobDetailHTML(job))
	})

	app.Get("/download/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		job, ok := utils.GetJob(id)
		if !ok {
			return c.Status(http.StatusNotFound).SendString("job not found")
		}
		if job.Status != utils.JobStatusCompleted || job.OutputExcel == "" {
			return c.Status(http.StatusBadRequest).SendString("job not completed yet")
		}
		return c.Download(job.OutputExcel)
	})

	addr := ":8080"
	log.Printf("Starting Fiber ORB server on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func loginPageHTML(errorMsg string) string {
	errBlock := ""
	if errorMsg != "" {
		errBlock = fmt.Sprintf(`<p style="color:red;">%s</p>`, errorMsg)
	}
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <title>ORB Extractor - Login</title>
  <style>
    body { font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; background:#f5f5f7; display:flex; align-items:center; justify-content:center; height:100vh; margin:0; }
    .card { background:white; padding:32px; border-radius:12px; box-shadow:0 10px 30px rgba(0,0,0,0.08); width:320px; }
    h1 { margin-top:0; font-size:20px; text-align:center; }
    label { display:block; margin-top:12px; font-size:13px; color:#444; }
    input[type="text"], input[type="password"] { width:100%%; padding:8px 10px; margin-top:4px; border-radius:6px; border:1px solid #ccc; font-size:14px; }
    button { margin-top:18px; width:100%%; padding:10px; border:none; border-radius:6px; background:#2563eb; color:white; font-size:14px; cursor:pointer; }
    button:hover { background:#1d4ed8; }
  </style>
</head>
<body>
  <div class="card">
    <h1>ORB Extractor Login</h1>
    %s
    <form method="POST" action="/login">
      <label>Username
        <input type="text" name="username" />
      </label>
      <label>Password
        <input type="password" name="password" />
      </label>
      <button type="submit">Login</button>
    </form>
  </div>
</body>
</html>`, errBlock)
}

func indexPageHTML(jobs []*utils.Job) string {
	rows := ""
	for _, j := range jobs {
		rows += fmt.Sprintf(
			`<tr>
  <td><a href="/jobs/%s">%s</a></td>
  <td>%s</td>
  <td>%s</td>
  <td>%d / %d</td>
  <td>%s</td>
</tr>`,
			j.ID,
			j.ID,
			j.Status,
			j.OriginalFilename,
			j.ProcessedPDFs,
			j.TotalPDFs,
			j.CreatedAt.Format(time.RFC3339),
		)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <title>ORB Extractor</title>
  <style>
    body { font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; background:#f3f4f6; margin:0; padding:24px; }
    .container { max-width:960px; margin:0 auto; }
    h1 { margin-top:0; }
    .card { background:white; padding:20px; border-radius:12px; box-shadow:0 10px 30px rgba(0,0,0,0.06); margin-bottom:24px; }
    table { width:100%%; border-collapse:collapse; font-size:14px; }
    th, td { padding:8px 10px; border-bottom:1px solid #e5e7eb; text-align:left; }
    th { background:#f9fafb; }
    input[type="file"] { margin-top:8px; }
    button { margin-top:8px; padding:8px 16px; border:none; border-radius:6px; background:#2563eb; color:white; cursor:pointer; font-size:14px; }
    button:hover { background:#1d4ed8; }
  </style>
</head>
<body>
  <div class="container">
    <div class="card">
      <h1>ORB PDF Extraction</h1>
      <form method="POST" action="/upload" enctype="multipart/form-data">
        <label>Select ZIP file with ORB PDFs</label><br/>
        <input type="file" name="file" accept=".zip" required />
        <br/>
        <button type="submit">Start Extraction</button>
      </form>
    </div>

    <div class="card">
      <h2>Jobs</h2>
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>Status</th>
            <th>Original File</th>
            <th>Progress</th>
            <th>Created</th>
          </tr>
        </thead>
        <tbody>
          %s
        </tbody>
      </table>
    </div>
  </div>
</body>
</html>`, rows)
}

func jobDetailHTML(j *utils.Job) string {
	downloadLink := ""
	if j.Status == utils.JobStatusCompleted && j.OutputExcel != "" {
		downloadLink = fmt.Sprintf(`<p><a href="/download/%s">Download Excel</a></p>`, j.ID)
	}
	errBlock := ""
	if j.Status == utils.JobStatusFailed && j.ErrorMessage != "" {
		errBlock = fmt.Sprintf(`<p style="color:red;">Error: %s</p>`, j.ErrorMessage)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <title>Job %s</title>
  <style>
    body { font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif; background:#f3f4f6; margin:0; padding:24px; }
    .card { background:white; padding:20px; border-radius:12px; box-shadow:0 10px 30px rgba(0,0,0,0.06); max-width:720px; margin:0 auto; }
    dt { font-weight:600; margin-top:8px; }
    dd { margin-left:0; margin-bottom:4px; }
  </style>
</head>
<body>
  <div class="card">
    <h1>Job %s</h1>
    %s
    <dl>
      <dt>Status</dt><dd>%s</dd>
      <dt>Original file</dt><dd>%s</dd>
      <dt>Progress</dt><dd>%d / %d</dd>
      <dt>Created</dt><dd>%s</dd>
      <dt>Updated</dt><dd>%s</dd>
    </dl>
    %s
    <p><a href="/">Back to list</a></p>
  </div>
</body>
</html>`,
		j.ID,
		j.ID,
		errBlock,
		j.Status,
		j.OriginalFilename,
		j.ProcessedPDFs,
		j.TotalPDFs,
		j.CreatedAt.Format(time.RFC3339),
		j.UpdatedAt.Format(time.RFC3339),
		downloadLink,
	)
}
