import React from 'react';
import { Route, Routes, Navigate } from 'react-router-dom';

// Layout
import TenantLayout from './components/layout/TenantLayout';

// Auth pages
import Login from './pages/auth/Login';
import Register from './pages/auth/Register';
import ForgotPassword from './pages/auth/ForgotPassword';
import ResetPassword from './pages/auth/ResetPassword';
import VerifyEmail from './pages/auth/VerifyEmail';
import VerificationPrompt from './pages/auth/VerificationPrompt';

// Home and Dashboard
import TenantDashboard from './pages/dashboard/TenantDashboard';
import TenantHome from './pages/home/TenantHome';

// Room pages
import RoomListing from './pages/rooms/RoomListing';
import RoomDetail from './pages/rooms/RoomDetail';
import BookRoom from './pages/rooms/BookRoom';

// Booking pages
import BookingsList from './pages/bookings/BookingsList';
import BookingDetail from './pages/bookings/BookingDetail';
import CheckInPage from './pages/bookings/CheckInPage';
import CheckOutPage from './pages/bookings/CheckOutPage';

// Payment pages
import PaymentMethodSelection from './pages/payments/PaymentMethodSelection';
import PaymentDetails from './pages/payments/PaymentDetails';
import PaymentConfirmation from './pages/payments/PaymentConfirmation';
import ManualPayment from './pages/payments/ManualPayment';
import PaymentStatus from './pages/payments/PaymentStatus'; // Add this import

// Invoice pages
import InvoicesList from './pages/invoices/InvoicesList';
import InvoiceDetail from './pages/invoices/InvoiceDetail';

// Profile pages
import Profile from './pages/profile/Profile';
import EditProfile from './pages/profile/EditProfile';
import Documents from './pages/profile/Documents';
import UploadDocument from './pages/profile/UploadDocument';

// Debug page (only for development)
import ApiDebug from './pages/debug/ApiDebug';

// Auth provider and private route
import { TenantAuthProvider } from './context/tenantAuthContext';
import PrivateRoute from './components/auth/PrivateRoute';
import PublicOnlyRoute from './components/auth/PublicOnlyRoute';
import VerifiedRoute from './components/auth/VerifiedRoute';

const TenantRoutes = () => {
  return (
    <TenantAuthProvider>
      <Routes>
        {/* Public Routes */}
        <Route path="/login" element={<PublicOnlyRoute><Login /></PublicOnlyRoute>} />
        <Route path="/register" element={<PublicOnlyRoute><Register /></PublicOnlyRoute>} />
        <Route path="/forgot-password" element={<PublicOnlyRoute><ForgotPassword /></PublicOnlyRoute>} />
        <Route path="/reset-password" element={<PublicOnlyRoute><ResetPassword /></PublicOnlyRoute>} />
        <Route path="/verify-email" element={<VerifyEmail />} />
        {/* Make verification-prompt a public route, not a private route */}
        <Route path="/verification-prompt" element={<VerificationPrompt />} />
        
        {/* Public Landing Pages */}
        <Route path="/" element={<TenantHome />} />
        <Route path="/rooms" element={<RoomListing />} />
        <Route path="/rooms/:roomId" element={<RoomDetail />} />
        
        {/* Protected Routes (need authentication AND email verification) */}
        <Route path="/dashboard" element={<VerifiedRoute><TenantDashboard /></VerifiedRoute>} />
        
        {/* Booking Routes */}
        <Route path="/rooms/:roomId/book" element={<VerifiedRoute><BookRoom /></VerifiedRoute>} />
        <Route path="/bookings" element={<VerifiedRoute><BookingsList /></VerifiedRoute>} />
        <Route path="/bookings/:bookingId" element={<VerifiedRoute><BookingDetail /></VerifiedRoute>} />
        <Route path="/bookings/:bookingId/check-in" element={<VerifiedRoute><CheckInPage /></VerifiedRoute>} />
        <Route path="/bookings/:bookingId/check-out" element={<VerifiedRoute><CheckOutPage /></VerifiedRoute>} />
        
        {/* Payment Routes */}
        <Route path="/bookings/:bookingId/payment" element={<VerifiedRoute><PaymentMethodSelection /></VerifiedRoute>} />
        <Route path="/payments/:paymentId" element={<VerifiedRoute><PaymentDetails /></VerifiedRoute>} />
        <Route path="/payments/:paymentId/confirmation" element={<VerifiedRoute><PaymentConfirmation /></VerifiedRoute>} />
        <Route path="/invoices/:invoiceId/manual-payment" element={<VerifiedRoute><ManualPayment /></VerifiedRoute>} />
        
        {/* Payment status routes (doesn't need verification) */}
        <Route path="/payments/status" element={<PaymentStatus />} />
        <Route path="/payments/status/:invoiceId" element={<PaymentStatus />} />
        
        {/* Invoice Routes */}
        <Route path="/invoices" element={<VerifiedRoute><InvoicesList /></VerifiedRoute>} />
        <Route path="/invoices/:invoiceId" element={<VerifiedRoute><InvoiceDetail /></VerifiedRoute>} />
        
        {/* Profile Routes */}
        <Route path="/profile" element={<VerifiedRoute><Profile /></VerifiedRoute>} />
        <Route path="/profile/edit" element={<VerifiedRoute><EditProfile /></VerifiedRoute>} />
        <Route path="/documents" element={<VerifiedRoute><Documents /></VerifiedRoute>} />
        <Route path="/documents/upload" element={<VerifiedRoute><UploadDocument /></VerifiedRoute>} />
        
        {/* Debug Route - Only in Development */}
        {process.env.NODE_ENV === 'development' && (
          <Route path="/debug" element={<ApiDebug />} />
        )}
        
        {/* Redirect or 404 */}
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </TenantAuthProvider>
  );
};

export default TenantRoutes;
