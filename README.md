<div align="center">

<br/>

```
 ██████╗  ██████╗ ██╗     ██╗███╗   ██╗██╗  ██╗
██╔════╝ ██╔═══██╗██║     ██║████╗  ██║██║ ██╔╝
██║  ███╗██║   ██║██║     ██║██╔██╗ ██║█████╔╝ 
██║   ██║██║   ██║██║     ██║██║╚██╗██║██╔═██╗
╚██████╔╝╚██████╔╝███████╗██║██║ ╚████║██║  ██╗
 ╚═════╝  ╚═════╝ ╚══════╝╚═╝╚═╝  ╚═══╝╚═╝  ╚═╝
```

**A minimal, zero-dependency URL shortener — written entirely in Go.**

<br/>

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat-square&logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-22c55e?style=flat-square)
![Status](https://img.shields.io/badge/Status-Active-6366f1?style=flat-square)
![Standard Library](https://img.shields.io/badge/Deps-Zero%20External-f59e0b?style=flat-square)

<br/>

</div>

---

## Overview

GoLink converts long, unwieldy URLs into clean short links — no databases, no frameworks, no overhead. A pure Go web server using only the standard library, persisting data as flat JSON.

```
https://github.com/some/very/long/path/to/a/repository  →  localhost:8080/r/aB3xK2
```

---

## Features

| | |
|---|---|
| ⚡ **Instant shortening** | Paste a URL, get a short code immediately |
| 🔀 **Auto code generation** | Random 6-character alphanumeric codes |
| 💾 **Persistent storage** | All links survive server restarts via `links.json` |
| 🌐 **Live redirects** | `/r/{code}` resolves and redirects in milliseconds |
| 🧱 **Zero dependencies** | Built on Go's `net/http` — nothing else |
| 🖥️ **Clean frontend** | Minimal HTML/CSS interface, no JavaScript frameworks |

---

## Tech Stack

```
Backend    →  Go (net/http, encoding/json, math/rand)
Frontend   →  HTML5 + CSS3 (Go templates)
Storage    →  JSON flat file
Runtime    →  Any platform with Go 1.21+
```

---

## Project Structure

```
golink-url-shortener/
│
├── main.go               ← Server, routing, handlers, storage logic
├── links.json            ← Persistent URL store (auto-created)
│
├── templates/
│   └── index.html        ← Main UI (Go template)
│
├── static/
│   └── css/
│       └── style.css     ← Stylesheet
│
└── README.md
```

---

## Getting Started

**Prerequisites:** Go 1.21 or newer — [download here](https://go.dev/dl/)

```bash
# 1. Clone the repository
git clone https://github.com/yourusername/golink-url-shortener.git
cd golink-url-shortener

# 2. Start the server
go run main.go

# 3. Open in your browser
open http://localhost:8080
```

No `go mod tidy`, no `npm install`, no setup scripts. It just runs.

---

## How It Works

```
[User] ──submits URL──▶ [POST /shorten]
                              │
                    Generate short code (e.g. aB3xK2)
                              │
                    Save to links.json { code: originalURL }
                              │
                    Return short link to user
                              
[User] ──visits /r/aB3xK2──▶ [GET /r/{code}]
                              │
                    Lookup code in links.json
                              │
                    HTTP 301 Redirect ──▶ Original URL
```

---

## API Reference

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/` | Render the homepage |
| `POST` | `/shorten` | Accept a URL, return a short code |
| `GET` | `/r/{code}` | Redirect to the original URL |

---

## Learning Goals

This project was built to explore:

- Structuring a full-stack web app using **only the Go standard library**
- Registering and handling **HTTP routes** with `net/http`
- Rendering dynamic pages with **Go's `html/template`**
- Parsing and validating **HTML form submissions**
- Reading and writing **JSON files** for lightweight persistence
- Keeping a Go project **clean, minimal, and self-contained**

---

## Roadmap

- [ ] Custom short codes (user-defined)
- [ ] Click analytics per link
- [ ] Link expiry / TTL support
- [ ] SQLite storage option
- [ ] Docker support

---

## License

Released under the [MIT License](LICENSE). Free to use, modify, and distribute.

---

<div align="center">

Built with Go &nbsp;·&nbsp; No frameworks harmed in the making of this project

</div>