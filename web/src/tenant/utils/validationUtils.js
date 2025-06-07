/**
 * Utility functions for form validation
 */

// Email validation
export const isValidEmail = (email) => {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
  return emailRegex.test(email);
};

// Password validation (at least 8 chars, 1 uppercase, 1 lowercase, 1 number)
export const isValidPassword = (password) => {
  return password.length >= 8 && 
         /[A-Z]/.test(password) && 
         /[a-z]/.test(password) && 
         /[0-9]/.test(password);
};

// Phone number validation (simple format check)
export const isValidPhone = (phone) => {
  // Allow +, spaces, and digits only
  const phoneRegex = /^[+\s0-9]{10,15}$/;
  return phoneRegex.test(phone);
};

// NIM validation (Student ID - alphanumeric)
export const isValidNIM = (nim) => {
  return /^[a-zA-Z0-9]{5,20}$/.test(nim);
};

// Convert frontend tenant type to backend type_id
export const getTenantTypeId = (tenantType) => {
  switch(tenantType) {
    case 'mahasiswa':
      return 1;
    case 'non_mahasiswa':
      return 2;
    default:
      return 2; // Default to non-student
  }
};

// Convert backend type_id to frontend tenant type
export const getTenantTypeString = (typeId) => {
  switch(parseInt(typeId)) {
    case 1:
      return 'mahasiswa';
    case 2:
      return 'non_mahasiswa';
    default:
      return 'non_mahasiswa';
  }
};

// Validate a complete tenant form
export const validateTenantForm = (formData) => {
  const errors = {};
  
  if (!formData.name || formData.name.trim() === '') 
    errors.name = 'Name is required';
  
  if (!formData.email || !isValidEmail(formData.email)) 
    errors.email = 'Valid email is required';
  
  if (!formData.password || !isValidPassword(formData.password)) 
    errors.password = 'Password must be at least 8 characters with uppercase, lowercase, and numbers';
  
  if (formData.password !== formData.confirmPassword) 
    errors.confirmPassword = 'Passwords do not match';
  
  if (formData.phone && !isValidPhone(formData.phone)) 
    errors.phone = 'Invalid phone number format';
  
  if (!formData.gender) 
    errors.gender = 'Gender is required';
  
  if (formData.tenant_type === 'mahasiswa' && (!formData.nim || !isValidNIM(formData.nim))) 
    errors.nim = 'Valid Student ID is required for student accounts';
  
  return {
    isValid: Object.keys(errors).length === 0,
    errors
  };
};
