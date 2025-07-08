# Alur Login & Autentikasi Penyewa - Detail Implementation

## Overview
Sistem autentikasi menggunakan JWT (JSON Web Token) dengan refresh token mechanism, role-based access control, dan session management yang secure.

## 1. Frontend Login Implementation

### A. Login Form Component
```javascript
// src/tenant/pages/auth/Login.jsx
import React, { useState } from 'react';
import { useForm } from 'react-hook-form';
import { yupResolver } from '@hookform/resolvers/yup';
import * as yup from 'yup';
import { Link, useNavigate, useLocation } from 'react-router-dom';
import { toast } from 'react-toastify';
import { useTenantAuth } from '../../context/tenantAuthContext';

const validationSchema = yup.object({
  email: yup
    .string()
    .email('Format email tidak valid')
    .required('Email wajib diisi'),
  password: yup
    .string()
    .min(6, 'Password minimal 6 karakter')
    .required('Password wajib diisi'),
});

const Login = () => {
  const [isLoading, setIsLoading] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const { login } = useTenantAuth();
  const navigate = useNavigate();
  const location = useLocation();

  const { register, handleSubmit, formState: { errors } } = useForm({
    resolver: yupResolver(validationSchema)
  });

  // Redirect destination setelah login
  const from = location.state?.from?.pathname || '/tenant/dashboard';

  const onSubmit = async (data) => {
    setIsLoading(true);
    
    try {
      const response = await login(data.email, data.password);
      
      if (response.success) {
        toast.success('Login berhasil!');
        
        // Check if email verified
        if (!response.user.is_verified) {
          toast.warning('Email belum diverifikasi. Silakan cek email Anda.');
          navigate('/tenant/verification-prompt');
          return;
        }
        
        // Redirect to intended page or dashboard
        navigate(from, { replace: true });
      }
    } catch (error) {
      const errorMessage = error.response?.data?.message || 'Login gagal';
      toast.error(errorMessage);
      
      // Handle specific error cases
      if (error.response?.status === 401) {
        if (error.response?.data?.code === 'EMAIL_NOT_VERIFIED') {
          navigate('/tenant/verification-prompt');
        }
      }
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-gray-50 flex flex-col justify-center py-12 sm:px-6 lg:px-8">
      <div className="sm:mx-auto sm:w-full sm:max-w-md">
        <div className="flex justify-center">
          <h1 className="text-3xl font-bold text-indigo-600">🏠 Rusunawa</h1>
        </div>
        <h2 className="mt-6 text-center text-3xl font-extrabold text-gray-900">
          Masuk ke Akun Anda
        </h2>
        <p className="mt-2 text-center text-sm text-gray-600">
          Atau{' '}
          <Link
            to="/tenant/register"
            className="font-medium text-indigo-600 hover:text-indigo-500"
          >
            buat akun baru
          </Link>
        </p>
      </div>

      <div className="mt-8 sm:mx-auto sm:w-full sm:max-w-md">
        <div className="bg-white py-8 px-4 shadow sm:rounded-lg sm:px-10">
          <form onSubmit={handleSubmit(onSubmit)} className="space-y-6">
            {/* Email Field */}
            <div>
              <label htmlFor="email" className="block text-sm font-medium text-gray-700">
                Email
              </label>
              <div className="mt-1">
                <input
                  {...register('email')}
                  type="email"
                  autoComplete="email"
                  className={`appearance-none block w-full px-3 py-2 border rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm ${
                    errors.email ? 'border-red-300' : 'border-gray-300'
                  }`}
                  placeholder="Masukkan email Anda"
                />
                {errors.email && (
                  <p className="mt-1 text-sm text-red-600">{errors.email.message}</p>
                )}
              </div>
            </div>

            {/* Password Field */}
            <div>
              <label htmlFor="password" className="block text-sm font-medium text-gray-700">
                Password
              </label>
              <div className="mt-1 relative">
                <input
                  {...register('password')}
                  type={showPassword ? 'text' : 'password'}
                  autoComplete="current-password"
                  className={`appearance-none block w-full px-3 py-2 border rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm pr-10 ${
                    errors.password ? 'border-red-300' : 'border-gray-300'
                  }`}
                  placeholder="Masukkan password Anda"
                />
                <button
                  type="button"
                  className="absolute inset-y-0 right-0 pr-3 flex items-center"
                  onClick={() => setShowPassword(!showPassword)}
                >
                  {showPassword ? (
                    <svg className="h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13.875 18.825A10.05 10.05 0 0112 19c-4.478 0-8.268-2.943-9.543-7a9.97 9.97 0 011.563-3.029m5.858.908a3 3 0 114.243 4.243M9.878 9.878l4.242 4.242M9.878 9.878L3 3m6.878 6.878L21 21" />
                    </svg>
                  ) : (
                    <svg className="h-5 w-5 text-gray-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                    </svg>
                  )}
                </button>
                {errors.password && (
                  <p className="mt-1 text-sm text-red-600">{errors.password.message}</p>
                )}
              </div>
            </div>

            {/* Remember Me & Forgot Password */}
            <div className="flex items-center justify-between">
              <div className="flex items-center">
                <input
                  id="remember-me"
                  name="remember-me"
                  type="checkbox"
                  className="h-4 w-4 text-indigo-600 focus:ring-indigo-500 border-gray-300 rounded"
                />
                <label htmlFor="remember-me" className="ml-2 block text-sm text-gray-900">
                  Ingat saya
                </label>
              </div>

              <div className="text-sm">
                <Link
                  to="/tenant/forgot-password"
                  className="font-medium text-indigo-600 hover:text-indigo-500"
                >
                  Lupa password?
                </Link>
              </div>
            </div>

            {/* Submit Button */}
            <div>
              <button
                type="submit"
                disabled={isLoading}
                className={`group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 ${
                  isLoading 
                    ? 'bg-indigo-400 cursor-not-allowed' 
                    : 'bg-indigo-600 hover:bg-indigo-700'
                }`}
              >
                {isLoading ? (
                  <>
                    <svg className="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                      <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                      <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                    </svg>
                    Memproses...
                  </>
                ) : (
                  'Masuk'
                )}
              </button>
            </div>
          </form>

          {/* Additional Links */}
          <div className="mt-6">
            <div className="relative">
              <div className="absolute inset-0 flex items-center">
                <div className="w-full border-t border-gray-300" />
              </div>
              <div className="relative flex justify-center text-sm">
                <span className="px-2 bg-white text-gray-500">Belum punya akun?</span>
              </div>
            </div>

            <div className="mt-6">
              <Link
                to="/tenant/register"
                className="w-full flex justify-center py-2 px-4 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
              >
                Daftar Sekarang
              </Link>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default Login;
```

