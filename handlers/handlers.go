package handlers

import (
    "context"
    "database/sql"
    "encoding/json"
    "fmt"
    "io"
    "mime"
    "net/http"
    "os"
    "path/filepath"
    "strconv"
    "strings"
    "time"

    _ "github.com/lib/pq"
)

type Handler struct {
    DB *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
    return &Handler{DB: db}
}

type uploadResponse struct {
    ID         int64  `json:"id"`
    Filename   string `json:"filename"`
    URL        string `json:"url"`
    Size       int64  `json:"size"`
    ContentType string `json:"content_type"`
}

var allowedTypes = map[string]bool{
    "image/jpeg": true,
    "image/png":  true,
    "image/gif":  true,
    "image/webp": true,
}

const maxUploadSize = 10 << 20 // 10 MB

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
    // limit request size
    r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize+1024)
    if err := r.ParseMultipartForm(maxUploadSize); err != nil {
        http.Error(w, "file too large", http.StatusBadRequest)
        return
    }
    file, header, err := r.FormFile("file")
    if err != nil {
        http.Error(w, "file is required (form field 'file')", http.StatusBadRequest)
        return
    }
    defer file.Close()

    // read first 512 bytes to detect content type
    buf := make([]byte, 512)
    n, _ := file.Read(buf)
    contentType := http.DetectContentType(buf[:n])
    if !allowedTypes[contentType] {
        http.Error(w, "unsupported file type", http.StatusBadRequest)
        return
    }

    // reset file reader
    if seeker, ok := file.(io.Seeker); ok {
        seeker.Seek(0, io.SeekStart)
    } else {
        // fallback: re-open via temp file (rare)
        http.Error(w, "cannot read uploaded file", http.StatusInternalServerError)
        return
    }

    // sanitize filename and create unique name
    origName := filepath.Base(header.Filename)
    ext := filepath.Ext(origName)
    if ext == "" {
        // try to infer ext from content type
        exts, _ := mime.ExtensionsByType(contentType)
        if len(exts) > 0 {
            ext = exts[0]
        }
    }
    timestamp := time.Now().UnixNano()
    filename := fmt.Sprintf("%d_%s%s", timestamp, strings.ReplaceAll(strings.TrimSuffix(origName, ext), " ", "_"), ext)
    dstPath := filepath.Join("uploads", filename)

    out, err := os.Create(dstPath)
    if err != nil {
        http.Error(w, "failed to create file", http.StatusInternalServerError)
        return
    }
    defer out.Close()

    written, err := io.Copy(out, file)
    if err != nil {
        http.Error(w, "failed to write file", http.StatusInternalServerError)
        return
    }

    // store metadata in DB
    ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
    defer cancel()

    var id int64
    err = h.DB.QueryRowContext(ctx, "INSERT INTO images (filename, path, content_type, size) VALUES ($1, $2, $3, $4) RETURNING id", filename, dstPath, contentType, written).Scan(&id)
    if err != nil {
        http.Error(w, "failed to save metadata", http.StatusInternalServerError)
        return
    }

    resp := uploadResponse{
        ID:         id,
        Filename:   filename,
        URL:        "/uploads/" + filename,
        Size:       written,
        ContentType: contentType,
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

func (h *Handler) GetImage(w http.ResponseWriter, r *http.Request) {
    idStr := strings.TrimPrefix(r.URL.Path, "/api/images/")
    id, err := strconv.ParseInt(idStr, 10, 64)
    if err != nil {
        http.Error(w, "invalid id", http.StatusBadRequest)
        return
    }

    ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
    defer cancel()

    var filename, path, contentType string
    var size int64
    err = h.DB.QueryRowContext(ctx, "SELECT filename, path, content_type, size FROM images WHERE id = $1", id).Scan(&filename, &path, &contentType, &size)
    if err != nil {
        if err == sql.ErrNoRows {
            http.NotFound(w, r)
            return
        }
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }

    out := map[string]interface{}{
        "id": id,
        "filename": filename,
        "url": "/uploads/" + filename,
        "size": size,
        "content_type": contentType,
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(out)
}
