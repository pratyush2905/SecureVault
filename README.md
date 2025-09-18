# File Service Microservices

A comprehensive microservices-based file management system with authentication, upload, search, and user management capabilities.

## Architecture

This project consists of four microservices:

- **authService** (Port 8081) - Authentication and user management
- **uploadService** (Port 8080) - File upload with deduplication and storage
- **searchService** (Port 8083) - Elasticsearch-based search functionality
- **userService** (Port 8082) - User management and quotas

## Features

### 🔐 Authentication Service
- User registration and login
- JWT token generation and validation
- Password hashing with bcrypt
- User session management

### 📤 Upload Service
- File upload with deduplication (SHA256-based)
- Storage quota management
- Multiple file format support
- Automatic indexing to search service
- Content extraction for searchable text

### 🔍 Search Service
- Full-text search across file names and content
- Advanced filtering by MIME type, size, date, uploader
- Real-time aggregations for filter options
- User-based access control (private/public files)
- Elasticsearch-powered search engine

### 👤 User Service
- User profile management
- Storage quota tracking
- User statistics and analytics

## Technology Stack

- **Backend**: Go 1.21
- **Database**: PostgreSQL
- **Search Engine**: Elasticsearch 8.11.0
- **Authentication**: JWT tokens
- **Containerization**: Docker & Docker Compose
- **HTTP Framework**: Gin (searchService), Gorilla Mux (others)

## Quick Start

### Prerequisites
- Docker and Docker Compose
- Go 1.21+ (for local development)

### Running with Docker Compose

1. **Clone and start services**:
```bash
git clone <repository-url>
cd vit-2026-capstone-internship-hiring-task-pratyush2905
docker-compose up -d
```

2. **Wait for services to initialize** (about 30 seconds)

3. **Test the integration**:
```bash
./test_integration.sh
```

### Service Endpoints

#### Upload Service (Port 8080)
- `POST /api/files` - Upload file
- `GET /api/files` - List user files
- `GET /api/files/{id}` - Get file details
- `GET /api/files/{id}/download` - Download file
- `DELETE /api/files/{id}` - Delete file
- `GET /api/stats` - Get storage statistics

#### Search Service (Port 8083)
- `GET /api/search` - Search files
- `GET /api/search/filters` - Get filter options
- `POST /api/search/internal/index` - Index file (internal)

#### Auth Service (Port 8081)
- `POST /api/auth/register` - Register user
- `POST /api/auth/login` - Login user
- `POST /api/auth/validate` - Validate token

#### User Service (Port 8082)
- `GET /api/users/profile` - Get user profile
- `PUT /api/users/profile` - Update user profile
- `GET /api/users/quota` - Get storage quota

## API Usage Examples

### Upload a File
```bash
curl -X POST \
  -F "file=@example.txt" \
  -F "user_id=550e8400-e29b-41d4-a716-446655440000" \
  http://localhost:8080/api/files
```

### Search Files
```bash
curl "http://localhost:8083/api/search?q=example&type=text/plain" \
  -H "Authorization: Bearer your-jwt-token" \
  -H "X-User-ID: 550e8400-e29b-41d4-a716-446655440000"
```

### Get Filter Options
```bash
curl "http://localhost:8083/api/search/filters" \
  -H "Authorization: Bearer your-jwt-token" \
  -H "X-User-ID: 550e8400-e29b-41d4-a716-446655440000"
```

## Development

### Local Development Setup

1. **Start dependencies**:
```bash
docker-compose up -d postgres elasticsearch
```

2. **Set environment variables**:
```bash
export DATABASE_URL="postgres://postgres:password@localhost:5432/file_service?sslmode=disable"
export ELASTICSEARCH_URL="http://localhost:9200"
export SEARCH_SERVICE_URL="http://localhost:8083"
```

3. **Run services individually**:
```bash
# Terminal 1 - Auth Service
cd authService && go run server.go

# Terminal 2 - Upload Service  
cd uploadService && go run server.go

# Terminal 3 - Search Service
cd searchService && go run server.go

# Terminal 4 - User Service
cd userService && go run server.go
```

## Configuration

### Environment Variables

#### Upload Service
- `PORT` - Server port (default: 8080)
- `DATABASE_URL` - PostgreSQL connection string
- `STORAGE_PATH` - File storage directory
- `SEARCH_SERVICE_URL` - Search service URL

#### Search Service
- `SERVER_PORT` - Server port (default: 8083)
- `ELASTICSEARCH_URL` - Elasticsearch URL
- `AUTH_SERVICE_URL` - Auth service URL

#### Auth Service
- `SERVER_PORT` - Server port (default: 8081)
- `DATABASE_URL` - PostgreSQL connection string

#### User Service
- `SERVER_PORT` - Server port (default: 8082)
- `DATABASE_URL` - PostgreSQL connection string
- `AUTH_SERVICE_URL` - Auth service URL

## Features in Detail

### File Deduplication
Files are deduplicated based on SHA256 hash. Multiple users can upload the same file, but only one copy is stored physically.

### Search Capabilities
- **Full-text search**: Search across file names, original names, tags, and content
- **Filtering**: Filter by MIME type, file size, upload date, uploader
- **Security**: Users can only search their own files and public files
- **Aggregations**: Real-time filter options based on indexed data

### Content Extraction
- Plain text files are fully indexed for search
- PDF content extraction (placeholder for future implementation)
- Extensible for other file types

## Monitoring and Health Checks

All services provide health check endpoints:
- Upload Service: `GET /api/health`
- Search Service: `GET /api/health`
- Auth Service: `GET /api/health`
- User Service: `GET /api/health`

## Future Enhancements

- [ ] PDF text extraction
- [ ] Image metadata extraction
- [ ] Advanced content analysis
- [ ] File versioning
- [ ] Collaborative features
- [ ] API rate limiting
- [ ] Comprehensive logging and monitoring
- [ ] Kubernetes deployment manifests

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is part of the VIT 2026 Capstone Internship Hiring Task.