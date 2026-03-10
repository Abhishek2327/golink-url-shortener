<div align="center">

# 🔗 GoLink

### Minimal URL Shortener built with Go

Convert long URLs into clean, shareable short links.
Built using **pure Go** with **zero external dependencies**.

<br>

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge\&logo=go\&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-gray?style=for-the-badge)
![Dependencies](https://img.shields.io/badge/Dependencies-Zero-22c55e?style=for-the-badge)
![Storage](https://img.shields.io/badge/Storage-JSON-f59e0b?style=for-the-badge)

</div>

---

## 📸 Preview

![alt text](image.png)

---

## ✨ Features

| Feature               | Description                        |
| --------------------- | ---------------------------------- |
| 🔗 URL Shortening     | Convert long URLs into short links |
| ⚡ Fast                | Built with Go's `net/http`         |
| 💾 Persistent Storage | Links stored in `links.json`       |
| 🧩 Zero Dependencies  | Uses only the Go standard library  |
| 🎨 Clean UI           | Minimal HTML + CSS interface       |

---

## 🚀 Quick Start

Clone and run the project in seconds.

```bash
git clone https://github.com/yourusername/golink-url-shortener.git
cd golink-url-shortener
go run main.go
```

Open your browser:

```
http://localhost:8080
```

No frameworks.
No package managers.
Just Go.

---

## 🧠 How It Works

1. User submits a long URL.
2. Go generates a random short code.
3. The code + URL are saved to `links.json`.
4. Visiting `/r/{code}` redirects to the original URL.

Example:

```
Original URL
https://github.com/yourusername/golink-url-shortener

Short URL
http://localhost:8080/r/aB3xK2
```

---

## 🌐 Routes

| Method | Route       | Description                |
| ------ | ----------- | -------------------------- |
| `GET`  | `/`         | Homepage showing all links |
| `POST` | `/shorten`  | Create a new short link    |
| `GET`  | `/r/{code}` | Redirect to original URL   |

---

## 📦 Storage

All links are saved inside **links.json**.

Example:

```json
[
  { "code": "aB3xK2", "url": "https://github.com" },
  { "code": "xZ9qR1", "url": "https://example.com/very/long/path" }
]
```

This means:

* No database
* No migrations
* Easy portability

---

## 📁 Project Structure

```
golink-url-shortener/
│
├── main.go
├── links.json
│
├── templates/
│   └── index.html
│
└── static/
    └── css/
        └── style.css
```

---

## ⚙️ Tech Stack

| Layer     | Technology    |
| --------- | ------------- |
| Language  | Go 1.21+      |
| Server    | net/http      |
| Templates | html/template |
| Storage   | encoding/json |
| Frontend  | HTML5 + CSS3  |

---

## 🗺 Roadmap

* [ ] Custom short URLs
* [ ] Click analytics
* [ ] Link expiration
* [ ] SQLite support
* [ ] Docker deployment
* [ ] REST API

---

## 📜 License

MIT License — free to use, modify, and distribute.

---

<div align="center">

Built with ❤️ using **Go**

</div>
