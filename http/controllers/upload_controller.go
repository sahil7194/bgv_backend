package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"backend_bgv/utils"
)

// UploadController stores verification files on local disk and serves them back
// to signed-in users. Verification records keep the returned path (uploads/<name>)
// in their *_file columns and file lists.
type UploadController struct {
	dir      string
	maxBytes int64
}

func NewUploadController(dir string, maxMB int) *UploadController {
	return &UploadController{dir: dir, maxBytes: int64(maxMB) << 20}
}

// Images and PDFs only: what verification proofs are.
var uploadTypes = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/webp":      ".webp",
	"image/gif":       ".gif",
	"application/pdf": ".pdf",
}

var (
	unsafeNameChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)
	storedName      = regexp.MustCompile(`^[a-f0-9]{24}-[A-Za-z0-9._-]{1,120}$`)
)

type uploadResource struct {
	Path        string `json:"path"`
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
}

// uploadError is why a file was not stored.
type uploadError struct {
	kind string // missing, too_big, bad_type, server
	msg  string
	err  error
}

// receive stores the multipart field "file" after checking its size and its
// type from the file's bytes. The caller writes the response.
func (c *UploadController) receive(w http.ResponseWriter, r *http.Request) (uploadResource, *uploadError) {
	tooBig := &uploadError{kind: "too_big", msg: fmt.Sprintf("file must be at most %d MB", c.maxBytes>>20)}
	r.Body = http.MaxBytesReader(w, r.Body, c.maxBytes+1<<20)
	file, header, err := r.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return uploadResource{}, tooBig
		}
		return uploadResource{}, &uploadError{kind: "missing", msg: "send one file in the multipart field \"file\""}
	}
	defer file.Close()
	if header.Size > c.maxBytes {
		return uploadResource{}, tooBig
	}

	// Trust the bytes, not the client's content type.
	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	contentType := http.DetectContentType(head[:n])
	ext, ok := uploadTypes[contentType]
	if !ok {
		return uploadResource{}, &uploadError{kind: "bad_type", msg: "file must be a JPG, PNG, WebP, GIF or PDF"}
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return uploadResource{}, &uploadError{kind: "server", err: fmt.Errorf("upload seek: %w", err)}
	}

	base := strings.TrimSuffix(filepath.Base(header.Filename), filepath.Ext(header.Filename))
	base = strings.Trim(unsafeNameChars.ReplaceAllString(base, "-"), "-.")
	if len(base) > 80 {
		base = base[:80]
	}
	if base == "" {
		base = "file"
	}
	id := make([]byte, 12)
	if _, err := rand.Read(id); err != nil {
		return uploadResource{}, &uploadError{kind: "server", err: fmt.Errorf("upload id: %w", err)}
	}
	name := hex.EncodeToString(id) + "-" + base + ext

	if err := os.MkdirAll(c.dir, 0o750); err != nil {
		return uploadResource{}, &uploadError{kind: "server", err: fmt.Errorf("upload dir: %w", err)}
	}
	dst, err := os.OpenFile(filepath.Join(c.dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return uploadResource{}, &uploadError{kind: "server", err: fmt.Errorf("upload create: %w", err)}
	}
	size, err := io.Copy(dst, file)
	if closeErr := dst.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(filepath.Join(c.dir, name))
		return uploadResource{}, &uploadError{kind: "server", err: fmt.Errorf("upload write: %w", err)}
	}
	return uploadResource{Path: "uploads/" + name, Name: base + ext, Size: size, ContentType: contentType}, nil
}

// remove deletes a stored file (when recording it failed).
func (c *UploadController) remove(path string) {
	os.Remove(filepath.Join(c.dir, strings.TrimPrefix(path, "uploads/")))
}

// Store POST /api/uploads — multipart form with one `file`.
func (c *UploadController) Store(w http.ResponseWriter, r *http.Request) {
	res, uerr := c.receive(w, r)
	if uerr != nil {
		if uerr.kind == "server" {
			serverError(w, "upload", uerr.err)
			return
		}
		utils.ValidationError(w, map[string]string{"file": uerr.msg})
		return
	}
	utils.Success(w, http.StatusCreated, "file uploaded successfully", res)
}

// Show GET /api/uploads/{name} — the file itself, for signed-in users.
func (c *UploadController) Show(w http.ResponseWriter, r *http.Request) {
	c.serve(w, r, r.PathValue("name"))
}

// serve writes a stored file, or a 404.
func (c *UploadController) serve(w http.ResponseWriter, r *http.Request, name string) {
	if !storedName.MatchString(name) {
		utils.Error(w, http.StatusNotFound, "file not found")
		return
	}
	f, err := os.Open(filepath.Join(c.dir, name))
	if err != nil {
		utils.Error(w, http.StatusNotFound, "file not found")
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		serverError(w, "upload stat", err)
		return
	}
	if ct := mime.TypeByExtension(filepath.Ext(name)); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": name[25:]}))
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeContent(w, r, name, info.ModTime(), f)
}
