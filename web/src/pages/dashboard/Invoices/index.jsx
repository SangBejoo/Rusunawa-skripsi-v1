import React from 'react';
import { Routes, Route } from 'react-router-dom';
import InvoicesList from './InvoicesList';
import InvoiceDetail from './InvoiceDetail';
import DashboardLayout from '../../../components/layout/DashboardLayout';

const Invoices = () => {
  return (
    <Routes>
      <Route path="/" element={<InvoicesList />} />
      <Route path="/:id" element={<InvoiceDetail />} />
    </Routes>
  );
};

export default Invoices;
