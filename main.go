package main

import (
	"encoding/json"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
)

const (
	addr      = ":8080"
	storePath = "links.json"
	codeLen   = 6
	charset   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

type Link struct {
	Code string `json:"code"`
	URL  string `json:"url"`
}

var (
	links []Link
	tpl   = template.Must(template.ParseFiles("templates/index.html"))
)

func main() {
	loadLinks()

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/shorten", shortenHandler)
	mux.HandleFunc("/r/", redirectHandler)

	log.Printf("GoLink running → http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if err := tpl.Execute(w, links); err != nil {
		http.Error(w, "failed to render template", http.StatusInternalServerError)
	}
}

func shortenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	url := strings.TrimSpace(r.FormValue("url"))
	if url == "" || (!strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://")) {
		http.Error(w, "invalid URL", http.StatusBadRequest)
		return
	}

	link := Link{
		Code: generateCode(),
		URL:  url,
	}

	links = append(links, link)

	if err := saveLinks(); err != nil {
		log.Printf("failed to save links: %v", err)
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/r/")
	if code == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	for _, l := range links {
		if l.Code == code {
			http.Redirect(w, r, l.URL, http.StatusMovedPermanently)
			return
		}
	}

	http.NotFound(w, r)
}

func generateCode() string {
	b := make([]byte, codeLen)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func saveLinks() error {
	file, err := os.Create(storePath)
	if err != nil {
		return err
	}
	defer file.Close()
	return json.NewEncoder(file).Encode(links)
}

func loadLinks() {
	file, err := os.Open(storePath)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("failed to open %s: %v", storePath, err)
		}
		return
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(&links); err != nil {
		log.Printf("failed to decode links: %v", err)
	}
}
