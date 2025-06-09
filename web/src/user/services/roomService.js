import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';

// Create axios instance for room-related API calls
const api = axios.create({
  baseURL: `${API_BASE_URL}/v1/rooms`,
  headers: {
    'Content-Type': 'application/json'
  }
});

/**
 * Service for room-related operations
 */
const roomService = {
  /**
   * Get all rooms with optional filtering
   * @param {Object} params Query parameters
   * @returns {Promise<Object>} Rooms data
   */
  getRooms: async (params = {}) => {
    try {
      const response = await api.get('/', { params });
      return response.data;
    } catch (error) {
      console.error('Error fetching rooms:', error);
      throw error.response?.data || { message: 'Failed to fetch rooms' };
    }
  },

  /**
   * Get room by ID
   * @param {number} roomId Room ID
   * @returns {Promise<Object>} Room data
   */
  getRoom: async (roomId) => {
    try {
      const response = await api.get(`/${roomId}`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch room details' };
    }
  },

  /**
   * Create a new room (admin only)
   * @param {Object} roomData Room data
   * @returns {Promise<Object>} Created room
   */
  createRoom: async (roomData) => {
    try {
      const response = await api.post('/', roomData);
      return response.data;
    } catch (error) {
      console.error('Error creating room:', error);
      if (error.response?.status === 401) {
        throw { message: "Authentication failed. Please log in again." };
      }
      throw error.response?.data || { message: 'Failed to create room' };
    }
  },

  /**
   * Update a room (admin only)
   * @param {number} roomId Room ID
   * @param {Object} roomData Updated room data
   * @returns {Promise<Object>} Updated room
   */
  updateRoom: async (roomId, roomData) => {
    try {
      const response = await api.put(`/${roomId}`, roomData);
      return response.data;
    } catch (error) {
      console.error(`Error updating room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to update room' };
    }
  },

  /**
   * Delete a room (admin only)
   * @param {number} roomId Room ID
   * @returns {Promise<Object>} Response data
   */
  deleteRoom: async (roomId) => {
    try {
      const response = await api.delete(`/${roomId}`);
      return response.data;
    } catch (error) {
      console.error(`Error deleting room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to delete room' };
    }
  },

  /**
   * Get available rooms for booking
   * @param {Date} checkIn Check-in date
   * @param {Date} checkOut Check-out date
   * @param {number} capacity Required capacity
   * @returns {Promise<Object>} List of available rooms
   */
  getAvailableRooms: async (checkIn, checkOut, capacity) => {
    try {
      const params = {
        check_in: checkIn,
        check_out: checkOut,
        capacity
      };
      const response = await api.get('/available', { params });
      return response.data;
    } catch (error) {
      console.error('Error fetching available rooms:', error);
      throw error.response?.data || { message: 'Failed to fetch available rooms' };
    }
  },

  /**
   * Get room features/amenities
   * @returns {Promise<Object>} List of available room features
   */
  getRoomFeatures: async () => {
    try {
      const response = await api.get('/features');
      return response.data;
    } catch (error) {
      console.error('Error fetching room features:', error);
      throw error.response?.data || { message: 'Failed to fetch room features' };
    }
  },

  /**
   * Get room classifications
   * @returns {Promise<Object>} List of room classifications
   */
  getRoomClassifications: async () => {
    try {
      const response = await api.get('/classifications');
      return response.data;
    } catch (error) {
      console.error('Error fetching room classifications:', error);
      throw error.response?.data || { message: 'Failed to fetch room classifications' };
    }
  },

  /**
   * Get room rental types
   * @returns {Promise<Object>} List of room rental types
   */
  getRoomRentalTypes: async () => {
    try {
      const response = await api.get('/rental-types');
      return response.data;
    } catch (error) {
      console.error('Error fetching room rental types:', error);
      throw error.response?.data || { message: 'Failed to fetch room rental types' };
    }
  },

  /**
   * Upload room image
   * @param {number} roomId Room ID
   * @param {File} imageFile Image file to upload
   * @returns {Promise<Object>} Upload response
   */
  uploadRoomImage: async (roomId, imageFile) => {
    try {
      const formData = new FormData();
      formData.append('image', imageFile);
      
      const response = await api.post(`/${roomId}/images`, formData, {
        headers: {
          'Content-Type': 'multipart/form-data'
        }
      });
      
      return response.data;
    } catch (error) {
      console.error(`Error uploading image for room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to upload room image' };
    }
  }
};

export default roomService;
