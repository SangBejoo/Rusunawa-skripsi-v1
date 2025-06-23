import api from '../utils/apiClient';

/**
 * Dashboard Service
 * Handles fetching real data from your APIs for dashboard analytics
 */
const dashboardService = {
  /**
   * Get all tenants data
   * @returns {Promise<Object>} Tenants data
   */
  getTenants: async () => {
    try {
      const response = await api.get('/tenants');
      return response.data;
    } catch (error) {
      console.error('Get tenants error:', error);
      throw new Error(error.message || 'Failed to fetch tenants');
    }
  },

  /**
   * Get all bookings data
   * @returns {Promise<Object>} Bookings data
   */
  getBookings: async () => {
    try {
      const response = await api.get('/bookings');
      return response.data;
    } catch (error) {
      console.error('Get bookings error:', error);
      throw new Error(error.message || 'Failed to fetch bookings');
    }
  },

  /**
   * Get all rooms data
   * @returns {Promise<Object>} Rooms data
   */
  getRooms: async () => {
    try {
      const response = await api.get('/rooms');
      return response.data;
    } catch (error) {
      console.error('Get rooms error:', error);
      throw new Error(error.message || 'Failed to fetch rooms');
    }
  },
  /**
   * Get all payments data
   * @returns {Promise<Object>} Payments data
   */
  getPayments: async () => {
    try {
      const response = await api.get('/payments');
      return response.data;
    } catch (error) {
      console.error('Get payments error:', error);
      throw new Error(error.message || 'Failed to fetch payments');
    }
  },

  /**
   * Get combined dashboard data
   * @returns {Promise<Object>} Combined dashboard analytics
   */  getDashboardData: async () => {
    try {
      // Fetch all data in parallel
      const [tenantsResponse, bookingsResponse, roomsResponse, paymentsResponse] = await Promise.all([
        dashboardService.getTenants(),
        dashboardService.getBookings(),
        dashboardService.getRooms(),
        dashboardService.getPayments()
      ]);

      const tenants = tenantsResponse.tenants || [];
      const bookings = bookingsResponse.bookings || [];
      const rooms = roomsResponse.rooms || [];
      const payments = paymentsResponse.payments || [];

      // Calculate basic metrics
      const totalTenants = tenants.length;
      const totalRooms = rooms.length;
      const activeBookings = bookings.filter(booking => 
        booking.status === 'approved' || booking.status === 'confirmed'
      ).length;      // Calculate available rooms - improved logic
      // If room has currentRoomAssignment in tenants, it's occupied
      const occupiedRoomIds = new Set();
      tenants.forEach(tenant => {
        if (tenant.currentRoomAssignment) {
          occupiedRoomIds.add(tenant.currentRoomAssignment.roomId);
        }
      });
      
      const availableRooms = rooms.filter(room => !occupiedRoomIds.has(room.roomId)).length;// Calculate revenue metrics
      const totalRevenue = payments.reduce((sum, payment) => {
        if (payment.status === 'verified' || payment.status === 'paid' || payment.status === 'completed') {
          return sum + (payment.amount || 0);
        }
        return sum;
      }, 0);

      // Current month revenue
      const currentDate = new Date();
      const currentMonth = currentDate.getMonth();
      const currentYear = currentDate.getFullYear();
        const monthlyRevenue = payments.reduce((sum, payment) => {
        if (payment.status === 'verified' || payment.status === 'paid' || payment.status === 'completed') {
          const paymentDate = new Date(payment.paidAt || payment.createdAt);
          if (paymentDate.getMonth() === currentMonth && paymentDate.getFullYear() === currentYear) {
            return sum + (payment.amount || 0);
          }
        }
        return sum;
      }, 0);

      // Payment method distribution
      const paymentMethodDistribution = payments.reduce((acc, payment) => {
        const method = payment.paymentMethod || 'Unknown';
        acc[method] = (acc[method] || 0) + 1;
        return acc;
      }, {});

      // Payment channel distribution  
      const paymentChannelDistribution = payments.reduce((acc, payment) => {
        const channel = payment.paymentChannel || 'Unknown';
        acc[channel] = (acc[channel] || 0) + 1;
        return acc;
      }, {});

      // Payment status distribution
      const paymentStatusDistribution = payments.reduce((acc, payment) => {
        const status = payment.status || 'Unknown';
        acc[status] = (acc[status] || 0) + 1;
        return acc;
      }, {});      // Revenue by payment method
      const revenueByPaymentMethod = payments.reduce((acc, payment) => {
        if (payment.status === 'verified' || payment.status === 'paid' || payment.status === 'completed') {
          const method = payment.paymentMethod || 'Unknown';
          acc[method] = (acc[method] || 0) + (payment.amount || 0);
        }
        return acc;
      }, {});

      // Monthly revenue trend (last 6 months)
      const monthlyRevenueTrend = [];
      for (let i = 5; i >= 0; i--) {
        const date = new Date();
        date.setMonth(date.getMonth() - i);
        const month = date.getMonth();
        const year = date.getFullYear();
          const monthRevenue = payments.reduce((sum, payment) => {
          if (payment.status === 'verified' || payment.status === 'paid' || payment.status === 'completed') {
            const paymentDate = new Date(payment.paidAt || payment.createdAt);
            if (paymentDate.getMonth() === month && paymentDate.getFullYear() === year) {
              return sum + (payment.amount || 0);
            }
          }
          return sum;
        }, 0);
        
        monthlyRevenueTrend.push({
          month: date.toLocaleDateString('id-ID', { month: 'short', year: 'numeric' }),
          revenue: monthRevenue
        });
      }

      // Gender distribution
      const genderDistribution = tenants.reduce((acc, tenant) => {
        const gender = tenant.gender === 'L' ? 'Laki-laki' : 'Perempuan';
        acc[gender] = (acc[gender] || 0) + 1;
        return acc;
      }, {});

      // Distance analysis
      const distanceRanges = {
        'Sangat Dekat (< 5km)': 0,
        'Dekat (5-15km)': 0,
        'Sedang (15-30km)': 0,
        'Jauh (> 30km)': 0
      };

      tenants.forEach(tenant => {
        const distance = tenant.distanceToCampus || 0;
        if (distance < 5) {
          distanceRanges['Sangat Dekat (< 5km)']++;
        } else if (distance < 15) {
          distanceRanges['Dekat (5-15km)']++;
        } else if (distance < 30) {
          distanceRanges['Sedang (15-30km)']++;
        } else {
          distanceRanges['Jauh (> 30km)']++;
        }
      });

      // Tenant type distribution
      const tenantTypeDistribution = tenants.reduce((acc, tenant) => {
        const type = tenant.tenantType?.name || 'Unknown';
        acc[type] = (acc[type] || 0) + 1;
        return acc;
      }, {});

      // Booking status distribution
      const bookingStatusDistribution = bookings.reduce((acc, booking) => {
        const status = booking.status || 'Unknown';
        acc[status] = (acc[status] || 0) + 1;
        return acc;
      }, {});

      // Room classification distribution
      const roomClassificationDistribution = rooms.reduce((acc, room) => {
        const classification = room.classification?.name || 'Unknown';
        acc[classification] = (acc[classification] || 0) + 1;
        return acc;
      }, {});

      // Document verification status
      const documentStats = tenants.reduce((acc, tenant) => {
        const documents = tenant.documents || [];
        documents.forEach(doc => {
          acc[doc.status] = (acc[doc.status] || 0) + 1;
        });
        return acc;
      }, { pending: 0, approved: 0, rejected: 0 });      // Rental type distribution
      const rentalTypeDistribution = rooms.reduce((acc, room) => {
        const rentalType = room.rentalType?.name || 'Unknown';
        acc[rentalType] = (acc[rentalType] || 0) + 1;
        return acc;
      }, {});      // Booking statistics for success rate calculation
      const totalBookings = bookings.length;
      const completedBookings = bookings.filter(booking => 
        booking.status === 'completed' || booking.status === 'finished' || booking.status === 'approved'
      ).length;

      // Document statistics (if documents exist in tenants)
      const totalDocuments = tenants.reduce((sum, tenant) => {
        return sum + (tenant.documents?.length || 0);
      }, 0);
      const approvedDocuments = tenants.reduce((sum, tenant) => {
        return sum + (tenant.documents?.filter(doc => doc.status === 'approved').length || 0);
      }, 0);

      return {        // Basic metrics
        totalTenants,
        totalRooms,
        availableRooms,
        activeBookings,
        totalRevenue,
        monthlyRevenue,
        totalBookings,
        completedBookings,
        totalDocuments,
        approvedDocuments,
        
        // Chart data
        genderDistribution,
        distanceRanges,
        tenantTypeDistribution,
        bookingStatusDistribution,
        roomClassificationDistribution,
        documentStats,
        rentalTypeDistribution,
        paymentMethodDistribution,
        paymentChannelDistribution,
        paymentStatusDistribution,
        revenueByPaymentMethod,
        monthlyRevenueTrend,
        
        // Raw data for additional processing
        tenants,
        bookings,
        rooms,
        payments
      };
    } catch (error) {
      console.error('Get dashboard data error:', error);
      throw new Error(error.message || 'Failed to fetch dashboard data');
    }
  }
};

export default dashboardService;
