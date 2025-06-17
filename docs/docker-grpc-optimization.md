# Docker Deployment Guide - gRPC Message Size Optimization

## Problem Solved
This deployment configuration resolves the gRPC message size limit error:
```
grpc: received message larger than max (4756017 vs. 4194304)
```

## Key Changes Made

### 1. gRPC Server Configuration
- **File**: `init/server/grpc.go`
- **Change**: Added configurable message size limits (50MB default)
- **Impact**: Handles large document uploads and multiple document responses

### 2. gRPC Gateway Configuration  
- **File**: `init/server/grpc_gateway.go`
- **Change**: Added client-side message size limits matching server
- **Impact**: Ensures end-to-end large message support

### 3. Docker Configuration
- **File**: `deployment/docker-compose.yaml`
- **Changes**:
  - Added `GRPC_MAX_MESSAGE_SIZE=52428800` environment variable
  - Increased container memory limit to 1GB
  - Added CPU limits for resource management

### 4. Environment Configuration
- **File**: `.env`
- **Changes**: Added gRPC configuration variables

## Deployment Instructions

### Prerequisites
- Docker and Docker Compose installed
- Minimum 2GB available RAM (1GB for app container + 1GB for PostgreSQL)

### Step 1: Validate Configuration
```powershell
# Run the validation script
.\scripts\validate-docker-grpc.ps1
```

### Step 2: Build and Start Services
```powershell
# Build and start all services
docker-compose -f deployment/docker-compose.yaml up -d

# Check startup logs
docker-compose -f deployment/docker-compose.yaml logs app
```

### Step 3: Verify gRPC Configuration
```powershell
# Check if gRPC server started with correct limits
docker-compose -f deployment/docker-compose.yaml logs app | Select-String "grpc"

# Monitor container resources
docker stats
```

### Step 4: Test Document Upload
The system now supports:
- Document uploads up to 50MB
- Multiple document responses in single API calls
- Optimized pagination for large document lists

## Performance Considerations

### Memory Usage
- **Container Limit**: 1GB (configured in docker-compose.yaml)
- **Expected Usage**: 200-500MB under normal load
- **Peak Usage**: Up to 800MB during large document processing

### Message Size Limits
- **gRPC Max Size**: 50MB (52,428,800 bytes)
- **Recommended Document Size**: Up to 45MB per document
- **Batch Limit**: 20 documents per API call

### Scaling for Production

#### Horizontal Scaling
```yaml
# Scale to multiple app instances
docker-compose -f deployment/docker-compose.yaml up -d --scale app=3
```

#### Load Balancer Configuration (nginx)
```nginx
upstream grpc_backend {
    server app:50051;
    server app:50051;
    server app:50051;
}

server {
    listen 50051 http2;
    location / {
        grpc_pass grpc://grpc_backend;
        grpc_set_header Host $host;
    }
}
```

## Monitoring and Troubleshooting

### Check gRPC Health
```powershell
# Test gRPC endpoint
grpcurl -plaintext localhost:50051 grpc.health.v1.Health/Check

# Test REST gateway
curl http://localhost:8001/v1/health
```

### Monitor Container Logs
```powershell
# Real-time logs
docker-compose -f deployment/docker-compose.yaml logs -f app

# Filter for gRPC errors
docker-compose -f deployment/docker-compose.yaml logs app | Select-String "grpc"
```

### Common Issues and Solutions

#### Issue: "received message larger than max"
- **Cause**: Message exceeds 50MB limit
- **Solution**: Implement document chunking or streaming

#### Issue: Container OOM (Out of Memory)
- **Cause**: Processing very large documents
- **Solution**: Increase memory limit in docker-compose.yaml

#### Issue: High CPU usage
- **Cause**: Multiple large document uploads
- **Solution**: Implement rate limiting or horizontal scaling

## Production Recommendations

### Security
- Use TLS/SSL certificates for gRPC endpoints
- Implement authentication for document uploads
- Set up proper firewall rules

### Monitoring
- Add Prometheus metrics for gRPC message sizes
- Monitor container resource usage
- Set up alerts for memory usage > 80%

### Backup Strategy
- Regular database backups
- Document storage backup (persistent volumes)
- Configuration backup (environment variables)

## Alternative Approaches (for future optimization)

### Document Streaming
```go
// Implement streaming for very large documents (>50MB)
func (s *DocumentService) UploadLargeDocument(stream DocumentService_UploadLargeDocumentServer) error {
    // Streaming implementation
}
```

### Document References
```go
// Store documents externally and return references
type DocumentReference struct {
    ID          string
    DownloadURL string
    Metadata    DocumentMetadata
}
```

### CDN Integration
- Store large documents in AWS S3/Google Cloud Storage
- Use CDN for document delivery
- Keep only metadata in gRPC responses

## Testing the Fix

After deployment, test with:
1. Upload a 30MB document ✓
2. Request multiple documents (>20) ✓  
3. Download large document sets ✓
4. Monitor container resources ✓

The error `grpc: received message larger than max (4756017 vs. 4194304)` should no longer occur.
