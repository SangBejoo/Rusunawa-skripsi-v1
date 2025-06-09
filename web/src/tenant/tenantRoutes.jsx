import React from 'react';
import { Routes, Route, Navigate } from 'react-router-dom';

// Auth pages
import Login from './pages/auth/Login';
import Register from './pages/auth/Register';
import ForgotPassword from './pages/auth/ForgotPassword';
import ResetPassword from './pages/auth/ResetPassword';
import EmailVerification from './pages/auth/EmailVerification';

// Content pages
import Dashboard from './pages/dashboard/Dashboard'; 
import RoomsList from './pages/rooms/RoomsList';  
import RoomDetail from './pages/rooms/RoomDetail';
import BookRoom from './pages/rooms/BookRoom';

// Payment pages
import PaymentMethodSelection from './pages/payments/PaymentMethodSelection';
import PaymentHistory from './pages/payments/PaymentHistory';  
import InvoiceHistory from './pages/payments/InvoiceHistory';
import InvoiceDetail from './pages/payments/InvoiceDetail';  
import ManualPayment from './pages/payments/ManualPayment';

// Document pages
import DocumentsPage from './pages/documents/DocumentsPage';
import DocumentDetail from './pages/documents/DocumentDetail';

// Issue pages
import IssuesPage from './pages/issues/IssuesPage';
import ReportIssuePage from './pages/issues/ReportIssuePage';
import IssueDetail from './pages/issues/IssueDetail';

// Profile pages
import Profile from './pages/profile/Profile';
import EditProfile from './pages/profile/EditProfile';

// Auth components
import ProtectedRoute from './components/auth/ProtectedRoute'; 
import { useTenantAuth } from './context/tenantAuthContext';

const TenantRoutes = () => {
  const { isAuthenticated } = useTenantAuth();

  // Define a public only route (redirect to dashboard if already logged in)
  const PublicOnlyRoute = ({ children }) => {
    return !isAuthenticated ? children : <Navigate to="/tenant/dashboard" replace />;
  };

  return (
    <Routes>
      {/* Public routes */}
      <Route 
        path="/login" 
        element={
          <PublicOnlyRoute>
            <Login />
          </PublicOnlyRoute>
        } 
      />
      <Route 
        path="/register" 
        element={
          <PublicOnlyRoute>
            <Register />
          </PublicOnlyRoute>
        } 
      />
      <Route path="/forgot-password" element={<ForgotPassword />} />
      <Route path="/reset-password" element={<ResetPassword />} />
      <Route path="/verify-email" element={<EmailVerification />} />

      {/* Protected routes */}
      <Route 
        path="/dashboard" 
        element={
          <ProtectedRoute>
            <Dashboard />
          </ProtectedRoute>
        } 
      />

      {/* Room routes */}
      <Route 
        path="/rooms" 
        element={
          <ProtectedRoute>
            <RoomsList />
          </ProtectedRoute>
        } 
      />
      <Route 
        path="/rooms/:roomId" 
        element={
          <ProtectedRoute>
            <RoomDetail />
          </ProtectedRoute>
        } 
      />
      <Route 
        path="/rooms/:roomId/book" 
        element={
          <ProtectedRoute>
            <BookRoom />
          </ProtectedRoute>
        } 
      />

      {/* Payment routes */}
      <Route 
        path="/bookings/:bookingId/payment" 
        element={
          <ProtectedRoute>
            <PaymentMethodSelection />
          </ProtectedRoute>
        } 
      />
      <Route 
        path="/payments/history" 
        element={
          <ProtectedRoute>
            <PaymentHistory />
          </ProtectedRoute>
        } 
      />
      <Route 
        path="/invoices/history" 
        element={
          <ProtectedRoute>
            <InvoiceHistory />
          </ProtectedRoute>
        } 
      />
      <Route 
        path="/invoices/:invoiceId" 
        element={
          <ProtectedRoute>
            <InvoiceDetail />
          </ProtectedRoute>
        } 
      />
      <Route 
        path="/invoices/:invoiceId/pay" 
        element={
          <ProtectedRoute>
            <PaymentMethodSelection />
          </ProtectedRoute>
        } 
      />
      <Route 
        path="/invoices/:invoiceId/manual-payment" 
        element={
          <ProtectedRoute>
            <ManualPayment />
          </ProtectedRoute>
        } 
      />

      {/* Document routes */}
      <Route 
        path="/documents" 
        element={
          <ProtectedRoute>
            <DocumentsPage />
          </ProtectedRoute>
        } 
      />
      <Route 
        path="/documents/:documentId" 
        element={
          <ProtectedRoute>
            <DocumentDetail />
          </ProtectedRoute>
        } 
      />

      {/* Issue routes */}
      <Route 
        path="/issues" 
        element={
          <ProtectedRoute>
            <IssuesPage />
          </ProtectedRoute>
        } 
      />
      <Route 
        path="/issues/report" 
        element={
          <ProtectedRoute>
            <ReportIssuePage />
          </ProtectedRoute>
        } 
      />
      <Route 
        path="/issues/:issueId" 
        element={
          <ProtectedRoute>
            <IssueDetail />
          </ProtectedRoute>
        } 
      />

      {/* Profile routes */}
      <Route 
        path="/profile" 
        element={
          <ProtectedRoute>
            <Profile />
          </ProtectedRoute>
        } 
      />
      <Route 
        path="/profile/edit" 
        element={
          <ProtectedRoute>
            <EditProfile />
          </ProtectedRoute>
        } 
      />

      {/* Redirect root to dashboard if logged in, otherwise to login */}
      <Route path="/" element={isAuthenticated ? <Navigate to="/tenant/dashboard" /> : <Navigate to="/tenant/login" />} />
    </Routes>
  );
};

export default TenantRoutes;
