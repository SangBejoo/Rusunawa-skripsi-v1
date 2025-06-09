import React, { createContext, useState, useContext, useEffect } from 'react';
import { useNavigate, useLocation, Navigate } from 'react-router-dom';
import { Flex, Spinner, Text } from '@chakra-ui/react';
import tenantAuthService from '../services/tenantAuthService';
import api from '../../utils/api';

// Create the context
const TenantAuthContext = createContext();

export const TenantAuthProvider = ({ children }) => {
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [tenant, setTenant] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [isEmailVerified, setIsEmailVerified] = useState(false);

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
    const token = tenantAuthService.getToken();
    if (!token) {
      setLoading(false);
      return;
    }
    
    setLoading(true);
    
    tenantAuthService.verifyToken({ token })
      .then(data => {
        if (data.valid && data.tenant) {
          setTenant(data.tenant);
          setIsAuthenticated(true);
          
          // Determine verification status primarily from the backend response
          const isVerifiedFromBackend = data.tenant.isVerified === true || data.tenant.user?.isVerified === true;
          const isVerifiedFromStorage = localStorage.getItem('email_verified') === 'true';
          
          // Log verification details for debugging
          console.log("Backend verified status:", isVerifiedFromBackend);
          console.log("Storage verified status:", isVerifiedFromStorage);
          
          // Use either backend or localStorage verification status
          const effectiveVerification = isVerifiedFromBackend || isVerifiedFromStorage;
          
          setIsEmailVerified(effectiveVerification);
          
          // Only update localStorage if backend says verified (don't downgrade)
          if (isVerifiedFromBackend) {
            localStorage.setItem('email_verified', 'true');
          }
        } else {
          // Invalid token, clear everything
          logout();
        }
      })
      .catch(error => {
        console.error("Error verifying token:", error);
        logout();
      })
      .finally(() => {
        setLoading(false);
      });
  }, []);

  // Login function
  const login = async (credentials) => {
    try {
      const response = await tenantAuthService.login(credentials);
      
      if (response.token && response.tenant) {
        setTenant(response.tenant);
        setIsAuthenticated(true);
        
        // Determine verification status primarily from the backend response
        const isVerifiedFromBackend = response.tenant.isVerified || response.tenant.user?.isVerified;
        
        setIsEmailVerified(isVerifiedFromBackend);
        
        if (isVerifiedFromBackend) {
          localStorage.setItem('email_verified', 'true');
        } else {
          // If backend says not verified, remove the flag, regardless of its previous state.
          localStorage.removeItem('email_verified');
        }
        
        return { success: true, isVerified: isVerifiedFromBackend };
      }
      
      return { success: false, error: 'Login failed' };
    } catch (error) {
      console.error('Login error:', error);
      // Check if the error indicates email verification is needed
      const requiresVerification = error.message?.toLowerCase().includes('not verified') || 
                                   error.error?.toLowerCase().includes('not verified');
      return { 
        success: false, 
        error: error.message || error.error || 'Login failed',
        requiresVerification: requiresVerification
      };
    }
  };

  // Logout function
  const logout = () => {
    tenantAuthService.logout();
    setTenant(null);
    setIsAuthenticated(false);
    setIsEmailVerified(false);
    // DON'T clear email_verified from localStorage
    // This allows us to remember verification status across sessions
  };

  // Update tenant information function
  const updateTenant = (updatedTenant) => {
    setTenant(updatedTenant);
    localStorage.setItem('tenant', JSON.stringify(updatedTenant));
  };

  // Verify email function
  const verifyEmail = async (token) => {
    try {
      const response = await tenantAuthService.verifyEmail({ token });
      if (response.status === 'success' || response.success) {
        // Mark as verified in local storage
        localStorage.setItem('email_verified', 'true');
        setIsEmailVerified(true);
        return { success: true };
      }
      return { success: false, error: response.message || 'Verification failed' };
    } catch (error) {
      console.error('Email verification error:', error);
      return { success: false, error: error.message || 'Verification failed' };
    }
  };
  
  // Resend verification email
  const resendVerification = async (email) => {
    try {
      const response = await tenantAuthService.resendVerification({ email });
      return { success: true, message: response.message };
    } catch (error) {
      console.error('Resend verification error:', error);
      return { success: false, error: error.message || 'Failed to resend verification email' };
    }
  };

  // Check email verification status from backend
  const checkEmailVerification = async (tenantId) => {
    try {
      // Make an API call to check verification status directly
      const result = await tenantAuthService.checkEmailVerification(tenantId);
      
      if (result && result.isVerified) {
        setIsEmailVerified(true);
        localStorage.setItem('email_verified', 'true');
        return true;
      } else {
        // Don't update state if it's not verified - trust the backend
        return false;
      }
    } catch (error) {
      console.error("Error checking verification status:", error);
      // Fallback to current state
      return isEmailVerified;
    }
  };

  // Context value
  const contextValue = {
    isAuthenticated,
    tenant,
    loading,
    error,
    isEmailVerified,
    login,
    logout,
    updateTenant,
    verifyEmail,
    resendVerification,
    checkEmailVerification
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

// Modify the VerifiedRoute component to check localStorage as backup
export const VerifiedRoute = ({ children }) => {
  const { isAuthenticated, tenant, isEmailVerified, loading } = useTenantAuth();
  const navigate = useNavigate();
  const location = useLocation();

  // Additionally check localStorage to prevent verification loops
  const storedVerificationState = localStorage.getItem('email_verified') === 'true';
  const effectiveVerificationStatus = isEmailVerified || storedVerificationState;

  useEffect(() => {
    if (!loading && isAuthenticated && !effectiveVerificationStatus) {
      navigate('/tenant/verification-prompt', { state: { from: location } });
    }
  }, [loading, isAuthenticated, effectiveVerificationStatus, navigate, location]);

  // Show loading spinner while checking auth status
  if (loading) {
    return (
      <Flex 
        height="100vh"
        width="100%"
        justifyContent="center"
        alignItems="center"
        flexDirection="column"
      >
        <Spinner size="xl" color="brand.500" thickness="4px" />
        <Text mt={4} fontSize="lg">Loading...</Text>
      </Flex>
    );
  }

  // Redirect to login if not authenticated
  if (!isAuthenticated) {
    return <Navigate to="/tenant/login" state={{ from: location }} replace />;
  }

  // User is authenticated and verified, show the protected content
  if (effectiveVerificationStatus) {
    return children;
  }

  // Otherwise redirect to verification prompt
  return <Navigate to="/tenant/verification-prompt" state={{ from: location }} replace />;
};
