import api from '../utils/apiClient';

const authService = {
  /**
   * Login user
   */  login: async (email, password) => {
    try {
      const response = await api.post('/auth/login', {
        email,
        password
      });
      
      // Normalize user data for frontend compatibility
      const user = response.data.user;
      const normalizedUser = {
        ...user,
        name: user.fullName, // Map fullName to name for compatibility
        role: user.role?.name || user.role // Extract role name from role object
      };
      
      return {
        success: true,
        user: normalizedUser,
        token: response.data.token
      };
    } catch (error) {
      throw new Error(error.message || 'Login failed');
    }
  },

  /**
   * Register new user
   */
  register: async (userData) => {
    try {
      const response = await api.post('/auth/register', userData);
      
      return {
        success: true,
        user: response.data.user
      };
    } catch (error) {
      throw new Error(error.message || 'Registration failed');
    }
  },

  /**
   * Verify token
   */  verifyToken: async (token) => {
    try {
      const response = await api.post('/auth/verify-token', {
        token
      });
      
      // Normalize user data for frontend compatibility
      const user = response.data.user;
      const normalizedUser = {
        ...user,
        name: user.fullName, // Map fullName to name for compatibility
        role: user.role?.name || user.role // Extract role name from role object
      };
      
      return normalizedUser;
    } catch (error) {
      throw new Error('Token verification failed');
    }
  },

  /**
   * Forgot password
   */
  forgotPassword: async (email) => {
    try {
      const response = await api.post('/auth/forgot-password', {
        email
      });
      
      return {
        success: true,
        message: response.data.message
      };
    } catch (error) {
      throw new Error(error.message || 'Failed to send reset email');
    }
  },

  /**
   * Reset password
   */
  resetPassword: async (token, newPassword) => {
    try {
      const response = await api.post('/auth/reset-password', {
        token,
        new_password: newPassword
      });
      
      return {
        success: true,
        message: response.data.message
      };
    } catch (error) {
      throw new Error(error.message || 'Failed to reset password');
    }
  }
};

export default authService;
