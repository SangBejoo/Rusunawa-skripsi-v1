/**
 * Authentication utility functions
 */

/**
 * Determine if the current user is in the tenant section of the application
 * @returns {boolean} true if in tenant section, false otherwise
 */
export const isTenantContext = () => {
  // Check if the current URL path contains 'tenant'
  return window.location.pathname.includes('/tenant/');
};

/**
 * Perform logout based on current context (tenant or admin)
 */
export const performLogout = () => {
  const isTenant = isTenantContext();
  
  // Remove appropriate token
  if (isTenant) {
    localStorage.removeItem('tenantToken');
  } else {
    localStorage.removeItem('adminToken');
  }
  
  // Redirect to appropriate login page
  window.location.href = isTenant ? '/tenant/login' : '/admin/login';
};
