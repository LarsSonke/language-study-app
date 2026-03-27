# German Learning Platform (Enterprise Portfolio Project)

Production-style full-stack language learning application built to demonstrate enterprise engineering skills: polyglot microservices, analytics, auditability, and performance-focused architecture.

## Why This Project

This project is designed to showcase skills relevant to enterprise software teams:

- Service-oriented architecture across multiple languages
- Secure authentication and protected APIs
- Analytics and reporting pipelines
- Audit logging for governance/compliance scenarios
- Redis caching patterns for performance
- Local-first development workflow without Docker requirement

## Tech Stack

| Layer | Technology |
|---|---|
| Frontend | React, TypeScript, Vite |
| API | Go, Chi router, JWT |
| AI service | Python, FastAPI, OpenAI |
| Admin panel | PHP 8.3, PDO |
| Database | MariaDB |
| Cache | Redis |
| Tooling | Taskfile |

## Core Features

### Learning features

- Vocabulary CRUD with difficulty levels and examples
- Spaced repetition review flow
- Quiz generation from user vocabulary
- AI sentence and grammar analysis
- Dashboard for progress and success metrics

### Enterprise features

- Audit logging endpoint and database trail
- User analytics and platform trend analytics endpoints
- Redis cache module for reusable caching primitives
- Admin-facing platform analytics page

## Architecture

Local development topology:

1. Frontend runs on port 3000 and proxies /api to the Go API.
2. Go API runs on port 8080 and handles auth, words, review, quiz, analytics, and audit log APIs.
3. AI service runs on port 8001 and is called by the Go API for language analysis.
4. MariaDB stores users, words, reviews, quizzes, AI results, audit logs, and analytics snapshots.
5. PHP admin panel runs on port 8002 for admin operations.

## API Summary

Public routes:

- POST /auth/register
- POST /auth/login
- GET /health

Protected routes:

- GET /words
- POST /words
- POST /words/generate
- GET /words/{id}
- PUT /words/{id}
- DELETE /words/{id}
- GET /review
- POST /review/{wordID}
- POST /quiz
- POST /analysis
- GET /dashboard
- GET /analytics/user
- GET /analytics/trend
- GET /audit-log

Note: the frontend calls these as /api/... and Vite rewrites that prefix to the Go API.

## Database Tables

- users
- words
- reviews
- quizzes
- ai_results
- audit_logs
- analytics_snapshots

Schema source: database/schema.sql

## Quick Start (No Docker)

### Prerequisites

- Go 1.22+
- Python 3.12+
- Node.js 20+
- MariaDB (local)
- Redis (local, for cache testing)
- PHP 8.3 (for admin panel)
- Task runner

Windows install examples:

- winget install Task.Task
- winget install OpenJS.NodeJS.LTS
- winget install MariaDB.Server

### 1) Configure environment

Create and edit .env in project root with local values.

Required variables include:

- DB_HOST
- DB_PORT
- DB_NAME
- DB_USER
- DB_PASSWORD
- JWT_SECRET
- AI_SERVICE_URL
- OPENAI_API_KEY
- REDIS_HOST
- REDIS_PORT
- REDIS_PASSWORD (optional)

### 2) Prepare database

- task db:create
- task db:init

### 3) Install dependencies

- task install

### 4) Run services

Option A (all):

- task start

Option B (separate terminals):

- task api
- task ai
- task frontend
- task admin

### 5) Open apps

- Frontend: http://localhost:3000
- API health: http://localhost:8080/health
- Admin panel: http://localhost:8002

## Testing Without Docker

Backend compile check:

- cd backend/go-api
- go test ./...

AI service syntax check:

- cd ai-service/python
- python -m py_compile main.py

Frontend build check:

- cd frontend
- npm run build

Manual smoke test flow:

1. Register or login from the frontend.
2. Add words, review them, and generate a quiz.
3. Run AI analysis from the Analyze page.
4. Open Analytics and Platform Analytics pages.
5. Confirm audit entries appear via /api/audit-log.

## Project Structure

Top-level layout:

- frontend: React app and pages
- backend/go-api: Go API, middleware, repository, models, cache
- ai-service/python: FastAPI service
- admin/php: PHP admin pages
- database: SQL schema and seed data
- Taskfile.yml: local workflow automation

## Security Notes

- Passwords are hashed with bcrypt
- JWT is used for protected API routes
- SQL queries are parameterized in repository layer
- Secrets are loaded from environment variables

## Portfolio Highlights

This project demonstrates practical experience with:

- Enterprise-grade API design
- Cross-service integration
- Data observability (analytics + audits)
- Performance primitives (caching layer)
- Full-stack delivery across Go, Python, TypeScript, and PHP

## Next Improvements

- Enforce role-based access control for admin-only analytics routes
- Add integration tests for analytics and audit endpoints
- Wire cache reads/writes in handlers for measurable speedups
- Add CI pipeline for lint, test, and build stages
