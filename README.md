# go-image-uploader

A simple Go image uploader REST API using Gorilla Mux and PostgreSQL.

Features
- Upload images via `POST /api/upload` using `multipart/form-data` (field name: `file`)
- Stores uploaded files in `uploads/` directory
- Saves metadata to PostgreSQL (`images` table)
- Serves uploaded files statically at `/uploads/{filename}`
- Fetch metadata at `GET /api/images/{id}`

Requirements
- Go 1.20+
- PostgreSQL
- `DATABASE_URL` env var (e.g. `postgres://user:pass@localhost:5432/dbname?sslmode=disable`)

Quick start
1. Create database and run migration:
   ```bash
   psql "$DATABASE_URL" -f migrations/init.sql
   ```
2. Create uploads directory and give write permission:
   ```bash
   mkdir uploads
   chmod 755 uploads
   ```
3. Run:
   ```bash
   export DATABASE_URL="postgres://user:pass@localhost:5432/go_image_uploader?sslmode=disable"
   go build -o bin/server .
   ./bin/server
   ```
4. Upload (example with curl):
   ```bash
   curl -X POST -F "file=@/path/to/image.jpg" http://localhost:8080/api/upload
   ```
5. Response contains JSON with ID and URL. Access image at `/uploads/{filename}`.

Notes
- This is a demo project. For production, add authentication, validation, virus scanning, rate limiting, and use cloud storage (S3) for scalability.
