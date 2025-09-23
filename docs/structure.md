```
positions/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── handlers/
│   │   ├── health.go            # Health check handlers
│   │   ├── user.go              # User-related handlers
│   │   └── middleware.go        # Custom middleware
│   ├── models/
│   │   ├── user.go              # Data models/structs
│   │   └── response.go          # Standard response types
│   ├── services/
│   │   ├── user_service.go      # Business logic
│   │   └── interfaces.go        # Service interfaces
│   ├── repository/
│   │   ├── user_repo.go         # Data access layer
│   │   └── interfaces.go        # Repository interfaces
│   └── database/
│       ├── connection.go        # DB connection setup
│       └── migrations/          # Database migrations
├── pkg/
│   ├── logger/
│   │   └── logger.go            # Logging utilities
│   ├── validator/
│   │   └── validator.go         # Input validation
│   └── utils/
│       └── helpers.go           # Common utilities
├── api/
│   └── v1/
│       └── routes.go            # Route definitions
├── docs/
│   ├── docs.go                  # Swagger generated docs
│   └── swagger.yaml             # API specification
├── deployments/
│   ├── docker/
│   │   └── Dockerfile
│   └── k8s/
│       ├── deployment.yaml
│       └── service.yaml
├── scripts/
│   ├── build.sh                 # Build scripts
│   └── migrate.sh               # Migration scripts
├── tests/
│   ├── integration/
│   └── unit/
├── .env.example                 # Environment template
├── .gitignore
├── go.mod
├── go.sum
├── Makefile                     # Build automation
└── README.md
```