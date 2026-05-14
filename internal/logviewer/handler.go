// Package logviewer provides a web UI and API for viewing application logs.
// It is protected by a token guard and should never be exposed in production
// without LOG_VIEWER_TOKEN set.
package logviewer

import (
	"bufio"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler serves log file listing and viewing.
type Handler struct {
	logDir string
	token  string   // required bearer token; empty means check APP_ENV
	env    string   // app environment for fallback auth
}

// NewHandler creates a log viewer handler.
// logDir is the directory containing daily log files.
// token is the required X-Log-Token header value (empty = only allow in non-prod).
func NewHandler(logDir, token, env string) *Handler {
	return &Handler{logDir: logDir, token: token, env: env}
}

// RegisterRoutes attaches log viewer endpoints to the given router group.
// GET /internal/logs       — list available log files
// GET /internal/logs/:date — view log contents (date format: YYYY-MM-DD)
// GET /internal/logs/ui    — web UI for browsing logs
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	g := rg.Group("/internal/logs")
	g.Use(h.authGuard())
	g.GET("", h.listFiles)
	g.GET("/ui", h.webUI)
	g.GET("/:date", h.viewFile)
}

// authGuard returns middleware that checks X-Log-Token header.
// If LOG_VIEWER_TOKEN is set, it must match exactly.
// If empty, access is only allowed when APP_ENV is "local" or "development".
func (h *Handler) authGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		if h.token != "" {
			if c.GetHeader("X-Log-Token") != h.token {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid or missing log token"})
				return
			}
		} else {
			env := strings.ToLower(h.env)
			if env != "local" && env != "development" {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
					"error": "log viewer requires LOG_VIEWER_TOKEN in production",
				})
				return
			}
		}
		c.Next()
	}
}

// logEntry represents metadata about a log file.
type logEntry struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime string `json:"mod_time"`
}

// listFiles returns a JSON array of available log files, newest first.
func (h *Handler) listFiles(c *gin.Context) {
	entries, err := os.ReadDir(h.logDir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot read log directory"})
		return
	}

	var files []logEntry
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".log") {
			continue
		}
		info, _ := e.Info()
		if info == nil {
			continue
		}
		files = append(files, logEntry{
			Name:    e.Name(),
			Size:    info.Size(),
			ModTime: info.ModTime().UTC().Format(time.RFC3339),
		})
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Name > files[j].Name // newest first
	})

	c.JSON(http.StatusOK, gin.H{"files": files})
}

// viewFile returns the content of a specific day's log file.
// Lines are returned newest-first. Accepts ?q=keyword for search.
func (h *Handler) viewFile(c *gin.Context) {
	date := c.Param("date")
	// Validate date format to prevent path traversal.
	if _, err := time.Parse("2006-01-02", date); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
		return
	}

	fileName := "app-" + date + ".log"
	absPath := filepath.Join(h.logDir, fileName)

	// Ensure the resolved path is within logDir (prevent path traversal).
	absPath = filepath.Clean(absPath)
	basePath := filepath.Clean(h.logDir)
	if !strings.HasPrefix(absPath, basePath) {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	f, err := os.Open(absPath)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "log file not found"})
		return
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	// Increase buffer for long lines.
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	searchQuery := strings.ToLower(c.Query("q"))

	for scanner.Scan() {
		line := scanner.Text()
		if searchQuery != "" {
			if !strings.Contains(strings.ToLower(line), searchQuery) {
				continue
			}
		}
		lines = append(lines, line)
	}

	// Reverse so newest entries appear first.
	for i, j := 0, len(lines)-1; i < j; i, j = i+1, j-1 {
		lines[i], lines[j] = lines[j], lines[i]
	}

	format := c.DefaultQuery("format", "json")
	if format == "text" {
		c.String(http.StatusOK, strings.Join(lines, "\n"))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"date": date,
		"file": fileName,
		"lines": lines,
		"total": len(lines),
	})
}

// webUI returns a self-contained HTML page for browsing logs.
func (h *Handler) webUI(c *gin.Context) {
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, logViewerHTML)
}

const logViewerHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>WMS Log Viewer</title>
<style>
*{box-sizing:border-box;margin:0;padding:0}
body{font-family:Inter,system-ui,-apple-system,sans-serif;background:#0f172a;color:#e2e8f0;padding:16px}
h1{font-size:1.25rem;margin-bottom:12px;color:#38bdf8}
.bar{display:flex;gap:8px;margin-bottom:12px;flex-wrap:wrap;align-items:center}
.bar select,.bar input,.bar button{padding:6px 10px;border-radius:6px;border:1px solid #334155;background:#1e293b;color:#e2e8f0;font-size:13px}
.bar input{flex:1;min-width:180px}
.bar button{background:#2563eb;border:none;cursor:pointer;color:#fff;font-weight:600}
.bar button:hover{background:#1d4ed8}
.bar button:disabled{opacity:.5;cursor:default}
#status{font-size:12px;color:#94a3b8}
.logs{background:#1e293b;border-radius:8px;overflow:hidden}
.logs pre{padding:12px;overflow-x:auto;font-size:12px;line-height:1.6;max-height:80vh;overflow-y:auto;white-space:pre-wrap;word-break:break-all}
.file-list{margin-bottom:12px}
.file-list .file-item{padding:6px 10px;border-radius:4px;cursor:pointer;display:flex;justify-content:space-between;font-size:13px;border-bottom:1px solid #334155}
.file-list .file-item:hover{background:#334155}
</style>
</head>
<body>
<h1>WMS Log Viewer</h1>
<div class="bar">
  <select id="fileSelect"></select>
  <input id="searchBox" placeholder="Search keywords..." />
  <button id="searchBtn" onclick="loadLogs()">Search</button>
  <button onclick="loadFiles()">Refresh</button>
  <span id="status"></span>
</div>
<div class="logs"><pre id="logContent">Select a date to view logs.</pre></div>
<script>
const token = document.cookie.match(/log_token=([^;]+)/)?.[1] || '';
const headers = {'X-Log-Token': token};
const $ = id => document.getElementById(id);

async function loadFiles(){
  try{
    const r = await fetch('/internal/logs',{headers});
    const d = await r.json();
    const sel = $('fileSelect');
    sel.innerHTML = '';
    (d.files||[]).forEach(f=>{
      const o = document.createElement('option');
      o.value = f.name.replace('app-','').replace('.log','');
      o.textContent = f.name + ' (' + (f.size/1024).toFixed(1) + ' KB)';
      sel.appendChild(o);
    });
  }catch(e){$('logContent').textContent='Failed to load files: '+e.message}
}

async function loadLogs(){
  const date = $('fileSelect').value;
  if(!date)return;
  const q = $('searchBox').value;
  $('status').textContent='Loading...';
  try{
    const r = await fetch('/internal/logs/'+date+'?format=text'+(q?'&q='+encodeURIComponent(q):''),{headers});
    if(!r.ok){$('logContent').textContent='Error: '+r.status;return}
    const t = await r.text();
    $('logContent').textContent = t || '(no matching lines)';
    $('status').textContent='Lines: '+t.split('\n').filter(l=>l).length;
  }catch(e){$('logContent').textContent='Error: '+e.message}
  finally{$('status').textContent=''}
}

$('fileSelect').addEventListener('change', loadLogs);
loadFiles();
</script>
</body>
</html>`