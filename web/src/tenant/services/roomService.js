import api from '../../utils/api';

const roomService = {
  // Get all rooms with filters
  async getRooms(filters = {}) {
    try {
      const response = await api.get('/v1/rooms', { params: filters });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Get room details
  async getRoom(roomId) {
    try {
      const response = await api.get(`/v1/rooms/${roomId}`);
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Check room availability
  async checkAvailability(roomId, startDate, endDate) {
    try {
      const response = await api.get(`/v1/rooms/${roomId}/availability`, {
        params: { 
          start_date: startDate, 
          end_date: endDate 
        }
      });
      return response.data;
    } catch (error) {
      throw error;
    }
  },
};

export default roomService;
