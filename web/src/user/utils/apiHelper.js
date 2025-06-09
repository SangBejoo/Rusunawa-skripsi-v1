import axios from 'axios';
import { API_BASE_URL, DEFAULT_HEADERS, API_TIMEOUT } from '../../config/apiConfig';

/**
 * Create axios instance with default configuration
 * @param {boolean} includeAuth Whether to include auth token in headers
 * @returns {AxiosInstance}
 */
export const createApiClient = (includeAuth = true) => {
  const defaultOptions = {
    baseURL: API_BASE_URL,
    headers: {
      ...DEFAULT_HEADERS
    },
    timeout: API_TIMEOUT
  };

  // Create axios instance
  const client = axios.create(defaultOptions);

  // Add auth token if includeAuth is true
  if (includeAuth) {
    client.interceptors.request.use(
      config => {
        const token = localStorage.getItem('admin-token');
        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }
        return config;
      },
      error => {
        return Promise.reject(error);
      }
    );
  }

  return client;
};

/**
 * Format error message from API response
 * @param {Error} error Error object from axios
 * @returns {string} Formatted error message
 */
export const formatErrorMessage = (error) => {
  if (error.response) {
    // Server responded with an error
    const { data, status } = error.response;
    
    // Check if data has status message
    if (data.status && data.status.message) {
      return data.status.message;
    }
    
    // Check if data has error message
    if (data.message) {
      return data.message;
    }
    
    // Default error based on status code
    if (status === 401) {
      return 'Unauthorized access. Please log in again.';
    } else if (status === 403) {
      return 'You do not have permission to perform this action.';
    } else if (status === 404) {
      return 'The requested resource was not found.';
    } else if (status === 422) {
      // Validation errors
      const validationErrors = data.errors || {};
      const firstError = Object.values(validationErrors)[0];
      return firstError ? firstError[0] : 'Validation error.';
    } else {
      return `Server error: ${status}`;
    }
  } else if (error.request) {
    // Request was made but no response was received
    return 'No response from server. Please check your internet connection.';
  } else {
    // Something happened in setting up the request
    return error.message || 'An unexpected error occurred.';
  }
};

/**
 * Handle API errors consistently
 * @param {Error} error Error object from axios
 * @param {Function} logoutFn Function to call for logout (optional)
 * @returns {Object} Formatted error object
 */
export const handleApiError = (error, logoutFn = null) => {
  const errorMessage = formatErrorMessage(error);
  
  // Handle authentication errors (401)
  if (error.response && error.response.status === 401 && logoutFn) {
    logoutFn();
  }
  
  // Log error for debugging
  console.error('API Error:', error);
  
  return {
    message: errorMessage,
    statusCode: error.response?.status || 0,
    originalError: error
  };
};

/**
 * Helper to create query string from params object
 * @param {Object} params Query parameters
 * @returns {string} Query string
 */
export const createQueryString = (params) => {
  const searchParams = new URLSearchParams();
  
  Object.keys(params).forEach(key => {
    if (params[key] !== undefined && params[key] !== null && params[key] !== '') {
      searchParams.append(key, params[key]);
    }
  });
  
  return searchParams.toString();
};
