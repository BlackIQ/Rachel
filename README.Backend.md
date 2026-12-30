# Rachel Backend

Backend service for **Rachel** — chat storage, API, agent loop and others.

## Techs

- **Python**: Programming language
- **FastAPI**: Backend framework
- **SQLAlchmey**: ORM
- **SQLite**: Database

## Setup

First go inside directory:

```bash
cd backend
```

Download dependencies:

```bash
uv sync
```

> Database file is created automatically as `./data/rachel.db` in the backend directory.

### Run

```bash
uv run fastapi run
```

- API: `http://127.0.0.1:8000`
- Swagger: `http://127.0.0.1:8000/docs`
- ReDoc: `http://127.0.0.1:8000/redoc`
