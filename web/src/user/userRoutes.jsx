import React from 'react';
import { Routes, Route, Navigate } from 'react-router-dom';

// Auth components
import Login from './pages/auth/Login';
import Register from './pages/auth/Register';
import ForgotPassword from './pages/auth/ForgotPassword';
import ResetPassword from './pages/auth/ResetPassword';
import PublicOnlyRoute from './components/auth/PublicOnlyRoute';
import PrivateRoute from './components/auth/PrivateRoute';

// Dashboard
import Dashboard from './pages/dashboard/Dashboard';

// Tenants
import TenantsList from './pages/tenants/TenantsList';
import TenantDetail from './pages/tenants/TenantDetail';
import CreateTenant from './pages/tenants/CreateTenant';
import EditTenant from './pages/tenants/EditTenant';

// Rooms
import RoomList from './pages/rooms/RoomList';
import CreateRoom from './pages/rooms/CreateRoom';
import AdminRoomDetail from './pages/rooms/AdminRoomDetail';
import EditRoom from './pages/rooms/EditRoom';

// Bookings
import BookingsList from './pages/bookings/BookingsList';
import BookingDetail from './pages/bookings/BookingDetail';
import CreateBooking from './pages/bookings/CreateBooking';

// Payments
import PaymentsList from './pages/payments/PaymentsList';
import PaymentDetail from './pages/payments/PaymentDetail';

// Issues
import IssuesList from './pages/issues/IssuesList';
import IssueDetail from './pages/issues/IssueDetail';
import CreateIssue from './pages/issues/CreateIssue';

// Analytics
import Analytics from './pages/analytics/Analytics';

// Settings
import Settings from './pages/settings/Settings';

const UserRoutes = () => {
  return (
    <Routes>
      {/* Public routes - accessible without authentication */}
      <Route 
        path="/admin/login" 
        element={
          <PublicOnlyRoute>
            <Login />
          </PublicOnlyRoute>
        } 
      />
      <Route 
        path="/admin/register" 
        element={
          <PublicOnlyRoute>
            <Register />
          </PublicOnlyRoute>
        } 
      />
      <Route 
        path="/admin/forgot-password" 
        element={
          <PublicOnlyRoute>
            <ForgotPassword />
          </PublicOnlyRoute>
        } 
      />
      <Route 
        path="/admin/reset-password" 
        element={
          <PublicOnlyRoute>
            <ResetPassword />
          </PublicOnlyRoute>
        } 
      />

      {/* Protected routes - require authentication */}
      {/* Dashboard */}
      <Route 
        path="/admin/dashboard" 
        element={
          <PrivateRoute>
            <Dashboard />
          </PrivateRoute>
        } 
      />

      {/* Tenants */}
      <Route 
        path="/admin/tenants" 
        element={
          <PrivateRoute>
            <TenantsList />
          </PrivateRoute>
        } 
      />
      <Route 
        path="/admin/tenants/:tenantId" 
        element={
          <PrivateRoute>
            <TenantDetail />
          </PrivateRoute>
        } 
      />
      <Route 
        path="/admin/tenants/new" 
        element={
          <PrivateRoute>
            <CreateTenant />
          </PrivateRoute>
        } 
      />
      <Route 
        path="/admin/tenants/:tenantId/edit" 
        element={
          <PrivateRoute>
            <EditTenant />
          </PrivateRoute>
        } 
      />

      {/* Rooms */}
      <Route 
        path="/admin/rooms" 
        element={
          <PrivateRoute>
            <RoomList />
          </PrivateRoute>
        } 
      />
      <Route 
        path="/admin/rooms/new" 
        element={
          <PrivateRoute>
            <CreateRoom />
          </PrivateRoute>
        } 
      />
      <Route 
        path="/admin/rooms/:roomId" 
        element={
          <PrivateRoute>
            <AdminRoomDetail />
          </PrivateRoute>
        } 
      />
      <Route 
        path="/admin/rooms/:roomId/edit" 
        element={
          <PrivateRoute>
            <EditRoom />
          </PrivateRoute>
        } 
      />

      {/* Bookings */}
      <Route 
        path="/admin/bookings" 
        element={
          <PrivateRoute>
            <BookingsList />
          </PrivateRoute>
        } 
      />
      <Route 
        path="/admin/bookings/:bookingId" 
        element={
          <PrivateRoute>
            <BookingDetail />
          </PrivateRoute>
        } 
      />
      <Route 
        path="/admin/bookings/new" 
        element={
          <PrivateRoute>
            <CreateBooking />
          </PrivateRoute>
        } 
      />

      {/* Payments */}
      <Route 
        path="/admin/payments" 
        element={
          <PrivateRoute>
            <PaymentsList />
          </PrivateRoute>
        } 
      />
      <Route 
        path="/admin/payments/:paymentId" 
        element={
          <PrivateRoute>
            <PaymentDetail />
          </PrivateRoute>
        } 
      />

      {/* Issues */}
      <Route 
        path="/admin/issues" 
        element={
          <PrivateRoute>
            <IssuesList />
          </PrivateRoute>
        } 
      />
      <Route 
        path="/admin/issues/:issueId" 
        element={
          <PrivateRoute>
            <IssueDetail />
          </PrivateRoute>
        } 
      />
      <Route 
        path="/admin/issues/new" 
        element={
          <PrivateRoute>
            <CreateIssue />
          </PrivateRoute>
        } 
      />

      {/* Analytics */}
      <Route 
        path="/admin/analytics" 
        element={
          <PrivateRoute>
            <Analytics />
          </PrivateRoute>
        } 
      />

      {/* Settings */}
      <Route 
        path="/admin/settings" 
        element={
          <PrivateRoute>
            <Settings />
          </PrivateRoute>
        } 
      />

      {/* Redirect from /admin to /admin/dashboard */}
      <Route 
        path="/admin" 
        element={<Navigate to="/admin/dashboard" replace />} 
      />
      
      {/* Default redirect for unmatched routes */}
      <Route 
        path="*" 
        element={<Navigate to="/admin/login" replace />} 
      />
    </Routes>
  );
};

export default UserRoutes;
