# Golang REST API Starter

Struktur proyek sesuai permintaan dengan modul `your-app` dan dependensi `chi`, `mysql driver`, dan `godotenv`.

Cara menjalankan:

1. Sesuaikan `.env`.
2. Buat tabel `users` di MySQL:
   ```sql
   CREATE TABLE users (
     id BIGINT PRIMARY KEY AUTO_INCREMENT,
     name VARCHAR(255) NOT NULL,
     email VARCHAR(255) NOT NULL UNIQUE
   );
   ```
3. Jalankan server:
   ```bash
   cd your-app
   go mod tidy
   go run ./cmd/server
   ```

Endpoint:

- `GET /users`
- `GET /users/{id}`
- `POST /users` body: `{ "name": "A", "email": "a@x" }`
- `PUT /users/{id}` body: `{ "name": "A", "email": "a@x" }`
- `DELETE /users/{id}`

