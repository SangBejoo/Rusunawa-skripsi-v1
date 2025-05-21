import React, { createContext, useState, useContext, useEffect } from 'react';
import tenantAuthService from '../services/tenantAuthService';

const TenantAuthContext = createContext();

export function TenantAuthProvider({ children }) {
  const [currentTenant, setCurrentTenant] = useState(null);
  const [tenantToken, setTenantToken] = useState(null);
  const [loading, setLoading] = useState(true);

  // Load tenant authentication data from localStorage on initial render
  useEffect(() => {
    const loadAuthState = async () => {
      try {
        const storedTenant = localStorage.getItem('tenant');
        const storedToken = localStorage.getItem('tenant_token');
        
        if (storedTenant && storedToken) {
          const tenant = JSON.parse(storedTenant);
          
          // Verify the token with the server to ensure it's still valid
          try {
            const response = await tenantAuthService.verifyToken(storedToken);
            if (response && response.valid) {
              // If valid, use the most up-to-date tenant information
              setCurrentTenant(response.tenant || tenant);
              setTenantToken(storedToken);
            } else {
              // If invalid, clear localStorage
              localStorage.removeItem('tenant');
              localStorage.removeItem('tenant_token');
            }
          } catch (error) {
            console.error("Token verification failed:", error);
            // Clear invalid tokens on error
            localStorage.removeItem('tenant');
            localStorage.removeItem('tenant_token');
          }
        }
      } finally {
        setLoading(false);
      }
    };
    
    loadAuthState();
  }, []);

  // Login function
  const login = (tenant, token) => {
    setCurrentTenant(tenant);
    setTenantToken(token);
    
    localStorage.setItem('tenant', JSON.stringify(tenant));
    localStorage.setItem('tenant_token', token);
  };

  // Logout function
  const logout = () => {
    setCurrentTenant(null);
    setTenantToken(null);
    
    localStorage.removeItem('tenant');
    localStorage.removeItem('tenant_token');
  };

  // Update tenant information
  const updateTenant = (tenant) => {
    setCurrentTenant(tenant);
    localStorage.setItem('tenant', JSON.stringify(tenant));
  };

  const value = {
    currentTenant,
    tenantToken,
    isAuthenticated: !!currentTenant,
    login,
    logout,
    updateTenant,
    loading
  };

  return (
    <TenantAuthContext.Provider value={value}>
      {children}
    </TenantAuthContext.Provider>
  );
}

export const useTenantAuth = () => {
  return useContext(TenantAuthContext);
};
