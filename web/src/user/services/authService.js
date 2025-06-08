import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';

const API_URL = `${API_BASE_URL}/v1/auth`;

/**
 * Service for handling admin authentication operations
 */
const authService = {
  /**
   * Login an admin with email and password
   * @param {string} email - Admin email
   * @param {string} password - Admin password
   * @returns {Promise<Object>} The login response with admin data and token
   */
  login: async (email, password) => {
    try {
      const response = await axios.post(`${API_URL}/login`, { email, password });
      
      // Store token in local storage
      if (response.data?.token) {
        localStorage.setItem('admin-token', response.data.token);
        localStorage.setItem('admin-user', JSON.stringify(response.data.user));
      }
      
      return response.data;
    } catch (error) {
      console.error('Login error:', error);
      throw error.response?.data || { message: 'Authentication failed' };
    }
  },

  /**
   * Register a new admin user (only available to super admins)
   * @param {Object} userData - The user registration data
   * @returns {Promise<Object>} The registration response
   */
  register: async (userData) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(`${API_URL}/register`, userData, config);
      return response.data;
    } catch (error) {
      console.error('Registration error:', error);
      throw error.response?.data || { message: 'Registration failed' };
    }
  },

  /**
   * Verify an authentication token
   * @param {string} token - The authentication token
   * @returns {Promise<Object>} The verification response
   */
  verifyToken: async (token) => {
    try {
      const response = await axios.post(`${API_URL}/verify-token`, { token });
      return response.data;
    } catch (error) {
      console.error('Token verification error:', error);
      throw error.response?.data || { message: 'Token verification failed' };
    }
  },

  /**
   * Request a password reset
   * @param {string} email - The email for password reset
   * @returns {Promise<Object>} The password reset response
   */
  forgotPassword: async (email) => {
    try {
      const response = await axios.post(`${API_URL}/forgot-password`, { email });
      return response.data;
    } catch (error) {
      console.error('Password reset request error:', error);
      throw error.response?.data || { message: 'Password reset request failed' };
    }
  },

  /**
   * Reset password with a token
   * @param {string} token - The reset token
   * @param {string} newPassword - The new password
   * @returns {Promise<Object>} The password reset response
   */
  resetPassword: async (token, newPassword) => {
    try {
      const response = await axios.post(`${API_URL}/reset-password`, {
        token,
        newPassword
      });
      return response.data;
    } catch (error) {
      console.error('Password reset error:', error);
      throw error.response?.data || { message: 'Password reset failed' };
    }
  },

  /**
   * Logout the current admin
   */
  logout: () => {
    localStorage.removeItem('admin-token');
    localStorage.removeItem('admin-user');
  },

  /**
   * Get the current authenticated admin
   * @returns {Object|null} The current admin or null if not authenticated
   */
  getCurrentUser: () => {
    const user = localStorage.getItem('admin-user');
    return user ? JSON.parse(user) : null;
  },

  /**
   * Get the authentication token
   * @returns {string|null} The authentication token or null if not authenticated
   */
  getToken: () => {
    return localStorage.getItem('admin-token');
  },

  /**
   * Check if an admin is authenticated
   * @returns {boolean} True if authenticated, false otherwise
   */
  isAuthenticated: () => {
    return !!localStorage.getItem('admin-token');
  }
};

export default authService;
