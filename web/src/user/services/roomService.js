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
  updateRoomAmenity: async (roomId, amenityName, amenityData) => {
    try {
      const response = await api.put(`/rooms/${roomId}/amenities`, {
        room_id: roomId,
        amenity_name: amenityName,
        quantity: amenityData.quantity
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update room amenity');
    }
  },

  /**
   * Remove room amenity
   */
  removeRoomAmenity: async (roomId, amenityName) => {
    try {
      const response = await api.delete(`/rooms/${roomId}/amenities`, {
        data: {
          room_id: roomId,
          amenity_name: amenityName
        }
      });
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
  },

  // ============================================================================
  // ROOM IMAGE METHODS
  // ============================================================================

  /**
   * Get all images for a room
   */
  getRoomImages: async (roomId) => {
    try {
      const response = await api.get(`/rooms/${roomId}/images`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch room images');
    }
  },

  /**
   * Get single room image with binary data
   */
  getRoomImage: async (imageId) => {
    try {
      const response = await api.get(`/room-images/${imageId}`, {
        responseType: 'blob' // For binary image data
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch room image');
    }
  },

  /**
   * Get room image URL for display
   */
  getRoomImageUrl: (imageId) => {
    return `${api.defaults.baseURL}/room-images/${imageId}`;
  },

  /**
   * Add image to room
   */
  addRoomImage: async (roomId, imageData) => {
    try {
      const response = await api.post(`/rooms/${roomId}/images`, {
        image: imageData
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to upload room image');
    }
  },

  /**
   * Delete room image
   */
  deleteRoomImage: async (imageId) => {
    try {
      const response = await api.delete(`/room-images/${imageId}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to delete room image');
    }
  },

  /**
   * Set primary room image
   */
  setPrimaryRoomImage: async (imageId) => {
    try {
      const response = await api.put(`/room-images/${imageId}/set-primary`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to set primary room image');
    }
  },
  // ============================================================================
  // ROOM IMAGE METHODS
  // ============================================================================

  /**
   * Upload room image
   */
  uploadRoomImage: async (roomId, imageFile, description = '', isPrimary = false) => {
    try {
      const formData = new FormData();
      formData.append('image', imageFile);
      formData.append('description', description);
      formData.append('isPrimary', isPrimary.toString());

      const response = await api.post(`/rooms/${roomId}/images`, formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to upload room image');
    }
  },

  /**
   * Get room images
   */
  getRoomImages: async (roomId) => {
    try {
      const response = await api.get(`/rooms/${roomId}/images`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch room images');
    }
  },

  /**
   * Update room image
   */
  updateRoomImage: async (roomId, imageId, updates) => {
    try {
      const response = await api.put(`/rooms/${roomId}/images/${imageId}`, updates);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update room image');
    }
  },

  /**
   * Delete room image
   */
  deleteRoomImage: async (roomId, imageId) => {
    try {
      const response = await api.delete(`/rooms/${roomId}/images/${imageId}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to delete room image');
    }
  },

  /**
   * Get image as base64 data URL
   */
  getImageDataUrl: (imageBytes) => {
    if (!imageBytes) return null;
    // Convert bytes array to base64
    const base64 = btoa(String.fromCharCode.apply(null, new Uint8Array(imageBytes)));
    return `data:image/jpeg;base64,${base64}`;
  },

  // ============================================================================
  // ROOM AMENITY METHODS
  // ============================================================================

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
   * Add amenities to room
   */
  addRoomAmenities: async (roomId, amenities) => {
    try {
      const response = await api.post(`/rooms/${roomId}/amenities`, {
        amenities
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to add room amenities');
    }
  },

  /**
   * Update room amenity
   */
  updateRoomAmenity: async (roomId, featureId, quantity) => {
    try {
      const response = await api.put(`/rooms/${roomId}/amenities/${featureId}`, {
        quantity
      });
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
   * Get available features for amenities
   */
  getAvailableFeatures: async () => {
    try {
      const response = await api.get('/room-features');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch available features');
    }
  }
};

export default roomService;
