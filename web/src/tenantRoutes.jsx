import React from 'react';
import { Routes, Route, Navigate } from 'react-router-dom';
import { TenantAuthProvider } from './tenant/context/tenantAuthContext';

// Auth Pages
import Login from './tenant/pages/auth/Login';
import Register from './tenant/pages/auth/Register';
import ForgotPassword from './tenant/pages/auth/ForgotPassword';
import ResetPassword from './tenant/pages/auth/ResetPassword';

// Main Pages
import Home from './tenant/pages/Home';
import RoomListing from './tenant/pages/rooms/RoomListing';
import RoomDetail from './tenant/pages/rooms/RoomDetail';
import BookingsList from './tenant/pages/bookings/BookingsList';
import BookingDetail from './tenant/pages/bookings/BookingDetail';
import Profile from './tenant/pages/profile/Profile';
import NotFound from './pages/NotFound';

// Debug Pages
import ApiDebug from './tenant/pages/debug/ApiDebug';

// Route Guards
import TenantProtectedRoute from './tenant/components/auth/TenantProtectedRoute';

const TenantRoutes = () => {
  return (
    <TenantAuthProvider>
      <Routes>
        {/* Public Routes */}
        <Route path="/" element={<Home />} />
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />
        <Route path="/forgot-password" element={<ForgotPassword />} />
        <Route path="/reset-password" element={<ResetPassword />} />
        <Route path="/rooms" element={<RoomListing />} />
        <Route path="/rooms/:roomId" element={<RoomDetail />} />
        
        {/* Protected Routes */}
        <Route path="/bookings" element={<TenantProtectedRoute><BookingsList /></TenantProtectedRoute>} />
        <Route path="/bookings/:bookingId" element={<TenantProtectedRoute><BookingDetail /></TenantProtectedRoute>} />
        <Route path="/profile" element={<TenantProtectedRoute><Profile /></TenantProtectedRoute>} />
        
        {/* Debug Route */}
        <Route path="/debug/api" element={<ApiDebug />} />
        
        {/* Fallback/404 */}
        <Route path="*" element={<NotFound />} />
      </Routes>
    </TenantAuthProvider>
  );
};

export default TenantRoutes;
