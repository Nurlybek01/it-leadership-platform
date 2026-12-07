package httpapi

import (
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"backend/internal/store"
)

const (
	maxVideoSize      = 500 << 20
	maxFileSize       = 50 << 20
	transferTimeout   = 30 * time.Minute
	multipartOverhead = 1 << 20
)

// Допустимые расширения и фиксированные Content-Type (тип от клиента не доверяем).
var videoTypes = map[string]string{
	".mp4": "video/mp4", ".m4v": "video/mp4", ".webm": "video/webm",
	".ogv": "video/ogg", ".mov": "video/quicktime",
}

var fileTypes = map[string]string{
	".pdf":  "application/pdf",
	".doc":  "application/msword",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".ppt":  "application/vnd.ms-powerpoint",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".xls":  "application/vnd.ms-excel",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".txt":  "text/plain; charset=utf-8",
	".zip":  "application/zip",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
}

func (a *API) removeFile(stored string) {
	if stored == "" || stored != filepath.Base(stored) {
		return
	}
	if err := os.Remove(filepath.Join(a.cfg.UploadDir, stored)); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Println("не удалось удалить файл:", err)
	}
}

func readField(r io.Reader) string {
	b, _ := io.ReadAll(io.LimitReader(r, 1024))
	return strings.TrimSpace(string(b))
}

func cleanTitle(title, fallback string) string {
	title = strings.TrimSpace(strings.ToValidUTF8(title, "�"))
	if title == "" {
		title = fallback
	}
	if utf8.RuneCountInString(title) > maxTitleLen {
		title = string([]rune(title)[:maxTitleLen])
	}
	return title
}

// uploadAttachment принимает multipart-форму: поля kind ("video"|"file") и title
// должны идти ДО поля file — тело читается потоком, без буферизации в памяти.
func (a *API) uploadAttachment(w http.ResponseWriter, r *http.Request) {
	moduleID := r.PathValue("id")
	if _, err := a.store.ModuleByID(r.Context(), moduleID, false); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "модуль не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}

	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(transferTimeout))
	_ = rc.SetWriteDeadline(time.Now().Add(transferTimeout))
	r.Body = http.MaxBytesReader(w, r.Body, maxVideoSize+multipartOverhead)

	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "ожидается multipart-форма")
		return
	}

	var kind, title string
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			writeError(w, http.StatusBadRequest, "файл не передан")
			return
		} else if err != nil {
			uploadError(w, err)
			return
		}
		switch part.FormName() {
		case "kind":
			kind = readField(part)
		case "title":
			title = readField(part)
		case "file":
			a.saveUpload(w, r, moduleID, kind, title, part.FileName(), part)
			return
		}
	}
}

func uploadError(w http.ResponseWriter, err error) {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		writeError(w, http.StatusRequestEntityTooLarge, "файл слишком большой")
		return
	}
	writeError(w, http.StatusBadRequest, "не удалось прочитать загрузку")
}

func (a *API) saveUpload(w http.ResponseWriter, r *http.Request, moduleID, kind, title, filename string, src io.Reader) {
	var allowed map[string]string
	var limit int64
	var storedKind string
	switch kind {
	case "video":
		allowed, limit, storedKind = videoTypes, maxVideoSize, store.KindVideoFile
	case "file":
		allowed, limit, storedKind = fileTypes, maxFileSize, store.KindFile
	default:
		writeError(w, http.StatusBadRequest, "kind должен быть video или file (и идти перед файлом)")
		return
	}
	filename = strings.ToValidUTF8(filepath.Base(strings.ReplaceAll(filename, "\\", "/")), "�")
	ext := strings.ToLower(filepath.Ext(filename))
	if _, ok := allowed[ext]; !ok {
		writeError(w, http.StatusBadRequest, "неподдерживаемый формат файла")
		return
	}

	id, err := a.store.NewAttachmentID(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	stored := id + ext
	f, err := os.OpenFile(filepath.Join(a.cfg.UploadDir, stored), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		serverError(w, err)
		return
	}
	n, err := io.Copy(f, io.LimitReader(src, limit+1))
	closeErr := f.Close()
	if err == nil && closeErr != nil {
		err = closeErr
	}
	if err != nil {
		a.removeFile(stored)
		uploadError(w, err)
		return
	}
	if n > limit {
		a.removeFile(stored)
		writeError(w, http.StatusRequestEntityTooLarge, "файл слишком большой")
		return
	}
	if n == 0 {
		a.removeFile(stored)
		writeError(w, http.StatusBadRequest, "файл пустой")
		return
	}

	att := store.Attachment{
		ID: id, Kind: storedKind, Size: n, StoredName: stored,
		Title: cleanTitle(title, strings.TrimSuffix(filename, filepath.Ext(filename))),
		Name:  truncateRunes(filename, 200),
	}
	if err := a.store.AddAttachment(r.Context(), moduleID, att); err != nil {
		a.removeFile(stored)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "модуль не найден")
		} else {
			serverError(w, err)
		}
		return
	}
	writeJSON(w, http.StatusCreated, a.withURLs([]store.Attachment{att}, userFromContext(r.Context()))[0])
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

func (a *API) addVideoLink(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
		URL   string `json:"url"`
	}
	if !decode(w, r, &req) {
		return
	}
	embed, ok := embedURL(req.URL)
	if !ok {
		writeError(w, http.StatusBadRequest, "поддерживаются ссылки YouTube и Vimeo")
		return
	}
	id, err := a.store.NewAttachmentID(r.Context())
	if err != nil {
		serverError(w, err)
		return
	}
	att := store.Attachment{ID: id, Kind: store.KindVideoLink, Title: cleanTitle(req.Title, "Видео"), External: embed}
	if err := a.store.AddAttachment(r.Context(), r.PathValue("id"), att); errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "модуль не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a.withURLs([]store.Attachment{att}, userFromContext(r.Context()))[0])
}

func (a *API) deleteAttachment(w http.ResponseWriter, r *http.Request) {
	stored, err := a.store.DeleteAttachment(r.Context(), r.PathValue("id"), r.PathValue("aid"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "вложение не найдено")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	a.removeFile(stored)
	w.WriteHeader(http.StatusNoContent)
}

// serveFile отдаёт файл с поддержкой Range (перемотка видео).
func (a *API) serveFile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !a.verifySignature(id, r) {
		writeError(w, http.StatusForbidden, "ссылка недействительна или устарела")
		return
	}
	att, err := a.store.AttachmentByID(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	if att.StoredName != filepath.Base(att.StoredName) {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	f, err := os.Open(filepath.Join(a.cfg.UploadDir, att.StoredName))
	if err != nil {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil {
		serverError(w, err)
		return
	}
	userID := r.URL.Query().Get("uid")
	if userID != "" && att.Kind == store.KindFile && r.Method == http.MethodGet {
		if err := a.store.RecordMaterialDownload(r.Context(), userID, att.ID); err != nil {
			serverError(w, err)
			return
		}
	}

	ext := strings.ToLower(filepath.Ext(att.StoredName))
	ctype, ok := videoTypes[ext]
	if !ok {
		ctype = fileTypes[ext]
	}
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	disposition := "attachment"
	if att.Kind == store.KindVideoFile || ext == ".pdf" || ext == ".png" || ext == ".jpg" || ext == ".jpeg" {
		disposition = "inline"
	}
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, max-age=3600")
	h.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": att.Name}))
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(transferTimeout))
	http.ServeContent(w, r, att.StoredName, stat.ModTime(), f)
}
