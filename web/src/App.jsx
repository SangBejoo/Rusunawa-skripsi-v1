import React from 'react';
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { ChakraProvider } from '@chakra-ui/react';
import { AuthProvider } from './utils/authContext';
import { TenantAuthProvider } from './tenant/context/tenantAuthContext';
import theme from './theme';

// Import routes
import AdminRoutes from './adminRoutes';
import TenantRoutes from './tenant/tenantRoutes';
import LandingPage from './pages/LandingPage';

function App() {
  return (
    <ChakraProvider theme={theme}>
      <Router>
        <AuthProvider>
          <Routes>
            {/* Landing page route */}
            <Route path="/" element={<LandingPage />} />
            
            {/* Tenant routes - wrapped in TenantAuthProvider */}
            <Route path="/tenant/*" element={
              <TenantAuthProvider>
                <TenantRoutes />
              </TenantAuthProvider>
            } />
            
            {/* Admin routes */}
            <Route path="/admin/*" element={<AdminRoutes />} />
            
            {/* 404 fallback */}
            <Route path="*" element={<div>Page Not Found</div>} />
          </Routes>
        </AuthProvider>
      </Router>
    </ChakraProvider>
  );
}

export default App;
