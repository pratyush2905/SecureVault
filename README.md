markdown
# Multi-Service File Storage & Search Platform

## 📌 Overview

This project is a **microservices-based file storage and search platform** with authentication, user management, file deduplication, full-text search, quotas, public file listing, and admin controls.

It is containerized using **Docker Compose** and provides a complete system including frontend, backend services, and supporting databases.

---

## 🚀 Features

- 🔑 **Authentication & Profiles** – JWT-based login/registration with user profiles and default quotas
- 📂 **File Upload & Deduplication** – Efficient storage with SHA-256 deduplication and per-user stats
- 🔎 **Search Service** – Elasticsearch-backed full-text and metadata search with filters
- 👤 **User Service** – Manage profiles, quotas, and settings
- 🛡 **Admin Service** – System stats, user management, quota updates, and file control
- 🌍 **Public File Service** – Browse files marked public with uploader info enrichment
- 💻 **Frontend** – React + TypeScript UI consuming backend APIs
- **Architecture Style**: Microservices, containerized via Docker Compose

---

## ⚙️ Technologies

- **Backend**: Go 1.25, Gin, Gorilla Mux, pgx/pg, bcrypt, uuid, CORS middleware
- **Search**: Elasticsearch 8, go-elasticsearch v8, esapi
- **Frontend**: React, TypeScript, Axios, React Router, Vite
- **Containerization**: Docker, Docker Compose
- **Database**: PostgreSQL 15

---

## 🗂 Entities & Data Models

### Users (`users`)
- Fields: `id`, `email`, `name`, `password_hash`, `role`, `created_at`, `updated_at`, `is_active`
- Relationships: referenced by `user_profiles`, `user_quotas`, `user_files`

### User Profiles (`user_profiles`)
- Fields: `user_id`, `full_name`, `storage_stats (json)`, `settings (json)`, `created_at`, `updated_at`

### User Quotas (`user_quotas`)
- Fields: `user_id`, `max_storage_bytes`, `used_storage_bytes`, `updated_at`

### File Contents (`file_contents`)
- Fields: `id`, `sha256_hash`, `size`, `created_at`, `reference_count`
- Purpose: physical content unit for deduplication

### User Files (`user_files`)
- Fields: `id`, `user_id`, `file_content_id`, `original_name`, `mime_type`, `uploaded_at`, `is_public`, `download_count`

### Search Index `files`
- Fields: `id`, `user_id`, `filename`, `original_name`, `mime_type`, `size`, `uploaded_at`, `is_public`, `uploader_name`, `tags`, `content`

---

## 🔌 Microservices / Modules

- **Auth Service**: Handles register/login, JWT issuance, profile retrieval; calls user-service to create profile/quota post-registration
- **Upload Service**: Uploads user files with SHA-256 deduplication and updates reference count if file is already present; list/get/delete files; serve downloads; toggle public access; internal APIs for storage usage and public file list
- **Search Service**: Authenticated search with filters; internal index/delete APIs; backed by Elasticsearch
- **User Service**: User profile retrieval/update, quotas, settings; internal APIs for profile creation and batch fetch to show multiple user uploads on Home page

- **Admin Service**: Admin-only: system stats, users CRUD, file listing/deletion, quota management, integrated to provide analysis & system statistics
- **Public File Service**: Public listing of files enriched with uploader info

---

## 🌐 API Endpoints

### Auth Service (8081)
- `POST /api/auth/register` – register user
- `POST /api/auth/login` – login user
- `GET /api/auth/profile` – get profile by token
- `GET /api/auth/validate` – validate token

### Upload Service (8080)
- Public: `GET /public/files/{id}`, `GET /public/download/{id}`
- Internal: `GET /internal/users/{userID}/storage`, `GET /internal/files/public`
- Authenticated: `GET /api/files`, `POST /api/files`, `GET /api/files/{id}`, `GET /api/files/{id}/download`, `DELETE /api/files/{id}`, `PATCH /api/files/{id}/share`, `GET /api/stats`

### Search Service (8083)
- `GET /health`
- `GET /api/search`
- Internal: `POST /internal/search/index`, `DELETE /internal/search/:id`

### User Service (8082)
- Internal: `POST /internal/users/profile`, `GET /internal/users/batch?ids=`
- Authenticated: `GET /api/users/profile`, `PUT /api/users/profile`, `GET /api/users/quota`, `GET /api/users/quota/validate`, `GET /api/users/stats`, `PUT /api/users/settings`

### Admin Service (8084)
- `GET /api/admin/stats`, `GET /api/admin/users`, `POST /api/admin/users`, `PUT /api/admin/users/:id`, `DELETE /api/admin/users/:id`
- Files: `GET /api/admin/files`, `DELETE /api/admin/files/:id`
- Quotas: `GET /api/admin/users/:id/quota`, `PUT /api/admin/users/:id/quota`

### Public File Service (8085)
- `GET /public-files` – list public files with uploader info

---

## 🔐 Security & Authentication

- JWT issued by auth-service
- All backend services validate JWT
- Most of the routes require **Authorization : Bearer < USER_TOKEN >** Header for secure validation 
- Admin routes protected by `AdminAuthMiddleware`
- File ownership enforced at repository level
- Internal endpoints require `X-Internal-Request: true`
- Secure password hashing with bcrypt

---

## 🐳 Dockerization & Deployment

- `docker-compose.yml` brings up:
    - PostgreSQL 15
    - Elasticsearch 8.11.0
    - Backend services (`auth-service`, `upload-service`, `search-service`, `user-service`, `admin-service`, `public-file-service`)
    - Frontend (React/Vite)
- Volumes: `elastic_data`, `postgres_data`, `upload_data`
- Networks: `app-network` (bridge)

---

## 🛠️ Local Setup & How to Run

### Prerequisites
- [Docker](https://www.docker.com/products/docker-desktop/) and Docker Compose
- Node.js (for frontend)
- Code editor (e.g., VS Code)

### Step 1: Clone the Repository
```bash
git clone <your-repository-url>
cd <your-project-directory>
```
### Step 2: Build and Run Services
```bash
docker compose up --build
Services:

search-service: 8083

auth-service: 8081

user-service: 8082

upload-service: 8080

admin-service: 8084

public-file-service: 8085

PostgreSQL: 5432

Elasticsearch: 9200
```
**Note: Ensure these ports are free.**

### Step 3: Run Frontend
```bash
cd frontend
npm install
npm run dev
```
Access frontend now at **http://localhost:5173**

### Step 4: Access Services
Backend APIs: ports 8080–8085

Elasticsearch: http://localhost:9200

PostgreSQL: postgres/postgres on port 5432, DB file_service

### Shutting Down
```bash
docker compose down
```
### 🧪 Local API Testing (Postman)
Register
```
POST http://localhost:8081/api/auth/register
Content-Type: application/json

{
    "name": "Test User",
    "email": "test@example.com",
    "password": "password123"
}
```
Login

(*Note :Copy JWT token from response for authenticated requests*)
```
POST http://localhost:8081/api/auth/login
Content-Type: application/json

{
    "email": "test@example.com",
    "password": "password123"
}
```


List Files

```
GET http://localhost:8080/api/files
Authorization: Bearer <JWT_TOKEN>
```
**This pattern applies to all authenticated endpoints.**