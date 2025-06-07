import React, { createContext, useState, useContext, useEffect } from 'react';
import api from '../../utils/api';
import tenantAuthService from '../services/tenantAuthService';

// Create context with default values to avoid null errors
const TenantAuthContext = createContext({
  isAuthenticated: false,
  tenant: null,
  loading: false, // Start with false to avoid blocking initial render
  login: () => Promise.resolve(),
  logout: () => {},
  register: () => Promise.resolve(),
  updateProfile: () => Promise.resolve(),
  updateLocation: () => Promise.resolve()
});

// Create a hook to use the context
export const useTenantAuth = () => useContext(TenantAuthContext);

// Create provider component
export const TenantAuthProvider = ({ children }) => {
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [tenant, setTenant] = useState(null);
  const [loading, setLoading] = useState(false); // Start with false
  const [initialCheckDone, setInitialCheckDone] = useState(false);

  // Check if user is already logged in on mount
  useEffect(() => {
    const checkAuth = async () => {
      setLoading(true);
      try {
        const token = localStorage.getItem('tenantToken');
        if (token) {
          api.defaults.headers.common['Authorization'] = `Bearer ${token}`;
          const response = await tenantAuthService.verifyToken(token);
          
          if (response && response.valid && response.tenant) {
            setTenant(response.tenant);
            setIsAuthenticated(true);
          } else {
            // Invalid token, log out
            logout();
          }
        }
      } catch (error) {
        console.error("Auth check error:", error);
        logout();
      } finally {
        setLoading(false);
        setInitialCheckDone(true);
      }
    };
    
    checkAuth();
  }, []);
  
  // Login function
  const login = async (email, password) => {
    try {
      setLoading(true);
      const response = await tenantAuthService.login(email, password);
      
      if (response?.token) {
        localStorage.setItem('tenantToken', response.token);
        api.defaults.headers.common['Authorization'] = `Bearer ${response.token}`;
        
        // Make sure we always have a valid tenant object with proper name field
        const tenant = response.tenant || {};
        
        // Normalize tenant data to ensure it always has expected fields
        const normalizedTenant = {
          ...tenant,
          name: tenant.name || tenant.full_name || (tenant.user && tenant.user.fullName) || "User"
        };
        
        setTenant(normalizedTenant);
        setIsAuthenticated(true);
        
        return normalizedTenant;  // Return normalized tenant to ensure it has a name
      } else {
        throw new Error('Invalid response from server');
      }
    } catch (error) {
      console.error("Login error:", error);
      throw error;
    } finally {
      setLoading(false);
    }
  };
  
  // Logout function
  const logout = () => {
    localStorage.removeItem('tenantToken');
    delete api.defaults.headers.common['Authorization'];
    setTenant(null);
    setIsAuthenticated(false);
  };

  // Register function with type validation
  const register = async (tenantData) => {
    try {
      setLoading(true);
      
      // Ensure tenant type is valid
      if (!tenantData.tenant_type && !tenantData.type_id) {
        tenantData.type_id = 2; // Default to non-student (non_mahasiswa)
      }
      
      // If student tenant, validate NIM
      if ((tenantData.tenant_type === 'mahasiswa' || tenantData.type_id === 1) && !tenantData.nim) {
        throw new Error('Student ID (NIM) is required for student accounts');
      }
      
      console.log('Registering tenant with data:', tenantData);
      
      const response = await tenantAuthService.register(tenantData);
      
      console.log('Registration response:', response);
      
      // In development mode, the user is automatically verified
      if (process.env.NODE_ENV === 'development') {
        console.log('Development mode: User can proceed to login without email verification');
      }
      
      return response;
    } catch (error) {
      console.error('Registration error in context:', error);
      throw error;
    } finally {
      setLoading(false);
    }
  };
  
  // Update tenant profile
  const updateProfile = async (profileData) => {
    try {
      const response = await tenantAuthService.updateProfile(profileData);
      if (response?.tenant) {
        setTenant(response.tenant);
      }
      return response;
    } catch (error) {
      console.error("Profile update error:", error);
      throw error;
    }
  };
  
  // Update tenant location
  const updateLocation = async (lat, lng) => {
    try {
      if (!tenant) {
        throw new Error('Tenant not logged in');
      }
      
      const tenantId = tenant.tenant_id || tenant.id;
      const response = await tenantAuthService.updateLocation(tenantId, lat, lng);
      
      if (response?.tenant) {
        setTenant(response.tenant);
      }
      return response;
    } catch (error) {
      console.error("Location update error:", error);
      throw error;
    }
  };
  
  const value = {
    isAuthenticated,
    tenant,
    loading,
    initialized: initialCheckDone, // Add this to let components know if initial check is complete
    login,
    logout,
    register,
    updateProfile,
    updateLocation
  };
  
  return (
    <TenantAuthContext.Provider value={value}>
      {children}
    </TenantAuthContext.Provider>
  );
};

export default TenantAuthContext;
