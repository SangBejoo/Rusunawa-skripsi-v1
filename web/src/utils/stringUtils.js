/**
 * Safely converts an object to a string representation
 * Used to prevent React errors when trying to render objects as children
 * 
 * @param {any} value - The value to convert to a string
 * @param {string} defaultProperty - The property to use if the value is an object (defaults to 'name')
 * @param {string} fallback - The fallback value if the value is empty or the property doesn't exist
 * @returns {string} - A string representation of the value
 */
export const getStringValue = (value, defaultProperty = 'name', fallback = '') => {
  if (value === null || value === undefined) return fallback;
  if (typeof value === 'object') {
    return value[defaultProperty] || value.label || fallback;
  }
  return String(value);
};

/**
 * Gets the string representation of a room classification
 * 
 * @param {any} classification - The classification value, which might be an object
 * @returns {string} - The string representation of the classification
 */
export const getClassificationString = (classification) => {
  return getStringValue(classification);
};

/**
 * Gets the string representation of a rental type
 * 
 * @param {any} rentalType - The rental type value, which might be an object
 * @returns {string} - The string representation of the rental type
 */
export const getRentalTypeString = (rentalType) => {
  return getStringValue(rentalType);
};

/**
 * Gets the string representation of a tenant type
 * 
 * @param {any} tenantType - The tenant type value, which might be an object
 * @returns {string} - The string representation of the tenant type
 */
export const getTenantTypeString = (tenantType) => {
  // For better debugging
  console.log("Getting tenant type string from:", tenantType);

  // Case 1: Direct object with name property (most common API response)
  if (tenantType && typeof tenantType === 'object' && tenantType.name) {
    console.log(`Found tenant type name: ${tenantType.name}`);
    return tenantType.name;
  }
  
  // Case 2: Object with typeId but no name
  if (tenantType && typeof tenantType === 'object' && tenantType.typeId) {
    const typeName = tenantType.typeId === 1 ? 'mahasiswa' : 'non_mahasiswa';
    console.log(`Mapped typeId ${tenantType.typeId} to ${typeName}`);
    return typeName;
  }
  
  // Case 3: Direct numeric typeId
  if (typeof tenantType === 'number') {
    const typeName = tenantType === 1 ? 'mahasiswa' : 'non_mahasiswa';
    console.log(`Mapped numeric typeId ${tenantType} to ${typeName}`);
    return typeName;
  }
  
  // Case 4: Direct string value
  if (typeof tenantType === 'string') {
    console.log(`Using direct string tenant type: ${tenantType}`);
    return tenantType;
  }
  
  // Fallback
  console.log("Could not determine tenant type, returning empty string");
  return '';
};

/**
 * Gets the string representation of a user role
 * 
 * @param {any} role - The role value, which might be an object
 * @returns {string} - The string representation of the role
 */
export const getRoleString = (role) => {
  return getStringValue(role);
};

/**
 * Safely retrieves an invoice ID from an invoice object
 * Handles different naming conventions (invoice_id vs id)
 * 
 * @param {Object} invoice - The invoice object
 * @returns {string|null} - The invoice ID or null if not found
 */
export const getInvoiceId = (invoice) => {
  if (!invoice) return null;
  return invoice.invoice_id || invoice.id || null;
};

/**
 * Checks if an invoice ID is valid (not null, undefined, or 'undefined')
 * 
 * @param {string|null} invoiceId - The invoice ID to check
 * @returns {boolean} - True if the invoice ID is valid
 */
export const isValidInvoiceId = (invoiceId) => {
  return invoiceId !== null && 
         invoiceId !== undefined && 
         invoiceId !== 'undefined' &&
         invoiceId !== '';
};

/**
 * Gets a properly formatted tenant name from a tenant object
 * @param {Object} tenant - The tenant object from API
 * @returns {string} Formatted tenant name or fallback
 */
export const getTenantName = (tenant) => {
  if (!tenant) return 'Unknown';
  
  // Access name in priority order
  if (tenant.user && tenant.user.fullName) {
    return tenant.user.fullName;
  }
  
  if (tenant.name) {
    return tenant.name;
  }
  
  if (tenant.full_name) {
    return tenant.full_name;
  }
  
  // Last resort - use ID
  return `Tenant #${tenant.tenantId || tenant.id || 'Unknown'}`;
};

/**
 * Gets a properly formatted tenant email from a tenant object
 * @param {Object} tenant - The tenant object from API
 * @returns {string} Tenant email or fallback
 */
export const getTenantEmail = (tenant) => {
  if (!tenant) return 'N/A';
  
  if (tenant.user && tenant.user.email) {
    return tenant.user.email;
  }
  
  if (tenant.email) {
    return tenant.email;
  }
  
  return 'N/A';
};
