import React, { createContext, useState, useContext, useEffect } from 'react';
import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';

// Create context
const AuthContext = createContext(null);

// Provider component
export const AuthProvider = ({ children }) => {
  const [currentUser, setCurrentUser] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  // Check if user is already logged in on mount
  useEffect(() => {
    const checkLoggedIn = async () => {
      setLoading(true);
      try {
        const token = localStorage.getItem('admin-token');
        if (token) {
          // Get user details with token
          const response = await axios.post(
            `${API_BASE_URL}/v1/auth/verify-token`,
            { token },
            { headers: { Authorization: `Bearer ${token}` } }
          );
          
          if (response.data && response.data.valid) {
            setCurrentUser(response.data.user);
          } else {
            // If token is invalid, clear it
            localStorage.removeItem('admin-token');
            setCurrentUser(null);
          }
        } else {
          setCurrentUser(null);
        }
      } catch (err) {
        console.error("Authentication error:", err);
        localStorage.removeItem('admin-token');
        setCurrentUser(null);
      } finally {
        setLoading(false);
      }
    };

    checkLoggedIn();
  }, []);

  // Login function - Updated to match API response format
  const login = async (email, password) => {
    try {
      setError(null);
      const response = await axios.post(`${API_BASE_URL}/v1/auth/login`, { 
        email, 
        password 
      });
      
      // Handle the API response format from the example
      if (response.data && response.data.token) {
        localStorage.setItem('admin-token', response.data.token);
        setCurrentUser(response.data.user);
        return response.data;
      } else {
        throw new Error('Invalid response from server');
      }
    } catch (err) {
      setError(err.response?.data?.status?.message || 'Login failed');
      throw err;
    }
  };

  // Logout function
  const logout = () => {
    localStorage.removeItem('admin-token');
    setCurrentUser(null);
  };

  // Register function - Updated to match API request format
  const register = async (userData) => {
    try {
      setError(null);
      // Format data to match API expectations
      const requestData = {
        email: userData.email,
        name: userData.fullName, // Map fullName to name as expected by API
        password: userData.password,
        role: "admin" // Default role for admin registration
      };
      
      const response = await axios.post(`${API_BASE_URL}/v1/auth/register`, requestData);
      return response.data;
    } catch (err) {
      setError(err.response?.data?.status?.message || 'Registration failed');
      throw err;
    }
  };

  // Password reset functions
  const forgotPassword = async (email) => {
    try {
      setError(null);
      const response = await axios.post(`${API_BASE_URL}/v1/auth/forgot-password`, { email });
      return response.data;
    } catch (err) {
      setError(err.response?.data?.status?.message || 'Password reset request failed');
      throw err;
    }
  };

  const resetPassword = async (token, newPassword) => {
    try {
      setError(null);
      const response = await axios.post(`${API_BASE_URL}/v1/auth/reset-password`, {
        token,
        newPassword
      });
      return response.data;
    } catch (err) {
      setError(err.response?.data?.status?.message || 'Password reset failed');
      throw err;
    }
  };

  // Helper function to get token
  const getToken = () => {
    return localStorage.getItem('admin-token');
  };

  // Context value
  const value = {
    currentUser,
    isAuthenticated: !!currentUser,
    loading,
    error,
    login,
    logout,
    register,
    forgotPassword,
    resetPassword,
    getToken
  };

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  );
};

// Custom hook for using auth context
export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};

export default AuthContext;
