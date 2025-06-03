import React from 'react';
import { Routes, Route } from 'react-router-dom';
import TenantsList from './TenantsList';
import TenantDetail from './TenantDetail';
import EditTenant from './EditTenant';

const Tenants = () => {
  return (
    <Routes>
      <Route path="/" element={<TenantsList />} />
      <Route path="/view/:id" element={<TenantDetail />} />
      <Route path="/edit/:id" element={<EditTenant />} />
    </Routes>
  );
};

export default Tenants;
