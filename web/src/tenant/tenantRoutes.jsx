import React from 'react';
import { Routes, Route, Navigate } from 'react-router-dom';
import { TenantAuthProvider } from './context/tenantAuthContext';

// Auth Pages
import Login from './pages/auth/Login';
import Register from './pages/auth/Register';
import ForgotPassword from './pages/auth/ForgotPassword';
import ResetPassword from './pages/auth/ResetPassword';

// Main Pages
import Home from './pages/Home';
import RoomListing from './pages/rooms/RoomListing';
import RoomDetail from './pages/rooms/RoomDetail';
import BookingsList from './pages/bookings/BookingsList';
import BookingDetail from './pages/bookings/BookingDetail';
import Profile from './pages/profile/Profile';
import NotFound from '../pages/NotFound';

// Payment Pages
import PaymentMethod from './pages/payments/PaymentMethod';
import ManualPayment from './pages/payments/ManualPayment';
import PaymentProcess from './pages/payments/PaymentProcess';
import PaymentConfirmation from './pages/payments/PaymentConfirmation';
import PaymentHistory from './pages/payments/PaymentHistory';
import InvoicesList from './pages/invoices/InvoicesList';
import InvoiceDetail from './pages/bookings/InvoiceDetail';

// Debug Pages
import ApiDebug from './pages/debug/ApiDebug';

// Route Guards
import TenantProtectedRoute from './components/auth/TenantProtectedRoute';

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
        
        {/* Invoice & Payment Routes */}
        <Route path="/invoices" element={<TenantProtectedRoute><InvoicesList /></TenantProtectedRoute>} />
        <Route path="/invoices/:invoiceId" element={<TenantProtectedRoute><InvoiceDetail /></TenantProtectedRoute>} />
        <Route path="/payments" element={<TenantProtectedRoute><PaymentHistory /></TenantProtectedRoute>} />
        <Route path="/payments/method/:invoiceId" element={<TenantProtectedRoute><PaymentMethod /></TenantProtectedRoute>} />
        <Route path="/payments/manual/:paymentId" element={<TenantProtectedRoute><ManualPayment /></TenantProtectedRoute>} />
        <Route path="/payments/process/:paymentId" element={<TenantProtectedRoute><PaymentProcess /></TenantProtectedRoute>} />
        <Route path="/payments/confirmation/:paymentId" element={<TenantProtectedRoute><PaymentConfirmation /></TenantProtectedRoute>} />
        
        {/* Debug Route */}
        <Route path="/debug/api" element={<ApiDebug />} />
        
        {/* Fallback/404 */}
        <Route path="*" element={<NotFound />} />
      </Routes>
    </TenantAuthProvider>
  );
};

export default TenantRoutes;
