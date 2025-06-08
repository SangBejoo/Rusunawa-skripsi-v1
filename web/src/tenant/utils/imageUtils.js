/**
 * Default room images to use when room images are not available
 */
export const defaultImages = {
  // Image for female dormitory rooms
  perempuan: "https://images.unsplash.com/photo-1555854877-bab0e564b8d5?ixlib=rb-4.0.3&auto=format&fit=crop&w=600&q=80",
  
  // Image for male dormitory rooms
  laki_laki: "https://images.unsplash.com/photo-1505693416388-ac5ce068fe85?ixlib=rb-4.0.3&auto=format&fit=crop&w=600&q=80",
  
  // Image for VIP rooms
  VIP: "https://images.unsplash.com/photo-1631049307264-da0ec9d70304?ixlib=rb-4.0.3&auto=format&fit=crop&w=600&q=80",
  
  // Image for meeting rooms
  ruang_rapat: "https://images.unsplash.com/photo-1497366811353-6870744d04b2?ixlib=rb-4.0.3&auto=format&fit=crop&w=600&q=80",
  
  // Default image for any other room type
  default: "https://images.unsplash.com/photo-1560448204-603b3fc33ddc?ixlib=rb-4.0.3&auto=format&fit=crop&w=600&q=80"
};

/**
 * Get an appropriate default image URL based on room classification
 * @param {Object} room - The room object
 * @returns {string} The default image URL
 */
export const getDefaultRoomImage = (room) => {
  if (!room || !room.classification || !room.classification.name) {
    return defaultImages.default;
  }
  
  const classificationName = room.classification.name.toLowerCase();
  
  return defaultImages[classificationName] || defaultImages.default;
};
