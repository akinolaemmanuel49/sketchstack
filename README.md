# 🧪 SketchStack

**SketchStack** is a CLI tool for scaffolding Go web backend projects using popular frameworks like **Fiber** and **Gin**. It helps developers rapidly generate structured, modular codebases with pluggable features like authentication, user management, and database integration.

---

## ✨ Features

### ✅ Available

- `sketchstack init` – interactively scaffold a new Go project with your choice of framework.
- Built-in templates for:
  - [x] Fiber
  - [x] Gin
- Modular features (opt-in):
  - Auth (JWT + password hashing)
  - User CRUD
  - MongoDB or PostgreSQL support

### 🧭 Planned

- `sketchstack add <resource>` to generate full CRUD routes and models.

---

## ⚙️ Installation

```bash
go install github.com/akinolaemmanuel49/sketchstack@latest
```

Or clone the repo and build manually:

```bash
git clone https://github.com/akinolaemmanuel49/sketchstack.git
cd sketchstack
go build -o sketchstack main.go
```

---

## 🚀 Usage

To generate a new project:

```bash
sketchstack init
```

Follow the interactive prompts to:

- Choose a framework (Gin or Fiber)
- Select optional features (auth, user, database)
- Set a project name and path

---

## 🗂️ Template Directory Structure

SketchStack templates are organized under:

```
internal/generator/templates/go/
```

Each framework (Fiber, Gin) has its own `base` project and pluggable `features`:

```
templates/
└── go/
    ├── fiber/
    │   ├── base/
    │   └── features/
    │       ├── auth/
    │       ├── mongo/
    │       ├── postgres/
    │       └── user/
    └── gin/
        ├── base/
        └── features/
            ├── auth/
            ├── mongo/
            ├── postgres/
            └── user/
```

Each feature typically includes:

- `handlers/` for business logic
- `routes/` for HTTP routing
- `middleware/` for things like auth
- `models/` for data schemas
- `utils/` for reusable helpers (e.g., JWT, password hashing)

Templates use the `.tmpl` suffix and are parsed and rendered when generating projects.

---

## 🧪 Example of a Generated Project

A typical generated project (excluding temporary files and scripts) looks like:

```
.
├── go.mod
├── go.sum
├── internal/
│   ├── database/
│   ├── handlers/
│   ├── middleware/
│   ├── models/
│   ├── routes/
│   └── utils/
├── main.go
├── README.md
```

---

## 👨‍💻 Contributing

Got a new template idea? Want to improve the CLI? Contributions are welcome!

- Fork the repo
- Add your feature
- Open a pull request

<!-- --- -->

<!-- ## 📄 License

MIT License © 2025 \Akinola Abiodun E.

--- -->

Built with ❤️ to speed up Go backend development.
