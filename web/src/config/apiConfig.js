// API configuration for the application

// Base API URL from environment variable
export const API_BASE_URL = process.env.REACT_APP_API_BASE_URL || 'http://localhost:8001';

// Complete API URL with version
export const API_URL = `${API_BASE_URL}/v1`;

// API endpoints
export const ENDPOINTS = {
  auth: {
    tenant: `${API_URL}/tenant/auth`,
    admin: `${API_URL}/auth`
  },
  rooms: `${API_URL}/rooms`,
  bookings: `${API_URL}/bookings`,
  tenants: `${API_URL}/tenants`,
  payments: `${API_URL}/payments`,
  invoices: `${API_URL}/invoices`
};

// Timeouts (in milliseconds)
export const DEFAULT_TIMEOUT = 30000; // 30 seconds

// Other API configuration
export const API_CONFIG = {
  headers: {
    'Content-Type': 'application/json',
    'Accept': 'application/json'
  }
};

// Log API configuration on startup (only in development)
if (process.env.NODE_ENV === 'development') {
  console.info('API Configuration:', {
    BASE_URL: API_BASE_URL,
    FULL_URL: API_URL,
  });
}

export default {
  API_BASE_URL,
  API_URL,
  ENDPOINTS,
  DEFAULT_TIMEOUT,
  API_CONFIG
};
