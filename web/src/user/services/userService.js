import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import authService from './authService';

const API_URL = `${API_BASE_URL}/v1/users`;

/**
 * Service for handling user management operations
 */
const userService = {
  /**
   * Get a list of users with optional filtering
   * @param {Object} params - Query parameters for filtering
   * @returns {Promise<Object>} The users response
   */
  getUsers: async (params = {}) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` }, params };
      
      const response = await axios.get(API_URL, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching users:', error);
      throw error.response?.data || { message: 'Failed to fetch users' };
    }
  },

  /**
   * Get a specific user by ID
   * @param {number} userId - The user ID
   * @returns {Promise<Object>} The user details
   */
  getUser: async (userId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/${userId}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching user ${userId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch user details' };
    }
  },

  /**
   * Create a new user
   * @param {Object} userData - The user data
   * @returns {Promise<Object>} The created user
   */
  createUser: async (userData) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(API_URL, userData, config);
      return response.data;
    } catch (error) {
      console.error('Error creating user:', error);
      throw error.response?.data || { message: 'Failed to create user' };
    }
  },

  /**
   * Update a user
   * @param {number} userId - The user ID
   * @param {Object} userData - The updated user data
   * @returns {Promise<Object>} The updated user
   */
  updateUser: async (userId, userData) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.put(`${API_URL}/${userId}`, userData, config);
      return response.data;
    } catch (error) {
      console.error(`Error updating user ${userId}:`, error);
      throw error.response?.data || { message: 'Failed to update user' };
    }
  },

  /**
   * Delete a user
   * @param {number} userId - The user ID
   * @returns {Promise<Object>} The deletion response
   */
  deleteUser: async (userId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.delete(`${API_URL}/${userId}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error deleting user ${userId}:`, error);
      throw error.response?.data || { message: 'Failed to delete user' };
    }
  }
};

export default userService;
