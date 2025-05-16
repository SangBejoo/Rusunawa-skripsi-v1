import api from './api';

const authService = {
  login: async (email, password) => {
    try {
      const response = await api.post('/v1/auth/login', { email, password });
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  register: async (userData) => {
    try {
      const response = await api.post('/v1/auth/register', userData);
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  forgotPassword: async (email) => {
    try {
      const response = await api.post('/v1/auth/forgot-password', { email });
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  resetPassword: async (token, newPassword) => {
    try {
      const response = await api.post('/v1/auth/reset-password', { 
        token, 
        new_password: newPassword 
      });
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  verifyToken: async (token) => {
    try {
      const response = await api.post('/v1/auth/verify-token', { token });
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },

  healthCheck: async () => {
    try {
      const response = await api.get('/v1/health');
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  }
};

export default authService;
