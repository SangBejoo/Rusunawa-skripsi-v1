import React, { createContext, useState, useEffect, useContext } from 'react';
import api from './api';

// Create the auth context
const AuthContext = createContext();

export const AuthProvider = ({ children }) => {
  const [user, setUser] = useState(null);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [loading, setLoading] = useState(true);

  // Verify token on initial load
  useEffect(() => {
    const verifyToken = async () => {
      const token = localStorage.getItem('adminToken');
      if (!token) {
        setLoading(false);
        return;
      }

      try {
        const response = await api.post('/v1/auth/verify-token', { token });
        if (response.data && response.data.valid) {
          setUser(response.data.user);
          setIsAuthenticated(true);
        } else {
          // Token is invalid
          localStorage.removeItem('adminToken');
        }
      } catch (error) {
        console.error('Token verification error:', error);
        localStorage.removeItem('adminToken');
      } finally {
        setLoading(false);
      }
    };

    verifyToken();
  }, []);

  // Login function
  const login = async (email, password) => {
    try {
      const response = await api.post('/v1/auth/login', { email, password });
      const { token, user } = response.data;
      
      localStorage.setItem('adminToken', token);
      setUser(user);
      setIsAuthenticated(true);
      
      return user;
    } catch (error) {
      throw error.response?.data || new Error('Login failed');
    }
  };

  // Register function
  const register = async (email, name, password, role) => {
    try {
      const response = await api.post('/v1/auth/register', { 
        email,
        name, 
        password,
        role
      });
      
      return response.data;
    } catch (error) {
      throw error.response?.data || new Error('Registration failed');
    }
  };

  // Logout function
  const logout = () => {
    localStorage.removeItem('adminToken');
    setUser(null);
    setIsAuthenticated(false);
  };

  // Forgot password
  const forgotPassword = async (email) => {
    try {
      const response = await api.post('/v1/auth/forgot-password', { email });
      return response.data;
    } catch (error) {
      throw error.response?.data || new Error('Password reset request failed');
    }
  };

  // Reset password
  const resetPassword = async (token, newPassword) => {
    try {
      const response = await api.post('/v1/auth/reset-password', { 
        token, 
        new_password: newPassword 
      });
      return response.data;
    } catch (error) {
      throw error.response?.data || new Error('Password reset failed');
    }
  };

  // Auth context value
  const value = {
    user,
    isAuthenticated,
    loading,
    login,
    register,
    logout,
    forgotPassword,
    resetPassword
  };

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
};

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};
