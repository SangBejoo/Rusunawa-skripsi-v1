import React from 'react';
import { Routes, Route } from 'react-router-dom';
import { AuthProvider } from './utils/authContext';

// Auth Pages
import Login from './pages/auth/Login';
import Register from './pages/auth/Register';

// Dashboard Pages
import Dashboard from './pages/dashboard/Dashboard';
import UsersList from './pages/dashboard/Users/index';
import RoomsList from './pages/dashboard/Rooms/index';
import RoomDetail from './pages/dashboard/Rooms/RoomDetail';
import CreateRoom from './pages/dashboard/Rooms/CreateRoom';
import EditRoom from './pages/dashboard/Rooms/EditRoom';
import NotImplemented from './pages/dashboard/NotImplemented';

// Booking and Invoice Pages
import BookingsList from './pages/dashboard/Bookings/index';
import BookingDetail from './pages/dashboard/Bookings/BookingDetail';
import InvoicesList from './pages/dashboard/Invoices/index';
import InvoiceDetail from './pages/dashboard/Invoices/InvoiceDetail';

// Not Found Page
import NotFound from './pages/NotFound';

const AdminRoutes = () => {
  return (
    <AuthProvider>
      <Routes>
        {/* Auth Routes */}
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />
        
        {/* Dashboard Routes */}
        <Route path="/dashboard" element={<Dashboard />} />
        
        {/* User Management */}
        <Route path="/users" element={<UsersList />} />
        <Route path="/users/create" element={<NotImplemented title="Create User Form" />} />
        <Route path="/users/edit/:id" element={<NotImplemented title="Edit User Form" />} />
        <Route path="/users/create-admin" element={<NotImplemented title="Create Admin Form" />} />
        <Route path="/users/create-tenant" element={<NotImplemented title="Create Tenant Form" />} />
        
        {/* Room Management */}
        <Route path="/rooms" element={<RoomsList />} />
        <Route path="/rooms/create" element={<CreateRoom />} />
        <Route path="/rooms/edit/:id" element={<EditRoom />} />
        <Route path="/rooms/:id" element={<RoomDetail />} />
        
        {/* Booking Management */}
        <Route path="/bookings" element={<BookingsList />} />
        <Route path="/bookings/:id" element={<BookingDetail />} />
        
        {/* Invoice Management */}
        <Route path="/invoices" element={<InvoicesList />} />
        <Route path="/invoices/:id" element={<InvoiceDetail />} />
        
        {/* Other Management Routes - Not Yet Implemented */}
        <Route path="/tenants" element={<NotImplemented title="Tenant Management" />} />
        <Route path="/tenants/view/:id" element={<NotImplemented title="Tenant Detail" />} />
        <Route path="/tenants/edit/:id" element={<NotImplemented title="Edit Tenant" />} />
        <Route path="/issues" element={<NotImplemented title="Issue Management" />} />
        
        {/* Default route */}
        <Route path="/" element={<Dashboard />} />
        
        {/* 404 Not Found */}
        <Route path="*" element={<NotFound />} />
      </Routes>
    </AuthProvider>
  );
};

export default AdminRoutes;
