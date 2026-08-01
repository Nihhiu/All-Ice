package main

import (
    "flag"
    "fmt"
    "log"
    "net/http"
    "os"
    "path/filepath"

    "all-ice-arg-engine/internal/engine"
)

func main() {
    port := flag.Int("port", 8080, "HTTP port")
    contentDir := flag.String("content", "", "Path to game-content folder")
    flag.Parse()

    resolvedContentDir := *contentDir
    if resolvedContentDir == "" {
        resolvedContentDir = defaultContentDir()
    }

    server, err := engine.NewServer(resolvedContentDir)
    if err != nil {
        log.Fatalf("failed to start engine: %v", err)
    }

    addr := fmt.Sprintf(":%d", *port)
    log.Printf("All Ice engine running at http://localhost%s", addr)
    log.Printf("Using content folder: %s", resolvedContentDir)

    if err := http.ListenAndServe(addr, server.Routes()); err != nil {
        log.Fatalf("server stopped: %v", err)
    }
}

func defaultContentDir() string {
    exePath, err := os.Executable()
    if err != nil {
        return "game-content"
    }

    return filepath.Join(filepath.Dir(exePath), "game-content")
}
