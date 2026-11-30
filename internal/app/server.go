package app

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"polka/internal/config"
	"polka/internal/scan"
	"polka/internal/winplat"
)

// Server is the local UI backend. The library is scanned on every request,
// so a shortcut deleted from the desktop disappears without a restart.
type Server struct {
	mu       sync.Mutex
	settings config.Settings
	last     scan.Result
	allow    map[string]struct{}
}

func New() *Server {
	return &Server{settings: config.Load(), allow: map[string]struct{}{}}
}

func (s *Server) Listen() (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.page)
	mux.HandleFunc("/api/scan", s.scan)
	mux.HandleFunc("/api/launch", s.launch)
	mux.HandleFunc("/api/hide", s.hide)
	mux.HandleFunc("/api/favorite", s.favorite)
	mux.HandleFunc("/api/settings", s.settingsHandler)
	mux.HandleFunc("/api/folder", s.folder)
	mux.HandleFunc("/api/cover", s.cover)
	go http.Serve(ln, mux)
	return "http://" + ln.Addr().String() + "/", nil
}

func (s *Server) page(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(indexHTML)
}

func (s *Server) scan(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	in := s.input()
	res := scan.Collect(in)
	res.Games = filterHidden(res.Games, s.settings.Hidden)
	s.last = res
	s.allow = map[string]struct{}{}
	for _, g := range res.Games {
		if g.CoverPath != "" {
			s.allow[strings.ToLower(filepath.Clean(g.CoverPath))] = struct{}{}
		}
	}
	writeJSON(w, res)
}

func (s *Server) input() scan.Input {
	in := winplat.Resolve(s.settings.Folders, s.settings.IncludeStartMenu)
	in.Folders = s.settings.Folders
	return in
}

func (s *Server) launch(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID string `json:"id"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, "Invalid request.")
		return
	}
	s.mu.Lock()
	var game *scan.Game
	for i := range s.last.Games {
		if s.last.Games[i].ID == body.ID {
			g := s.last.Games[i]
			game = &g
			break
		}
	}
	s.mu.Unlock()
	if game == nil {
		writeErr(w, 404, "That game is no longer in the list. Refresh the library.")
		return
	}
	if err := winplat.Launch(game.Launch); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	msg := "Game launched."
	if game.Running {
		msg = "The game was already running. The command was sent again."
	} else if game.Launch.Kind == "uri" {
		msg = "Launch was passed to the launcher."
	}
	writeJSON(w, map[string]any{"ok": true, "message": msg})
}

func (s *Server) hide(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID string `json:"id"`
	}
	if err := readJSON(r, &body); err != nil || body.ID == "" {
		writeErr(w, 400, "Invalid request.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.settings.Hidden = append(s.settings.Hidden, body.ID)
	_ = config.Save(s.settings)
	writeJSON(w, map[string]any{"ok": true})
}

func (s *Server) favorite(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID string `json:"id"`
	}
	if err := readJSON(r, &body); err != nil || body.ID == "" {
		writeErr(w, 400, "Invalid request.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.settings.Favorites[:0]
	found := false
	for _, id := range s.settings.Favorites {
		if id == body.ID {
			found = true
			continue
		}
		next = append(next, id)
	}
	if !found {
		next = append([]string{body.ID}, s.settings.Favorites...)
	}
	s.settings.Favorites = next
	_ = config.Save(s.settings)
	writeJSON(w, s.settings)
}

func (s *Server) settingsHandler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Method == http.MethodGet {
		writeJSON(w, s.publicSettings())
		return
	}
	var body struct {
		SteamGridDBKey   *string `json:"steamGridDbKey"`
		IncludeStartMenu *bool   `json:"includeStartMenu"`
		LaunchAtStartup  *bool   `json:"launchAtStartup"`
		ClearHidden      bool    `json:"clearHidden"`
	}
	if err := readJSON(r, &body); err != nil {
		writeErr(w, 400, "Invalid request.")
		return
	}
	if body.SteamGridDBKey != nil {
		s.settings.SteamGridDBKey = strings.TrimSpace(*body.SteamGridDBKey)
	}
	if body.IncludeStartMenu != nil {
		s.settings.IncludeStartMenu = *body.IncludeStartMenu
	}
	if body.LaunchAtStartup != nil {
		s.settings.LaunchAtStartup = *body.LaunchAtStartup
		if err := winplat.SetStartup(*body.LaunchAtStartup); err != nil && *body.LaunchAtStartup {
			writeErr(w, 500, "Could not save launch at startup: "+err.Error())
			return
		}
	}
	if body.ClearHidden {
		s.settings.Hidden = nil
	}
	if err := config.Save(s.settings); err != nil {
		writeErr(w, 500, "Could not save settings.")
		return
	}
	writeJSON(w, s.publicSettings())
}

func (s *Server) folder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path   string `json:"path"`
		Remove bool   `json:"remove"`
	}
	if err := readJSON(r, &body); err != nil || strings.TrimSpace(body.Path) == "" {
		writeErr(w, 400, "A full folder path is required.")
		return
	}
	path := strings.TrimSpace(body.Path)
	if !filepath.IsAbs(path) {
		writeErr(w, 400, "A full folder path is required.")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if body.Remove {
		next := s.settings.Folders[:0]
		for _, f := range s.settings.Folders {
			if !strings.EqualFold(f, path) {
				next = append(next, f)
			}
		}
		s.settings.Folders = next
	} else {
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			writeErr(w, 400, "That folder was not found.")
			return
		}
		s.settings.Folders = append(s.settings.Folders, path)
	}
	if err := config.Save(s.settings); err != nil {
		writeErr(w, 500, "Could not save the folder.")
		return
	}
	writeJSON(w, s.publicSettings())
}

func (s *Server) cover(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("path")
	clean := strings.ToLower(filepath.Clean(raw))
	s.mu.Lock()
	_, ok := s.allow[clean]
	s.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, raw)
}

func (s *Server) publicSettings() map[string]any {
	return map[string]any{
		"folders":          s.settings.Folders,
		"favorites":        s.settings.Favorites,
		"hidden":           len(s.settings.Hidden),
		"includeStartMenu": s.settings.IncludeStartMenu,
		"launchAtStartup":  s.settings.LaunchAtStartup,
		"hasCoverKey":      config.Key(s.settings) != "",
	}
}

func filterHidden(games []scan.Game, hidden []string) []scan.Game {
	if len(hidden) == 0 {
		return games
	}
	skip := map[string]struct{}{}
	for _, id := range hidden {
		skip[id] = struct{}{}
	}
	out := make([]scan.Game, 0, len(games))
	for _, g := range games {
		if _, ok := skip[g.ID]; ok {
			continue
		}
		out = append(out, g)
	}
	return out
}

func readJSON(r *http.Request, dest any) error {
	defer r.Body.Close()
	buf, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	if len(buf) == 0 {
		return errors.New("empty")
	}
	return json.Unmarshal(buf, dest)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "message": msg})
}
