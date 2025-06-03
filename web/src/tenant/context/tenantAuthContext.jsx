import React, { createContext, useState, useEffect, useContext } from 'react';
import api from '../../utils/api';
import tenantAuthService from '../services/tenantAuthService';

const TenantAuthContext = createContext();

export const TenantAuthProvider = ({ children }) => {
  const [tenant, setTenant] = useState(null);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [loading, setLoading] = useState(true);

  // Verify token on initial load
  useEffect(() => {
    const verifyToken = async () => {
      const token = localStorage.getItem('tenantToken');
      if (!token) {
        setLoading(false);
        return;
      }

      try {
        const response = await tenantAuthService.verifyToken(token);
        if (response && response.valid) {
          setTenant(response.tenant);
          setIsAuthenticated(true);
          
          // Set Authorization header for authenticated requests
          if (token) {
            api.defaults.headers.common['Authorization'] = `Bearer ${token}`;
          }
        } else {
          // Clear invalid token
          localStorage.removeItem('tenantToken');
          delete api.defaults.headers.common['Authorization'];
        }
      } catch (error) {
        console.error('Token verification error:', error);
        localStorage.removeItem('tenantToken');
        delete api.defaults.headers.common['Authorization'];
      } finally {
        setLoading(false);
      }
    };

    verifyToken();
  }, []);

  // Login function with expanded tenant info
  const login = async (email, password) => {
    try {
      const response = await tenantAuthService.login(email, password);
      const { token, tenant } = response;
      
      localStorage.setItem('tenantToken', token);
      setTenant(tenant);
      setIsAuthenticated(true);
      
      // Fetch complete tenant profile for additional info
      try {
        const profileResponse = await tenantAuthService.getProfile();
        if (profileResponse?.tenant) {
          setTenant(profileResponse.tenant);
        }
      } catch (profileError) {
        console.warn('Error fetching complete profile:', profileError);
      }
      
      return tenant;
    } catch (error) {
      throw error;
    }
  };

  // Logout function with cleanup
  const logout = () => {
    localStorage.removeItem('tenantToken');
    delete api.defaults.headers.common['Authorization'];
    setTenant(null);
    setIsAuthenticated(false);
  };

  // Register function with type validation
  const register = async (tenantData) => {
    try {
      // Ensure tenant type is valid
      if (!tenantData.tenant_type) {
        tenantData.tenant_type = 'non_mahasiswa';
      }
      
      // If student tenant, validate NIM
      if (tenantData.tenant_type === 'mahasiswa' && !tenantData.nim) {
        throw new Error('Student ID (NIM) is required for student accounts');
      }
      
      return await tenantAuthService.register(tenantData);
    } catch (error) {
      throw error;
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
      throw error;
    }
  };

  // Auth context value
  const value = {
    tenant,
    isAuthenticated,
    loading,
    login,
    logout,
    register,
    updateProfile
  };

  return <TenantAuthContext.Provider value={value}>{children}</TenantAuthContext.Provider>;
};

export const useTenantAuth = () => {
  const context = useContext(TenantAuthContext);
  if (!context) {
    throw new Error('useTenantAuth must be used within a TenantAuthProvider');
  }
  return context;
};
