import axios from 'axios';
import { API_URL } from '../../config/apiConfig';

// Use the centralized API_URL from config
const AUTH_URL = `${API_URL}/tenant/auth`;

/**
 * Service for handling tenant authentication operations
 */
const tenantAuthService = {
  /**
   * Login a tenant with email and password
   * @param {Object} credentials - The login credentials
   * @param {string} credentials.email - The tenant's email
   * @param {string} credentials.password - The tenant's password
   * @returns {Promise<Object>} The login response with tenant data and token
   */
  login: async (credentials) => {
    try {
      // Ensure we're sending a properly formatted object
      const loginData = {
        email: credentials.email,
        password: credentials.password
      };
      
      console.log("Sending login request to:", `${AUTH_URL}/login`);
      
      const response = await axios.post(`${AUTH_URL}/login`, loginData, {
        headers: {
          'Content-Type': 'application/json'
        }
      });
      
      // Store token in local storage - using the 'token' key to match the context
      if (response.data?.token) {
        localStorage.setItem('token', response.data.token);
        localStorage.setItem('tenant', JSON.stringify(response.data.tenant));
        // Clear the verification flag when login succeeds
        localStorage.removeItem('email_verified');
      }
      
      return response.data;
    } catch (error) {
      console.error('Login error:', error);
      
      // Handle verification error with more details
      if (error.response?.status === 401 && 
          error.response.data?.message?.includes('not verified')) {
        
        // If recently verified but still getting this error, it might be a sync issue
        const recentlyVerified = localStorage.getItem('email_verified') === 'true';
        if (recentlyVerified) {
          localStorage.removeItem('email_verified'); // Clear the flag
          
          // Try again once with a slight delay for server sync
          try {
            console.log("Recent verification detected - retrying login after delay");
            await new Promise(resolve => setTimeout(resolve, 1500));
            const retryResponse = await axios.post(`${AUTH_URL}/login`, credentials);
            
            if (retryResponse.data?.token) {
              localStorage.setItem('token', retryResponse.data.token);
              localStorage.setItem('tenant', JSON.stringify(retryResponse.data.tenant));
            }
            
            return retryResponse.data;
          } catch (retryError) {
            console.error('Retry login error:', retryError);
            throw retryError.response?.data || { 
              message: 'Email not verified, please check your email for verification link' 
            };
          }
        }
      }
      
      throw error.response?.data || { message: 'Authentication failed' };
    }
  },

  /**
   * Register a new tenant
   * @param {Object} tenantData - The tenant registration data
   * @returns {Promise<Object>} The registration response
   */
  register: async (tenantData) => {
    try {
      // Create a clean copy of the data for submission
      const dataToSubmit = { ...tenantData };
      
      // Ensure location data is properly formatted as numbers
      if (dataToSubmit.homeLatitude !== undefined) {
        dataToSubmit.homeLatitude = dataToSubmit.homeLatitude === null ? 
          null : Number(dataToSubmit.homeLatitude);
      }
      
      if (dataToSubmit.homeLongitude !== undefined) {
        dataToSubmit.homeLongitude = dataToSubmit.homeLongitude === null ? 
          null : Number(dataToSubmit.homeLongitude);
      }
      
      // Log the final data being sent (for debugging)
      console.log("Final registration payload:", dataToSubmit);
      
      const response = await axios.post(`${AUTH_URL}/register`, dataToSubmit);
      return response.data;
    } catch (error) {
      console.error('Registration error:', error);
      throw error.response?.data || { message: 'Registration failed' };
    }
  },

  /**
   * Verify tenant's authentication token
   * @param {Object} data - The verification data
   * @param {string} data.token - The authentication token
   * @returns {Promise<Object>} The verification response
   */
  verifyToken: async (data) => {
    try {
      // Add retry logic for better reliability
      const maxRetries = 2;
      let retries = 0;
      let lastError;
      
      while (retries <= maxRetries) {
        try {
          const response = await axios.post(`${AUTH_URL}/verify-token`, data, {
            timeout: 5000 // 5 second timeout
          });
          return response.data;
        } catch (error) {
          lastError = error;
          retries++;
          if (retries <= maxRetries) {
            // Wait before retrying (exponential backoff)
            await new Promise(r => setTimeout(r, 1000 * retries));
            console.log(`Retrying token verification (attempt ${retries})`);
          }
        }
      }
      
      // If we've exhausted retries, throw the last error
      console.error('Token verification failed after retries:', lastError);
      throw lastError;
    } catch (error) {
      console.error('Token verification error:', error);
      
      // For network errors, return a special response that allows offline functionality
      if (error.code === 'ERR_NETWORK') {
        console.warn('Network error during token verification, allowing offline mode');
        return { 
          valid: true, 
          status: { status: 'warning', message: 'Using cached credentials due to connectivity issues' },
          offline: true
        };
      }
      
      throw error.response?.data || { message: 'Token verification failed' };
    }
  },

  /**
   * Request a password reset
   * @param {Object} data - The password reset request data
   * @param {string} data.email - The email for password reset
   * @returns {Promise<Object>} The password reset response
   */
  forgotPassword: async (data) => {
    try {
      const response = await axios.post(`${AUTH_URL}/forgot-password`, data);
      return response.data;
    } catch (error) {
      console.error('Password reset request error:', error);
      throw error.response?.data || { message: 'Password reset request failed' };
    }
  },

  /**
   * Reset tenant's password with a token
   * @param {Object} data - The password reset data
   * @param {string} data.token - The reset token
   * @param {string} data.newPassword - The new password
   * @returns {Promise<Object>} The password reset response
   */
  resetPassword: async (data) => {
    try {
      const response = await axios.post(`${AUTH_URL}/reset-password`, data);
      return response.data;
    } catch (error) {
      console.error('Password reset error:', error);
      throw error.response?.data || { message: 'Password reset failed' };
    }
  },

  /**
   * Verify tenant email with verification token
   * @param {Object} data - The verification data
   * @param {string} data.token - The verification token
   * @returns {Promise<Object>} The verification response
   */
  verifyEmail: async (data) => {
    try {
      console.log("Attempting to verify email with token:", data.token);
      
      // Log the complete URL for debugging
      const verifyEndpoint = `${AUTH_URL}/verify-email`;
      console.log("Sending verification request to:", verifyEndpoint);
      
      // Make the API call
      const response = await axios.post(verifyEndpoint, data, {
        timeout: 10000
      });
      
      console.log("Verification successful:", response.data);
      return response.data;
    } catch (error) {
      console.error('Email verification error:', error);
      
      // Log detailed connection error information
      if (error.code === 'ERR_NETWORK') {
        console.error(`Network error connecting to ${AUTH_URL}/verify-email`);
        console.error('Please ensure your API server is running at:', API_URL.split('/v1')[0]);
        
        // Development mode fallback
        if (process.env.NODE_ENV === 'development') {
          console.warn('DEVELOPMENT MODE: Returning mock success for email verification due to network error');
          return { 
            success: true, 
            message: 'Email verification successful (MOCK - connection issue)',
            mock: true
          };
        }
      }
      
      throw error.response?.data || { message: 'Email verification failed' };
    }
  },

  /**
   * Resend verification email
   * @param {Object} data - The resend verification data
   * @param {string} data.email - The email to resend verification to
   * @returns {Promise<Object>} The response
   */
  resendVerification: async (data) => {
    try {
      const response = await axios.post(`${AUTH_URL}/resend-verification`, data);
      return response.data;
    } catch (error) {
      console.error('Resend verification error:', error);
      throw error.response?.data || { message: 'Failed to resend verification' };
    }
  },

  /**
   * Logout the current tenant
   */
  logout: () => {
    localStorage.removeItem('token');
    localStorage.removeItem('tenant');
  },

  /**
   * Get the current authenticated tenant
   * @returns {Object|null} The current tenant or null if not authenticated
   */
  getCurrentTenant: () => {
    const tenant = localStorage.getItem('tenant');
    return tenant ? JSON.parse(tenant) : null;
  },

  /**
   * Get the authentication token
   * @returns {string|null} The authentication token or null if not authenticated
   */
  getToken: () => {
    return localStorage.getItem('token');  // Use 'token' instead of 'tenant-token'
  },

  /**
   * Check if a tenant is authenticated
   * @returns {boolean} True if authenticated, false otherwise
   */
  isAuthenticated: () => {
    return !!localStorage.getItem('token');  // Use 'token' instead of 'tenant-token'
  }
};

export default tenantAuthService;
