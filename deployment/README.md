# Rusunawa Docker Deployment

Panduan lengkap untuk menjalankan aplikasi Rusunawa menggunakan Docker.

## Prerequisites

1. **Docker Desktop** - Pastikan Docker Desktop terinstall dan berjalan
2. **Git** - Untuk clone repository
3. **PowerShell** - Untuk menjalankan script deployment

## Quick Start

### 1. Clone Repository
```bash
git clone <your-repo-url>
cd Rusunawa-skripsi-v1
```

### 2. Setup Environment
```powershell
# Copy template environment file
Copy-Item .env.example .env

# Edit .env file dengan konfigurasi yang sesuai
notepad .env
```

### 3. Run dengan Docker
```powershell
# Menggunakan script deployment
.\docker-deploy.ps1 up

# Atau langsung dengan docker-compose
cd deployment
docker-compose up -d
```

## Available Commands

Script `docker-deploy.ps1` menyediakan beberapa command:

```powershell
# Start all services
.\docker-deploy.ps1 up

# Stop all services
.\docker-deploy.ps1 down

# Build application image
.\docker-deploy.ps1 build

# Rebuild and restart
.\docker-deploy.ps1 rebuild

# Show logs
.\docker-deploy.ps1 logs

# Show service status
.\docker-deploy.ps1 status

# Clean up everything
.\docker-deploy.ps1 clean

# Show help
.\docker-deploy.ps1 help
```

## Services

Docker Compose akan menjalankan:

1. **PostgreSQL Database** (Port 5432)
   - Username: `postgres`
   - Password: `postgres`
   - Database: `postgres`

2. **Rusunawa Application**
   - gRPC Server: `localhost:50051`
   - REST API: `http://localhost:8001`

## Configuration

### Environment Variables

Konfigurasi penting yang perlu disesuaikan di file `.env`:

#### Database
```env
DB_HOST=db  # Use 'localhost' for local development
DB_USERNAME=postgres
DB_PASSWORD=postgres
DB_NAME=postgres
```

#### Midtrans
```env
MIDTRANS_SERVER_KEY=SB-Mid-server-YOUR_KEY
MIDTRANS_CLIENT_KEY=SB-Mid-client-YOUR_KEY
MIDTRANS_ENVIRONMENT=sandbox
```

#### Email
```env
SMTP_USERNAME=your-email@gmail.com
SMTP_PASSWORD=your-app-password
```

#### JWT
```env
JWT_SECRET=your-secure-secret-key
REFRESH_TOKEN_SECRET=your-refresh-token-secret
```

## Development

### Local Development vs Docker

#### Local Development
```powershell
# Set environment untuk local
$env:DB_HOST="localhost"
go run main.go
```

#### Docker Development
```powershell
# Use docker-compose
.\docker-deploy.ps1 up
```

### Database Migration

Database akan otomatis di-setup saat container pertama kali dijalankan. Script SQL di folder `migration/db/script/` akan dieksekusi otomatis.

### Logs

```powershell
# View application logs
.\docker-deploy.ps1 logs

# View specific service logs
cd deployment
docker-compose logs -f app
docker-compose logs -f db
```

### Hot Reload untuk Development

Untuk development dengan hot reload, Anda bisa mount source code:

```yaml
# Tambahkan di docker-compose.yaml
volumes:
  - ..:/app
  - /app/vendor  # Exclude vendor folder
```

## Troubleshooting

### Common Issues

1. **Port already in use**
   ```powershell
   # Check what's using the port
   netstat -ano | findstr :8001
   netstat -ano | findstr :5432
   
   # Stop the process or change port in docker-compose.yaml
   ```

2. **Docker not running**
   ```powershell
   # Start Docker Desktop
   # Wait until Docker is ready
   docker version
   ```

3. **Database connection issues**
   ```powershell
   # Check if database is ready
   docker-compose ps
   docker-compose logs db
   ```

4. **Build issues**
   ```powershell
   # Clean and rebuild
   .\docker-deploy.ps1 clean
   .\docker-deploy.ps1 rebuild
   ```

### Reset Everything

```powershell
# Stop and remove everything
.\docker-deploy.ps1 clean

# Remove all unused Docker resources
docker system prune -a

# Start fresh
.\docker-deploy.ps1 up
```

## Production Deployment

Untuk production deployment, ubah konfigurasi berikut:

1. **Environment Variables**
   ```env
   MIDTRANS_ENVIRONMENT=production
   APP_ENV=production
   DEBUG=false
   ```

2. **Database**
   - Gunakan managed database service
   - Konfigurasi SSL/TLS
   - Setup backup automated

3. **Security**
   - Generate secure JWT secrets
   - Setup HTTPS
   - Configure firewall rules

4. **Monitoring**
   - Add health checks
   - Setup logging aggregation
   - Configure alerts

## API Endpoints

Setelah aplikasi berjalan, Anda dapat mengakses:

- **REST API**: http://localhost:8001
- **gRPC**: localhost:50051
- **Health Check**: http://localhost:8001/v1/health

## Support

Jika mengalami masalah, silakan:
1. Check logs dengan `.\docker-deploy.ps1 logs`
2. Verify service status dengan `.\docker-deploy.ps1 status`
3. Restart services dengan `.\docker-deploy.ps1 rebuild`
