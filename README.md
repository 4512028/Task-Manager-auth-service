# 🛡️ Go Auth Service

A **robust, production-ready microservice** built in **Go (Golang)** for handling **user authentication**, **authorization (RBAC)**, and **modern JWT token management**, including **token rotation** and **revocation**.

---

## ✨ Features

- 🔐 **Authentication** – User registration and login  
- 🔑 **Token Management** – Secure JWT generation (Access & Refresh tokens)  
- 🧱 **Security** – Token rotation using Redis, token revocation, and bcrypt password hashing  
- 🧭 **Authorization (RBAC)** – Role-Based Access Control middleware  
- ⚡ **Rate Limiting** – Protects public endpoints against brute-force or DoS attacks  
- 💾 **Persistence** – PostgreSQL (via GORM) for users, Redis for tokens  
- 🧪 **Testing** – Comprehensive integration tests  
- 🧩 **Architecture** – Clean `Handler → Service → Repository` structure  

---

## 📦 Technology Stack

| Component | Technology | Description |
|------------|-------------|-------------|
| Language | Go (Golang) | High-performance backend development |
| Database | PostgreSQL | Primary user data persistence |
| Cache/Store | Redis | Efficient JWT refresh token storage & revocation |
| Web Framework | gorilla/mux | Router and URL dispatcher |
| ORM | GORM | Simplified ORM for PostgreSQL |
| JWT | golang-jwt/jwt | Standard JWT library |
| Config | godotenv | Environment variable management |

---

## 🚀 Getting Started

### ✅ Prerequisites
Make sure you have the following installed:
- Go **(v1.20 or higher)**
- Docker **(for PostgreSQL & Redis)**

---

### 1️⃣ Setup Environment Variables

Create a `.env` file in the project root:

```env
# --- Application Config ---
PORT=8080
JWT_SECRET="YourVerySecretAndLongJWTKey"
RATE_LIMIT_MAX_REQUESTS=20  # For production: 5–10

# --- PostgreSQL Config (via GORM) ---
DB_HOST=localhost
DB_PORT=5432
DB_USER=root
DB_PASSWORD=secret
DB_NAME=auth_db
DB_SSLMODE=disable

# --- Redis Config ---
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

---



### 2️⃣ Run Dependencies (PostgreSQL & Redis)

You can spin them up using Docker:

```bash
# PostgreSQL
docker run --name pg-db   -e POSTGRES_PASSWORD=secret   -e POSTGRES_USER=root   -e POSTGRES_DB=auth_db   -p 5432:5432 -d postgres:latest

# Redis
docker run --name redis-cache   -p 6379:6379   -d redis:latest
```
# prometheous  
docker run -d \
  --name prometheus \
  -p 9090:9090 \
  -v $(pwd)/prometheus.yml:/etc/prometheus/prometheus.yml \
  prom/prometheus

📝 *If your app runs inside Docker too, use service names like `DB_HOST=pg-db` and `REDIS_HOST=redis-cache`.*

---

### 3️⃣ Install Dependencies

```bash
go mod tidy
```

---

### 4️⃣ Run the Application

```bash
go run cmd/main.go
```

---

## 🧪 Running Integration Tests

The project includes a **complete integration test suite** that validates:

- ✅ User Registration  
- 🔑 Login & Token Generation  
- 🔄 Token Rotation  
- 🚪 Logout & Token Revocation  
- 🛡️ RBAC Access Control  

Run all tests with:

```bash
go test -v ./tests
```

### 🧭 Test Log Legend

| Stage | Icon | Description |
|--------|------|-------------|
| Test A | ➡️ | Registration & Login |
| Test B | 🛡️ | Protected route & RBAC validation |
| Test C | 🔄 | Token refresh & logout |

Example output:

```
=== RUN   TestA_RegistrationAndLogin
--- PASS: TestA_RegistrationAndLogin (0.01s)
    ✅ PASS: [Registration POST] Status 201
    ✅ PASS: [Login POST] Status 200
    🔑 Tokens successfully obtained
```

---

## 🗺️ API Endpoints

| Method | Endpoint | Description | Authentication |
|--------|-----------|--------------|----------------|
| POST | `/api/register` | Register a new user | Public (Rate-Limited) |
| POST | `/api/login` | Authenticate and issue JWT pair | Public (Rate-Limited) |
| POST | `/api/refresh` | Refresh JWT (token rotation) | Public (Rate-Limited) |
| POST | `/api/logout` | Invalidate Refresh Token | Public (Rate-Limited) |
| GET | `/api/user/profile` | Fetch user profile | Required (`Role: user`) |
| GET | `/api/admin/products` | Admin resource access | Required (`Role: admin`) |
| GET | `/api/pm/projects` | Project manager resources | Required (`Role: pm`) |

---

## 🧱 Folder Structure

```
📂 go-auth-service
 ┣ 📂 cmd
 ┃ ┗ 📜 main.go
 ┣ 📂 config
 ┣ 📂 handlers
 ┣ 📂 services
 ┣ 📂 repositories
 ┣ 📂 middleware
 ┣ 📂 models
 ┣ 📂 utils
 ┣ 📂 tests
 ┣ 📜 go.mod
 ┣ 📜 go.sum
 ┣ 📜 .env
 ┗ 📜 README.md
```

---

## ⚙️ Deployment Notes

- If running **inside Docker**, replace `localhost` with container service names (`pg-db`, `redis-cache`)
- Always use **strong JWT secrets**
- Use **rate limiting** and **token expiry** in production
- Secure `.env` and secrets with Docker secrets or environment variables in production

---

## 💬 Contributing

Pull requests are welcome!  
For major changes, please open an issue first to discuss what you would like to change.

---

## 🧑‍💻 Author

**Umer Saleem**  
🔗 Building production-grade Go microservices  
📧 [Your Email Here]  
🌐 [LinkedIn/GitHub Link]

---

## 🪪 License

MIT License © 2025  
Use freely for learning or building production-ready Go authentication systems.
