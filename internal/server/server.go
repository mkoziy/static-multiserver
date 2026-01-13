package server

import (
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"static-multiserver/internal/config"
)

type Server struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Server {
	// ensure common mime types
	mime.AddExtensionType(".js", "application/javascript")
	mime.AddExtensionType(".wasm", "application/wasm")
	mime.AddExtensionType(".css", "text/css")
	mime.AddExtensionType(".json", "application/json")
	return &Server{cfg: cfg}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	proj, relPath := s.findProject(r)
	if proj == nil {
		http.NotFound(w, r)
		return
	}

	// apply global headers first, then project headers
	for k, v := range s.cfg.GlobalHeaders {
		w.Header().Set(k, v)
	}
	for k, v := range proj.Headers {
		w.Header().Set(k, v)
	}

	// ensure path is clean
	relPath = path.Clean("/" + relPath)
	fsPath := filepath.Join(proj.DistPath, filepath.FromSlash(strings.TrimPrefix(relPath, "/")))

	// protect against path traversal: resolved path must be inside proj.DistPath
	absDist, err := filepath.Abs(proj.DistPath)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	absFsPath, err := filepath.Abs(fsPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !strings.HasPrefix(absFsPath, absDist) {
		// outside of project directory
		http.NotFound(w, r)
		return
	}

	// if path points to dir, try index file
	fi, err := os.Stat(fsPath)
	if err == nil && fi.IsDir() {
		fsPath = filepath.Join(fsPath, proj.IndexFile)
	}

	// try to open file
	f, err := os.Open(fsPath)
	if err != nil {
		// if SPA enabled, serve index file
		if proj.Spa {
			idx := filepath.Join(proj.DistPath, proj.IndexFile)
			i, err2 := os.Open(idx)
			if err2 == nil {
				defer i.Close()
				// set cookie so subsequent asset requests include project identifier
				http.SetCookie(w, &http.Cookie{
					Name:     "project",
					Value:    proj.Name,
					Path:     "/",
					SameSite: http.SameSiteLaxMode,
				})
				w.Header().Set("Content-Type", detectContentType(idx))
				io.Copy(w, i)
				return
			}
		}
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	// set cookie when serving the index HTML so browser will send it on later asset requests
	if filepath.Base(fsPath) == proj.IndexFile {
		http.SetCookie(w, &http.Cookie{
			Name:     "project",
			Value:    proj.Name,
			Path:     "/",
			SameSite: http.SameSiteLaxMode,
		})
	}

	// content-type
	w.Header().Set("Content-Type", detectContentType(fsPath))

	// for HEAD requests, don't write body
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}

	io.Copy(w, f)
}

func detectContentType(name string) string {
	ext := strings.ToLower(path.Ext(name))
	if t := mime.TypeByExtension(ext); t != "" {
		return t
	}
	// fallback
	return "application/octet-stream"
}

// findProject determines project by cookie first, then by Host subdomain, then by URL path prefix
// returns project and relative path inside project
func (s *Server) findProject(r *http.Request) (*config.Project, string) {
	host := r.Host
	if i := strings.Index(host, ":"); i != -1 {
		host = host[:i]
	}

	// cookie-based: if browser sent a project cookie, prefer it
	if c, err := r.Cookie("project"); err == nil {
		name := c.Value
		for i := range s.cfg.Projects {
			p := &s.cfg.Projects[i]
			if p.Name == name {
				return p, strings.TrimPrefix(r.URL.Path, "/")
			}
		}
	}

	// host-based (subdomain)
	if host != "" {
		parts := strings.Split(host, ".")
		if len(parts) >= 3 {
			sub := parts[0]
			for i := range s.cfg.Projects {
				p := &s.cfg.Projects[i]
				if p.Name == sub {
					return p, strings.TrimPrefix(r.URL.Path, "/")
				}
			}
		}
	}

	up := path.Clean(r.URL.Path)

	// path-based
	for i := range s.cfg.Projects {
		p := &s.cfg.Projects[i]
		if p.Endpoint != "" && strings.HasPrefix(up, p.Endpoint) {
			rel := strings.TrimPrefix(up, p.Endpoint)
			rel = strings.TrimPrefix(rel, "/")
			if rel == "" {
				rel = p.IndexFile
			}
			return p, rel
		}
	}

	// root project
	for i := range s.cfg.Projects {
		p := &s.cfg.Projects[i]
		if p.Endpoint == "" {
			rel := strings.TrimPrefix(up, "/")
			return p, rel
		}
	}

	return nil, ""
}
