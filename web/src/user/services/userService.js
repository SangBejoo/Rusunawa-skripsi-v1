import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';

// Create axios instance for user-related API calls
const api = axios.create({
  baseURL: `${API_BASE_URL}/v1/users`,
  headers: {
    'Content-Type': 'application/json'
  }
});

/**
 * Get all users with optional filtering
 * @param {Object} params - Query parameters for filtering
 * @returns {Promise} - List of users
 */
const getUsers = async (params = {}) => {
  try {
    const response = await api.get('/', { params });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get user by ID
 * @param {number} id - User ID
 * @returns {Promise} - User details
 */
const getUserById = async (id) => {
  try {
    const response = await api.get(`/${id}`);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Create new user
 * @param {Object} userData - User data for creation
 * @returns {Promise} - Created user data
 */
const createUser = async (userData) => {
  try {
    const response = await api.post('/', userData);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Update existing user
 * @param {number} id - User ID
 * @param {Object} userData - Updated user data
 * @returns {Promise} - Updated user data
 */
const updateUser = async (id, userData) => {
  try {
    const response = await api.put(`/${id}`, userData);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Delete user
 * @param {number} id - User ID
 * @returns {Promise} - Deletion response
 */
const deleteUser = async (id) => {
  try {
    const response = await api.delete(`/${id}`);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Change user password
 * @param {number} id - User ID
 * @param {Object} passwordData - Old and new passwords
 * @returns {Promise} - Password change response
 */
const changePassword = async (id, passwordData) => {
  try {
    const response = await api.post(`/${id}/change-password`, passwordData);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get user permissions
 * @param {number} userId - User ID
 * @returns {Promise} - User permissions
 */
const getUserPermissions = async (userId) => {
  try {
    const response = await api.get(`/${userId}/permissions`);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Update user role
 * @param {number} userId - User ID
 * @param {number} roleId - Role ID
 * @returns {Promise} - Role update response
 */
const updateUserRole = async (userId, roleId) => {
  try {
    const response = await api.put(`/${userId}/role`, { roleId });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

const userService = {
  getUsers,
  getUserById,
  createUser,
  updateUser,
  deleteUser,
  changePassword,
  getUserPermissions,
  updateUserRole
};

export default userService;
