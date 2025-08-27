# OTEL Demo - Observable Go Application

A complete observability demo application built with Go, showcasing production-ready patterns for distributed tracing, metrics collection, and centralized logging using OpenTelemetry, Jaeger, Prometheus, Loki, and Grafana.

## 🚀 Features

- **Full CRUD REST API** for user management
- **External API Integration** with JSONPlaceholder
- **Distributed Tracing** with Jaeger via OpenTelemetry
- **Metrics Collection** with Prometheus
- **Centralized Logging** with Loki and Promtail
- **Rich Dashboards** with Grafana
- **Production-Ready** patterns and best practices
- **Docker Compose** setup for easy deployment
- **Comprehensive Observability** across all components

## 🏗️ Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Grafana       │    │   Prometheus    │    │     Jaeger      │
│  (Dashboards)   │    │   (Metrics)     │    │   (Tracing)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│      Loki       │    │   Go App        │    │   PostgreSQL    │
│    (Logs)       │    │ (otel-demo)     │    │  (Database)     │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │
┌─────────────────┐              │
│   Promtail      │              │
│ (Log Collector) │              │
└─────────────────┘              │
                                 │
                    ┌─────────────────┐
                    │ JSONPlaceholder │
                    │ (External API)  │
                    └─────────────────┘
```

## 📋 Prerequisites

- **Docker** and **Docker Compose**
- **Go 1.21+** (for local development)
- **Make** (optional, for convenience commands)

## 🚀 Quick Start

### 1. Clone and Start

```bash
git clone <repository-url>
cd otel-demo

# Start all services
make docker-up

# Or without make
docker-compose up -d
```

### 2. Wait for Services

```bash
# Check service health
make health-check

# Watch logs
make docker-logs
```

### 3. Generate Sample Data

```bash
# Create sample users
make generate-sample-data
```

### 4. Access Dashboards

| Service | URL | Credentials |
|---------|-----|-------------|
| **Application API** | http://localhost:8080 | - |
| **Grafana** | http://localhost:3000 | admin/admin |
| **Jaeger UI** | http://localhost:16686 | - |
| **Prometheus** | http://localhost:9090 | - |

## 📊 Observability Stack

### Metrics (Prometheus)
- HTTP request metrics (rate, duration, status codes)
- Business operation metrics
- Database operation metrics
- External API call metrics
- System resource metrics

### Tracing (Jaeger)
- End-to-end request tracing
- Database query tracing
- External API call tracing
- Cross-service correlation
- Performance analysis

### Logging (Loki)
- Structured JSON logging
- Trace correlation
- Real-time log streaming
- Multi-level logging (Debug, Info, Warn, Error)

### Dashboards (Grafana)
- **Application Dashboard**: Request rates, error rates, response times
- **Infrastructure Dashboard**: CPU, memory, disk, network metrics
- **Log Explorer**: Real-time log viewing with trace correlation

## 🔧 API Endpoints

### User Management
```bash
# Create user
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com"}'

# List users
curl http://localhost:8080/api/v1/users

# Get user
curl http://localhost:8080/api/v1/users/1

# Update user
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Jane Doe"}'

# Delete user
curl -X DELETE http://localhost:8080/api/v1/users/1

# Get user posts (external API)
curl http://localhost:8080/api/v1/users/1/posts
```

### Health & Metrics
```bash
# Health check
curl http://localhost:8080/health

# Prometheus metrics
curl http://localhost:8080/metrics
```

## 🛠️ Development

### Local Development Setup

```bash
# Install dependencies
go mod download

# Run locally (requires local PostgreSQL)
go run cmd/main.go

# Or use development environment with Docker
make dev
```

### Environment Variables

Copy `.env` file and modify as needed:

```bash
cp .env .env.local
# Edit .env.local with your settings
```

### Common Commands

```bash
# Build application
make build

# Run tests
make test

# Format code
make fmt

# Run linter
make lint

# Load testing
make load-test

