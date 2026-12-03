<div align="center">

<img src="https://capsule-render.vercel.app/api?type=waving&color=0:00ADD8,100:336791&height=220&section=header&text=FitLog%20API&fontSize=60&fontColor=ffffff&animation=fadeIn&fontAlignY=38&desc=Track%20workouts%20%26%20exercises%20%E2%80%94%20fast%2C%20simple%2C%20reliable&descAlignY=60&descSize=18" alt="FitLog API banner" width="100%"/>

<a href="https://github.com/eyobmdev/fitlog-api">
  <img src="https://readme-typing-svg.demolab.com?font=Fira+Code&weight=600&size=22&pause=1000&color=00ADD8&center=true&vCenter=true&width=600&lines=Log+your+workouts+%F0%9F%92%AA;Manage+exercises+%F0%9F%8F%8B%EF%B8%8F;Built+with+Go+%2B+Chi+%2B+PostgreSQL+%F0%9F%9A%80;Ship+it+with+Docker+%F0%9F%90%B3" alt="Typing animation" />
</a>

<br/>

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Chi](https://img.shields.io/badge/Chi_Router-1E1E1E?style=for-the-badge&logo=go&logoColor=00ADD8)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-336791?style=for-the-badge&logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)

![License](https://img.shields.io/badge/license-MIT-green?style=flat-square)
![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen?style=flat-square)
![Made with love](https://img.shields.io/badge/made%20with-%E2%9D%A4-red?style=flat-square)

[**Features**](#-features) •
[**Tech Stack**](#-tech-stack) •
[**Quick Start**](#-quick-start) •
[**API**](#-api-reference) •
[**Structure**](#-project-structure) •
[**Contributing**](#-contributing)

</div>

---

## ✨ About

**FitLog API** is a lightweight REST backend for tracking workouts and the exercises inside them. It is written in **Go**, routed with **Chi**, and backed by **PostgreSQL** with versioned **SQL migrations**. The whole stack spins up with a single `docker compose` command.

> Log it. Track it. Crush it. 💥

## 🔥 Features

| | Feature | Description |
|---|---|---|
| 🏋️ | **Workout tracking** | Create, read, update and delete workouts |
| 💪 | **Exercise management** | Attach exercises to workouts |
| 🗄️ | **PostgreSQL storage** | Reliable relational data with proper schemas |
| 🔄 | **SQL migrations** | Versioned database changes in `/migrations` |
| 🐳 | **Docker ready** | `docker-compose.yml` included for one-command setup |
| ⚡ | **Fast & minimal** | Chi router, standard `net/http` server, tuned timeouts |

## 🧰 Tech Stack

<div align="center">

| Layer | Technology |
|:---:|:---:|
| Language | **Go** |
| Router | **go-chi/chi** |
| Database | **PostgreSQL** |
| Migrations | **SQL migration files** |
| Containers | **Docker & Docker Compose** |

</div>

## 🚀 Quick Start

### Prerequisites

- [Go](https://go.dev/dl/) 1.21+
- [Docker](https://www.docker.com/) & Docker Compose

### 1. Clone the repo

```bash
git clone https://github.com/eyobmdev/fitlog-api.git
cd fitlog-api
```

### 2. Start PostgreSQL

```bash
docker compose up -d
```

### 3. Run the server

```bash
go run main.go
```

The server starts on port **8080** by default. Want a different port? Use the `-port` flag:

```bash
go run main.go -port 3000
```

You should see:

```
we are running on port 8080
```

### 4. Build a binary (optional)

```bash
go build -o fitlog-api .
./fitlog-api -port 8080
```

## 📡 API Reference

> 🧪 **Example routes** — update this table so it matches the routes defined in `internal/routes`.

| Method | Endpoint | Description |
|:---:|---|---|
| `GET` | `/health` | Health check |
| `GET` | `/workouts/{id}` | Get a workout by ID |
| `POST` | `/workouts` | Create a new workout |
| `PUT` | `/workouts/{id}` | Update a workout |
| `DELETE` | `/workouts/{id}` | Delete a workout |

### Example request

```bash
curl -X POST http://localhost:8080/workouts \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Push Day",
    "description": "Chest, shoulders and triceps",
    "duration_minutes": 60,
    "calories_burned": 450,
    "entries": [
      {
        "exercise_name": "Bench Press",
        "sets": 4,
        "reps": 8,
        "weight": 80.0,
        "order_index": 1
      }
    ]
  }'
```

## 📁 Project Structure

```
fitlog-api/
├── database/          # Database connection & helpers
├── internal/
│   ├── app/           # Application setup (DB, logger, handlers)
│   └── routes/        # Chi router & route definitions
├── migrations/        # SQL migration files
├── docker-compose.yml # PostgreSQL container
├── main.go            # Entry point
├── go.mod
└── go.sum
```

## 🗺️ How It Works

```mermaid
flowchart LR
    A[Client] -->|HTTP| B[Chi Router]
    B --> C[Handlers]
    C --> D[(PostgreSQL)]
    D --> C
    C --> B
    B -->|JSON| A
```

## 🛣️ Roadmap

- [x] Project setup with Go + Chi
- [x] PostgreSQL + Docker Compose
- [x] SQL migrations
- [ ] Authentication (JWT)
- [ ] Pagination & filtering
- [ ] Unit & integration tests
- [ ] CI/CD with GitHub Actions
- [ ] OpenAPI / Swagger docs

## 🤝 Contributing

Contributions are always welcome!

1. 🍴 Fork the project
2. 🌿 Create your branch: `git checkout -b feature/amazing-feature`
3. 💾 Commit your changes: `git commit -m "Add amazing feature"`
4. 📤 Push to the branch: `git push origin feature/amazing-feature`
5. 🔁 Open a Pull Request

## 📄 License

Distributed under the MIT License. See `LICENSE` for more information.

## 👤 Author

<div align="center">

**Eyob** — [@eyobmdev](https://github.com/eyobmdev)

<a href="https://github.com/eyobmdev">
  <img src="https://img.shields.io/badge/GitHub-eyobmdev-181717?style=for-the-badge&logo=github" alt="GitHub" />
</a>

<br/><br/>

⭐ **If you like this project, give it a star!** ⭐

<img src="https://capsule-render.vercel.app/api?type=waving&color=0:336791,100:00ADD8&height=120&section=footer" alt="footer" width="100%"/>

</div>
