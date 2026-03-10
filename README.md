# golink

> Minimal URL shortener written in Go. No frameworks. No dependencies. Just `net/http`.

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-gray?style=flat-square)

---

## install & run

```bash
git clone https://github.com/yourusername/golink-url-shortener.git
cd golink-url-shortener
go run main.go
# → http://localhost:8080
```

no `go.mod`, no `npm install`. just Go.

---

## how it works

```
POST /shorten        body: url=https://example.com
                     → generates code e.g. aB3xK2
                     → saves to links.json
                     → redirects to /

GET  /r/{code}       → 301 to original URL
GET  /               → renders index.html with all links
```

storage is a flat JSON file:

```json
[
  { "code": "aB3xK2", "url": "https://example.com" },
  { "code": "xZ9qR1", "url": "https://github.com" }
]
```

---

## structure

```
golink-url-shortener/
├── main.go          → server, routes, handlers, storage
├── links.json       → persistent url store (auto-created)
├── templates/
│   └── index.html   → go template UI
└── static/
    └── css/
        └── style.css
```

---

## stack

```
language   Go 1.21+
server     net/http
templates  html/template
storage    encoding/json → links.json
frontend   HTML + CSS (no JS frameworks)
```

---

## roadmap

```
[ ] custom short codes
[ ] click tracking
[ ] link expiry / TTL
[ ] SQLite backend
[ ] Docker support
```

---

## license

[MIT](LICENSE)
