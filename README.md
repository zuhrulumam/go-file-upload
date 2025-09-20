# File Upload Service

A clean architecture file upload service built with Go, featuring hot reload development with Air and comprehensive Swagger API documentation.

## Features

- File upload with validation
- File metadata storage
- File listing with pagination and filtering
- File download
- File deletion
- RESTful API with Swagger documentation
- Clean architecture structure
- Hot reload development setup

## Project Structure

```
.
├── main.go                    # Entry point with Swagger annotations
├── cmd/
│   └── root.go               # CLI commands with Swagger setup
├── handler/
│   └── api/
│       ├── request/          # Request models
│       ├── response/         # Response models
│       └── file_handler.go   # API endpoints with Swagger docs
├── business/
│   ├── usecase/             # Business logic
│   │   ├── usecase.go
│   │   └── file_upload.go
│   ├── domain/              # Domain services
│   │   ├── usecase.go
│   │   └── file_upload.go
│   └── entity/              # Data models & repositories
│   │   └── file_upload.go
├── docs/                    # Generated Swagger documentation
├── Makefile                 # Build automation with Swagger
├── .air.toml               # Hot reload configuration
├── Dockerfile              # Container with Swagger support
└── go.mod                  # Dependencies including Swagger
```

## Quick Start

### Development (with hot reload and Swagger)
```bash
make dev
# Server: http://localhost:8080
# Swagger UI: http://localhost:8080/swagger/index.html
```

### Production Build & Run
```bash
make run
# Includes automatic Swagger docs generation
```

### Generate Swagger Documentation Only
```bash
make swagger
# Generates docs in ./docs directory
```

## Available Make Commands

```bash
make help                 # Show all available commands
make deps                 # Install dependencies
make air-install          # Install air for hot reloading
make swagger              # Generate swagger documentation
make dev                  # Start development server with hot reload + swagger
make build                # Build the application (includes swagger generation)
make run                  # Build and run the application
make test                 # Run tests
make test-coverage        # Run tests with coverage report
make lint                 # Run linter
make format               # Format code
make clean                # Clean build artifacts (includes docs)
make docker-build         # Build Docker image with swagger
make docker-run           # Build and run Docker container
make swagger-serve        # Show swagger URL info
make docs                 # Alias for swagger
```

## Swagger Documentation

### Access Swagger UI
Once the server is running, access the interactive API documentation at:
**http://localhost:8080/swagger/index.html**

### API Features in Swagger
- **Interactive testing** - Try out API endpoints directly
- **Request/Response examples** - See sample data structures
- **Parameter validation** - View required fields and constraints
- **Error responses** - Understand different error scenarios
- **File upload testing** - Test file uploads through the UI

### Swagger Annotations
The API endpoints are documented using Swagger 2.0 annotations:
- `@Summary` - Brief description
- `@Description` - Detailed explanation
- `@Tags` - Group related endpoints
- `@Param` - Parameter definitions
- `@Success/@Failure` - Response codes and models
- `@Router` - HTTP method and path

## API Endpoints

### Upload File
```bash
curl -X POST http://localhost:8080/api/v1/files/upload \
  -F "file=@example.jpg" \
  -F "description=My image" \
  -F "category=photos"
```

### Get File Info
```bash
curl http://localhost:8080/api/v1/files/{file-id}
```

### List Files (with pagination)
```bash
curl "http://localhost:8080/api/v1/files?page=1&limit=10&category=photos"
```

### Download File
```bash
curl -O http://localhost:8080/api/v1/files/{file-id}/download
```

### Delete File
```bash
curl -X DELETE http://localhost:8080/api/v1/files/{file-id}
```

## Development Features

### Hot Reload with Air + Swagger Auto-generation
- Automatic rebuilds on file changes
- Automatic Swagger docs regeneration
- Fast development cycle
- Configurable file watching
- Build error logging

### Comprehensive Documentation
- OpenAPI 3.0 compatible
- Interactive Swagger UI
- Request/Response models
- Parameter validation docs
- Error code explanations

### Make Commands Integration
- Automated Swagger generation in build process
- Development workflow optimization
- Docker support with docs included

## Configuration

- `--port, -p`: Server port (default: 8080)
- `--upload-dir, -d`: Upload directory (default: ./uploads)

## File Validation

- Maximum file size: 10MB
- Allowed extensions: .jpg, .jpeg, .png, .gif, .pdf, .doc, .docx, .txt

## Architecture

This project follows clean architecture principles:

- **Handler Layer**: HTTP request/response handling with Swagger docs
- **Usecase Layer**: Business logic implementation  
- **Domain Layer**: Domain services and external integrations
- **Entity Layer**: Data models and repository interfaces

## Docker

Build and run with Docker (includes Swagger):
```bash
make docker-run
```

Or manually:
```bash
docker build -t file-upload .
docker run -p 8080:8080 -v $(pwd)/uploads:/app/uploads file-upload
```

Access Swagger UI in container: http://localhost:8080/swagger/index.html

## Development Tips

1. **Start with Swagger**: Visit `/swagger/index.html` to explore the API
2. **Hot Reload**: Use `make dev` for instant feedback during development
3. **API Testing**: Use Swagger UI to test endpoints interactively
4. **Documentation**: Swagger docs auto-update when you modify annotations
5. **Clean Build**: Use `make clean` to remove generated docs and rebuild fresh