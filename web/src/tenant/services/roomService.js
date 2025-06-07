import api from '../../utils/api';

const roomService = {
  // Get all rooms with optional filters
  async getRooms(params = {}) {
    try {
      // Format query parameters to match backend expectations
      const queryParams = {
        page: params.page || 1,
        limit: params.limit || 10
      };
      
      // Add optional filters
      if (params.classification) queryParams.classification = params.classification;
      if (params.rental_type) queryParams.rental_type = params.rental_type;
      
      const response = await api.get('/v1/rooms', { params: queryParams });
      return response.data;
    } catch (error) {
      console.error('Error fetching rooms:', error);
      throw error;
    }
  },

  // Get room by ID
  async getRoom(roomId) {
    try {
      // Convert ID to number to match proto expectations
      const numericRoomId = typeof roomId === 'string' ? parseInt(roomId) : roomId;
      
      const response = await api.get(`/v1/rooms/${numericRoomId}`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching room ${roomId}:`, error);
      throw error;
    }
  },

  // Get room availability
  async getRoomAvailability(roomId, startDate, endDate) {
    try {
      // Convert ID to number to match proto expectations
      const numericRoomId = typeof roomId === 'string' ? parseInt(roomId) : roomId;
      
      // Format dates to ISO string format
      const start = startDate instanceof Date ? startDate.toISOString() : startDate;
      const end = endDate instanceof Date ? endDate.toISOString() : endDate;
      
      const response = await api.get(`/v1/rooms/${numericRoomId}/availability`, {
        params: {
          start_date: start,
          end_date: end
        }
      });
      return response.data;
    } catch (error) {
      console.error(`Error fetching room availability for ${roomId}:`, error);
      throw error;
    }
  },

  // Get rooms by gender
  async getRoomsByGender(gender, params = {}) {
    try {
      // Format query parameters to match backend expectations
      const queryParams = {
        page: params.page || 1,
        limit: params.limit || 10
      };
      
      // Add optional filters
      if (params.classification) queryParams.classification = params.classification;
      if (params.rental_type) queryParams.rental_type = params.rental_type;
      
      const response = await api.get(`/v1/rooms/by-gender/${gender}`, { params: queryParams });
      return response.data;
    } catch (error) {
      console.error(`Error fetching rooms for gender ${gender}:`, error);
      throw error;
    }
  },

  // Get rooms by student type
  async getRoomsByStudentType(tenantType, params = {}) {
    try {
      // Format query parameters to match backend expectations
      const queryParams = {
        page: params.page || 1,
        limit: params.limit || 10
      };
      
      // Add optional filters
      if (params.rental_type) queryParams.rental_type = params.rental_type;
      
      const response = await api.get(`/v1/rooms/by-student-type/${tenantType}`, { params: queryParams });
      return response.data;
    } catch (error) {
      console.error(`Error fetching rooms for tenant type ${tenantType}:`, error);
      throw error;
    }
  },

  // Get popular rooms for homepage
  async getPopularRooms(limit = 6) {
    try {
      // For simplicity, we'll just get the first few rooms
      // In a real app, you might have a dedicated endpoint for popular rooms
      const response = await api.get('/v1/rooms', { 
        params: { 
          page: 1, 
          limit: limit 
        } 
      });
      
      return response.data;
    } catch (error) {
      console.error('Error fetching popular rooms:', error);
      throw error;
    }
  },

  // Get payment link for a room
  async getPaymentLinkByRoom(roomId) {
    try {
      // Convert ID to number to match proto expectations
      const numericRoomId = typeof roomId === 'string' ? parseInt(roomId) : roomId;
      
      const response = await api.get(`/v1/rooms/${numericRoomId}/payment-link`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching payment link for room ${roomId}:`, error);
      throw error;
    }
  }
};

export default roomService;
