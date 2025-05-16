import api from './api';

const userService = {
  getUser: async (userId) => {
    try {
      const response = await api.get(`/v1/users/${userId}`);
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  getUsers: async (page = 1, limit = 10) => {
    try {
      const response = await api.get(`/v1/users?page=${page}&limit=${limit}`);
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  updateUser: async (userId, userData) => {
    try {
      const response = await api.put(`/v1/users/${userId}`, userData);
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  deleteUser: async (userId) => {
    try {
      const response = await api.delete(`/v1/users/${userId}`);
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  }
};

export default userService;
