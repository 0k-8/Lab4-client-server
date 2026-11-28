package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"

	"device-registry/internal/handler"
	"device-registry/internal/repository"
)

func main() {
	deviceHandler := handler.NewDeviceHandler(repository.NewMemoryDeviceRepository())

	r := chi.NewRouter()
	r.Route("/api/v1/devices", func(r chi.Router) {
		r.Get("/", deviceHandler.List)
		r.Post("/", deviceHandler.Create)
		r.Get("/{id}", deviceHandler.GetByID)
	})

	// Serve the demo page from web/ at /web/ (same-origin fetch to the API).
	webDir := findWebDir()
	r.Get("/web", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/web/", http.StatusTemporaryRedirect)
	})
	r.Handle("/web/*", http.StripPrefix("/web/", http.FileServer(http.Dir(webDir))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port

	log.Printf("Device Registry API listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}

// findWebDir allows running the binary either from the lab root or from server/.
func findWebDir() string {
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}

	candidates := []string{"web", filepath.Join("..", "web")}
	if exeDir != "" {
		candidates = append(candidates,
			filepath.Join(exeDir, "web"),
			filepath.Join(exeDir, "..", "web"),
		)
	}

	for _, dir := range candidates {
		info, err := os.Stat(filepath.Join(dir, "index.html"))
		if err == nil && !info.IsDir() {
			return dir
		}
	}
	return "web"
}
