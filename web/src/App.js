import React from 'react';
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom';
import AdminRoutes from './adminRoutes'; // Changed from AppRoutes to AdminRoutes for clarity
import TenantRoutes from './tenant/tenantRoutes.jsx';

function App() {
  return (
    <Router>
      <Routes>
        {/* Admin Routes */}
        <Route path="/admin/*" element={<AdminRoutes />} />
        
        {/* Tenant Routes */}
        <Route path="/tenant/*" element={<TenantRoutes />} />
        
        {/* Root path redirect to admin dashboard for testing */}
        <Route path="/" element={<Navigate to="/admin/login" replace />} />
      </Routes>
    </Router>
  );
}

export default App;
