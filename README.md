

 


auth-service/
├── cmd/
│   └── main.go                     # Server entry point
├── configs/
│   └── config.go                   # Env variables: DB URL, Redis URL, JWT secret, token expiry
├── internal/
│   ├── handler/
│   │   ├── auth_handler.go         # /register, /login, /refresh, /validate, /roles
│   │   └── oauth_handler.go        # OAuth2 login endpoints
│   ├── service/
│   │   ├── auth_service.go         # Business logic: hashing, JWT generation
│   │   ├── redis_service.go        # Redis interaction: blacklist, rate limit
│   │   ├── password_service.go     # Password reset, validation, MFA
│   │   └── monitoring_service.go   # Custom metrics for Prometheus
│   ├── repository/
│   │   ├── auth_repo.go            # User CRUD in Postgres
│   │   └── token_repo.go           # Refresh token handling
│   ├── model/
│   │   ├── user.go                 # User struct, roles
│   │   └── token_claims.go         # JWT claims struct
│   └── middleware/
│       ├── jwt_middleware.go       # JWT validation
│       ├── rate_limit.go           # Rate limiting
│       └── metrics_middleware.go   # Prometheus metrics per request
├── database/
│   └── postgres.go                 # DB connection & migrations
├── cache/
│   └── redis.go                     # Redis client initialization
├── monitoring/
│   └── prometheus.go               # Prometheus client setup
├── k8s/
│   ├── auth-deployment.yaml        # Auth Service deployment
│   ├── auth-service.yaml           # ClusterIP Service for Auth
│   ├── postgres-deployment.yaml
│   ├── postgres-service.yaml
│   ├── redis-deployment.yaml
│   ├── redis-service.yaml
│   ├── prometheus-deployment.yaml
│   ├── prometheus-service.yaml
│   ├── grafana-deployment.yaml
│   └── grafana-service.yaml
├── scripts/
│   └── seed_roles.sql              # Optional DB seed scripts
├── tests/
│   └── auth_test.go
├── Dockerfile
├── docker-compose.yml              # Optional local dev (DB + Redis + service)
├── go.mod
└── go.sum






docker run --name authdb -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=authdb -p 5432:5432 -d postgres




docker run --name redis \ -p 6379:6379 \ -d redis:7 \ redis-server --requirepass redis

docker exec -it redis redis-cli -a redis
