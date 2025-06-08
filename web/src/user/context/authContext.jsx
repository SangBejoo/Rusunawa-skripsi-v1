import React, { createContext, useContext, useState, useEffect } from 'react';
import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';

const AuthContext = createContext();

export const AuthProvider = ({ children }) => {
  const [currentUser, setCurrentUser] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    // Check if user is already logged in
    const token = localStorage.getItem('admin-token');
    const storedUser = localStorage.getItem('admin-user');
    
    if (token && storedUser) {
      setCurrentUser(JSON.parse(storedUser));
      axios.defaults.headers.common['Authorization'] = `Bearer ${token}`;
    }
    
    setLoading(false);
  }, []);

  const login = async (email, password) => {
    try {
      setLoading(true);
      const response = await axios.post(`${API_BASE_URL}/v1/auth/login`, {
        email,
        password
      });
      
      const { token, user } = response.data;
      
      // Store auth data
      localStorage.setItem('admin-token', token);
      localStorage.setItem('admin-user', JSON.stringify(user));
      
      // Set auth header for future requests
      axios.defaults.headers.common['Authorization'] = `Bearer ${token}`;
      
      setCurrentUser(user);
      setError(null);
      return user;
    } catch (err) {
      setError(err.response?.data?.message || 'Login failed');
      throw err;
    } finally {
      setLoading(false);
    }
  };

  const logout = () => {
    localStorage.removeItem('admin-token');
    localStorage.removeItem('admin-user');
    delete axios.defaults.headers.common['Authorization'];
    setCurrentUser(null);
  };

  const register = async (userData) => {
    try {
      setLoading(true);
      const response = await axios.post(`${API_BASE_URL}/v1/auth/register`, userData);
      setError(null);
      return response.data;
    } catch (err) {
      setError(err.response?.data?.message || 'Registration failed');
      throw err;
    } finally {
      setLoading(false);
    }
  };

  const verifyToken = async () => {
    try {
      const token = localStorage.getItem('admin-token');
      
      if (!token) {
        logout();
        return false;
      }
      
      const response = await axios.post(`${API_BASE_URL}/v1/auth/verify-token`, {
        token
      });
      
      if (response.data.valid) {
        setCurrentUser(response.data.user);
        return true;
      } else {
        logout();
        return false;
      }
    } catch (err) {
      logout();
      return false;
    }
  };

  const value = {
    currentUser,
    loading,
    error,
    login,
    logout,
    register,
    verifyToken,
    isAuthenticated: !!currentUser,
  };

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
};

export const useAuth = () => useContext(AuthContext);
