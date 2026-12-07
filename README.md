# We Listen and We ~~Don't~~ Judge

A web forum where users ask others to **Listen** by starting a post, and others **Judge** by commenting on it.

Built by **Godwin Oh** for the CVWO AY26/27 Winter Assignment.

## Tech stack

| Layer    | Technology                                         |
| -------- | -------------------------------------------------- |
| Frontend | React + TypeScript (Vite), MUI, React Router       |
| Backend  | Go, chi router, pgx                                |
| Database | PostgreSQL                                         |
| Auth     | bcrypt (password hashing), JWT (golang-jwt)        |

## Project structure

```
we-listen/
├── backend/
│   ├── main.go            # entry point: loads config, connects to the DB, sets up routes
│   ├── internal/
│   │   ├── handlers/      # HTTP handlers
│   │   ├── models/        # data structs
│   │   ├── db/            # database connection
│   │   └── auth/          # password hashing and tokens
│   └── migrations/        # SQL schema
└── frontend/
    └── src/
        ├── api/           # functions that call the backend
        ├── components/    # reusable UI pieces
        ├── pages/         # one component per screen
        └── types/         # shared TypeScript types
```

## Setup

### Prerequisites

- Go
- Node.js (LTS) and npm
- PostgreSQL

### 1. Clone the repository

```bash
git clone https://github.com/Godwin-Coding/we-listen.git
cd we-listen
```

### 2. Create the database

```bash
sudo service postgresql start
sudo -u postgres psql -c "CREATE USER welisten WITH PASSWORD 'welisten';" -c "CREATE DATABASE welisten OWNER welisten;"
```

### 3. Configure the backend

```bash
cd backend
cp .env.example .env
```

Edit `.env` if your database URL differs from the default.

### 4. Run the backend

```bash
go run .
```

The API runs on http://localhost:8080. Check it with:

```bash
curl localhost:8080/api/health
# {"status":"ok"}
```

### 5. Run the frontend (in a second terminal)

```bash
cd frontend
npm install
npm run dev
```

Open http://localhost:5173. In development, Vite forwards requests starting with `/api` to the backend.

## Database schema

_To be added._

## Design decisions

- **Who can edit or delete topics:** _to be decided._

## AI usage

- **Claude (Anthropic):** used as a tutor while learning the stack. It explained concepts, provided guidance and code skeletons with TODOs for me to complete, and reviewed code I wrote. All application code was written by me.
- **This README** was drafted by Claude and edited by me.
