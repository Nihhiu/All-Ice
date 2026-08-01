package engine

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

//go:embed web/*
var webFS embed.FS

type Server struct {
	store      *Store
	contentDir string
}

type validateRequest struct {
	StageID        string `json:"stageId"`
	PuzzleID       string `json:"puzzleId"`
	Answer         string `json:"answer"`
	AttemptNumber  int    `json:"attemptNumber"`
	ElapsedSeconds int    `json:"elapsedSeconds"`
}

type validateResponse struct {
	Result               string   `json:"result"`
	Feedback             string   `json:"feedback,omitempty"`
	PartialAnswerMessage string   `json:"partialAnswerMessage,omitempty"`
	CloseMessage         string   `json:"closeMessage,omitempty"`
	IncorrectMessage     string   `json:"incorrectMessage,omitempty"`
	Message              string   `json:"message,omitempty"`
	Actions              []Action `json:"actions,omitempty"`
}

func NewServer(contentDir string) (*Server, error) {
	store, err := LoadStore(contentDir)
	if err != nil {
		return nil, err
	}

	return &Server{store: store, contentDir: contentDir}, nil
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/api/game", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, s.store.Game())
	})

	mux.HandleFunc("/api/stages/", func(w http.ResponseWriter, r *http.Request) {
		stageID := strings.TrimPrefix(r.URL.Path, "/api/stages/")
		if stageID == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing stageId"})
			return
		}

		stage, ok := s.store.Stage(stageID)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "stage not found"})
			return
		}

		writeJSON(w, http.StatusOK, stage)
	})

	mux.HandleFunc("/api/stages-metadata", func(w http.ResponseWriter, _ *http.Request) {
		metadata := s.store.StagesMetadata()
		writeJSON(w, http.StatusOK, metadata)
	})

	mux.HandleFunc("/api/validate", s.handleValidate)

	mux.Handle("/content/", http.StripPrefix("/content/", http.FileServer(http.Dir(s.contentDir))))

	for rawPath, relativeFile := range s.store.Game().RouteMappings {
		routePath := rawPath
		filePath := relativeFile
		mux.HandleFunc(routePath, func(w http.ResponseWriter, _ *http.Request) {
			resolved, ok := safeJoin(s.contentDir, filePath)
			if !ok {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid route mapping"})
				return
			}

			content, err := os.ReadFile(resolved)
			if err != nil {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "mapped file not found"})
				return
			}

			mimeType := mime.TypeByExtension(filepath.Ext(resolved))
			if mimeType == "" {
				mimeType = "text/plain; charset=utf-8"
			}

			w.Header().Set("Content-Type", mimeType)
			_, _ = io.WriteString(w, string(content))
		})
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			serveEmbeddedFile(w, "web/index.html", "text/html; charset=utf-8")
			return
		}

		switch r.URL.Path {
		case "/app.js":
			serveEmbeddedFile(w, "web/app.js", "application/javascript; charset=utf-8")
			return
		case "/styles.css":
			serveEmbeddedFile(w, "web/styles.css", "text/css; charset=utf-8")
			return
		default:
			http.NotFound(w, r)
			return
		}
	})

	return mux
}

func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	req := validateRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
		return
	}

	stage, ok := s.store.Stage(req.StageID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "stage not found"})
		return
	}

	puzzle, found := findPuzzle(stage, req.PuzzleID)
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "puzzle not found"})
		return
	}

	game := s.store.Game()
	normalized := normalizeAnswer(req.Answer, puzzle.TrimWhitespace)

	for _, correct := range puzzle.CorrectAnswers {
		if matches(normalized, correct, puzzle.CaseSensitive) {
			feedback := extractFeedback(puzzle.OnCorrect)
			writeJSON(w, http.StatusOK, validateResponse{
				Result:   "correct",
				Feedback: feedback,
				Actions:  puzzle.OnCorrect,
			})
			return
		}
	}

	for _, partial := range puzzle.PartialAnswers {
		if matchesPartial(normalized, partial, puzzle.CaseSensitive) {
			feedback := extractFeedback(puzzle.OnIncorrect)
			// Use priority: partialAnswer.message → game.closeMessage → puzzle.onIncorrect → nothing
			partialMessage := partial.Message
			writeJSON(w, http.StatusOK, validateResponse{
				Result:               "partial",
				Feedback:             feedback,
				PartialAnswerMessage: partialMessage,
				CloseMessage:         game.CloseMessage,
				Actions:              puzzle.OnIncorrect,
			})
			return
		}
	}

	feedback := extractFeedback(puzzle.OnIncorrect)
	// Use priority: puzzle.onIncorrect → game.incorrectMessage → nothing
	writeJSON(w, http.StatusOK, validateResponse{
		Result:           "incorrect",
		Feedback:         feedback,
		IncorrectMessage: game.IncorrectMessage,
		Actions:          puzzle.OnIncorrect,
	})
}

func findPuzzle(stage Stage, puzzleID string) (Puzzle, bool) {
	for _, puzzle := range stage.Puzzles {
		if puzzle.PuzzleID == puzzleID {
			return puzzle, true
		}
	}

	return Puzzle{}, false
}

func extractFeedback(actions []Action) string {
	for _, action := range actions {
		if action.Type == "showMessage" && action.Message != "" {
			return action.Message
		}
	}
	return ""
}

func serveEmbeddedFile(w http.ResponseWriter, path string, contentType string) {
	content, err := webFS.ReadFile(path)
	if err != nil {
		http.Error(w, fmt.Sprintf("missing embedded file %s", path), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", contentType)
	_, _ = w.Write(content)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func safeJoin(baseDir string, rel string) (string, bool) {
	cleanRel := filepath.Clean(rel)
	fullPath := filepath.Join(baseDir, cleanRel)

	relPath, err := filepath.Rel(baseDir, fullPath)
	if err != nil {
		return "", false
	}

	if strings.HasPrefix(relPath, "..") {
		return "", false
	}

	return fullPath, true
}