### B. Authentication Context
```javascript
// src/tenant/context/tenantAuthContext.jsx
import React, { createContext, useContext, useReducer, useEffect } from 'react';
import api from '../services/api';
import { toast } from 'react-toastify';

const TenantAuthContext = createContext();

// Auth states
const AUTH_ACTIONS = {
  LOGIN_START: 'LOGIN_START',
  LOGIN_SUCCESS: 'LOGIN_SUCCESS',
  LOGIN_FAILURE: 'LOGIN_FAILURE',
  LOGOUT: 'LOGOUT',
  SET_USER: 'SET_USER',
  REFRESH_TOKEN: 'REFRESH_TOKEN',
  CLEAR_ERROR: 'CLEAR_ERROR'
};

const initialState = {
  user: null,
  token: localStorage.getItem('authToken'),
  refreshToken: localStorage.getItem('refreshToken'),
  isAuthenticated: false,
  isLoading: false,
  error: null
};

// Auth reducer
const authReducer = (state, action) => {
  switch (action.type) {
    case AUTH_ACTIONS.LOGIN_START:
      return {
        ...state,
        isLoading: true,
        error: null
      };
    
    case AUTH_ACTIONS.LOGIN_SUCCESS:
      return {
        ...state,
        user: action.payload.user,
        token: action.payload.token,
        refreshToken: action.payload.refreshToken,
        isAuthenticated: true,
        isLoading: false,
        error: null
      };
    
    case AUTH_ACTIONS.LOGIN_FAILURE:
      return {
        ...state,
        user: null,
        token: null,
        refreshToken: null,
        isAuthenticated: false,
        isLoading: false,
        error: action.payload
      };
    
    case AUTH_ACTIONS.LOGOUT:
      return {
        ...state,
        user: null,
        token: null,
        refreshToken: null,
        isAuthenticated: false,
        isLoading: false,
        error: null
      };
    
    case AUTH_ACTIONS.SET_USER:
      return {
        ...state,
        user: action.payload,
        isAuthenticated: true
      };
    
    case AUTH_ACTIONS.REFRESH_TOKEN:
      return {
        ...state,
        token: action.payload.token,
        refreshToken: action.payload.refreshToken
      };
    
    case AUTH_ACTIONS.CLEAR_ERROR:
      return {
        ...state,
        error: null
      };
    
    default:
      return state;
  }
};

export const TenantAuthProvider = ({ children }) => {
  const [state, dispatch] = useReducer(authReducer, initialState);

  // Check authentication on app load
  useEffect(() => {
    const token = localStorage.getItem('authToken');
    if (token) {
      validateToken(token);
    }
  }, []);

  // Setup axios interceptors
  useEffect(() => {
    const requestInterceptor = api.interceptors.request.use(
      (config) => {
        if (state.token) {
          config.headers.Authorization = `Bearer ${state.token}`;
        }
        return config;
      },
      (error) => Promise.reject(error)
    );

    const responseInterceptor = api.interceptors.response.use(
      (response) => response,
      async (error) => {
        const originalRequest = error.config;

        if (error.response?.status === 401 && !originalRequest._retry) {
          originalRequest._retry = true;

          try {
            await refreshToken();
            return api(originalRequest);
          } catch (refreshError) {
            logout();
            return Promise.reject(refreshError);
          }
        }

        return Promise.reject(error);
      }
    );

    return () => {
      api.interceptors.request.eject(requestInterceptor);
      api.interceptors.response.eject(responseInterceptor);
    };
  }, [state.token]);

  const validateToken = async (token) => {
    try {
      const response = await api.get('/auth/validate', {
        headers: { Authorization: `Bearer ${token}` }
      });

      if (response.data.success) {
        dispatch({
          type: AUTH_ACTIONS.SET_USER,
          payload: response.data.user
        });
      } else {
        logout();
      }
    } catch (error) {
      console.error('Token validation failed:', error);
      logout();
    }
  };

  const login = async (email, password) => {
    dispatch({ type: AUTH_ACTIONS.LOGIN_START });

    try {
      const response = await api.post('/auth/login', { email, password });
      
      const { user, token, refreshToken } = response.data;

      // Store tokens
      localStorage.setItem('authToken', token);
      localStorage.setItem('refreshToken', refreshToken);

      // Update state
      dispatch({
        type: AUTH_ACTIONS.LOGIN_SUCCESS,
        payload: { user, token, refreshToken }
      });

      return { success: true, user };
    } catch (error) {
      const errorMessage = error.response?.data?.message || 'Login gagal';
      
      dispatch({
        type: AUTH_ACTIONS.LOGIN_FAILURE,
        payload: errorMessage
      });

      throw error;
    }
  };

  const refreshToken = async () => {
    try {
      const currentRefreshToken = localStorage.getItem('refreshToken');
      
      if (!currentRefreshToken) {
        throw new Error('No refresh token available');
      }

      const response = await api.post('/auth/refresh', {
        refresh_token: currentRefreshToken
      });

      const { token, refreshToken: newRefreshToken } = response.data;

      // Update stored tokens
      localStorage.setItem('authToken', token);
      localStorage.setItem('refreshToken', newRefreshToken);

      // Update state
      dispatch({
        type: AUTH_ACTIONS.REFRESH_TOKEN,
        payload: { token, refreshToken: newRefreshToken }
      });

      return token;
    } catch (error) {
      console.error('Token refresh failed:', error);
      logout();
      throw error;
    }
  };

  const logout = async () => {
    try {
      // Call logout endpoint to invalidate tokens on server
      if (state.token) {
        await api.post('/auth/logout', {}, {
          headers: { Authorization: `Bearer ${state.token}` }
        });
      }
    } catch (error) {
      console.error('Logout endpoint failed:', error);
    } finally {
      // Clear local storage and state regardless of API call result
      localStorage.removeItem('authToken');
      localStorage.removeItem('refreshToken');
      
      dispatch({ type: AUTH_ACTIONS.LOGOUT });
      
      toast.info('Anda telah logout');
    }
  };

  const updateUser = (userData) => {
    dispatch({
      type: AUTH_ACTIONS.SET_USER,
      payload: { ...state.user, ...userData }
    });
  };

  const clearError = () => {
    dispatch({ type: AUTH_ACTIONS.CLEAR_ERROR });
  };

  const value = {
    ...state,
    login,
    logout,
    refreshToken,
    updateUser,
    clearError
  };

  return (
    <TenantAuthContext.Provider value={value}>
      {children}
    </TenantAuthContext.Provider>
  );
};

export const useTenantAuth = () => {
  const context = useContext(TenantAuthContext);
  if (!context) {
    throw new Error('useTenantAuth must be used within a TenantAuthProvider');
  }
  return context;
};
```

