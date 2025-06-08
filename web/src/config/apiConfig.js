// API configuration for the application

// Base API URL - change this based on environment
export const API_BASE_URL = process.env.REACT_APP_API_BASE_URL || 'http://localhost:8001';

// API versions
export const API_VERSION = 'v1';

// API path prefix - adjust based on your backend configuration
// Remove "/api" since your backend doesn't expect it
export const API_PATH_PREFIX = '';

// Full API URL with version
export const API_URL = `${API_BASE_URL}${API_PATH_PREFIX}/${API_VERSION}`;

// Timeouts (in milliseconds)
export const DEFAULT_TIMEOUT = 30000; // 30 seconds

// Other API configuration
export const API_CONFIG = {
  headers: {
    'Content-Type': 'application/json',
    'Accept': 'application/json'
  }
};

// Add console logs to help debug API configuration on startup
console.info('API Configuration:', {
  BASE_URL: API_BASE_URL,
  FULL_URL: API_URL,
  VERSION: API_VERSION
});

export default {
  API_BASE_URL,
  API_URL,
  API_VERSION,
  DEFAULT_TIMEOUT,
  API_CONFIG
};
