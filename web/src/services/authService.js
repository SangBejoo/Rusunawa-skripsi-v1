import api, { checkApiConnectivity } from '../utils/api';

const authService = {
  // Login function
  async login(email, password) {
    try {
      // Perform quick connectivity test before attempting login
      const isConnected = await checkApiConnectivity();
      if (!isConnected) {
        throw new Error('Cannot connect to server. Please check your internet connection and try again.');
      }
      
      const response = await api.post('/v1/auth/login', { 
        email: email.trim(),
        password: password
      });
      
      // Validate response structure
      if (!response.data || !response.data.token) {
        console.error('Invalid login response:', response.data);
        throw new Error('Invalid response from authentication server');
      }
      
      return response.data;
    } catch (error) {
      // Special handling for network errors
      if (error.message === 'Network Error' || !error.response) {
        throw new Error('Cannot connect to server. Please check your internet connection and try again.');
      }
      
      // Pass through server validation errors
      if (error.response?.data?.message) {
        throw new Error(error.response.data.message);
      }
      
      throw error;
    }
  },

  // Registration function
  async register(userData) {
    try {
      // Perform quick connectivity test before attempting registration
      const isConnected = await checkApiConnectivity();
      if (!isConnected) {
        throw new Error('Cannot connect to server. Please check your internet connection and try again.');
      }
      
      // Make sure to exactly match the RegisterRequest proto definition
      const registerData = {
        email: userData.email.trim(),
        password: userData.password,
        name: userData.name.trim(),
        role: userData.role || 'admin'
      };
      
      console.log('Attempting registration with:', { 
        email: registerData.email,
        name: registerData.name,
        role: registerData.role
      });
      
      const response = await api.post('/v1/auth/register', {
        email: userData.email.trim(),
        password: userData.password,
        name: userData.name.trim(),
        role: userData.role || 'admin'
      });
      
      return response.data;
    } catch (error) {
      // Special handling for network errors
      if (error.message === 'Network Error' || !error.response) {
        throw new Error('Cannot connect to server. Please check your internet connection and try again.');
      }
      
      // Pass through server validation errors
      if (error.response?.data?.message) {
        throw new Error(error.response.data.message);
      }
      
      throw error;
    }
  },

  // Verify token function
  async verifyToken(token) {
    try {
      if (!token) {
        throw new Error('No token provided');
      }
      
      const response = await api.post('/v1/auth/verify-token', { token });
      return response.data;
    } catch (error) {
      console.error('Token verification error:', error.response?.data || error.message);
      throw error;
    }
  },

  // Forgot password function
  async forgotPassword(email) {
    try {
      const response = await api.post('/v1/auth/forgot-password', { email });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Reset password function
  async resetPassword(token, newPassword) {
    try {
      const response = await api.post('/v1/auth/reset-password', { 
        token, 
        new_password: newPassword 
      });
      return response.data;
    } catch (error) {
      throw error;
    }
  }
};

export default authService;
