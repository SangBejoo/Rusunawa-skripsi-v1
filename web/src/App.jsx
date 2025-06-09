import React from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import { ChakraProvider } from '@chakra-ui/react';
import './App.css';

// Import routes
import TenantRoutes from './tenant/tenantRoutes';
import AdminRoutes from './admin/AdminRoutes';

// Import theme
import theme from './theme';

const App = () => {
  return (
    <ChakraProvider theme={theme}>
      <Router>
        <Routes>
          {/* Tenant Routes */}
          <Route path="/tenant/*" element={<TenantRoutes />} />
          
          {/* Admin Routes */}
          <Route path="/admin/*" element={<AdminRoutes />} />
          
          {/* Default redirect */}
          <Route path="/" element={<Navigate to="/tenant" replace />} />
          <Route path="*" element={<Navigate to="/tenant" replace />} />
        </Routes>
      </Router>
    </ChakraProvider>
  );
};

export default App;
