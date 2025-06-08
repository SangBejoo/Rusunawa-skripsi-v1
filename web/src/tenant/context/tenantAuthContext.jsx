import React, { createContext, useState, useContext, useEffect } from 'react';
import tenantAuthService from '../services/tenantAuthService';
import api from '../../utils/api';

// Create the context
const TenantAuthContext = createContext();

export const TenantAuthProvider = ({ children }) => {
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [tenant, setTenant] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  // Function to set up axios interceptor for authentication token
  const setupAxiosInterceptors = (token) => {
    // Remove any existing interceptors
    api.interceptors.request.eject(api.interceptors.request.handlers?.[0]);
    
    // Add token to every request
    api.interceptors.request.use(
      (config) => {
        if (token) {
          config.headers.Authorization = `Bearer ${token}`;
        }
        return config;
      },
      (error) => Promise.reject(error)
    );
  };

  // Check authentication status on mount
  useEffect(() => {
    const verifyAuth = async () => {
      setLoading(true);
      
      try {
        const token = localStorage.getItem('token');
        const storedTenant = localStorage.getItem('tenant');
        
        console.log('Initializing auth state. Token exists:', !!token);
        console.log('Stored tenant data exists:', !!storedTenant);
        
        if (token && storedTenant) {
          // Setup axios interceptors
          setupAxiosInterceptors(token);
          
          // Try to verify the token with the server
          try {
            const response = await tenantAuthService.verifyToken({ token });
            
            if (response.valid) {
              console.log('Token verified successfully');
              setIsAuthenticated(true);
              
              // Use the tenant data from verification response or stored data
              const tenantData = response.tenant || JSON.parse(storedTenant);
              setTenant(tenantData);
            } else {
              console.log('Token verification failed, logging out');
              logout(); // Clean up invalid session
            }
          } catch (verifyError) {
            console.error('Error verifying token:', verifyError);
            
            // If server is unavailable, trust the stored token
            // This prevents logout when server is temporarily down
            console.log('Using stored authentication state due to verification error');
            setIsAuthenticated(true);
            setTenant(JSON.parse(storedTenant));
          }
        } else {
          // No stored credentials
          setIsAuthenticated(false);
          setTenant(null);
        }
      } catch (err) {
        console.error('Error during auth initialization:', err);
        setError(err.message || 'Authentication error');
        setIsAuthenticated(false);
        setTenant(null);
      } finally {
        setLoading(false);
      }
    };

    verifyAuth();
  }, []);

  // Login function
  const login = async (credentials) => {
    try {
      setLoading(true);
      const response = await tenantAuthService.login(credentials);
      
      // Store authentication data
      localStorage.setItem('token', response.token);
      localStorage.setItem('tenant', JSON.stringify(response.tenant));
      
      // Update state
      setIsAuthenticated(true);
      setTenant(response.tenant);
      setError(null);
      
      // Setup axios interceptors
      setupAxiosInterceptors(response.token);
      
      return response;
    } catch (err) {
      setError(err.message || 'Authentication failed');
      throw err;
    } finally {
      setLoading(false);
    }
  };

  // Logout function
  const logout = () => {
    // Clear stored data
    localStorage.removeItem('token');
    localStorage.removeItem('tenant');
    
    // Update state
    setIsAuthenticated(false);
    setTenant(null);
    
    // Remove authorization headers
    setupAxiosInterceptors(null);
  };

  // Update tenant information function
  const updateTenant = (updatedTenant) => {
    setTenant(updatedTenant);
    localStorage.setItem('tenant', JSON.stringify(updatedTenant));
  };

  // Context value
  const contextValue = {
    isAuthenticated,
    tenant,
    loading,
    error,
    login,
    logout,
    updateTenant
  };

  return (
    <TenantAuthContext.Provider value={contextValue}>
      {children}
    </TenantAuthContext.Provider>
  );
};

// Custom hook for using the auth context
export const useTenantAuth = () => {
  const context = useContext(TenantAuthContext);
  if (!context) {
    throw new Error('useTenantAuth must be used within a TenantAuthProvider');
  }
  return context;
};