## 2. Backend Authentication Implementation

### A. JWT Service
```go
// internal/service/jwt_service.go
package service

import (
    "errors"
    "fmt"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/your-project/internal/config"
)

type JWTService struct {
    secretKey      []byte
    refreshKey     []byte
    tokenDuration  time.Duration
    refreshDuration time.Duration
}

type Claims struct {
    UserID     int    `json:"user_id"`
    TenantID   int    `json:"tenant_id"`
    Email      string `json:"email"`
    Role       string `json:"role"`
    TenantType string `json:"tenant_type"`
    IsVerified bool   `json:"is_verified"`
    jwt.RegisteredClaims
}

type RefreshClaims struct {
    UserID   int    `json:"user_id"`
    TenantID int    `json:"tenant_id"`
    TokenID  string `json:"token_id"` // For token blacklisting
    jwt.RegisteredClaims
}

func NewJWTService(cfg *config.Config) *JWTService {
    return &JWTService{
        secretKey:       []byte(cfg.JWT.SecretKey),
        refreshKey:      []byte(cfg.JWT.RefreshKey),
        tokenDuration:   time.Duration(cfg.JWT.TokenDuration) * time.Hour,
        refreshDuration: time.Duration(cfg.JWT.RefreshDuration) * time.Hour * 24, // Days
    }
}

func (j *JWTService) GenerateTokenPair(userID, tenantID int, email, role, tenantType string, isVerified bool) (string, string, error) {
    // Generate access token
    accessToken, err := j.GenerateAccessToken(userID, tenantID, email, role, tenantType, isVerified)
    if err != nil {
        return "", "", fmt.Errorf("failed to generate access token: %w", err)
    }

    // Generate refresh token
    refreshToken, err := j.GenerateRefreshToken(userID, tenantID)
    if err != nil {
        return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
    }

    return accessToken, refreshToken, nil
}

func (j *JWTService) GenerateAccessToken(userID, tenantID int, email, role, tenantType string, isVerified bool) (string, error) {
    now := time.Now()
    claims := &Claims{
        UserID:     userID,
        TenantID:   tenantID,
        Email:      email,
        Role:       role,
        TenantType: tenantType,
        IsVerified: isVerified,
        RegisteredClaims: jwt.RegisteredClaims{
            IssuedAt:  jwt.NewNumericDate(now),
            ExpiresAt: jwt.NewNumericDate(now.Add(j.tokenDuration)),
            NotBefore: jwt.NewNumericDate(now),
            Issuer:    "rusunawa-api",
            Subject:   fmt.Sprintf("user:%d", userID),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(j.secretKey)
}

func (j *JWTService) GenerateRefreshToken(userID, tenantID int) (string, error) {
    now := time.Now()
    tokenID := fmt.Sprintf("%d_%d_%d", userID, tenantID, now.Unix())
    
    claims := &RefreshClaims{
        UserID:   userID,
        TenantID: tenantID,
        TokenID:  tokenID,
        RegisteredClaims: jwt.RegisteredClaims{
            IssuedAt:  jwt.NewNumericDate(now),
            ExpiresAt: jwt.NewNumericDate(now.Add(j.refreshDuration)),
            NotBefore: jwt.NewNumericDate(now),
            Issuer:    "rusunawa-api",
            Subject:   fmt.Sprintf("refresh:%d", userID),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(j.refreshKey)
}

func (j *JWTService) ValidateAccessToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return j.secretKey, nil
    })

    if err != nil {
        return nil, fmt.Errorf("failed to parse token: %w", err)
    }

    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }

    return nil, errors.New("invalid token")
}

func (j *JWTService) ValidateRefreshToken(tokenString string) (*RefreshClaims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &RefreshClaims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return j.refreshKey, nil
    })

    if err != nil {
        return nil, fmt.Errorf("failed to parse refresh token: %w", err)
    }

    if claims, ok := token.Claims.(*RefreshClaims); ok && token.Valid {
        return claims, nil
    }

    return nil, errors.New("invalid refresh token")
}

func (j *JWTService) ExtractTokenFromHeader(authHeader string) (string, error) {
    if authHeader == "" {
        return "", errors.New("authorization header is required")
    }

    const bearerPrefix = "Bearer "
    if !strings.HasPrefix(authHeader, bearerPrefix) {
        return "", errors.New("authorization header must start with Bearer")
    }

    return strings.TrimPrefix(authHeader, bearerPrefix), nil
}
```

