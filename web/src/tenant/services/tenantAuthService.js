import api from '../../utils/api';
import { getAuthHeader } from '../../utils/auth';

const tenantAuthService = {
  // Login function with improved error handling
  async login(email, password) {
    try {
      const response = await api.post('/v1/tenant/auth/login', { email, password });
      
      // Set Authorization header for future requests
      if (response.data?.token) {
        api.defaults.headers.common['Authorization'] = `Bearer ${response.data.token}`;
      }
      
      return response.data;
    } catch (error) {
      console.error('Login error:', error.response || error);
      
      // Provide more descriptive error messages based on error status
      if (error.response) {
        switch (error.response.status) {
          case 401:
            throw new Error('Invalid email or password');
          case 404:
            throw new Error('Account not found. Please check your email or register');
          case 403:
            throw new Error('Your account is suspended. Please contact support');
          case 429:
            throw new Error('Too many login attempts. Please try again later');
          default:
            throw error.response.data || error;
        }
      }
      throw error;
    }
  },

  // Registration function with improved error handling
  async register(tenantData) {
    try {
      // Format tenant type according to backend expectations
      const formattedData = {
        ...tenantData,
        tenant_type: tenantData.tenant_type || 'non_mahasiswa'
      };
      
      // Check if we need to handle specifically required fields
      if (formattedData.tenant_type === 'mahasiswa' && !formattedData.nim) {
        throw new Error('Student ID (NIM) is required for student accounts');
      }
      
      const response = await api.post('/v1/tenant/auth/register', formattedData);
      return response.data;
    } catch (error) {
      console.error('Registration error:', error.response || error);
      
      // Handle specific registration errors
      if (error.response) {
        switch (error.response.status) {
          case 400:
            throw new Error(error.response.data?.message || 'Invalid registration data');
          case 409:
            throw new Error('Email already in use. Please use a different email');
          case 422:
            throw new Error('Invalid input. Please check all fields');
          default:
            throw error.response.data || error;
        }
      }
      throw error;
    }
  },

  // Verify token function
  async verifyToken(token) {
    try {
      // Use the token directly in the header for this specific request
      const response = await api.post('/v1/tenant/auth/verify-token', { token }, {
        headers: { Authorization: `Bearer ${token}` }
      });
      return response.data;
    } catch (error) {
      console.error('Token verification error:', error);
      throw error;
    }
  },

  // Forgot password function
  async forgotPassword(email) {
    try {
      const response = await api.post('/v1/tenant/auth/forgot-password', { email });
      return response.data;
    } catch (error) {
      console.error('Forgot password error:', error);
      throw error;
    }
  },

  // Reset password function
  async resetPassword(token, newPassword) {
    try {
      const response = await api.post('/v1/tenant/auth/reset-password', { 
        token, 
        new_password: newPassword 
      });
      return response.data;
    } catch (error) {
      console.error('Reset password error:', error);
      throw error;
    }
  },
  
  // Get tenant profile
  async getProfile() {
    try {
      const response = await api.get('/v1/tenant/profile', {
        headers: getAuthHeader()
      });
      return response.data;
    } catch (error) {
      console.error('Get profile error:', error);
      throw error;
    }
  },
  
  // Update tenant profile
  async updateProfile(profileData) {
    try {
      const response = await api.put('/v1/tenant/profile', profileData, {
        headers: getAuthHeader()
      });
      return response.data;
    } catch (error) {
      console.error('Update profile error:', error);
      throw error;
    }
  }
};

export default tenantAuthService;
