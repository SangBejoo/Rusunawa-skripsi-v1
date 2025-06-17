# gRPC Message Size Optimization Implementation

## Problem Analysis

The application was encountering gRPC message size limit errors when handling document uploads and retrieval:

```
grpc: received message larger than max (4756017 vs. 4194304)
```

This error indicated that document payloads (4.7MB) were exceeding the default gRPC message size limit of 4MB (4194304 bytes), causing failures in the document management system.

## Root Cause

The gRPC server configuration didn't specify custom message size limits, defaulting to the 4MB limit. With multiple documents and images being transmitted, this limit was frequently exceeded.

## Solution Implementation

### 1. **Server Configuration Enhancement**

**File: `init/server/grpc.go`**
- Added configurable message size limits using `grpc.MaxRecvMsgSize()` and `grpc.MaxSendMsgSize()`
- Default size increased to 50MB to handle large document uploads
- Made message size configurable through environment variables

```go
// Configure message size limits for document handling
maxMsgSize := cfg.GrpcServer.MaxMessageSize

grpcServer := grpc.NewServer(
    grpc.MaxRecvMsgSize(maxMsgSize),
    grpc.MaxSendMsgSize(maxMsgSize),
    // ... other options
)
```

### 2. **Client Configuration Enhancement**

**File: `init/server/grpc_gateway.go`**
- Updated gRPC gateway client to use matching message size limits
- Ensures client can handle responses as large as server can send

```go
opts := []grpc.DialOption{
    grpc.WithTransportCredentials(insecure.NewCredentials()),
    grpc.WithDefaultCallOptions(
        grpc.MaxCallRecvMsgSize(maxMsgSize),
        grpc.MaxCallSendMsgSize(maxMsgSize),
    ),
}
```

### 3. **Configuration Structure Enhancement**

**File: `init/config/config.go`**
- Added `MaxMessageSize` field to `grpcServer` configuration
- Default set to 50MB with environment variable override capability
- Environment variable: `GRPC_MAX_MESSAGE_SIZE`

### 4. **Pagination Optimization**

**File: `internal/handler/document/document_handler.go`**
- Reduced default pagination limits for document retrieval
- Maximum documents per request capped at 20 to prevent large payloads
- Default page size reduced from 10 to 5 for better performance

## Performance Considerations

### Message Size Scaling
- **50MB limit**: Handles most document scenarios including multiple large files
- **Memory impact**: Larger messages require more memory allocation
- **Network performance**: Consider compression for very large payloads

### Alternative Approaches for Future Enhancement

1. **Streaming Implementation**
   - For documents > 100MB, implement gRPC streaming
   - Reduces memory footprint and improves responsiveness

2. **Content Separation**
   - Separate metadata endpoints from content endpoints
   - Load document lists without content, fetch content on-demand

3. **Compression**
   - Implement gzip compression for large document transfers
   - Balance between CPU usage and network bandwidth

## Environment Configuration

Add to your `.env` file:
```bash
# gRPC message size limit (50MB default)
GRPC_MAX_MESSAGE_SIZE=52428800
```

## Monitoring and Alerts

Consider implementing monitoring for:
- Message size distribution
- Memory usage during large transfers  
- Network latency for document operations
- gRPC error rates and types

## Testing Validation

The implementation addresses the original error by:
1. Increasing server message limits to 50MB
2. Matching client configuration to server limits
3. Implementing smart pagination to prevent oversized responses
4. Making the configuration environment-driven for flexibility

This solution provides immediate relief while maintaining system performance and scalability for future growth.
