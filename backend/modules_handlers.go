package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxVideoSize      = 500 << 20
	maxFileSize       = 50 << 20
	maxTitleLen       = 150
	maxDescLen        = 500
	maxContentLen     = 100_000
	transferTimeout   = 30 * time.Minute
	signedURLTTL      = 6 * time.Hour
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

func (a *API) registerModuleRoutes(mux *http.ServeMux) {
	authed := func(h http.HandlerFunc) http.Handler { return a.requireAuth(h) }
	teacher := func(h http.HandlerFunc) http.Handler { return a.requireAuth(requireRole(RoleTeacher, h)) }

	mux.Handle("GET /api/modules", authed(a.listModules))
	mux.Handle("GET /api/modules/{id}", authed(a.getModule))
	mux.Handle("POST /api/modules", teacher(a.createModule))
	mux.Handle("PUT /api/modules/{id}", teacher(a.updateModule))
	mux.Handle("DELETE /api/modules/{id}", teacher(a.deleteModule))
	mux.Handle("POST /api/modules/{id}/move", teacher(a.moveModule))
	mux.Handle("POST /api/modules/{id}/attachments", teacher(a.uploadAttachment))
	mux.Handle("POST /api/modules/{id}/links", teacher(a.addVideoLink))
	mux.Handle("DELETE /api/modules/{id}/attachments/{aid}", teacher(a.deleteAttachment))
	// Без заголовка Authorization (<video src> его не шлёт): доступ по подписанной ссылке.
	mux.HandleFunc("GET /api/files/{id}", a.serveFile)
}

// ---------- подписанные ссылки ----------

