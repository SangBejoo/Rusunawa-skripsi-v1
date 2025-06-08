import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import tenantAuthService from './tenantAuthService';

const API_URL = `${API_BASE_URL}/v1/rooms`;

/**
 * Service for handling room-related operations
 */
const roomService = {
  /**
   * Get a list of rooms with optional filtering
   * @param {Object} params - Query parameters for filtering
   * @returns {Promise<Object>} The rooms response
   */
  getRooms: async (params = {}) => {
    try {
      // Use the main rooms endpoint with optional query parameters
      const response = await axios.get(API_URL, { params });
      return response.data;
    } catch (error) {
      console.error('Error fetching rooms:', error);
      throw error.response?.data || { message: 'Failed to fetch rooms' };
    }
  },

  /**
   * Get room details by ID
   * @param {number} roomId - The room ID
   * @returns {Promise<Object>} The room details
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
   * Check if a room is available for a specific date range
   * @param {number} roomId - The room ID
   * @param {string} startDate - Check-in date in ISO format
   * @param {string} endDate - Check-out date in ISO format
   * @returns {Promise<Object>} - Availability status
   */
  checkAvailability: async (roomId, startDate, endDate) => {
    try {
      const params = { startDate, endDate };
      const response = await axios.get(`${API_URL}/${roomId}/availability`, { params });
      
      // Process the availability data to return a simple status
      const availabilityData = response.data.availability || [];
      const unavailableDates = availabilityData.filter(date => !date.isAvailable);
      
      return {
        is_available: unavailableDates.length === 0,
        unavailable_dates: unavailableDates
      };
    } catch (error) {
      console.error(`Error checking availability for room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to check room availability' };
    }
  },

  /**
   * Get room types from the available rooms data
   * @returns {Promise<Object>} Room types data
   */
  getRoomTypes: async () => {
    try {
      // Use the main rooms endpoint and extract unique types
      const response = await axios.get(API_URL);
      const rooms = response.data.rooms || [];
      
      // Extract unique classifications and rental types
      const classifications = [...new Set(rooms
        .map(room => room.classification?.name || '')
        .filter(Boolean)
      )];
      
      const rental_types = [...new Set(rooms
        .map(room => room.rentalType?.name || '')
        .filter(Boolean)
      )];
      
      return { 
        classifications, 
        rental_types 
      };
    } catch (error) {
      console.error('Error fetching room types:', error);
      throw error.response?.data || { message: 'Failed to fetch room types' };
    }
  }
};

export default roomService;
