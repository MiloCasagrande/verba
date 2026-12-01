// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"encoding/base64"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"

	verba "github.com/MiloCasagrande/verba/runtime/go"
	"github.com/MiloCasagrande/verba/runtime/go/middleware"
)

type PageData struct {
	Locale        string
	UserName      string
	ItemCount     int
	CatalogBase64 string
}

func findFixturePath() (string, error) {
	candidates := []string{
		"../../testdata/fixtures/minimal.smo",
		"testdata/fixtures/minimal.smo",
		"../../../testdata/fixtures/minimal.smo",
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return filepath.Abs(c)
		}
	}
	return "", fmt.Errorf("minimal.smo fixture not found")
}

func findRuntimeJsPath() (string, error) {
	candidates := []string{
		"../../runtime/js/dist/index.js",
		"runtime/js/dist/index.js",
		"../../../runtime/js/dist/index.js",
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return filepath.Abs(c)
		}
	}
	return "", fmt.Errorf("runtime/js/dist/index.js not found")
}

func findTemplatePath() (string, error) {
	candidates := []string{
		"templates/index.html",
		"examples/fullstack-ssr/templates/index.html",
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return filepath.Abs(c)
		}
	}
	return "", fmt.Errorf("templates/index.html not found")
}

func findStaticDir() (string, error) {
	candidates := []string{
		"static",
		"examples/fullstack-ssr/static",
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && fi.IsDir() {
			return filepath.Abs(c)
		}
	}
	return "", fmt.Errorf("static directory not found")
}

func SetupServer() (http.Handler, error) {
	fixturePath, err := findFixturePath()
	if err != nil {
		return nil, err
	}

	rawSmo, err := os.ReadFile(fixturePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", fixturePath, err)
	}

	catalog, err := verba.LoadBytes(rawSmo)
	if err != nil {
		return nil, fmt.Errorf("failed to load sMO binary: %w", err)
	}

	tmplPath, err := findTemplatePath()
	if err != nil {
		return nil, err
	}

	tmpl, err := template.New("index.html").
		Funcs(middleware.FuncMap(catalog)).
		ParseFiles(tmplPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template %s: %w", tmplPath, err)
	}

	catalogB64 := base64.StdEncoding.EncodeToString(rawSmo)

	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data := PageData{
			Locale:        "en_US",
			UserName:      "Alice",
			ItemCount:     5,
			CatalogBase64: catalogB64,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, data); err != nil {
			log.Printf("Template execution error: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	})

	// Serve client static assets
	if staticDir, err := findStaticDir(); err == nil {
		mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))
	}

	// Serve JS runtime for browser imports
	if jsPath, err := findRuntimeJsPath(); err == nil {
		mux.HandleFunc("/runtime.js", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			http.ServeFile(w, r, jsPath)
		})
	}

	return mux, nil
}

func main() {
	handler, err := SetupServer()
	if err != nil {
		log.Fatalf("Server setup failed: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("Verba SSR sample server listening at http://127.0.0.1%s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("ListenAndServe error: %v", err)
	}
}