func (a *API) sign(id string, exp int64) string {
	mac := hmac.New(sha256.New, a.cfg.JWTSecret)
	mac.Write([]byte("file:" + id + ":" + strconv.FormatInt(exp, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

func (a *API) fileURL(id string) string {
	exp := time.Now().Add(signedURLTTL).Unix()
	return "/api/files/" + id + "?exp=" + strconv.FormatInt(exp, 10) + "&sig=" + a.sign(id, exp)
}

func (a *API) verifySignature(id string, r *http.Request) bool {
	exp, err := strconv.ParseInt(r.URL.Query().Get("exp"), 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return false
	}
	return hmac.Equal([]byte(r.URL.Query().Get("sig")), []byte(a.sign(id, exp)))
}

// withURLs заполняет URL вложений: подписанный для файлов, embed для ссылок.
func (a *API) withURLs(list []Attachment) []Attachment {
	for i := range list {
		if list[i].Kind == kindVideoLink {
			list[i].URL = list[i].external
		} else {
			list[i].URL = a.fileURL(list[i].ID)
		}
	}
	return list
}

// ---------- модули ----------

func (a *API) listModules(w http.ResponseWriter, r *http.Request) {
	onlyPublished := userFromContext(r.Context()).Role != RoleTeacher
	list, err := a.store.ListModules(r.Context(), onlyPublished)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (a *API) getModule(w http.ResponseWriter, r *http.Request) {
	onlyPublished := userFromContext(r.Context()).Role != RoleTeacher
	m, err := a.store.ModuleByID(r.Context(), r.PathValue("id"), onlyPublished)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "модуль не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	m.Attachments = a.withURLs(m.Attachments)
	writeJSON(w, http.StatusOK, m)
}

type moduleRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Published   bool   `json:"published"`
}

func parseModuleRequest(w http.ResponseWriter, r *http.Request) (ModuleInput, bool) {
	var req moduleRequest
	if !decode(w, r, &req) {
		return ModuleInput{}, false
	}
	in := ModuleInput{
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		Content:     req.Content,
		Published:   req.Published,
	}
	switch {
	case in.Title == "" || utf8.RuneCountInString(in.Title) > maxTitleLen:
		writeError(w, http.StatusBadRequest, "название должно содержать от 1 до 150 символов")
	case utf8.RuneCountInString(in.Description) > maxDescLen:
		writeError(w, http.StatusBadRequest, "описание не должно быть длиннее 500 символов")
	case utf8.RuneCountInString(in.Content) > maxContentLen:
		writeError(w, http.StatusBadRequest, "текст лекции слишком длинный")
	default:
		return in, true
	}
	return ModuleInput{}, false
}

func (a *API) createModule(w http.ResponseWriter, r *http.Request) {
	in, ok := parseModuleRequest(w, r)
	if !ok {
		return
	}
	id, err := a.store.CreateModule(r.Context(), in, userFromContext(r.Context()).ID)
	if err != nil {
		serverError(w, err)
		return
	}
	m, err := a.store.ModuleByID(r.Context(), id, false)
	if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (a *API) updateModule(w http.ResponseWriter, r *http.Request) {
	in, ok := parseModuleRequest(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if err := a.store.UpdateModule(r.Context(), id, in); errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "модуль не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	m, err := a.store.ModuleByID(r.Context(), id, false)
	if err != nil {
		serverError(w, err)
		return
	}
	m.Attachments = a.withURLs(m.Attachments)
	writeJSON(w, http.StatusOK, m)
}

func (a *API) deleteModule(w http.ResponseWriter, r *http.Request) {
	names, err := a.store.DeleteModule(r.Context(), r.PathValue("id"))
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "модуль не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	for _, n := range names {
		a.removeFile(n)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) moveModule(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Direction int `json:"direction"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Direction != -1 && req.Direction != 1 {
		writeError(w, http.StatusBadRequest, "direction должен быть -1 или 1")
		return
	}
	if err := a.store.MoveModule(r.Context(), r.PathValue("id"), req.Direction); errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "модуль не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------- вложения ----------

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
	if _, err := a.store.ModuleByID(r.Context(), moduleID, false); errors.Is(err, ErrNotFound) {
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
		allowed, limit, storedKind = videoTypes, maxVideoSize, kindVideoFile
	case "file":
		allowed, limit, storedKind = fileTypes, maxFileSize, kindFile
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

	att := Attachment{
		ID: id, Kind: storedKind, Size: n, storedName: stored,
		Title: cleanTitle(title, strings.TrimSuffix(filename, filepath.Ext(filename))),
		Name:  truncateRunes(filename, 200),
	}
	if err := a.store.AddAttachment(r.Context(), moduleID, att); err != nil {
		a.removeFile(stored)
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "модуль не найден")
		} else {
			serverError(w, err)
		}
		return
	}
	writeJSON(w, http.StatusCreated, a.withURLs([]Attachment{att})[0])
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}

var (
	youtubeIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	vimeoIDRe   = regexp.MustCompile(`^[0-9]{5,12}$`)
)

// embedURL превращает обычную ссылку YouTube/Vimeo в безопасный embed-адрес.
// В iframe попадает только адрес, собранный нами из проверенного ID.
func embedURL(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", false
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	segs := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch host {
	case "youtu.be":
		if youtubeIDRe.MatchString(segs[0]) {
			return "https://www.youtube-nocookie.com/embed/" + segs[0], true
		}
	case "youtube.com", "m.youtube.com", "music.youtube.com":
		id := ""
		switch {
		case u.Path == "/watch":
			id = u.Query().Get("v")
		case len(segs) == 2 && (segs[0] == "embed" || segs[0] == "shorts" || segs[0] == "live"):
			id = segs[1]
		}
		if youtubeIDRe.MatchString(id) {
			return "https://www.youtube-nocookie.com/embed/" + id, true
		}
	case "vimeo.com", "player.vimeo.com":
		id := segs[len(segs)-1]
		if segs[0] == "video" && len(segs) > 1 {
			id = segs[1]
		}
		if vimeoIDRe.MatchString(id) {
			return "https://player.vimeo.com/video/" + id, true
		}
	}
	return "", false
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
	att := Attachment{ID: id, Kind: kindVideoLink, Title: cleanTitle(req.Title, "Видео"), external: embed}
	if err := a.store.AddAttachment(r.Context(), r.PathValue("id"), att); errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "модуль не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a.withURLs([]Attachment{att})[0])
}

func (a *API) deleteAttachment(w http.ResponseWriter, r *http.Request) {
	stored, err := a.store.DeleteAttachment(r.Context(), r.PathValue("id"), r.PathValue("aid"))
	if errors.Is(err, ErrNotFound) {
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
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	} else if err != nil {
		serverError(w, err)
		return
	}
	if att.storedName != filepath.Base(att.storedName) {
		writeError(w, http.StatusNotFound, "файл не найден")
		return
	}
	f, err := os.Open(filepath.Join(a.cfg.UploadDir, att.storedName))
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

	ext := strings.ToLower(filepath.Ext(att.storedName))
	ctype, ok := videoTypes[ext]
	if !ok {
		ctype = fileTypes[ext]
	}
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	disposition := "attachment"
	if att.Kind == kindVideoFile || ext == ".pdf" || ext == ".png" || ext == ".jpg" || ext == ".jpeg" {
		disposition = "inline"
	}
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, max-age=3600")
	h.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": att.Name}))
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(transferTimeout))
	http.ServeContent(w, r, att.storedName, stat.ModTime(), f)
}
