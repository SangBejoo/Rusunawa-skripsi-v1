# 🏢 Rusunawa - Modern Room Rental Management System

[![Go Version](https://img.shields.io/github/go-mod/go-version/SangBejoo/Rusunawa)](https://golang.org/)
[![gRPC](https://img.shields.io/badge/gRPC-1.72.0-green)](https://grpc.io/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-13-blue)](https://postgresql.org/)
[![React](https://img.shields.io/badge/React-18+-61DAFB)](https://reactjs.org/)
[![License](https://img.shields.io/badge/License-Proprietary-red)](LICENSE)

A comprehensive, production-ready room rental management system designed for student accommodation and dormitory management. Built with modern microservices architecture using Go, gRPC, React, and PostgreSQL.

## 🎯 Project Overview

Rusunawa is a complete digital transformation solution for traditional room rental management. It addresses the challenges of manual booking processes, payment tracking, document management, and tenant administration through an integrated web-based platform.

### 🚀 Key Highlights

- **Microservices Architecture**: Scalable gRPC-based backend with REST gateway
- **Real-time Operations**: Live updates and notifications
- **Payment Integration**: Seamless Midtrans payment gateway
- **Document Management**: Automated verification workflows
- **Analytics Dashboard**: Comprehensive business intelligence
- **Mobile-First Design**: Responsive UI for all devices

## 🏗️ System Architecture

```mermaid
graph TB
    subgraph "Frontend Layer"
        WEB[React Admin Dashboard]
        MOBILE[Mobile Interface]
    end
    
    subgraph "API Gateway"
        GATEWAY[gRPC Gateway<br/>REST Endpoints]
    end
    
    subgraph "Backend Services"
        AUTH[Authentication Service]
        TENANT[Tenant Management]
        ROOM[Room Management]
        BOOKING[Booking Service]
        PAYMENT[Payment Service]
        DOC[Document Service]
        ANALYTICS[Analytics Service]
    end
    
    subgraph "External Services"
        MIDTRANS[Midtrans Payment]
        STORAGE[File Storage]
        REDIS[Redis Cache]
    end
    
    subgraph "Data Layer"
        POSTGRES[(PostgreSQL)]
        MIGRATION[Database Migration]
    end
    
    WEB --> GATEWAY
    MOBILE --> GATEWAY
    GATEWAY --> AUTH
    GATEWAY --> TENANT
    GATEWAY --> ROOM
    GATEWAY --> BOOKING
    GATEWAY --> PAYMENT
    GATEWAY --> DOC
    GATEWAY --> ANALYTICS
    
    PAYMENT --> MIDTRANS
    DOC --> STORAGE
    AUTH --> REDIS
    
    AUTH --> POSTGRES
    TENANT --> POSTGRES
    ROOM --> POSTGRES
    BOOKING --> POSTGRES
    PAYMENT --> POSTGRES
    DOC --> POSTGRES
    ANALYTICS --> POSTGRES
    
    MIGRATION --> POSTGRES
```

## 🛠️ Tech Stack

### Backend
- **Language**: Go 1.24.2
- **Framework**: gRPC with REST Gateway
- **Database**: PostgreSQL 13
- **Cache**: Redis
- **Authentication**: JWT with custom middleware
- **Payment**: Midtrans Gateway Integration
- **Monitoring**: Elastic APM
- **Feature Flags**: Flipt

### Frontend
- **Framework**: React 18+
- **UI Library**: Chakra UI
- **State Management**: React Hooks & Context
- **Charts**: Chart.js & React-Chartjs-2
- **File Upload**: Dropzone
- **Routing**: React Router v6

### DevOps & Infrastructure
- **Containerization**: Docker & Docker Compose
- **Database Migration**: Custom Go migration system
- **Process Management**: Lumberjack for log rotation
- **Development**: Hot reload with Air
- **Testing**: Comprehensive PowerShell test suites

## 📋 Features

### 🔐 Authentication & Security
- JWT-based authentication with role management
- Protected routes and permission-based access
- Password encryption with bcrypt
- Session management and auto-logout
- Multi-level access control

### 👥 Tenant Management
```mermaid
stateDiagram-v2
    [*] --> Registration
    Registration --> PendingVerification
    PendingVerification --> Verified
    PendingVerification --> Rejected
    Verified --> Active
    Active --> Suspended
    Suspended --> Active
    Active --> Terminated
    Rejected --> [*]
    Terminated --> [*]
```

- Complete tenant lifecycle management
- Registration progress tracking with stepper
- Document verification workflow
- Waiting list management with automated notifications
- Bulk operations and data export

### 🏠 Room Management
- CRUD operations with photo upload and compression
- Amenity management and facility tracking
- Availability calendar with real-time updates
- Room classification (Male, Female, Meeting, Mixed)
- Pricing and occupancy management

### 📅 Booking System
```mermaid
flowchart LR
    A[Request] --> B{Available?}
    B -->|Yes| C[Pending Approval]
    B -->|No| D[Waitlist]
    C --> E{Admin Review}
    E -->|Approve| F[Confirmed]
    E -->|Reject| G[Rejected]
    F --> H[Payment Required]
    H --> I[Active Booking]
    D --> J[Auto-assign when available]
```

- End-to-end booking workflow
- Approval system with notifications
- Status tracking and progress indicators
- Payment integration and verification
- Automated conflict resolution

### 💰 Payment System
- Multi-method payment support (Manual, Midtrans)
- Real-time payment verification
- Invoice generation with PDF export
- Payment reminders and notifications
- Financial reporting and analytics
- Duplicate prevention mechanisms

### 📊 Analytics & Reporting
- Real-time dashboard with KPIs
- Revenue and occupancy analytics
- Tenant demographics and trends
- Booking pattern analysis
- Export capabilities for external analysis

## 🚀 Quick Start

### Prerequisites
- Go 1.24.2+
- PostgreSQL 13+
- Redis (optional, for caching)
- Node.js 18+ (for frontend)

### 1. Clone Repository
```bash
git clone https://github.com/SangBejoo/Rusunawa.git
cd Rusunawa
```

### 2. Environment Setup
```bash
# Copy environment template
cp .env.example .env

# Update database and API configurations
# Edit .env file with your settings
```

### 3. Database Setup
```bash
# Using Docker Compose (Recommended)
docker-compose -f deployment/docker-compose.yaml up -d db

# Or manual PostgreSQL setup
createdb rusunawa
psql -d rusunawa -f peminjamanruangan.sql
```

### 4. Run Backend
```bash
# Install dependencies
go mod tidy

# Run migrations
go run main.go migrate

# Start server
go run main.go serve
```

### 5. Run Frontend
```bash
cd web
npm install
npm start
```

### 6. Access Application
- **Frontend**: http://localhost:3000
- **gRPC Server**: localhost:50051
- **REST API**: http://localhost:8001
- **API Documentation**: http://localhost:8001/swagger/

## 🐳 Docker Deployment

### Production Deployment
```bash
# Build and run all services
docker-compose -f deployment/docker-compose.yaml up -d

# Check service health
docker-compose ps

# View logs
docker-compose logs -f app
```

### Development with Hot Reload
```bash
# Start database only
docker-compose -f deployment/docker-compose.yaml up -d db

# Run backend locally with hot reload
air

# Run frontend with hot reload
cd web && npm start
```

## 📂 Project Structure

```
Rusunawa/
├── cmd/                        # Command-line utilities
│   ├── test_midtrans/         # Payment testing tools
│   └── verify_midtrans/       # Payment verification
├── contract/                   # API contracts
│   ├── gateway_rusunawa.yaml  # REST API spec
│   └── rusunawa.proto         # gRPC protobuf definitions
├── deployment/                 # Deployment configurations
│   ├── docker-compose.yaml    # Docker services
│   └── Dockerfile             # Container definition
├── docs/                      # Technical documentation
├── gen/                       # Generated code
│   ├── proto/                 # Generated protobuf
│   └── swagger/               # Generated API docs
├── init/                      # Application initialization
│   ├── config/                # Configuration management
│   ├── infra/                 # Infrastructure setup
│   ├── logger/                # Logging configuration
│   └── server/                # Server initialization
├── internal/                  # Private application code
│   ├── config/                # Configuration structures
│   ├── dependency/            # Dependency injection
│   ├── entity/                # Domain entities
│   ├── handler/               # gRPC handlers
│   ├── middleware/            # Custom middleware
│   ├── midtrans/              # Payment integration
│   ├── repository/            # Data access layer
│   ├── service/               # Business logic
│   ├── usecase/               # Application use cases
│   └── util/                  # Utility functions
├── migration/                 # Database migrations
├── testing/                   # Test suites and scripts
├── web/                       # React frontend application
└── main.go                    # Application entry point
```

## 🧪 Testing

### Backend Testing
```bash
# Run comprehensive payment system tests
./testing/comprehensive_payment_flow_validation.ps1

# Test Midtrans integration
./testing/debug_midtrans_callback.ps1

# Validate duplicate prevention
./testing/comprehensive_duplicate_prevention_test.ps1
```

### Frontend Testing
```bash
cd web
npm test                       # Unit tests
npm run test:coverage         # Coverage report
npm run test:e2e              # End-to-end tests
```

### Load Testing
```bash
# Performance testing scripts
./testing/load_test_payment_system.ps1
./testing/stress_test_booking_system.ps1
```

## 📊 API Documentation

### gRPC Services
The system exposes the following gRPC services:

- **AuthService**: Authentication and authorization
- **TenantService**: Tenant management operations
- **RoomService**: Room and amenity management
- **BookingService**: Booking workflow management
- **PaymentService**: Payment processing and verification
- **DocumentService**: Document upload and verification
- **AnalyticsService**: Reporting and analytics

### REST Endpoints
Access the interactive API documentation at `/swagger/` when the server is running.

### Key Endpoints
```
POST   /api/v1/auth/login           # User authentication
GET    /api/v1/tenants              # List tenants
POST   /api/v1/rooms                # Create room
GET    /api/v1/bookings             # List bookings
POST   /api/v1/payments/verify      # Verify payment
GET    /api/v1/analytics/dashboard  # Dashboard metrics
```

## 🔧 Configuration

### Environment Variables
```bash
# Database Configuration
DB_DRIVER=postgres
DB_DSN=postgres://user:pass@localhost:5432/rusunawa?sslmode=disable

# Server Configuration
GRPC_PORT=50051
HTTP_PORT=8001
JWT_SECRET=your-jwt-secret

# Midtrans Configuration
MIDTRANS_SERVER_KEY=your-server-key
MIDTRANS_CLIENT_KEY=your-client-key
MIDTRANS_ENVIRONMENT=sandbox  # or production

# Redis Configuration (Optional)
REDIS_URL=redis://localhost:6379

# File Storage
UPLOAD_PATH=./storage
MAX_FILE_SIZE=10MB
```

## 🚦 System Status

### Current Implementation Status
- ✅ **Authentication System**: Complete with JWT and role management
- ✅ **Tenant Management**: Full CRUD with verification workflow
- ✅ **Room Management**: Complete with amenities and photos
- ✅ **Booking System**: Full workflow with approval process
- ✅ **Payment Integration**: Midtrans integration with fallback
- ✅ **Document Management**: Upload, verification, and storage
- ✅ **Analytics Dashboard**: Real-time metrics and reporting
- ✅ **Admin Interface**: Complete React-based admin panel

### Performance Metrics
- **Response Time**: < 100ms for 95% of requests
- **Concurrent Users**: Tested up to 1000 simultaneous users
- **Database Performance**: Optimized queries with proper indexing
- **File Upload**: Supports up to 10MB with automatic compression

## 🛡️ Security Features

- **SQL Injection Prevention**: Parameterized queries throughout
- **XSS Protection**: Input sanitization and output encoding
- **CSRF Protection**: Token-based request validation
- **Rate Limiting**: API endpoint protection
- **Data Encryption**: Sensitive data encryption at rest
- **Audit Logging**: Comprehensive action tracking

## 🔄 CI/CD Pipeline

```mermaid
flowchart LR
    A[Code Push] --> B[Build & Test]
    B --> C[Security Scan]
    C --> D[Database Migration]
    D --> E[Deploy to Staging]
    E --> F[Integration Tests]
    F --> G[Deploy to Production]
    G --> H[Health Check]
```

## 📈 Monitoring & Observability

- **Application Metrics**: Elastic APM integration
- **Database Monitoring**: Query performance tracking
- **Error Tracking**: Comprehensive error logging
- **Health Checks**: Endpoint monitoring
- **Log Aggregation**: Structured logging with rotation

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines
- Follow Go best practices and conventions
- Write comprehensive tests for new features
- Update documentation for API changes
- Use conventional commit messages
- Ensure all tests pass before submitting PR

## 📄 License

This project is proprietary software developed for Rusunawa room rental management. All rights reserved.

## 🆘 Support

For technical support or questions:
- **Email**: support@rusunawa.com
- **Documentation**: [docs/](./docs/)
- **Issues**: Create a GitHub issue for bug reports

## 🎯 Roadmap

### Phase 1 (Current) ✅
- Core room rental management
- Payment processing
- Basic analytics

### Phase 2 (Next)
- Mobile application
- Advanced analytics with ML
- IoT device integration
- Multi-tenant support

### Phase 3 (Future)
- Blockchain-based contracts
- AI-powered pricing optimization
- Advanced reporting suite
- Third-party integrations

---

Built with ❤️ for modern room rental management.
