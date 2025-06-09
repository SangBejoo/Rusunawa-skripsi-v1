import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';

// Configure axios instance for auth requests
const authApi = axios.create({
  baseURL: `${API_BASE_URL}/v1/auth`,
  headers: {
    'Content-Type': 'application/json'
  }
});

/**
 * Set auth token for API requests
 * @param {string} token - JWT token
 */
const setAuthToken = (token) => {
  if (token) {
    authApi.defaults.headers.common['Authorization'] = `Bearer ${token}`;
    axios.defaults.headers.common['Authorization'] = `Bearer ${token}`;
  } else {
    delete authApi.defaults.headers.common['Authorization'];
    delete axios.defaults.headers.common['Authorization'];
  }
};

/**
 * Login user with email and password
 * @param {string} email - User email
 * @param {string} password - User password
 * @returns {Promise} - Login response with token and user data
 */
const login = async (email, password) => {
  try {
    const response = await authApi.post('/login', { email, password });
    
    // Store token and user data
    if (response.data && response.data.token) {
      localStorage.setItem('admin-token', response.data.token);
      localStorage.setItem('admin-user', JSON.stringify(response.data.user));
      setAuthToken(response.data.token);
    }
    
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Register new admin user
 * @param {Object} userData - User registration data
 * @returns {Promise} - Registration response
 */
const register = async (userData) => {
  try {
    const formattedData = {
      name: userData.fullName,
      email: userData.email,
      password: userData.password,
      role: 'admin'
    };
    
    const response = await authApi.post('/register', formattedData);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Logout user by removing stored tokens
 */
const logout = () => {
  localStorage.removeItem('admin-token');
  localStorage.removeItem('admin-user');
  setAuthToken(null);
};

/**
 * Send password reset email
 * @param {string} email - User email
 * @returns {Promise} - Password reset response
 */
const forgotPassword = async (email) => {
  try {
    const response = await authApi.post('/forgot-password', { email });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Reset user password with token
 * @param {string} token - Reset token from email
 * @param {string} newPassword - New password
 * @returns {Promise} - Password reset response
 */
const resetPassword = async (token, newPassword) => {
  try {
    const response = await authApi.post('/reset-password', {
      token,
      newPassword
    });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Verify JWT token validity
 * @returns {Promise} - Token verification response
 */
const verifyToken = async () => {
  try {
    const token = localStorage.getItem('admin-token');
    if (!token) return { valid: false };
    
    const response = await authApi.post('/verify-token', { token });
    return response.data;
  } catch (error) {
    logout(); // Clear invalid tokens
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get current authenticated user
 * @returns {Object|null} - User data or null if not authenticated
 */
const getCurrentUser = () => {
  try {
    const userStr = localStorage.getItem('admin-user');
    return userStr ? JSON.parse(userStr) : null;
  } catch (error) {
    console.error('Error parsing user data:', error);
    return null;
  }
};

/**
 * Check if user has admin role
 * @returns {boolean} - True if user is admin
 */
const isAdmin = () => {
  try {
    const user = getCurrentUser();
    return user?.role?.name === 'admin' || 
           user?.role?.name === 'super_admin' ||
           user?.role?.name === 'wakil_direktorat';
  } catch (e) {
    return false;
  }
};

const authService = {
  login,
  register,
  logout,
  forgotPassword,
  resetPassword,
  verifyToken,
  getCurrentUser,
  isAdmin,
  setAuthToken
};

export default authService;
