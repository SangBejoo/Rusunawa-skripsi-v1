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

export default {
  getFormattedRoomPrice,
  getRoomCapacityText,
  getRoomTypeDisplay
};
