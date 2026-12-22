package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/victor-lis-bronzo/professional-hub/internal/blob"
	"github.com/victor-lis-bronzo/professional-hub/internal/httpserver"
	"github.com/victor-lis-bronzo/professional-hub/internal/store"
)

// MaxFileSize é o limite por arquivo anexado.
const MaxFileSize = 10 << 20

// allowedTypes são os únicos tipos aceitos, por extensão. O tipo é decidido pela
// extensão confirmada pelo conteúdo, nunca pelo Content-Type enviado pelo cliente.
var allowedTypes = map[string]string{
	".pdf":  "application/pdf",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".txt":  "text/plain; charset=utf-8",
	".md":   "text/plain; charset=utf-8",
}

// Blobs é o armazenamento dos arquivos (disco local hoje, S3 depois).
type Blobs interface {
	Put(key string, r io.Reader) error
	Open(key string) (io.ReadCloser, error)
	Delete(key string) error
}

func (a *API) listCompanies(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	cs, err := repo.ListCompanies(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"companies": cs})
}

func (a *API) getCompany(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	c, err := repo.GetCompany(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, c)
}

func (a *API) addLink(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	var b struct {
		Label   string `json:"label"`
		URL     string `json:"url"`
		Purpose string `json:"purpose"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&b); err != nil {
		httpserver.WriteError(w, http.StatusBadRequest, "corpo da requisição não é um JSON válido")
		return
	}
	if b.Purpose == "" {
		b.Purpose = "pesquisa"
	}
	l, err := repo.AddCompanyLink(r.Context(), r.PathValue("id"), b.Label, b.URL, b.Purpose, store.ActorUser)
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusCreated, l)
}

// sniffOK confere se o conteúdo bate com a extensão declarada.
func sniffOK(ext string, head []byte) bool {
	switch ext {
	case ".pdf":
		return strings.HasPrefix(string(head), "%PDF-")
	case ".png":
		return strings.HasPrefix(string(head), "\x89PNG\r\n\x1a\n")
	case ".jpg", ".jpeg":
		return len(head) > 3 && head[0] == 0xFF && head[1] == 0xD8 && head[2] == 0xFF
	default: // texto: sem bytes nulos
		return !strings.ContainsRune(string(head), 0)
	}
}

// uploadFile recebe multipart (campo "file", e opcionalmente "label") e anexa o
// arquivo à empresa ou à candidatura da URL.
func (a *API) uploadFile(parent string) func(http.ResponseWriter, *http.Request, *store.Repo) {
	return func(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
		r.Body = http.MaxBytesReader(w, r.Body, MaxFileSize+(64<<10))
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			var tooBig *http.MaxBytesError
			if errors.As(err, &tooBig) {
				httpserver.WriteError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("arquivo grande demais: o limite é %d MB", MaxFileSize>>20))
				return
			}
			httpserver.WriteError(w, http.StatusBadRequest, "envie o arquivo como multipart/form-data, no campo \"file\"")
			return
		}
		defer r.MultipartForm.RemoveAll()
		file, hdr, err := r.FormFile("file")
		if err != nil {
			httpserver.WriteError(w, http.StatusBadRequest, "campo \"file\" ausente")
			return
		}
		defer file.Close()
		name := filepath.Base(strings.ReplaceAll(hdr.Filename, `\`, "/"))
		ext := strings.ToLower(filepath.Ext(name))
		mt, ok := allowedTypes[ext]
		if !ok {
			httpserver.WriteError(w, http.StatusUnsupportedMediaType, "tipo de arquivo não permitido; aceitos: pdf, png, jpg, txt, md")
			return
		}
		if hdr.Size > MaxFileSize {
			httpserver.WriteError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("arquivo grande demais: o limite é %d MB", MaxFileSize>>20))
			return
		}
		head := make([]byte, 512)
		n, _ := io.ReadFull(file, head)
		if n == 0 {
			httpserver.WriteError(w, http.StatusUnprocessableEntity, "o arquivo está vazio")
			return
		}
		if !sniffOK(ext, head[:n]) {
			httpserver.WriteError(w, http.StatusUnsupportedMediaType, "o conteúdo do arquivo não corresponde à extensão "+ext)
			return
		}
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			fail(w, err)
			return
		}
		key := repo.NewStorageKey()
		if err := a.files.Put(key, file); err != nil {
			log.Printf("api: gravar arquivo: %v", err)
			httpserver.WriteError(w, http.StatusInternalServerError, "não foi possível gravar o arquivo; nada foi salvo, tente novamente")
			return
		}
		in := store.FileInput{Label: r.FormValue("label"), Filename: name, MimeType: mt, SizeBytes: hdr.Size, StorageKey: key, Origin: store.ActorUser}
		if parent == "company" {
			in.CompanyID = r.PathValue("id")
		} else {
			in.ApplicationID = r.PathValue("id")
		}
		att, err := repo.AddFile(r.Context(), in)
		if err != nil {
			_ = a.files.Delete(key) // não deixa arquivo órfão
			fail(w, err)
			return
		}
		httpserver.WriteJSON(w, http.StatusCreated, att)
	}
}

func (a *API) downloadFile(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	att, err := repo.GetFile(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	f, err := a.files.Open(att.StorageKey)
	if err != nil {
		if errors.Is(err, blob.ErrNotFound) {
			httpserver.WriteError(w, http.StatusNotFound, "o arquivo não está mais no armazenamento")
			return
		}
		fail(w, err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", att.MimeType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "sandbox")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": att.Filename}))
	_, _ = io.Copy(w, f)
}

func (a *API) deleteAttachment(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	if err := repo.DeleteAttachment(r.Context(), r.PathValue("id")); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) listTrash(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	items, err := repo.ListTrash(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *API) restore(w http.ResponseWriter, r *http.Request, repo *store.Repo) {
	if err := repo.RestoreFromTrash(r.Context(), r.PathValue("kind"), r.PathValue("id")); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
