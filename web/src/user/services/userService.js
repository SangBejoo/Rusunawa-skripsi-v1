import api from '../utils/apiClient';

const userService = {
  /**
   * Get user by ID
   * @param {number} userId - The user ID
   * @returns {Promise<Object>} The user data
   */
  getUserById: async (userId) => {
    try {
      const response = await api.get(`/users/${userId}`);
      return response.data;
    } catch (error) {
      console.error('Failed to get user:', error);
      throw new Error(error.message || 'Failed to fetch user details');
    }
  },

  /**
   * Get multiple users by IDs
   * @param {Array<number>} userIds - Array of user IDs
   * @returns {Promise<Object>} Map of user ID to user data
   */
  getUsersByIds: async (userIds) => {
    try {
      // Remove duplicates and invalid IDs
      const uniqueIds = [...new Set(userIds)].filter(id => id && id > 0);
      
      if (uniqueIds.length === 0) {
        return {};
      }

      // Fetch all users in parallel
      const userPromises = uniqueIds.map(id => 
        userService.getUserById(id).catch(error => {
          console.warn(`Failed to fetch user ${id}:`, error);
          return null;
        })
      );

      const userResponses = await Promise.all(userPromises);
      
      // Create a map of userId -> user data
      const userMap = {};
      uniqueIds.forEach((id, index) => {
        const response = userResponses[index];
        if (response && response.user) {
          userMap[id] = response.user;
        }
      });

      return userMap;
    } catch (error) {
      console.error('Failed to get users:', error);
      return {};
    }
  },

  /**
   * Get current user profile
   * @returns {Promise<Object>} The current user data
   */
  getCurrentUser: async () => {
    try {
      const response = await api.get('/users/profile');
      return response.data;
    } catch (error) {
      console.error('Failed to get current user:', error);
      throw new Error(error.message || 'Failed to fetch user profile');
    }
  },

  /**
   * Update user profile
   * @param {Object} userData - User data to update
   * @returns {Promise<Object>} The updated user data
   */
  updateProfile: async (userData) => {
    try {
      const response = await api.put('/users/profile', userData);
      return response.data;
    } catch (error) {
      console.error('Failed to update profile:', error);
      throw new Error(error.message || 'Failed to update profile');
    }
  },

  /**
   * Get all users (admin only)
   * @param {Object} params - Query parameters
   * @returns {Promise<Object>} List of users
   */
  getUsers: async (params = {}) => {
    try {
      const response = await api.get('/users', { params });
      return response.data;
    } catch (error) {
      console.error('Failed to get users:', error);
      throw new Error(error.message || 'Failed to fetch users');
    }
  }
};

export default userService;
