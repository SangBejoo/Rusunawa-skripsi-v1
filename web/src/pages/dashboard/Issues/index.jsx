import React from 'react';
import { Routes, Route } from 'react-router-dom';
import IssuesList from './IssuesList';
import IssueDetail from './IssueDetail';

const Issues = () => {
  return (
    <Routes>
      <Route path="/" element={<IssuesList />} />
      <Route path="/:id" element={<IssueDetail />} />
    </Routes>
  );
};

export default Issues;
