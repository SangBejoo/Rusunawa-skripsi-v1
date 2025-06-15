import api from '../utils/apiClient';

const roomService = {
  /**
   * Get all rooms with pagination and filters
   */
  getRooms: async (params = {}) => {
    try {
      const response = await api.get('/rooms', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch rooms');
    }
  },

  /**
   * Get room by ID
   */
  getRoomById: async (roomId) => {
    try {
      const response = await api.get(`/rooms/${roomId}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch room details');
    }
  },

  /**
   * Create new room
   */
  createRoom: async (roomData) => {
    try {
      const response = await api.post('/rooms', roomData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to create room');
    }
  },

  /**
   * Update room
   */
  updateRoom: async (roomId, roomData) => {
    try {
      const response = await api.put(`/rooms/${roomId}`, roomData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update room');
    }
  },

  /**
   * Delete room
   */
  deleteRoom: async (roomId) => {
    try {
      const response = await api.delete(`/rooms/${roomId}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to delete room');
    }
  },

  /**
   * Get rooms by gender
   */
  getRoomsByGender: async (gender, params = {}) => {
    try {
      const response = await api.get(`/rooms/by-gender/${gender}`, { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch rooms by gender');
    }
  },

  /**
   * Get rooms by student type
   */
  getRoomsByStudentType: async (tenantType, params = {}) => {
    try {
      const response = await api.get(`/rooms/by-student-type/${tenantType}`, { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch rooms by student type');
    }
  },

  /**
   * Get room availability
   */
  getRoomAvailability: async (roomId, params = {}) => {
    try {
      const response = await api.get(`/rooms/${roomId}/availability`, { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch room availability');
    }
  },

  /**
   * Update room availability
   */
  updateRoomAvailability: async (roomId, availabilityData) => {
    try {
      const response = await api.put(`/rooms/${roomId}/availability`, availabilityData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update room availability');
    }
  },

  /**
   * Get room amenities
   */
  getRoomAmenities: async (roomId) => {
    try {
      const response = await api.get(`/rooms/${roomId}/amenities`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch room amenities');
    }
  },

  /**
   * Add room amenity
   */
  addRoomAmenity: async (roomId, amenityData) => {
    try {
      const response = await api.post(`/rooms/${roomId}/amenities`, amenityData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to add room amenity');
    }
  },

  /**
   * Update room amenity
   */
  updateRoomAmenity: async (roomId, featureId, amenityData) => {
    try {
      const response = await api.put(`/rooms/${roomId}/amenities/${featureId}`, amenityData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update room amenity');
    }
  },

  /**
   * Remove room amenity
   */
  removeRoomAmenity: async (roomId, featureId) => {
    try {
      const response = await api.delete(`/rooms/${roomId}/amenities/${featureId}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to remove room amenity');
    }
  },

  /**
   * Get room rates
   */
  getRoomRates: async (params = {}) => {
    try {
      const response = await api.get('/room-rates', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch room rates');
    }
  },

  /**
   * Update room rates
   */
  updateRoomRates: async (rateData) => {
    try {
      const response = await api.put('/room-rates', rateData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update room rates');
    }
  },
  /**
   * Get room statistics
   */
  getRoomStats: async () => {
    try {
      const response = await api.get('/rooms/stats');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch room stats');
    }
  },

  /**
   * Upload room image
   * @param {number} roomId - Room ID
   * @param {File} imageFile - Image file
   * @returns {Promise<Object>} Upload response
   */
  uploadRoomImage: async (roomId, imageFile) => {
    try {
      const formData = new FormData();
      formData.append('image', imageFile);
      
      const response = await api.post(`/rooms/${roomId}/images`, formData, {
        headers: {
          'Content-Type': 'multipart/form-data'
        }
      });
      
      return response.data;
    } catch (error) {
      console.error(`Error uploading image for room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to upload room image' };
    }
  },

  /**
   * Get room occupants
   */
  getRoomOccupants: async (roomId) => {
    try {
      const response = await api.get(`/rooms/${roomId}/occupants`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch room occupants');
    }
  },

  /**
   * Get room history
   */
  getRoomHistory: async (roomId) => {
    try {
      const response = await api.get(`/rooms/${roomId}/history`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch room history');
    }
  },

  /**
   * Get room maintenance records
   */
  getRoomMaintenance: async (roomId) => {
    try {
      const response = await api.get(`/rooms/${roomId}/maintenance`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch room maintenance');
    }
  },

  /**
   * Update room status
   */
  updateRoomStatus: async (roomId, status) => {
    try {
      const response = await api.patch(`/rooms/${roomId}/status`, { status });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update room status');
    }
  },

  /**
   * Remove occupant from room
   */
  removeOccupant: async (roomId, tenantId) => {
    try {
      const response = await api.delete(`/rooms/${roomId}/occupants/${tenantId}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to remove occupant');
    }
  }
};

export default roomService;