# View logs
make logs-app
make logs-db
```

## 🐳 Docker Services

| Service | Port | Description |
|---------|------|-------------|
| **app** | 8080 | Go application |
| **postgres** | 5432 | PostgreSQL database |
| **jaeger** | 16686, 14268 | Distributed tracing |
| **prometheus** | 9090 | Metrics collection |
| **loki** | 3100 | Log aggregation |
| **promtail** | 9080 | Log collector |
| **grafana** | 3000 | Visualization |
| **node-exporter** | 9100 | System metrics |
| **cadvisor** | 8081 | Container metrics |

## 📈 Monitoring & Alerting

### Key Metrics to Monitor

1. **Application Health**
   - Request rate and response time
   - Error rates by endpoint
   - Active request count

2. **Business Metrics**
   - User operations (CRUD)
   - External API success rate
   - Data validation errors

3. **Infrastructure**
   - CPU and memory usage
   - Database connections
   - Disk and network I/O

### Grafana Dashboards

The project includes pre-built dashboards:

1. **Application Dashboard** (`otel_demo_app`)
   - HTTP metrics and trends
   - Error rate monitoring
   - External API performance
   - Real-time log viewer

2. **Infrastructure Dashboard** (`otel_demo_infra`)
   - System resource usage
   - Container metrics
   - Database performance

### Trace Analysis

Use Jaeger to:
- Track request flows across services
- Identify performance bottlenecks
- Debug errors with full context
- Analyze database query performance

## 🔍 Troubleshooting

### Common Issues

**Services not starting:**
```bash
# Check logs
docker-compose logs

# Restart services
make docker-restart
```

**Database connection issues:**
```bash
# Check database status
docker-compose exec postgres pg_isready -U postgres

# Run migrations manually
make migrate-up
```

**Missing metrics:**
```bash
# Check Prometheus targets
curl http://localhost:9090/api/v1/targets

# Verify app metrics endpoint
curl http://localhost:8080/metrics
```

### Log Analysis

```bash
# Search logs in Grafana
# Use query: {container_name=~".*otel.*"}

# Check trace correlation
# Look for trace_id and span_id fields in logs
```

## 🧪 Load Testing

Generate load to test observability:

```bash
# Install hey tool
go install github.com/rakyll/hey@latest

# Run load test
make load-test

# Or custom load test
hey -n 1000 -c 10 -m POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Load Test User","email":"test@example.com"}'
```

## 📁 Project Structure

```
otel-demo/
├── cmd/                    # Application entrypoint
├── internal/
│   ├── api/               # HTTP handlers, middleware, routes
│   ├── config/            # Configuration management
│   ├── database/          # Database models and migrations
│   ├── observability/     # Tracing, metrics, logging setup
│   └── service/           # Business logic services
├── config/                # External service configurations
│   ├── grafana/           # Dashboards and datasources
│   ├── prometheus/        # Scraping configuration
│   ├── loki/             # Log aggregation config
│   └── promtail/         # Log collection config
├── docker-compose.yml     # Service orchestration
├── Dockerfile            # Application container
├── Makefile             # Development commands
└── .env                 # Environment variables
```

## 🔒 Security Considerations

- Database credentials are for demo purposes only
- Use proper secrets management in production
- Enable TLS/HTTPS in production
- Implement rate limiting and authentication
- Regular security updates for dependencies

## 📝 Production Checklist

- [ ] Configure proper database credentials
- [ ] Enable TLS/HTTPS
- [ ] Set up proper logging retention
- [ ] Configure alerting rules
- [ ] Set up backup strategies
- [ ] Implement security scanning
- [ ] Configure resource limits
- [ ] Set up monitoring alerts

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes with tests
4. Run `make all` to verify
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- [OpenTelemetry](https://opentelemetry.io/) for observability standards
- [Jaeger](https://www.jaegertracing.io/) for distributed tracing
- [Prometheus](https://prometheus.io/) for metrics collection
- [Grafana](https://grafana.com/) for visualization
- [Loki](https://grafana.com/oss/loki/) for log aggregation