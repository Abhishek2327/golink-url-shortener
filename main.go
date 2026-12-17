package main

import (
	"encoding/json"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"
)

type Link struct {
	Code string `json:"code"`
	URL  string `json:"url"`
}

var links []Link
var tpl = template.Must(template.ParseFiles("templates/index.html"))

func main() {

	loadLinks()

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/shorten", shortenHandler)
	http.HandleFunc("/r/", redirectHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	tpl.Execute(w, links)
}

func shortenHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	url := r.FormValue("url")

	code := generateCode()

	link := Link{
		Code: code,
		URL:  url,
	}

	links = append(links, link)

	saveLinks()

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {

	code := r.URL.Path[len("/r/"):]

	for _, l := range links {
		if l.Code == code {
			http.Redirect(w, r, l.URL, http.StatusSeeOther)
			return
		}
	}

	http.NotFound(w, r)
}

func generateCode() string {

	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	rand.Seed(time.Now().UnixNano())

	b := make([]byte, 6)

	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}

	return string(b)
}

func saveLinks() {

	file, _ := os.Create("links.json")
	defer file.Close()

	json.NewEncoder(file).Encode(links)
}

func loadLinks() {

	file, err := os.Open("links.json")

	if err != nil {
		return
	}

	defer file.Close()

	json.NewDecoder(file).Decode(&links)
}
