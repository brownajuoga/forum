forum/
├── cmd/           # Application entry point
├── internal/      # Private application code
│   ├── handler/   # HTTP handlers
│   ├── service/   # Business logic
│   ├── repository/# Database operations
│   ├── model/     # Data structures (structs only)
│   ├── middleware/# HTTP middleware
│   └── db/        # Database connection
├── web/           # Frontend assets
│   ├── templates/ # HTML templates
│   └── static/    # CSS, JS files
├── tests/         # Test files
└── docs/          # Documentation