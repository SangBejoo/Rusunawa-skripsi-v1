import React, { createContext, useState, useEffect, useContext } from 'react';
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
        } else {
          localStorage.removeItem('tenantToken');
        }
      } catch (error) {
        console.error('Token verification error:', error);
        localStorage.removeItem('tenantToken');
      } finally {
        setLoading(false);
      }
    };

    verifyToken();
  }, []);

  // Login function
  const login = async (email, password) => {
    try {
      const response = await tenantAuthService.login(email, password);
      const { token, tenant } = response;
      
      localStorage.setItem('tenantToken', token);
      setTenant(tenant);
      setIsAuthenticated(true);
      
      return tenant;
    } catch (error) {
      throw error.response?.data || { message: 'Login failed' };
    }
  };

  // Logout function
  const logout = () => {
    localStorage.removeItem('tenantToken');
    setTenant(null);
    setIsAuthenticated(false);
  };

  // Register function
  const register = async (tenantData) => {
    try {
      return await tenantAuthService.register(tenantData);
    } catch (error) {
      throw error.response?.data || { message: 'Registration failed' };
    }
  };

  // Auth context value
  const value = {
    tenant,
    isAuthenticated,
    loading,
    login,
    logout,
    register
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
