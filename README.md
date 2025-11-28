## ORB PDF Extraction Fiber Server

This project runs a small web server that:

- Accepts a **ZIP** of Ontario Review Board (ORB) PDF reports
- Extracts text from each PDF
- Sends chunks of text to OpenRouter (LLM) using a JSON schema prompt
- Saves one JSON file per case
- Builds:
  - An SPSS‑ready CSV (`all_cases.csv`)
  - A multi‑sheet Excel workbook with flattened JSON content

Everything is wired into a minimal Fiber web UI with a simple login and per‑job status page.

### 1. Environment variables

Set these before running:

- **`ADMIN_USER`**: login username (default: `admin`)
- **`ADMIN_PASS`**: login password (default: `admin`)
- **`OPENROUTER_API_KEY`**: your OpenRouter API key (**required**)
- **`JOB_STORAGE_DIR`**: directory where job folders, JSON, CSV and Excel files are stored (default: `./jobs`)

Example on macOS / Linux:

```bash
export ADMIN_USER="admin"
export ADMIN_PASS="change_me"
export OPENROUTER_API_KEY="sk-or-XXXX..."
export JOB_STORAGE_DIR="/Users/you/orb_jobs"
```

### 2. Run the server

From the project root:

```bash
go mod tidy   # only needed once to fetch dependencies
go run .
```

The Fiber server listens on **`http://localhost:8080`**.

### 3. Using the web UI

1. Open `http://localhost:8080` in your browser
2. Log in with `ADMIN_USER` / `ADMIN_PASS`
3. On the main page:
   - Use the form to upload a `.zip` containing ORB PDFs
   - After upload you are redirected to `/jobs/:id`
4. The job detail page shows:
   - Status (`pending`, `running`, `completed`, `failed`)
   - Progress (`processed / total` PDFs)
   - Error message (if any)
   - **Download link** for the Excel file when the job is completed

Each job gets its own subdirectory under `JOB_STORAGE_DIR`:

- `<jobID>/<original_zip>`
- `<jobID>/output_json/*_extracted.json`
- `<jobID>/output_json/all_cases.csv`
- `<jobID>/orb_cases_<timestamp>.xlsx`

### 4. Current limitations

- **Single process, in‑memory job store**:
  - Jobs are lost when the server restarts
  - Not suitable for horizontal scaling / multi‑instance
- **Single‑user login** with a simple cookie flag (no password reset, no roles)
- **No automatic cleanup** of old job folders; delete old `JOB_STORAGE_DIR` contents manually as needed.


