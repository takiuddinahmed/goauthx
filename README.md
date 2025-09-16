# GoAuthX

A lightweight, scalable authentication and authorization service built with Go, following Clean Architecture principles.

## Features

- User registration, login, and logout
- JWT-based authentication
- Role-based access control (RBAC)
- OAuth2 client support
- Session management with Redis
- PostgreSQL for data persistence
- Clean Architecture design
- Scalable and maintainable codebase

## Project Structure

```
.
├── cmd/                 # Application entry points
├── config/             # Configuration management
├── internal/           # Private application code
│   ├── domain/        # Enterprise business rules
│   ├── repository/    # Data access layer
│   ├── usecase/       # Application business rules
│   └── delivery/      # Interface adapters (HTTP handlers)
├── pkg/               # Public library code
└── scripts/           # Build and deployment scripts
```

## Getting Started

### Prerequisites

- Go 1.21 or later
- PostgreSQL
- Redis
- Make (optional)
- Docker and Docker Compose (for containerized deployment)

### Local Development

1. Clone the repository:
```bash
git clone https://github.com/takiuddinahmed/goauthx.git
cd goauthx
```

2. Copy the environment file:
```bash
cp .env.example .env
```

3. Update the `.env` file with your configuration

4. Install dependencies:
```bash
go mod download
```

5. Run the application:
```bash
go run cmd/main.go
```

### Docker Deployment

1. Build and start the containers:
```bash
docker-compose up --build
```

2. To run in detached mode:
```bash
docker-compose up -d
```

3. To stop the services:
```bash
docker-compose down
```

4. To view logs:
```bash
docker-compose logs -f
```

The application will be available at `http://localhost:8080`

## API Documentation

The API documentation will be available at `/docs` when running the application.

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details. 