import React from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate, Link as RouterLink } from 'react-router-dom';
import { Box, Spinner, Heading, Button, Stack } from '@chakra-ui/react';
import { useAuth } from './utils/authContext';
import { useTenantAuth, TenantAuthProvider } from './utils/tenantAuthContext';

// Layout Components
import Layout from './components/layout/Layout';
import TenantLayout from './components/tenant/TenantLayout';

// Admin Pages
import Home from './pages/Home';
import Login from './pages/Login';
import Register from './pages/Register';
import ForgotPassword from './pages/ForgotPassword';
import ResetPassword from './pages/ResetPassword';
import Dashboard from './pages/Dashboard';
import UserManagement from './pages/UserManagement';
import Profile from './pages/Profile';
import NotFound from './pages/NotFound';

// Tenant Pages
import TenantLogin from './pages/tenant/TenantLogin';
import TenantDashboard from './pages/tenant/TenantDashboard';
import DocumentUpload from './pages/tenant/DocumentUpload';
import DocumentList from './pages/tenant/DocumentList';
import TenantRegister from './pages/tenant/TenantRegister';
import TenantNotFound from './pages/tenant/TenantNotFound';

// Protected Route Component for Admins
const ProtectedRoute = ({ children }) => {
  const { isAuthenticated, loading } = useAuth();
  
  if (loading) {
    return (
      <Box display="flex" justifyContent="center" alignItems="center" height="100vh">
        <Spinner size="xl" color="blue.500" />
      </Box>
    );
  }
  
  if (!isAuthenticated) {
    return <Navigate to="/admin/login" replace />;
  }
  
  return children;
};

// Protected Route Component for Tenants
const TenantProtectedRoute = ({ children }) => {
  const { isAuthenticated, loading } = useTenantAuth();
  
  // Show loading state while authentication is being checked
  if (loading) {
    return (
      <Box display="flex" justifyContent="center" alignItems="center" height="100vh">
        <Spinner size="xl" color="orange.500" />
      </Box>
    );
  }
  
  if (!isAuthenticated) {
    return <Navigate to="/tenant/login" replace />;
  }
  
  return children;
};

// Simple landing page component that redirects users
const LandingPage = () => {
  return (
    <Box p={8} textAlign="center">
      <Heading mb={4}>Welcome to Rusunawa Management System</Heading>
      <Stack direction="row" spacing={4} justify="center">
        <Button as={RouterLink} to="/admin" colorScheme="blue" size="lg">
          Admin Portal
        </Button>
        <Button as={RouterLink} to="/tenant" colorScheme="orange" size="lg">
          Tenant Portal
        </Button>
      </Stack>
    </Box>
  );
};

function App() {
  return (
    <Router>
      <Box minH="100vh">
        <TenantAuthProvider>
          <Routes>
            {/* Root path now shows landing page with links to both portals */}
            <Route path="/" element={<Layout />}>
              <Route index element={<LandingPage />} />
            </Route>

            {/* Legacy route redirects for backward compatibility */}
            <Route path="/login" element={<Navigate to="/admin/login" replace />} />
            <Route path="/register" element={<Navigate to="/admin/register" replace />} />
            <Route path="/forgot-password" element={<Navigate to="/admin/forgot-password" replace />} />
            <Route path="/reset-password" element={<Navigate to="/admin/reset-password" replace />} />

            {/* Admin Routes - now under /admin prefix */}
            <Route path="/admin" element={<Layout />}>
              <Route index element={
                <ProtectedRoute>
                  <Dashboard />
                </ProtectedRoute>
              } />
              <Route path="login" element={<Login />} />
              <Route path="register" element={<Register />} />
              <Route path="forgot-password" element={<ForgotPassword />} />
              <Route path="reset-password" element={<ResetPassword />} />
              
              {/* Protected Admin Routes */}
              <Route path="dashboard" element={
                <ProtectedRoute>
                  <Dashboard />
                </ProtectedRoute>
              } />
              <Route path="users" element={
                <ProtectedRoute>
                  <UserManagement />
                </ProtectedRoute>
              } />
              <Route path="profile" element={
                <ProtectedRoute>
                  <Profile />
                </ProtectedRoute>
              } />
              
              {/* Admin 404 Route */}
              <Route path="*" element={<NotFound />} />
            </Route>
            
            {/* Tenant Routes */}
            <Route path="/tenant" element={<TenantLayout />}>
              <Route index element={<Home />} />
              <Route path="login" element={<TenantLogin />} />
              <Route path="register" element={<TenantRegister />} />
              
              {/* Protected Tenant Routes */}
              <Route path="dashboard" element={
                <TenantProtectedRoute>
                  <TenantDashboard />
                </TenantProtectedRoute>
              } />
              <Route path="upload" element={
                <TenantProtectedRoute>
                  <DocumentUpload />
                </TenantProtectedRoute>
              } />
              <Route path="documents" element={
                <TenantProtectedRoute>
                  <DocumentList />
                </TenantProtectedRoute>
              } />
              
              {/* Tenant-specific 404 page - This must be the last route */}
              <Route path="*" element={<TenantNotFound />} />
            </Route>
            
            {/* Global 404 page for non-tenant/admin routes */}
            <Route path="*" element={<NotFound />} />
          </Routes>
        </TenantAuthProvider>
      </Box>
    </Router>
  );
}

export default App;
