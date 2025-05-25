# Rusunawa API Examples

This directory contains JSON examples for testing the Rusunawa API endpoints using tools like Postman, Insomnia, or curl.

## Files and Their Contents

1. `auth_examples.json` - Examples for admin authentication services
2. `tenant_auth_examples.json` - Examples for tenant authentication services
3. `document_examples.json` - Examples for document upload and policy signing
4. `room_examples.json` - Examples for room management
5. `booking_examples.json` - Examples for booking rooms
6. `payment_examples.json` - Examples for payments and invoices
7. `issue_examples.json` - Examples for reporting and managing issues

## How to Use

### With Postman

1. Create a new request in Postman
2. Set the request method (GET, POST, etc.)
3. Enter the base URL + endpoint path
4. For POST/PUT requests, copy the request JSON from the examples
5. For auth-required endpoints, add the Authorization header with a valid token

### With curl

Example for login:

```bash
curl -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@rusunawa.com", "password": "securePassword123"}'
```

## Base URL

The base URL for all examples is assumed to be `http://localhost:8080` but you should replace this with your actual API server URL.

## Authentication

Many endpoints require authentication. After logging in, you'll receive a JWT token. Include this token in subsequent requests as:

```
Authorization: Bearer <your-token-here>
```

## Notes for Binary Data

Some endpoints (like document uploads) require binary data. In the examples, these are indicated with placeholders. When using real requests:

1. Use `multipart/form-data` for file uploads
2. For Postman, use the form-data option and select file type for the binary fields
