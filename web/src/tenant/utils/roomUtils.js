/**
 * Utility functions for room operations
 */

/**
 * Get formatted room price with appropriate label
 * @param {Object} room - The room object
 * @returns {string} Formatted price string
 */
export const getFormattedRoomPrice = (room) => {
  if (!room) return '';
  
  const isMeetingRoom = room.classification?.name === 'ruang_rapat';
  const isDaily = room.rentalType?.name === 'harian';
  
  const formattedPrice = new Intl.NumberFormat('id-ID').format(room.rate);
  
  // Different display format based on room type
  if (isMeetingRoom) {
    return `Rp ${formattedPrice}/${isDaily ? 'hari' : 'bulan'}`;
  } else {
    return `Rp ${formattedPrice}/${isDaily ? 'hari' : 'bulan'}/orang`;
  }
};

/**
 * Get room capacity display text
 * @param {Object} room - The room object
 * @returns {string} Capacity display text
 */
export const getRoomCapacityText = (room) => {
  if (!room) return '';
  
  const isMeetingRoom = room.classification?.name === 'ruang_rapat';
  
  if (isMeetingRoom) {
    return 'Kapasitas tidak dibatasi';
  } else {
    return `${room.capacity || 4} orang`;
  }
};

/**
 * Get room type display text
 * @param {string} classificationType - Room classification name
 * @returns {Object} Display info including label and color
 */
export const getRoomTypeDisplay = (classificationType) => {
  switch (classificationType) {
    case 'perempuan':
      return { label: 'Kamar Mahasiswi', color: 'pink' };
    case 'laki_laki':
      return { label: 'Kamar Mahasiswa', color: 'blue' };
    case 'ruang_rapat':
      return { label: 'Ruang Rapat', color: 'purple' };
    case 'VIP':
      return { label: 'Kamar Non-Mahasiswa', color: 'green' };
    default:
      return { label: classificationType, color: 'gray' };
  }
};

/**
 * Check if room is available for the specified date range
 * @param {Object} room - The room object
 * @param {Date} startDate - Check-in date
 * @param {Date} endDate - Check-out date
 * @param {Array} availability - Room availability data
 * @returns {boolean} True if room is available
 */
export const isRoomAvailable = (room, startDate, endDate, availability = []) => {
  if (!room || !startDate || !endDate) return false;
  
  // If no availability data is provided, assume room is available
  if (!availability || availability.length === 0) return true;
  
  // Format dates for consistent comparison
  const start = new Date(startDate);
  const end = new Date(endDate);
  
  // Check each date in the range
  const current = new Date(start);
  while (current <= end) {
    const dateString = current.toISOString().split('T')[0];
    
    // Find if this date is marked as unavailable
    const dateAvailability = availability.find(a => 
      a.date.split('T')[0] === dateString
    );
    
    // If date exists in availability and is marked as not available
    if (dateAvailability && !dateAvailability.isAvailable) {
      return false;
    }
    
    // Move to next day
    current.setDate(current.getDate() + 1);
  }
  
  return true;
};

/**
 * Get occupancy status display for rooms
 * @param {Object} occupancyStatus - Room occupancy data
 * @returns {Object} Display info including color and message
 */
export const getOccupancyStatusDisplay = (occupancyStatus) => {
  if (!occupancyStatus) return { color: 'gray', message: 'No data available' };
  
  const percentage = occupancyStatus.occupancy_percentage;
  
  if (percentage >= 100) {
    return { color: 'red', message: 'Full' };
  } else if (percentage > 75) {
    return { color: 'orange', message: 'Limited' };
  } else if (percentage > 0) {
    return { color: 'green', message: 'Available' };
  } else {
    return { color: 'green', message: 'Empty' };
  }
};

export default {
  getFormattedRoomPrice,
  getRoomCapacityText,
  getRoomTypeDisplay,
  isRoomAvailable,
  getOccupancyStatusDisplay
};
