```javascript
import React, { createContext, useContext, useEffect, useState } from 'react';
import { api } from '../utils/api'; // Adjust the import based on your project structure

const AuthContext = createContext();

export const AuthProvider = ({ children }) => {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);
  const [userType, setUserType] = useState(null); // 'admin' or 'tenant'
  
  const login = async (email, password, isTenantLogin = false) => {
    try {
      const response = await api.post(isTenantLogin ? '/v1/tenant/auth/login' : '/v1/auth/login', {
        email,
        password,
      });
      
      const { token, user: userData } = response.data;
      
      setUser(userData);
      // Set the user type based on the login method
      setUserType(isTenantLogin ? 'tenant' : 'admin');
      
      // Save the token to localStorage
      if (isTenantLogin) {
        localStorage.setItem('tenantToken', token);
      } else {
        localStorage.setItem('adminToken', token);
      }
    } catch (error) {
      console.error('Login error:', error);
      throw error;
    }
  };

  const logout = () => {
    // Save the current user type before clearing it
    const currentUserType = userType;
    
    // Clear auth state
    setUser(null);
    setUserType(null);
    
    // Remove tokens based on user type
    if (currentUserType === 'tenant') {
      localStorage.removeItem('tenantToken');
      // Don't navigate here - let the component handle redirection
    } else {
      localStorage.removeItem('adminToken');
      // Don't navigate here - let the component handle redirection
    }
  };

  // Check if the user is authenticated on component mount
  useEffect(() => {
    const checkAuth = async () => {
      // Check for tenant token first
      const tenantToken = localStorage.getItem('tenantToken');
      if (tenantToken) {
        try {
          // Verify tenant token
          const response = await api.post('/v1/tenant/auth/verify-token', {
            token: tenantToken,
          });
          setUser(response.data.user);
          setUserType('tenant');
        } catch (error) {
          localStorage.removeItem('tenantToken');
        }
      } else {
        // Check for admin token
        const adminToken = localStorage.getItem('adminToken');
        if (adminToken) {
          try {
            // Verify admin token
            const response = await api.post('/v1/auth/verify-token', {
              token: adminToken,
            });
            setUser(response.data.user);
            setUserType('admin');
          } catch (error) {
            localStorage.removeItem('adminToken');
          }
        }
      }
      
      setLoading(false);
    };

    checkAuth();
  }, []);

  return (
    <AuthContext.Provider value={{
      user,
      loading,
      login,
      logout,
      isAuthenticated: !!user,
      userType, // Expose userType to components
    }}>
      {children}
    </AuthContext.Provider>
  );
};

export const useAuth = () => {
  return useContext(AuthContext);
};
```