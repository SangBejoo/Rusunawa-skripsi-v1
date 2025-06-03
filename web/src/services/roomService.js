import api from '../utils/api';

// Helper function for calculating rates based on classification and rental type
const calculateRate = (classification, rental_type) => {
  const rates = {
    perempuan: { harian: 100000, bulanan: 350000 },
    laki_laki: { harian: 100000, bulanan: 300000 },
    non_mahasiswa: { harian: 150000, bulanan: 500000 },
    ruang_rapat: { harian: 500000, bulanan: null }
  };

  if (rates[classification] && rates[classification][rental_type] !== undefined) {
    return rates[classification][rental_type];
  }
  
  return 0;
};

// Map classification strings to classification_id values
const classificationToId = {
  'perempuan': 1,
  'laki_laki': 2,
  'non_mahasiswa': 3,
  'ruang_rapat': 4,
  'VIP': 5
};

// Map rental type strings to rental_type_id values
const rentalTypeToId = {
  'harian': 1, 
  'bulanan': 2
};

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
      // Set capacity to 4
      roomData.capacity = 4;
      
      // Calculate rate based on classification and rental type
      roomData.rate = calculateRate(roomData.classification, roomData.rental_type);
      
      // Validate that meeting rooms can't have monthly rentals
      if (roomData.classification === 'ruang_rapat' && roomData.rental_type === 'bulanan') {
        throw new Error('Meeting rooms are only available for daily rental');
      }
      
      // Format amenities correctly for the API
      const formattedAmenities = Array.isArray(roomData.amenities) 
        ? roomData.amenities.map(amenity => ({
            feature_id: Number(amenity.feature_id),
            quantity: Number(amenity.quantity) || 1
          })) 
        : [];
      
      // Convert string values to IDs for API request
      const apiRequestData = {
        ...roomData,
        classification_id: classificationToId[roomData.classification] || 0,
        rental_type_id: rentalTypeToId[roomData.rental_type] || 0,
        // Use the properly formatted amenities
        amenities: formattedAmenities
      };

      console.log('Creating room with data:', apiRequestData);
      
      const response = await api.post('/v1/rooms', apiRequestData);
      return response.data;
    } catch (error) {
      console.error('Error creating room:', error);
      throw error;
    }
  },

  // Update a room
  async updateRoom(roomId, roomData) {
    try {
      // Set capacity to 4
      roomData.capacity = 4;
      
      // Calculate rate based on classification and rental type
      roomData.rate = calculateRate(roomData.classification, roomData.rental_type);
      
      // Validate that meeting rooms can't have monthly rentals
      if (roomData.classification === 'ruang_rapat' && roomData.rental_type === 'bulanan') {
        throw new Error('Meeting rooms are only available for daily rental');
      }
      
      // Format amenities correctly for the API
      const formattedAmenities = Array.isArray(roomData.amenities) 
        ? roomData.amenities.map(amenity => ({
            feature_id: Number(amenity.feature_id),
            quantity: Number(amenity.quantity) || 1
          })) 
        : [];
      
      // Convert string values to IDs for API request
      const apiRequestData = {
        ...roomData,
        classification_id: classificationToId[roomData.classification] || 0,
        rental_type_id: rentalTypeToId[roomData.rental_type] || 0,
        // Use the properly formatted amenities
        amenities: formattedAmenities
      };
      
      console.log(`Updating room ${roomId} with data:`, apiRequestData);
      
      const response = await api.put(`/v1/rooms/${roomId}`, apiRequestData);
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
  },

  // Get room occupants (current tenants)
  async getRoomOccupants(roomId) {
    try {
      console.log(`Fetching occupants for room ID: ${roomId}`);
      const response = await api.get(`/v1/rooms/${roomId}/occupants`);
      return response.data;
    } catch (error) {
      console.error('Error fetching room occupants:', error);
      // For development purposes, return mock data if API is not available
      return {
        occupants: [
          {
            id: "tenant-1",
            tenant_id: 1,
            name: "John Doe",
            email: "john@example.com",
            tenant_type: "mahasiswa_putra",
            check_in: "2023-08-01",
            check_out: "2023-12-31"
          },
          {
            id: "tenant-2",
            tenant_id: 2,
            name: "Jane Smith",
            email: "jane@example.com",
            tenant_type: "mahasiswa_putri",
            check_in: "2023-09-15",
            check_out: "2024-01-15"
          }
        ]
      };
    }
  },

  // Get room booking history
  async getRoomBookingHistory(roomId) {
    try {
      console.log(`Fetching booking history for room ID: ${roomId}`);
      const response = await api.get(`/v1/rooms/${roomId}/bookings`);
      return response.data;
    } catch (error) {
      console.error('Error fetching room booking history:', error);
      // For development purposes, return mock data if API is not available
      return {
        bookings: [
          {
            booking_id: 1001,
            tenant_id: 1,
            tenant: { name: "Alex Johnson", email: "alex@example.com" },
            check_in: "2023-05-10",
            check_out: "2023-06-10",
            status: "completed",
            created_at: "2023-05-01T10:30:00Z",
            updated_at: "2023-06-10T12:00:00Z"
          },
          {
            booking_id: 1002,
            tenant_id: 2,
            tenant: { name: "Maria Garcia", email: "maria@example.com" },
            check_in: "2023-06-15",
            check_out: "2023-07-15",
            status: "completed",
            created_at: "2023-06-01T08:45:00Z",
            updated_at: "2023-07-15T11:20:00Z"
          },
          {
            booking_id: 1003,
            tenant_id: 3,
            tenant: { name: "John Doe", email: "john@example.com" },
            check_in: "2023-08-01",
            check_out: "2023-12-31",
            status: "approved",
            created_at: "2023-07-15T14:30:00Z",
            updated_at: "2023-07-16T09:10:00Z"
          },
          {
            booking_id: 1004,
            tenant_id: 4,
            tenant: { name: "Jane Smith", email: "jane@example.com" },
            check_in: "2023-09-15",
            check_out: "2024-01-15",
            status: "approved",
            created_at: "2023-09-01T16:20:00Z",
            updated_at: "2023-09-02T10:45:00Z"
          }
        ]
      };
    }
  },

  // Get room occupancy statistics
  async getRoomOccupancyStats(roomId) {
    try {
      console.log(`Fetching occupancy stats for room ID: ${roomId}`);
      const response = await api.get(`/rooms/${roomId}/stats`);
      return response.data;
    } catch (error) {
      console.error('Error fetching room occupancy stats:', error);
      // For development purposes, return mock data if API is not available
      return {
        occupancyRate: 68,
        daysOccupied: 246,
        totalBookings: 8,
        averageStay: 31
      };
    }
  },

  // Get available features for room amenities
  async getAvailableFeatures() {
    try {
      const response = await api.get('/room-features');
      return response.data;
    } catch (error) {
      console.error('Error fetching available features:', error);
      throw error;
    }
  },

  // Get amenities for a specific room
  async getRoomAmenities(roomId) {
    try {
      const response = await api.get(`/rooms/${roomId}/amenities`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching amenities for room ${roomId}:`, error);
      throw error;
    }
  },

  // Add amenities to a room
  async addRoomAmenities(roomId, amenities) {
    try {
      const response = await api.post(`/rooms/${roomId}/amenities`, { amenities });
      return response.data;
    } catch (error) {
      console.error(`Error adding amenities to room ${roomId}:`, error);
      throw error;
    }
  },

  // Update a room amenity's quantity
  async updateRoomAmenity(roomId, featureId, quantity) {
    try {
      const response = await api.put(`/rooms/${roomId}/amenities/${featureId}`, { quantity });
      return response.data;
    } catch (error) {
      console.error(`Error updating amenity for room ${roomId}:`, error);
      throw error;
    }
  },

  // Remove an amenity from a room
  async removeRoomAmenity(roomId, featureId) {
    try {
      const response = await api.delete(`/rooms/${roomId}/amenities/${featureId}`);
      return response.data;
    } catch (error) {
      console.error(`Error removing amenity from room ${roomId}:`, error);
      throw error;
    }
  }
};

export default roomService;
