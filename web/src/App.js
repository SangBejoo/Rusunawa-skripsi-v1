import React from 'react';
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { ChakraProvider } from '@chakra-ui/react';
import theme from './theme';

// Import routes
import TenantRoutes from './tenant/tenantRoutes';
import UserRoutes from './user/userRoutes';

function App() {
  return (
    <ChakraProvider theme={theme}>
      <Router>
        <Routes>
          {/* Admin/User routes - prefix with /admin */}
          <Route path="/admin/*" element={<UserRoutes />} />
          
          {/* Tenant routes */}
          <Route path="/tenant/*" element={<TenantRoutes />} />
          <Route path="/*" element={<TenantRoutes />} />
        </Routes>
      </Router>
    </ChakraProvider>
  );
}

export default App;
