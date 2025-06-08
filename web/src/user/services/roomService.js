import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import { getAuthHeader } from '../utils/authHelper';

const API_URL = `${API_BASE_URL}/v1/rooms`;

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
      const response = await axios.get(API_URL, { params });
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
      const response = await axios.get(`${API_URL}/${roomId}`);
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
      // Get authentication token
      const token = localStorage.getItem('admin-token') || localStorage.getItem('token');
      if (!token) {
        throw new Error("Authentication required. Please log in again.");
      }
      
      const headers = {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`
      };
      
      console.log('Creating room with data:', roomData);
      console.log('Using headers:', headers);
      
      const response = await axios.post(API_URL, roomData, { headers });
      
      console.log('Response from create room API:', response.data);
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
      const headers = getAuthHeader();
      const response = await axios.put(`${API_URL}/${roomId}`, roomData, { headers });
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
      const headers = getAuthHeader();
      const response = await axios.delete(`${API_URL}/${roomId}`, { headers });
      return response.data;
    } catch (error) {
      console.error(`Error deleting room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to delete room' };
    }
  },

  /**
   * Get rooms by gender
   * @param {string} gender Gender ('L' or 'P')
   * @param {Object} params Additional parameters
   * @returns {Promise<Object>} Filtered rooms
   */
  getRoomsByGender: async (gender, params = {}) => {
    try {
      const response = await axios.get(`${API_URL}/by-gender/${gender}`, { params });
      return response.data;
    } catch (error) {
      console.error(`Error fetching rooms by gender ${gender}:`, error);
      throw error.response?.data || { message: 'Failed to fetch rooms by gender' };
    }
  },

  /**
   * Get rooms by tenant type
   * @param {string} tenantType Tenant type ('mahasiswa' or 'non_mahasiswa')
   * @param {Object} params Additional parameters
   * @returns {Promise<Object>} Filtered rooms
   */
  getRoomsByTenantType: async (tenantType, params = {}) => {
    try {
      const response = await axios.get(`${API_URL}/by-student-type/${tenantType}`, { params });
      return response.data;
    } catch (error) {
      console.error(`Error fetching rooms by tenant type ${tenantType}:`, error);
      throw error.response?.data || { message: 'Failed to fetch rooms by tenant type' };
    }
  },

  /**
   * Get room rates
   * @returns {Promise<Object>} Room rates
   */
  getRoomRates: async () => {
    try {
      const response = await axios.get(`${API_BASE_URL}/v1/room-rates`);
      return response.data;
    } catch (error) {
      console.error('Error fetching room rates:', error);
      throw error.response?.data || { message: 'Failed to fetch room rates' };
    }
  },

  /**
   * Get room amenities
   * @param {number} roomId Room ID
   * @returns {Promise<Object>} Room amenities
   */
  getRoomAmenities: async (roomId) => {
    try {
      const response = await axios.get(`${API_URL}/${roomId}/amenities`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching amenities for room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch room amenities' };
    }
  },

  /**
   * Add amenities to a room (admin only)
   * @param {number} roomId Room ID
   * @param {Array} amenities Array of amenity objects
   * @returns {Promise<Object>} Response data
   */
  addRoomAmenities: async (roomId, amenities) => {
    try {
      const headers = getAuthHeader();
      const response = await axios.post(
        `${API_URL}/${roomId}/amenities`,
        { amenities },
        { headers }
      );
      return response.data;
    } catch (error) {
      console.error(`Error adding amenities to room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to add room amenities' };
    }
  },

  /**
   * Update a room amenity (admin only)
   * @param {number} roomId Room ID
   * @param {number} featureId Feature ID
   * @param {Object} data Updated amenity data
   * @returns {Promise<Object>} Response data
   */
  updateRoomAmenity: async (roomId, featureId, data) => {
    try {
      const headers = getAuthHeader();
      const response = await axios.put(
        `${API_URL}/${roomId}/amenities/${featureId}`,
        data,
        { headers }
      );
      return response.data;
    } catch (error) {
      console.error(`Error updating amenity ${featureId} for room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to update room amenity' };
    }
  },

  /**
   * Delete a room amenity (admin only)
   * @param {number} roomId Room ID
   * @param {number} featureId Feature ID
   * @returns {Promise<Object>} Response data
   */
  deleteRoomAmenity: async (roomId, featureId) => {
    try {
      const headers = getAuthHeader();
      const response = await axios.delete(
        `${API_URL}/${roomId}/amenities/${featureId}`,
        { headers }
      );
      return response.data;
    } catch (error) {
      console.error(`Error deleting amenity ${featureId} from room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to delete room amenity' };
    }
  },

  /**
   * Get room availability
   * @param {number} roomId Room ID
   * @param {Object} params Query parameters (startDate, endDate)
   * @returns {Promise<Object>} Room availability data
   */
  getRoomAvailability: async (roomId, params = {}) => {
    try {
      const response = await axios.get(`${API_URL}/${roomId}/availability`, { params });
      return response.data;
    } catch (error) {
      console.error(`Error fetching availability for room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch room availability' };
    }
  },

  /**
   * Update room availability (admin only)
   * @param {number} roomId Room ID
   * @param {Object} availabilityData Availability data
   * @returns {Promise<Object>} Response data
   */
  updateRoomAvailability: async (roomId, availabilityData) => {
    try {
      const headers = getAuthHeader();
      const response = await axios.put(
        `${API_URL}/${roomId}/availability`,
        availabilityData,
        { headers }
      );
      return response.data;
    } catch (error) {
      console.error(`Error updating availability for room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to update room availability' };
    }
  }
};

export default roomService;
