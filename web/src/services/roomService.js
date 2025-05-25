import api from '../utils/api';

const roomService = {
  // Get all rooms (paginated)
  async getRooms(page = 1, limit = 10, classification = '', rentalType = '') {
    try {
      console.log('Fetching rooms with params:', { page, limit, classification, rental_type: rentalType });
      
      const response = await api.get('/v1/rooms', {
        params: { 
          page, 
          limit, 
          classification, 
          rental_type: rentalType 
        }
      });
      
      // Log the response for debugging
      console.log('Room API response:', response.data);
      
      // Normalize room data to handle snake_case vs camelCase inconsistencies
      if (response.data && response.data.rooms && Array.isArray(response.data.rooms)) {
        response.data.rooms = response.data.rooms.map(room => {
          // Create a normalized room object with both naming conventions
          if (room) {
            return {
              ...room,
              // Ensure both field naming styles are available
              room_id: room.room_id || room.roomId,
              roomId: room.roomId || room.room_id,
              rental_type: room.rental_type || room.rentalType,
              rentalType: room.rentalType || room.rental_type
            };
          }
          return room;
        });
      }
      
      return response.data;
    } catch (error) {
      console.error('Error fetching rooms:', error);
      throw error;
    }
  },

  // Get a specific room
  async getRoom(roomId) {
    try {
      const response = await api.get(`/v1/rooms/${roomId}`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching room ${roomId}:`, error);
      throw error;
    }
  },

  // Create a new room
  async createRoom(roomData) {
    try {
      const response = await api.post('/v1/rooms', roomData);
      return response.data;
    } catch (error) {
      console.error('Error creating room:', error);
      throw error;
    }
  },

  // Update a room
  async updateRoom(roomId, roomData) {
    try {
      const response = await api.put(`/v1/rooms/${roomId}`, roomData);
      return response.data;
    } catch (error) {
      console.error(`Error updating room ${roomId}:`, error);
      throw error;
    }
  },

  // Delete a room
  async deleteRoom(roomId) {
    try {
      // Validate roomId is a valid number
      if (roomId === undefined || roomId === null || isNaN(Number(roomId))) {
        console.error(`Invalid room ID: ${roomId}, type: ${typeof roomId}`);
        throw new Error(`Invalid room ID: ${roomId}`);
      }
      
      // Convert to number if it's a string
      const numericRoomId = Number(roomId);
      
      console.log(`Attempting to delete room with ID: ${numericRoomId}`);
      const response = await api.delete(`/v1/rooms/${numericRoomId}`);
      console.log('Delete room response:', response.data);
      return response.data;
    } catch (error) {
      // If this is our validation error, throw it directly
      if (error.message && error.message.includes('Invalid room ID')) {
        throw error;
      }
      
      console.error(`Error deleting room ${roomId}:`, error);
      // Improved error message with details
      const errorMsg = error.response?.data?.message || error.message || 'Unknown error occurred';
      throw new Error(`Failed to delete room: ${errorMsg}`);
    }
  },
  
  // Get room availability
  async getRoomAvailability(roomId, startDate, endDate) {
    try {
      const params = {};
      if (startDate) params.start_date = startDate.toISOString();
      if (endDate) params.end_date = endDate.toISOString();
      
      const response = await api.get(`/v1/rooms/${roomId}/availability`, { params });
      return response.data;
    } catch (error) {
      console.error(`Error fetching room availability for room ${roomId}:`, error);
      throw error;
    }
  },
  
  // Update room availability
  async updateRoomAvailability(roomId, date, isAvailable) {
    try {
      const response = await api.put(`/v1/rooms/${roomId}/availability`, {
        date: date.toISOString(),
        is_available: isAvailable
      });
      return response.data;
    } catch (error) {
      console.error(`Error updating room availability for room ${roomId}:`, error);
      throw error;
    }
  },

  // Get room availability statistics (if backend supports this)
  async getRoomsAvailabilityStats() {
    try {
      const response = await api.get('/v1/rooms/stats');
      return response.data;
    } catch (error) {
      // For development mode, return mock data when API doesn't exist
      if (process.env.NODE_ENV === 'development') {
        console.warn('Room stats endpoint not available, using mock data');
        return {
          available: 5,
          occupied: 8,
          maintenance: 2,
          total: 15
        };
      }
      console.error('Error fetching room stats:', error);
      throw error;
    }
  }
};

export default roomService;