### B. Authentication Handler
```go
// internal/handler/auth_handler.go
package handler

import (
    "context"
    "encoding/json"
    "net/http"
    "time"

    "github.com/your-project/internal/service"
    "github.com/your-project/internal/util"
    "golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
    authService service.AuthService
    jwtService  service.JWTService
    logger      util.Logger
}

type LoginRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=6"`
}

type LoginResponse struct {
    Success      bool        `json:"success"`
    Message      string      `json:"message"`
    User         interface{} `json:"user"`
    Token        string      `json:"token"`
    RefreshToken string      `json:"refresh_token"`
    ExpiresIn    int64       `json:"expires_in"`
}

func NewAuthHandler(authService service.AuthService, jwtService service.JWTService, logger util.Logger) *AuthHandler {
    return &AuthHandler{
        authService: authService,
        jwtService:  jwtService,
        logger:      logger,
    }
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    var req LoginRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        util.ErrorResponse(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    // Validate input
    if err := util.ValidateStruct(&req); err != nil {
        util.ErrorResponse(w, err.Error(), http.StatusBadRequest)
        return
    }

    // Get user by email
    user, err := h.authService.GetUserByEmail(ctx, req.Email)
    if err != nil {
        h.logger.Error("Error getting user by email", err)
        util.ErrorResponse(w, "Invalid email atau password", http.StatusUnauthorized)
        return
    }

    // Verify password
    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
        h.logger.Info("Invalid password attempt", map[string]interface{}{
            "email": req.Email,
            "ip":    r.RemoteAddr,
        })
        util.ErrorResponse(w, "Invalid email atau password", http.StatusUnauthorized)
        return
    }

    // Check if user is a tenant
    tenant, err := h.authService.GetTenantByUserID(ctx, user.UserID)
    if err != nil {
        h.logger.Error("Error getting tenant info", err)
        util.ErrorResponse(w, "User is not a tenant", http.StatusForbidden)
        return
    }

    // Check if email is verified
    if !tenant.IsVerified {
        util.ErrorResponse(w, "Email belum diverifikasi", http.StatusUnauthorized, map[string]interface{}{
            "code": "EMAIL_NOT_VERIFIED",
            "email": user.Email,
        })
        return
    }

    // Generate JWT tokens
    accessToken, refreshToken, err := h.jwtService.GenerateTokenPair(
        user.UserID,
        tenant.TenantID,
        user.Email,
        user.Role,
        tenant.TenantType,
        tenant.IsVerified,
    )
    if err != nil {
        h.logger.Error("Error generating JWT tokens", err)
        util.ErrorResponse(w, "Failed to generate authentication tokens", http.StatusInternalServerError)
        return
    }

    // Update last login
    if err := h.authService.UpdateLastLogin(ctx, user.UserID); err != nil {
        h.logger.Error("Error updating last login", err)
    }

    // Log successful login
    h.logger.Info("Successful login", map[string]interface{}{
        "user_id":   user.UserID,
        "tenant_id": tenant.TenantID,
        "email":     user.Email,
        "ip":        r.RemoteAddr,
    })

    // Prepare user response (exclude sensitive data)
    userResponse := map[string]interface{}{
        "user_id":     user.UserID,
        "tenant_id":   tenant.TenantID,
        "email":       user.Email,
        "full_name":   tenant.FullName,
        "phone":       tenant.Phone,
        "tenant_type": tenant.TenantType,
        "is_verified": tenant.IsVerified,
        "role":        user.Role,
    }

    response := LoginResponse{
        Success:      true,
        Message:      "Login berhasil",
        User:         userResponse,
        Token:        accessToken,
        RefreshToken: refreshToken,
        ExpiresIn:    time.Now().Add(24 * time.Hour).Unix(), // 24 hours
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(response)
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    var req struct {
        RefreshToken string `json:"refresh_token" validate:"required"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        util.ErrorResponse(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    // Validate refresh token
    claims, err := h.jwtService.ValidateRefreshToken(req.RefreshToken)
    if err != nil {
        util.ErrorResponse(w, "Invalid refresh token", http.StatusUnauthorized)
        return
    }

    // Check if refresh token is blacklisted
    if blacklisted, err := h.authService.IsRefreshTokenBlacklisted(ctx, claims.TokenID); err != nil {
        h.logger.Error("Error checking token blacklist", err)
        util.ErrorResponse(w, "Internal server error", http.StatusInternalServerError)
        return
    } else if blacklisted {
        util.ErrorResponse(w, "Refresh token has been revoked", http.StatusUnauthorized)
        return
    }

    // Get user and tenant info
    user, err := h.authService.GetUserByID(ctx, claims.UserID)
    if err != nil {
        h.logger.Error("Error getting user for token refresh", err)
        util.ErrorResponse(w, "User not found", http.StatusUnauthorized)
        return
    }

    tenant, err := h.authService.GetTenantByUserID(ctx, claims.UserID)
    if err != nil {
        h.logger.Error("Error getting tenant for token refresh", err)
        util.ErrorResponse(w, "Tenant not found", http.StatusUnauthorized)
        return
    }

    // Generate new token pair
    newAccessToken, newRefreshToken, err := h.jwtService.GenerateTokenPair(
        user.UserID,
        tenant.TenantID,
        user.Email,
        user.Role,
        tenant.TenantType,
        tenant.IsVerified,
    )
    if err != nil {
        h.logger.Error("Error generating new tokens", err)
        util.ErrorResponse(w, "Failed to refresh tokens", http.StatusInternalServerError)
        return
    }

    // Blacklist old refresh token
    if err := h.authService.BlacklistRefreshToken(ctx, claims.TokenID); err != nil {
        h.logger.Error("Error blacklisting old refresh token", err)
    }

    response := map[string]interface{}{
        "success":       true,
        "message":       "Token refreshed successfully",
        "token":         newAccessToken,
        "refresh_token": newRefreshToken,
        "expires_in":    time.Now().Add(24 * time.Hour).Unix(),
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(response)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    // Get user info from context (set by middleware)
    userID, exists := ctx.Value("user_id").(int)
    if !exists {
        util.ErrorResponse(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    // Get refresh token from request body
    var req struct {
        RefreshToken string `json:"refresh_token"`
    }
    json.NewDecoder(r.Body).Decode(&req)

    // If refresh token provided, blacklist it
    if req.RefreshToken != "" {
        if claims, err := h.jwtService.ValidateRefreshToken(req.RefreshToken); err == nil {
            if err := h.authService.BlacklistRefreshToken(ctx, claims.TokenID); err != nil {
                h.logger.Error("Error blacklisting refresh token on logout", err)
            }
        }
    }

    // Log logout
    h.logger.Info("User logout", map[string]interface{}{
        "user_id": userID,
        "ip":      r.RemoteAddr,
    })

    response := map[string]interface{}{
        "success": true,
        "message": "Logout berhasil",
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(response)
}

func (h *AuthHandler) ValidateToken(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    // Get user info from context (set by middleware)
    userID, exists := ctx.Value("user_id").(int)
    if !exists {
        util.ErrorResponse(w, "Unauthorized", http.StatusUnauthorized)
        return
    }

    // Get fresh user data
    user, err := h.authService.GetUserByID(ctx, userID)
    if err != nil {
        util.ErrorResponse(w, "User not found", http.StatusUnauthorized)
        return
    }

    tenant, err := h.authService.GetTenantByUserID(ctx, userID)
    if err != nil {
        util.ErrorResponse(w, "Tenant not found", http.StatusUnauthorized)
        return
    }

    userResponse := map[string]interface{}{
        "user_id":     user.UserID,
        "tenant_id":   tenant.TenantID,
        "email":       user.Email,
        "full_name":   tenant.FullName,
        "phone":       tenant.Phone,
        "tenant_type": tenant.TenantType,
        "is_verified": tenant.IsVerified,
        "role":        user.Role,
    }

    response := map[string]interface{}{
        "success": true,
        "user":    userResponse,
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(response)
}
```

## 3. Authentication Middleware

### A. JWT Middleware
```go
// internal/middleware/auth_middleware.go
package middleware

import (
    "context"
    "net/http"
    "strings"

    "github.com/your-project/internal/service"
    "github.com/your-project/internal/util"
)

type AuthMiddleware struct {
    jwtService service.JWTService
    logger     util.Logger
}

func NewAuthMiddleware(jwtService service.JWTService, logger util.Logger) *AuthMiddleware {
    return &AuthMiddleware{
        jwtService: jwtService,
        logger:     logger,
    }
}

func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Get authorization header
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" {
            util.ErrorResponse(w, "Authorization header required", http.StatusUnauthorized)
            return
        }

        // Extract token from header
        token, err := m.jwtService.ExtractTokenFromHeader(authHeader)
        if err != nil {
            util.ErrorResponse(w, err.Error(), http.StatusUnauthorized)
            return
        }

        // Validate token
        claims, err := m.jwtService.ValidateAccessToken(token)
        if err != nil {
            m.logger.Error("Token validation failed", err)
            util.ErrorResponse(w, "Invalid or expired token", http.StatusUnauthorized)
            return
        }

        // Add user info to context
        ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
        ctx = context.WithValue(ctx, "tenant_id", claims.TenantID)
        ctx = context.WithValue(ctx, "email", claims.Email)
        ctx = context.WithValue(ctx, "role", claims.Role)
        ctx = context.WithValue(ctx, "tenant_type", claims.TenantType)
        ctx = context.WithValue(ctx, "is_verified", claims.IsVerified)

        // Continue to next handler
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

func (m *AuthMiddleware) RequireVerifiedEmail(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        isVerified, exists := r.Context().Value("is_verified").(bool)
        if !exists || !isVerified {
            util.ErrorResponse(w, "Email verification required", http.StatusForbidden, map[string]interface{}{
                "code": "EMAIL_NOT_VERIFIED",
            })
            return
        }

        next.ServeHTTP(w, r)
    })
}

func (m *AuthMiddleware) RequireRole(roles ...string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            userRole, exists := r.Context().Value("role").(string)
            if !exists {
                util.ErrorResponse(w, "Role information not found", http.StatusForbidden)
                return
            }

            // Check if user has required role
            hasRole := false
            for _, role := range roles {
                if userRole == role {
                    hasRole = true
                    break
                }
            }

            if !hasRole {
                util.ErrorResponse(w, "Insufficient permissions", http.StatusForbidden)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}

func (m *AuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        authHeader := r.Header.Get("Authorization")
        
        if authHeader != "" {
            token, err := m.jwtService.ExtractTokenFromHeader(authHeader)
            if err == nil {
                if claims, err := m.jwtService.ValidateAccessToken(token); err == nil {
                    ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
                    ctx = context.WithValue(ctx, "tenant_id", claims.TenantID)
                    ctx = context.WithValue(ctx, "email", claims.Email)
                    ctx = context.WithValue(ctx, "role", claims.Role)
                    ctx = context.WithValue(ctx, "tenant_type", claims.TenantType)
                    ctx = context.WithValue(ctx, "is_verified", claims.IsVerified)
                    r = r.WithContext(ctx)
                }
            }
        }

        next.ServeHTTP(w, r)
    })
}
```

## 4. Database Schema untuk Authentication

### A. User Sessions & Token Blacklist
```sql
-- Tabel untuk tracking user sessions
CREATE TABLE user_sessions (
    session_id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(user_id),
    ip_address INET,
    user_agent TEXT,
    login_at TIMESTAMPTZ DEFAULT NOW(),
    last_activity TIMESTAMPTZ DEFAULT NOW(),
    is_active BOOLEAN DEFAULT TRUE,
    expires_at TIMESTAMPTZ,
    
    INDEX idx_user_sessions_user_id (user_id),
    INDEX idx_user_sessions_active (user_id, is_active),
    INDEX idx_user_sessions_expires (expires_at)
);

-- Tabel untuk blacklisted refresh tokens
CREATE TABLE blacklisted_tokens (
    id SERIAL PRIMARY KEY,
    token_id VARCHAR(255) UNIQUE NOT NULL,
    user_id INTEGER REFERENCES users(user_id),
    blacklisted_at TIMESTAMPTZ DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    reason VARCHAR(100), -- logout, security_breach, expired
    
    INDEX idx_blacklisted_tokens_token_id (token_id),
    INDEX idx_blacklisted_tokens_user_id (user_id),
    INDEX idx_blacklisted_tokens_expires (expires_at)
);

-- Cleanup expired blacklisted tokens (run periodically)
CREATE OR REPLACE FUNCTION cleanup_expired_blacklisted_tokens()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM blacklisted_tokens 
    WHERE expires_at < NOW();
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Cleanup expired sessions (run periodically)
CREATE OR REPLACE FUNCTION cleanup_expired_sessions()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    UPDATE user_sessions 
    SET is_active = false 
    WHERE expires_at < NOW() AND is_active = true;
    
    DELETE FROM user_sessions 
    WHERE expires_at < NOW() - INTERVAL '30 days';
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;
```

### B. Login Attempts & Security
```sql
-- Tabel untuk tracking login attempts (brute force protection)
CREATE TABLE login_attempts (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255),
    ip_address INET,
    success BOOLEAN DEFAULT FALSE,
    attempted_at TIMESTAMPTZ DEFAULT NOW(),
    user_agent TEXT,
    
    INDEX idx_login_attempts_email (email, attempted_at),
    INDEX idx_login_attempts_ip (ip_address, attempted_at),
    INDEX idx_login_attempts_time (attempted_at)
);

-- Function untuk check failed login attempts
CREATE OR REPLACE FUNCTION get_failed_login_attempts(
    p_email VARCHAR(255), 
    p_ip_address INET, 
    p_time_window INTERVAL DEFAULT '15 minutes'
)
RETURNS INTEGER AS $$
BEGIN
    RETURN (
        SELECT COUNT(*) 
        FROM login_attempts 
        WHERE (email = p_email OR ip_address = p_ip_address)
        AND success = false 
        AND attempted_at > NOW() - p_time_window
    );
END;
$$ LANGUAGE plpgsql;

-- Cleanup old login attempts (run daily)
CREATE OR REPLACE FUNCTION cleanup_old_login_attempts()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM login_attempts 
    WHERE attempted_at < NOW() - INTERVAL '30 days';
    
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;
```

## 5. Frontend Protected Routes

### A. Protected Route Component
```javascript
// src/tenant/components/ProtectedRoute.jsx
import React from 'react';
import { Navigate, useLocation } from 'react-router-dom';
import { useTenantAuth } from '../context/tenantAuthContext';
import LoadingSpinner from './LoadingSpinner';

const ProtectedRoute = ({ 
  children, 
  requireVerification = true,
  fallbackPath = '/tenant/login' 
}) => {
  const { isAuthenticated, user, isLoading } = useTenantAuth();
  const location = useLocation();

  // Show loading while checking authentication
  if (isLoading) {
    return <LoadingSpinner />;
  }

  // Redirect to login if not authenticated
  if (!isAuthenticated) {
    return <Navigate to={fallbackPath} state={{ from: location }} replace />;
  }

  // Check email verification if required
  if (requireVerification && user && !user.is_verified) {
    return <Navigate to="/tenant/verification-prompt" replace />;
  }

  return children;
};

// Higher-order component for specific protection needs
export const withAuthProtection = (Component, options = {}) => {
  return (props) => (
    <ProtectedRoute {...options}>
      <Component {...props} />
    </ProtectedRoute>
  );
};

// Role-based protection
export const RequireRole = ({ children, roles = [], fallback = null }) => {
  const { user } = useTenantAuth();
  
  if (!user || !roles.includes(user.role)) {
    return fallback || <div className="text-center p-8">
      <h2 className="text-xl font-semibold text-gray-900">Access Denied</h2>
      <p className="text-gray-600 mt-2">You don't have permission to access this page.</p>
    </div>;
  }
  
  return children;
};

export default ProtectedRoute;
```

### B. Route Configuration
```javascript
// src/tenant/tenantRoutes.jsx - Updated with proper protection
import React from 'react';
import { Routes, Route, Navigate } from 'react-router-dom';
import ProtectedRoute, { RequireRole } from './components/ProtectedRoute';

const TenantRoutes = () => {
  return (
    <Routes>
      {/* Public Routes */}
      <Route path="/" element={<TenantHome />} />
      <Route path="/rooms" element={<RoomsList />} />
      <Route path="/rooms/:roomId" element={<RoomDetail />} />
      
      {/* Auth Routes */}
      <Route path="/login" element={<Login />} />
      <Route path="/register" element={<Register />} />
      <Route path="/forgot-password" element={<ForgotPassword />} />
      <Route path="/email-verification" element={<EmailVerification />} />
      <Route path="/verification-prompt" element={<VerificationPrompt />} />

      {/* Protected Routes - Require Authentication */}
      <Route path="/dashboard" element={
        <ProtectedRoute>
          <TenantDashboard />
        </ProtectedRoute>
      } />

      <Route path="/profile" element={
        <ProtectedRoute>
          <Profile />
        </ProtectedRoute>
      } />

      {/* Protected Routes - Require Email Verification */}
      <Route path="/bookings/*" element={
        <ProtectedRoute requireVerification={true}>
          <Routes>
            <Route index element={<EnhancedBookingsList />} />
            <Route path=":bookingId" element={<BookingDetail />} />
            <Route path=":bookingId/check-in" element={<CheckInPage />} />
            <Route path=":bookingId/payment" element={<PaymentProcess />} />
          </Routes>
        </ProtectedRoute>
      } />

      <Route path="/rooms/:roomId/book" element={
        <ProtectedRoute requireVerification={true}>
          <DynamicRoomBooking />
        </ProtectedRoute>
      } />

      {/* Other protected routes... */}
      
      <Route path="*" element={<Navigate to="/tenant" replace />} />
    </Routes>
  );
};

export default TenantRoutes;
```

## 6. Security Features

### A. Rate Limiting (Backend)
```go
// internal/middleware/rate_limit_middleware.go
package middleware

import (
    "fmt"
    "net/http"
    "sync"
    "time"

    "golang.org/x/time/rate"
)

type RateLimiter struct {
    visitors map[string]*rate.Limiter
    mu       sync.RWMutex
    rate     rate.Limit
    burst    int
    cleanup  time.Duration
}

func NewRateLimiter(requestsPerMinute int, burst int) *RateLimiter {
    rl := &RateLimiter{
        visitors: make(map[string]*rate.Limiter),
        rate:     rate.Limit(requestsPerMinute) / 60, // per second
        burst:    burst,
        cleanup:  time.Minute * 5,
    }

    // Cleanup routine
    go rl.cleanupRoutine()
    
    return rl
}

func (rl *RateLimiter) getLimiter(ip string) *rate.Limiter {
    rl.mu.Lock()
    defer rl.mu.Unlock()

    limiter, exists := rl.visitors[ip]
    if !exists {
        limiter = rate.NewLimiter(rl.rate, rl.burst)
        rl.visitors[ip] = limiter
    }

    return limiter
}

func (rl *RateLimiter) cleanupRoutine() {
    ticker := time.NewTicker(rl.cleanup)
    defer ticker.Stop()

    for range ticker.C {
        rl.mu.Lock()
        for ip, limiter := range rl.visitors {
            if time.Since(limiter.LastAllowed()) > rl.cleanup {
                delete(rl.visitors, ip)
            }
        }
        rl.mu.Unlock()
    }
}

func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        ip := getRealIP(r)
        limiter := rl.getLimiter(ip)

        if !limiter.Allow() {
            http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
            return
        }

        next.ServeHTTP(w, r)
    })
}

func getRealIP(r *http.Request) string {
    // Check X-Forwarded-For header
    xff := r.Header.Get("X-Forwarded-For")
    if xff != "" {
        return strings.Split(xff, ",")[0]
    }

    // Check X-Real-IP header
    xri := r.Header.Get("X-Real-IP")
    if xri != "" {
        return xri
    }

    // Fall back to RemoteAddr
    return strings.Split(r.RemoteAddr, ":")[0]
}
```

### B. Brute Force Protection
```go
// internal/service/security_service.go
package service

import (
    "context"
    "fmt"
    "time"
)

type SecurityService struct {
    db *sql.DB
}

func NewSecurityService(db *sql.DB) *SecurityService {
    return &SecurityService{db: db}
}

func (s *SecurityService) RecordLoginAttempt(ctx context.Context, email, ipAddress, userAgent string, success bool) error {
    query := `
        INSERT INTO login_attempts (email, ip_address, success, user_agent, attempted_at)
        VALUES ($1, $2, $3, $4, NOW())
    `
    
    _, err := s.db.ExecContext(ctx, query, email, ipAddress, success, userAgent)
    return err
}

func (s *SecurityService) IsBlocked(ctx context.Context, email, ipAddress string) (bool, time.Duration, error) {
    // Check failed attempts in last 15 minutes
    query := `
        SELECT get_failed_login_attempts($1, $2, '15 minutes'::interval)
    `
    
    var failedAttempts int
    err := s.db.QueryRowContext(ctx, query, email, ipAddress).Scan(&failedAttempts)
    if err != nil {
        return false, 0, err
    }

    // Block after 5 failed attempts
    if failedAttempts >= 5 {
        // Get time of last failed attempt
        var lastAttempt time.Time
        err := s.db.QueryRowContext(ctx, `
            SELECT MAX(attempted_at) 
            FROM login_attempts 
            WHERE (email = $1 OR ip_address = $2) 
            AND success = false 
            AND attempted_at > NOW() - INTERVAL '15 minutes'
        `, email, ipAddress).Scan(&lastAttempt)
        
        if err != nil {
            return false, 0, err
        }

        // Calculate remaining block time
        blockDuration := time.Minute * 15
        elapsed := time.Since(lastAttempt)
        remaining := blockDuration - elapsed

        if remaining > 0 {
            return true, remaining, nil
        }
    }

    return false, 0, nil
}

func (s *SecurityService) ClearFailedAttempts(ctx context.Context, email string) error {
    query := `
        UPDATE login_attempts 
        SET success = true 
        WHERE email = $1 AND success = false
    `
    
    _, err := s.db.ExecContext(ctx, query, email)
    return err
}
```

## 7. Session Management

### A. Session Tracking
```go
// internal/service/session_service.go
package service

import (
    "context"
    "database/sql"
    "time"
)

type SessionService struct {
    db *sql.DB
}

type UserSession struct {
    SessionID    int       `json:"session_id"`
    UserID       int       `json:"user_id"`
    IPAddress    string    `json:"ip_address"`
    UserAgent    string    `json:"user_agent"`
    LoginAt      time.Time `json:"login_at"`
    LastActivity time.Time `json:"last_activity"`
    IsActive     bool      `json:"is_active"`
    ExpiresAt    time.Time `json:"expires_at"`
}

func NewSessionService(db *sql.DB) *SessionService {
    return &SessionService{db: db}
}

func (s *SessionService) CreateSession(ctx context.Context, userID int, ipAddress, userAgent string) (*UserSession, error) {
    expiresAt := time.Now().Add(30 * 24 * time.Hour) // 30 days
    
    query := `
        INSERT INTO user_sessions (user_id, ip_address, user_agent, expires_at)
        VALUES ($1, $2, $3, $4)
        RETURNING session_id, login_at, last_activity, is_active
    `
    
    session := &UserSession{
        UserID:    userID,
        IPAddress: ipAddress,
        UserAgent: userAgent,
        ExpiresAt: expiresAt,
    }
    
    err := s.db.QueryRowContext(ctx, query, userID, ipAddress, userAgent, expiresAt).Scan(
        &session.SessionID,
        &session.LoginAt,
        &session.LastActivity,
        &session.IsActive,
    )
    
    return session, err
}

func (s *SessionService) UpdateLastActivity(ctx context.Context, sessionID int) error {
    query := `
        UPDATE user_sessions 
        SET last_activity = NOW() 
        WHERE session_id = $1 AND is_active = true
    `
    
    _, err := s.db.ExecContext(ctx, query, sessionID)
    return err
}

func (s *SessionService) GetActiveSessions(ctx context.Context, userID int) ([]UserSession, error) {
    query := `
        SELECT session_id, user_id, ip_address, user_agent, login_at, last_activity, is_active, expires_at
        FROM user_sessions
        WHERE user_id = $1 AND is_active = true AND expires_at > NOW()
        ORDER BY last_activity DESC
    `
    
    rows, err := s.db.QueryContext(ctx, query, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var sessions []UserSession
    for rows.Next() {
        var session UserSession
        err := rows.Scan(
            &session.SessionID,
            &session.UserID,
            &session.IPAddress,
            &session.UserAgent,
            &session.LoginAt,
            &session.LastActivity,
            &session.IsActive,
            &session.ExpiresAt,
        )
        if err != nil {
            return nil, err
        }
        sessions = append(sessions, session)
    }
    
    return sessions, nil
}

func (s *SessionService) TerminateSession(ctx context.Context, sessionID int, userID int) error {
    query := `
        UPDATE user_sessions 
        SET is_active = false 
        WHERE session_id = $1 AND user_id = $2
    `
    
    _, err := s.db.ExecContext(ctx, query, sessionID, userID)
    return err
}

func (s *SessionService) TerminateAllSessions(ctx context.Context, userID int) error {
    query := `
        UPDATE user_sessions 
        SET is_active = false 
        WHERE user_id = $1 AND is_active = true
    `
    
    _, err := s.db.ExecContext(ctx, query, userID)
    return err
}
```

Dokumentasi ini mencover sistem autentikasi lengkap dengan JWT, session management, security features, dan implementasi frontend yang robust untuk alur login penyewa.
