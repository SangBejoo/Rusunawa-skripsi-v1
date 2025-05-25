import api from '../utils/api';

const adminService = {
  // Get all users (paginated)
  async getUsers(page = 1, limit = 10) {
    try {
      const response = await api.get('/v1/users', {
        params: { page, limit }
      });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Get a specific user
  async getUser(userId) {
    try {
      const response = await api.get(`/v1/users/${userId}`);
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Create a new admin user
  async createUser(userData) {
    try {
      // Create using the UserService endpoint
      const response = await api.post('/v1/users', {
        ...userData,
        role: userData.role || 'admin'
      });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Update a user
  async updateUser(userId, userData) {
    try {
      const response = await api.put(`/v1/users/${userId}`, userData);
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Delete a user
  async deleteUser(userId) {
    try {
      const response = await api.delete(`/v1/users/${userId}`);
      return response.data;
    } catch (error) {
      throw error;
    }
  }
};

export default adminService;
