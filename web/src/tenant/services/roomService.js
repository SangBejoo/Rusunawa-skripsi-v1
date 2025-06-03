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
  
  // Get room availability for a date range
  async getRoomAvailability(roomId, startDate, endDate) {
    try {
      const formattedStartDate = startDate instanceof Date ? startDate.toISOString() : startDate;
      const formattedEndDate = endDate instanceof Date ? endDate.toISOString() : endDate;
      
      const response = await api.get(`/v1/rooms/${roomId}/availability`, {
        params: {
          start_date: formattedStartDate,
          end_date: formattedEndDate
        }
      });
      return response.data;
    } catch (error) {
      console.error(`Error fetching room availability for ${roomId}:`, error);
      throw error;
    }
  },
  
  // Get fixed rate based on classification and rental type
  async getFixedRate(classification, rentalType) {
    // This is a fallback in case the API doesn't have an endpoint for this
    const rateTable = {
      perempuan: { harian: 100000, bulanan: 350000 },
      laki_laki: { harian: 100000, bulanan: 300000 },
      ruang_rapat: { harian: 500000 }
    };
    
    // Return the fixed rate if available
    if (rateTable[classification] && rateTable[classification][rentalType] !== undefined) {
      return rateTable[classification][rentalType];
    }
    
    return 0; // Default if not found
  }
};

export default roomService;
