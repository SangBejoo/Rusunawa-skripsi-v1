# Rusunawa Tenant API Reference

This document provides a comprehensive reference for all tenant-related operations in the Rusunawa dormitory management system. It covers the complete user journey from registration to various tenant actions.

## Table of Contents

1. [Authentication](#authentication)
   - [Registration](#registration)
   - [Email Verification](#email-verification)
   - [Login](#login)
   - [Token Verification](#token-verification)

2. [Room Management](#room-management)
   - [List Rooms](#list-rooms)
   - [Room Details](#room-details)
   - [Room Availability](#room-availability)

3. [Booking](#booking)
   - [Create Booking](#create-booking)
   - [List Bookings](#list-bookings)
   - [Booking Details](#booking-details)
   - [Cancel Booking](#cancel-booking)

4. [Payment](#payment)
   - [Payment Methods](#payment-methods)
   - [Midtrans Integration](#midtrans-integration)
   - [Manual Payment](#manual-payment)
   - [List Payments](#list-payments)
   - [Payment Details](#payment-details)

5. [Check-in & Check-out](#check-in--check-out)
   - [Check-in Process](#check-in-process)
   - [Check-out Process](#check-out-process)

6. [Document Management](#document-management)
   - [Upload Documents](#upload-documents)
   - [List Documents](#list-documents)

7. [Issue Reporting](#issue-reporting)
   - [Report Issue](#report-issue)
   - [List Issues](#list-issues)
   - [Issue Details](#issue-details)

8. [Tenant Profile](#tenant-profile)
   - [Get Profile](#get-profile)
   - [Update Profile](#update-profile)
   - [Update NIM](#update-nim)

---

## Authentication

### Registration

Register a new tenant account in the system.

**Endpoint:** `POST /api/v1/auth/register`

**Request Body:**
```json
{
  "email": "string",
  "password": "string",
  "name": "string",
  "phone": "string",
  "gender": "string",         // 'L' for male, 'P' for female
  "typeId": "number",         // 1 for students, 2 for non-students
  "nim": "string",            // Required only for students
  "homeLatitude": "number",   // Location data
  "homeLongitude": "number",  // Location data
  "address": "string"         // Optional detailed address
}
```

**Response:**
```json
{
  "success": true,
  "status": {
    "status": "success",
    "message": "Registration successful. Please check your email for verification instructions."
  },
  "tenant": {
    "tenantId": "number",
    "email": "string",
    "name": "string"
  }
}
```

**Notes:**
- The registration process requires comprehensive user information including personal details and location data.
- After successful registration, a verification email is sent to the provided email address.
- Students must provide a valid NIM (Student Identification Number).

### Email Verification

Verify a tenant's email address with the token sent via email.

**Endpoint:** `POST /api/v1/auth/verify-email`

**Request Body:**
```json
{
  "token": "string",
  "email": "string"
}
```

**Response:**
```json
{
  "success": true,
  "status": {
    "status": "success",
    "message": "Email verification successful. You can now log in."
  }
}
```

**Notes:**
- The token is sent to the user's email address after registration.
- Email verification is required before a tenant can log in and use the system.

### Login

Authenticate a tenant and receive a JWT token.

**Endpoint:** `POST /api/v1/auth/login`

**Request Body:**
```json
{
  "email": "string",
  "password": "string"
}
```

**Response:**
```json
{
  "token": "string",
  "tenant": {
    "tenantId": "number",
    "name": "string",
    "email": "string",
    "phone": "string",
    "gender": "string",
    "type": {
      "id": "number",
      "name": "string"
    },
    "verified": true,
    "nim": "string",
    "homeLatitude": "number",
    "homeLongitude": "number",
    "address": "string",
    "profileCompleted": true
  }
}
```

**Error Responses:**
- 401: Authentication failed (wrong credentials)
- 403: Email not verified (response will include a message about verification)

### Token Verification

Verify if a token is valid and not expired.

**Endpoint:** `POST /api/v1/auth/verify-token`

**Request Body:**
```json
{
  "token": "string"
}
```

**Response:**
```json
{
  "valid": true,
  "tenant": {
    "tenantId": "number",
    "name": "string",
    "email": "string"
    // Other tenant properties
  }
}
```

## Room Management

### List Rooms

Get a list of available rooms with optional filtering.

**Endpoint:** `GET /api/v1/rooms`

**Query Parameters:**
- `classification`: Filter by room classification (e.g., "perempuan", "laki_laki", "VIP", "ruang_rapat")
- `rental_type`: Filter by rental type (e.g., "harian", "bulanan")
- `search`: Search term for room name or description
- `page`: Page number for pagination
- `limit`: Number of results per page

**Response:**
```json
{
  "rooms": [
    {
      "roomId": "number",
      "name": "string",
      "classification": {
        "id": "number",
        "name": "string"
      },
      "rentalType": {
        "id": "number",
        "name": "string"
      },
      "rate": "number",
      "capacity": "number",
      "description": "string",
      "amenities": [
        {
          "featureId": "number",
          "feature": {
            "id": "number",
            "name": "string"
          },
          "quantity": "number"
        }
      ],
      "availability": {
        "available": true,
        "occupancyRate": "number"
      }
    }
  ],
  "totalCount": "number",
  "totalPages": "number",
  "currentPage": "number"
}
```

### Room Details

Get detailed information about a specific room.

**Endpoint:** `GET /api/v1/rooms/{roomId}`

**Response:**
```json
{
  "room": {
    "roomId": "number",
    "name": "string",
    "classification": {
      "id": "number",
      "name": "string"
    },
    "rentalType": {
      "id": "number",
      "name": "string"
    },
    "rate": "number",
    "capacity": "number",
    "description": "string",
    "amenities": [
      {
        "featureId": "number",
        "feature": {
          "id": "number",
          "name": "string"
        },
        "quantity": "number"
      }
    ],
    "images": [
      {
        "imageId": "number",
        "url": "string"
      }
    ]
  }
}
```

### Room Availability

Check a room's availability for specific dates.

**Endpoint:** `GET /api/v1/rooms/{roomId}/availability`

**Query Parameters:**
- `startDate`: Start date (ISO format)
- `endDate`: End date (ISO format)

**Response:**
```json
{
  "availability": [
    {
      "date": "string",
      "available": true,
      "remainingCapacity": "number"
    }
  ],
  "isAvailable": true
}
```

## Booking

### Create Booking

Create a new room booking.

**Endpoint:** `POST /api/v1/bookings`

**Request Headers:**
- `Authorization`: Bearer {token}

**Request Body:**
```json
{
  "tenantId": "number",
  "roomId": "number",
  "checkInDate": "string",  // ISO format date
  "checkOutDate": "string", // ISO format date
  "totalAmount": "number"   // Optional, system can calculate based on dates and room rate
}
```

**Response:**
```json
{
  "booking": {
    "bookingId": "number",
    "tenant": {
      "tenantId": "number",
      "name": "string"
    },
    "room": {
      "roomId": "number",
      "name": "string"
    },
    "checkIn": "string",
    "checkOut": "string",
    "totalAmount": "number",
    "status": "string",
    "createdAt": "string"
  },
  "invoice": {
    "invoiceId": "number",
    "amount": "number",
    "dueDate": "string",
    "status": "string"
  },
  "status": {
    "status": "success",
    "message": "Booking created successfully"
  }
}
```

**Notes:**
- After booking is created, an invoice is automatically generated.
- The booking status will be set to "pending" initially.
- Authentication is required to create a booking.

### List Bookings

Get a list of bookings for the authenticated tenant.

**Endpoint:** `GET /api/v1/bookings`

**Request Headers:**
- `Authorization`: Bearer {token}

**Query Parameters:**
- `status`: Filter by booking status (e.g., "pending", "approved", "cancelled", "checked_in", "checked_out")
- `start_date`: Filter by check-in date (start range)
- `end_date`: Filter by check-in date (end range)
- `search`: Search query
- `page`: Page number for pagination
- `limit`: Number of results per page

**Response:**
```json
{
  "bookings": [
    {
      "bookingId": "number",
      "room": {
        "roomId": "number",
        "name": "string",
        "classification": {
          "id": "number",
          "name": "string"
        }
      },
      "checkIn": "string",
      "checkOut": "string",
      "totalAmount": "number",
      "status": "string",
      "createdAt": "string",
      "invoice": {
        "invoiceId": "number",
        "status": "string"
      }
    }
  ],
  "totalCount": "number",
  "totalPages": "number",
  "currentPage": "number"
}
```

### Booking Details

Get detailed information about a specific booking.

**Endpoint:** `GET /api/v1/bookings/{bookingId}`

**Request Headers:**
- `Authorization`: Bearer {token}

**Response:**
```json
{
  "booking": {
    "bookingId": "number",
    "tenant": {
      "tenantId": "number",
      "name": "string",
      "email": "string",
      "phone": "string"
    },
    "room": {
      "roomId": "number",
      "name": "string",
      "classification": {
        "id": "number",
        "name": "string"
      },
      "rentalType": {
        "id": "number",
        "name": "string"
      },
      "rate": "number"
    },
    "checkIn": "string",
    "checkOut": "string",
    "totalAmount": "number",
    "status": "string",
    "createdAt": "string",
    "updatedAt": "string",
    "invoice": {
      "invoiceId": "number",
      "amount": "number",
      "dueDate": "string",
      "status": "string"
    },
    "approvals": [
      {
        "approvalId": "number",
        "status": "string",
        "approvedBy": "string",
        "approvedAt": "string",
        "notes": "string"
      }
    ],
    "checkInDetails": {
      "checkInTime": "string",
      "roomImage": "string",
      "notes": "string"
    },
    "checkOutDetails": {
      "checkOutTime": "string",
      "roomImage": "string",
      "notes": "string",
      "rating": "number"
    }
  }
}
```

### Cancel Booking

Cancel a booking.

**Endpoint:** `PUT /api/v1/bookings/{bookingId}/status`

**Request Headers:**
- `Authorization`: Bearer {token}

**Request Body:**
```json
{
  "status": "cancelled"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Booking cancelled successfully",
  "booking": {
    "bookingId": "number",
    "status": "cancelled",
    "updatedAt": "string"
  }
}
```

**Notes:**
- Only bookings in "pending" or "approved" status can be cancelled.
- If payment has been made, a refund process may be initiated based on the cancellation policy.

## Payment

### Payment Methods

Get available payment methods.

**Endpoint:** `GET /api/v1/payments/methods`

**Response:**
```json
{
  "methods": [
    {
      "id": "string",
      "name": "string",
      "description": "string",
      "type": "string"  // "manual" or "midtrans"
    }
  ]
}
```

### Midtrans Integration

Initiate a payment using Midtrans.

**Endpoint:** `POST /api/v1/payments/midtrans`

**Request Headers:**
- `Authorization`: Bearer {token}

**Request Body:**
```json
{
  "invoiceId": "number",
  "paymentMethod": "string"  // Optional, specific payment method code
}
```

**Response:**
```json
{
  "redirectUrl": "string",  // Midtrans payment page URL
  "token": "string",        // Midtrans transaction token
  "payment": {
    "paymentId": "number",
    "amount": "number",
    "status": "string",
    "createdAt": "string"
  }
}
```

**Notes:**
- The system integrates with Midtrans payment gateway.
- Different payment links are configured based on tenant type and rental type.
- The webhook URL for Midtrans notifications is: `/api/payments/webhook/midtrans`

### Manual Payment

Upload a receipt for manual payment.

**Endpoint:** `POST /api/v1/payments/{invoiceId}/receipt`

**Request Headers:**
- `Authorization`: Bearer {token}
- `Content-Type`: multipart/form-data

**Request Body:**
```
file_name: string
file_type: string
content: string (base64 encoded file)
notes: string
```

**Response:**
```json
{
  "success": true,
  "message": "Payment receipt uploaded successfully",
  "receipt": {
    "receiptId": "number",
    "status": "pending_verification",
    "uploadedAt": "string"
  }
}
```

**Notes:**
- Manual payments require admin verification.
- Receipt image should be uploaded as a base64 encoded string.
- The payment status will be "pending_verification" until approved by an admin.

### List Payments

Get a list of payments for the authenticated tenant.

**Endpoint:** `GET /api/v1/payments/tenant/{tenantId}`

**Request Headers:**
- `Authorization`: Bearer {token}

**Response:**
```json
{
  "payments": [
    {
      "paymentId": "number",
      "invoiceId": "number",
      "bookingId": "number",
      "amount": "number",
      "method": "string",
      "status": "string",
      "transactionTime": "string",
      "receipt": {
        "receiptId": "number",
        "url": "string",
        "status": "string"
      }
    }
  ]
}
```

### Payment Details

Get detailed information about a specific payment.

**Endpoint:** `GET /api/v1/payments/{paymentId}`

**Request Headers:**
- `Authorization`: Bearer {token}

**Response:**
```json
{
  "payment": {
    "paymentId": "number",
    "invoice": {
      "invoiceId": "number",
      "bookingId": "number",
      "amount": "number",
      "dueDate": "string",
      "status": "string"
    },
    "amount": "number",
    "method": "string",
    "status": "string",
    "transactionId": "string",
    "transactionTime": "string",
    "receipt": {
      "receiptId": "number",
      "url": "string",
      "notes": "string",
      "status": "string",
      "uploadedAt": "string",
      "verifiedAt": "string",
      "verifiedBy": "string"
    }
  }
}
```

## Check-in & Check-out

### Check-in Process

Complete the check-in process for a booking.

**Endpoint:** `POST /api/v1/bookings/{bookingId}/check-in`

**Request Headers:**
- `Authorization`: Bearer {token}
- `Content-Type`: multipart/form-data

**Request Body:**
```
room_image: file  // Image of room condition at check-in
notes: string     // Optional notes about room condition
```

**Response:**
```json
{
  "success": true,
  "message": "Check-in completed successfully",
  "checkIn": {
    "checkInId": "number",
    "bookingId": "number",
    "checkInTime": "string",
    "roomImageUrl": "string",
    "notes": "string"
  }
}
```

**Notes:**
- Check-in can only be performed if the booking status is "approved" or "ready_for_checkin".
- The tenant must accept the terms and policies during check-in.
- Room condition images are required to document the state of the room at check-in.

### Check-out Process

Complete the check-out process for a booking.

**Endpoint:** `POST /api/v1/bookings/{bookingId}/check-out`

**Request Headers:**
- `Authorization`: Bearer {token}
- `Content-Type`: multipart/form-data

**Request Body:**
```
room_image: file  // Image of room condition at check-out
notes: string     // Optional notes about room condition
rating: number    // Rating for the stay experience (1-5)
```

**Response:**
```json
{
  "success": true,
  "message": "Check-out completed successfully",
  "checkOut": {
    "checkOutId": "number",
    "bookingId": "number",
    "checkOutTime": "string",
    "roomImageUrl": "string",
    "notes": "string",
    "rating": "number"
  }
}
```

**Notes:**
- Check-out can only be performed if the booking status is "checked_in".
- Room condition images are required to document the state of the room at check-out.
- Feedback and rating are collected during the check-out process.

## Document Management

### Upload Documents

Upload required documents for tenant verification.

**Endpoint:** `POST /api/v1/tenants/{tenantId}/documents`

**Request Headers:**
- `Authorization`: Bearer {token}
- `Content-Type`: multipart/form-data

**Request Body:**
```
document_type: string  // Type of document (e.g., "id_card", "student_card")
file: file             // Document file
```

**Response:**
```json
{
  "success": true,
  "message": "Document uploaded successfully",
  "document": {
    "documentId": "number",
    "type": "string",
    "url": "string",
    "status": "string",
    "uploadedAt": "string"
  }
}
```

**Notes:**
- Required documents depend on the tenant type (student vs. non-student).
- Documents need to be verified by admins before certain actions can be taken.

### List Documents

Get a list of documents uploaded by the tenant.

**Endpoint:** `GET /api/v1/tenants/{tenantId}/documents`

**Request Headers:**
- `Authorization`: Bearer {token}

**Response:**
```json
{
  "documents": [
    {
      "documentId": "number",
      "type": "string",
      "url": "string",
      "status": "string",
      "uploadedAt": "string",
      "verifiedAt": "string"
    }
  ]
}
```

## Issue Reporting

### Report Issue

Submit a new issue report.

**Endpoint:** `POST /api/v1/issues`

**Request Headers:**
- `Authorization`: Bearer {token}
- `Content-Type`: multipart/form-data

**Request Body:**
```
title: string
description: string
category: string
bookingId: number  // Optional, if the issue is related to a specific booking
roomId: number     // Optional, if the issue is related to a specific room
images: file[]     // Optional images of the issue
```

**Response:**
```json
{
  "success": true,
  "message": "Issue reported successfully",
  "issue": {
    "issueId": "number",
    "title": "string",
    "status": "open",
    "createdAt": "string"
  }
}
```

### List Issues

Get a list of issues reported by the tenant.

**Endpoint:** `GET /api/v1/issues`

**Request Headers:**
- `Authorization`: Bearer {token}

**Query Parameters:**
- `status`: Filter by issue status (e.g., "open", "in_progress", "resolved", "closed")
- `page`: Page number for pagination
- `limit`: Number of results per page

**Response:**
```json
{
  "issues": [
    {
      "issueId": "number",
      "title": "string",
      "category": "string",
      "status": "string",
      "createdAt": "string",
      "updatedAt": "string"
    }
  ],
  "totalCount": "number",
  "totalPages": "number",
  "currentPage": "number"
}
```

### Issue Details

Get detailed information about a specific issue.

**Endpoint:** `GET /api/v1/issues/{issueId}`

**Request Headers:**
- `Authorization`: Bearer {token}

**Response:**
```json
{
  "issue": {
    "issueId": "number",
    "tenant": {
      "tenantId": "number",
      "name": "string"
    },
    "title": "string",
    "description": "string",
    "category": "string",
    "status": "string",
    "booking": {
      "bookingId": "number",
      "room": {
        "roomId": "number",
        "name": "string"
      }
    },
    "room": {
      "roomId": "number",
      "name": "string"
    },
    "images": [
      {
        "imageId": "number",
        "url": "string"
      }
    ],
    "responses": [
      {
        "responseId": "number",
        "responder": {
          "id": "number",
          "name": "string",
          "role": "string"
        },
        "message": "string",
        "createdAt": "string"
      }
    ],
    "createdAt": "string",
    "updatedAt": "string",
    "resolvedAt": "string"
  }
}
```

## Tenant Profile

### Get Profile

Get the tenant's profile information.

**Endpoint:** `GET /api/v1/tenants/{tenantId}`

**Request Headers:**
- `Authorization`: Bearer {token}

**Response:**
```json
{
  "tenant": {
    "tenantId": "number",
    "name": "string",
    "email": "string",
    "phone": "string",
    "gender": "string",
    "type": {
      "id": "number",
      "name": "string"
    },
    "nim": "string",
    "verified": true,
    "homeLatitude": "number",
    "homeLongitude": "number",
    "address": "string",
    "profileCompleted": true,
    "distanceToCampus": "number",
    "createdAt": "string",
    "documents": [
      {
        "documentId": "number",
        "type": "string",
        "status": "string"
      }
    ]
  }
}
```

### Update Profile

Update the tenant's profile information.

**Endpoint:** `PUT /api/v1/tenants/{tenantId}`

**Request Headers:**
- `Authorization`: Bearer {token}

**Request Body:**
```json
{
  "name": "string",
  "phone": "string",
  "address": "string",
  "homeLatitude": "number",
  "homeLongitude": "number"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Profile updated successfully",
  "tenant": {
    "tenantId": "number",
    "name": "string",
    "phone": "string",
    "address": "string",
    "homeLatitude": "number",
    "homeLongitude": "number",
    "updatedAt": "string"
  }
}
```

### Update NIM

Update a student tenant's NIM (Student ID Number).

**Endpoint:** `PUT /api/v1/tenants/{tenantId}/nim`

**Request Headers:**
- `Authorization`: Bearer {token}

**Request Body:**
```json
{
  "nim": "string"
}
```

**Response:**
```json
{
  "success": true,
  "message": "NIM updated successfully",
  "tenant": {
    "tenantId": "number",
    "nim": "string",
    "updatedAt": "string"
  }
}
```

**Notes:**
- This endpoint is only available for tenants with student type.
- NIM validation may be performed to ensure it's a valid student ID number.
