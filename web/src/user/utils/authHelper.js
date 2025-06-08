/**
 * Get authentication header for API requests
 * @returns {Object} Headers object with Authorization
 */
export const getAuthHeader = () => {
  const token = localStorage.getItem('admin-token');
  
  // Debug information
  console.log('Getting auth header, token exists:', !!token);
  
  if (!token) {
    // Look for fallback token
    const fallbackToken = localStorage.getItem('token');
    if (fallbackToken) {
      console.log('Using fallback token');
      return { Authorization: `Bearer ${fallbackToken}` };
    }
    console.log('No authentication token found');
  }
  
  return token ? { Authorization: `Bearer ${token}` } : {};
};

/**
 * Check if user has admin role
 * @returns {boolean} True if user is admin
 */
export const isUserAdmin = () => {
  const user = localStorage.getItem('user');
  if (!user) return false;
  
  try {
    const userData = JSON.parse(user);
    const isAdmin = userData?.role?.name === 'admin' || 
           userData?.role?.name === 'super_admin' || 
           userData?.role?.name === 'wakil_direktorat';
    
    console.log('User role check:', userData?.role?.name, 'Is admin:', isAdmin);
    return isAdmin;
  } catch (e) {
    console.error('Error parsing user data:', e);
    return false;
  }
};
