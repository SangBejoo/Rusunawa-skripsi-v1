import React from 'react';
import { Route, Routes, Navigate } from 'react-router-dom';

// Auth pages
import Login from './pages/auth/Login';
import Register from './pages/auth/Register';
import ForgotPassword from './pages/auth/ForgotPassword';
import ResetPassword from './pages/auth/ResetPassword';

// Admin pages
import Dashboard from './pages/dashboard/Dashboard';

// Tenant management
import TenantsList from './pages/tenants/TenantsList';
import TenantDetail from './pages/tenants/TenantDetail';

// Room management 
import RoomList from './pages/rooms/RoomList';
import CreateRoom from './pages/rooms/CreateRoom';
import AdminRoomDetail from './pages/rooms/AdminRoomDetail';
import EditRoom from './pages/rooms/EditRoom';

// Booking management
import BookingsList from './pages/bookings/BookingsList';
import BookingDetail from './pages/bookings/BookingDetail';

// Payment management
import PaymentsList from './pages/payments/PaymentsList';
import PaymentDetail from './pages/payments/PaymentDetail';

// Issue management
import IssuesList from './pages/issues/IssuesList';
import IssueDetail from './pages/issues/IssueDetail';

// Analytics
import Analytics from './pages/analytics/Analytics';

// Settings
import Settings from './pages/settings/Settings';

// Auth components 
import { AuthProvider, useAuth } from './context/authContext';
import PrivateRoute from './components/auth/PrivateRoute';
import PublicOnlyRoute from './components/auth/PublicOnlyRoute';

// Simple component that uses the useAuth hook to determine redirect
const DefaultRedirect = () => {
  const { isAuthenticated } = useAuth();
  return isAuthenticated ? <Navigate to="/admin/dashboard" replace /> : <Navigate to="/admin/login" replace />;
};

const UserRoutes = () => {
  return (
    <AuthProvider>
      <Routes>
        {/* Public Routes - accessible without authentication */}
        <Route path="/login" element={
          <PublicOnlyRoute>
            <Login />
          </PublicOnlyRoute>
        } />
        
        {/* Registration route - make this accessible without authentication guards */}
        <Route path="/register" element={<Register />} />
        
        <Route path="/forgot-password" element={
          <PublicOnlyRoute>
            <ForgotPassword />
          </PublicOnlyRoute>
        } />
        
        <Route path="/reset-password" element={
          <PublicOnlyRoute>
            <ResetPassword />
          </PublicOnlyRoute>
        } />

        {/* Protected Routes */}
        <Route path="/dashboard" element={
          <PrivateRoute>
            <Dashboard />
          </PrivateRoute>
        } />
        
        {/* Tenant Routes */}
        <Route path="/tenants" element={
          <PrivateRoute>
            <TenantsList />
          </PrivateRoute>
        } />
        <Route path="/tenants/:id" element={
          <PrivateRoute>
            <TenantDetail />
          </PrivateRoute>
        } />
        
        {/* Room Routes */}
        <Route path="/rooms" element={
          <PrivateRoute>
            <RoomList />
          </PrivateRoute>
        } />
        <Route path="/rooms/create" element={
          <PrivateRoute>
            <CreateRoom />
          </PrivateRoute>
        } />
        <Route path="/rooms/:roomId" element={
          <PrivateRoute>
            <AdminRoomDetail />
          </PrivateRoute>
        } />
        <Route path="/rooms/:roomId/edit" element={
          <PrivateRoute>
            <EditRoom />
          </PrivateRoute>
        } />
        
        {/* Booking Routes */}
        <Route path="/bookings" element={
          <PrivateRoute>
            <BookingsList />
          </PrivateRoute>
        } />
        <Route path="/bookings/:bookingId" element={
          <PrivateRoute>
            <BookingDetail />
          </PrivateRoute>
        } />
        
        {/* Payment Routes */}
        <Route path="/payments" element={
          <PrivateRoute>
            <PaymentsList />
          </PrivateRoute>
        } />
        <Route path="/payments/:paymentId" element={
          <PrivateRoute>
            <PaymentDetail />
          </PrivateRoute>
        } />
        
        {/* Issue Routes */}
        <Route path="/issues" element={
          <PrivateRoute>
            <IssuesList />
          </PrivateRoute>
        } />
        <Route path="/issues/:issueId" element={
          <PrivateRoute>
            <IssueDetail />
          </PrivateRoute>
        } />
        
        {/* Analytics */}
        <Route path="/analytics" element={
          <PrivateRoute>
            <Analytics />
          </PrivateRoute>
        } />
        
        {/* Settings */}
        <Route path="/settings" element={
          <PrivateRoute>
            <Settings />
          </PrivateRoute>
        } />
        
        {/* Default route - redirect based on auth state */}
        <Route path="/" element={<DefaultRedirect />} />
        
        {/* Fallback for any other routes */}
        <Route path="*" element={<DefaultRedirect />} />
      </Routes>
    </AuthProvider>
  );
};

export default UserRoutes;
