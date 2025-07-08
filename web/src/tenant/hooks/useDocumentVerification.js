import { useState, useEffect } from 'react';
import documentService from '../services/documentService';

/**
 * Custom hook for document verification status
 * Returns document verification state and helper functions
 */
export const useDocumentVerification = () => {
  const [documents, setDocuments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [verificationStatus, setVerificationStatus] = useState({
    canBook: false,
    hasDocuments: false,
    allApproved: false,
    hasPending: false,
    hasRejected: false,
    approvedCount: 0,
    pendingCount: 0,
    rejectedCount: 0,
    totalCount: 0,
    message: '',
    statusType: 'loading' // loading, success, warning, error
  });

  // Fetch documents and calculate verification status
  const fetchDocuments = async () => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await documentService.getTenantDocuments();
      const docs = response.documents || [];
      setDocuments(docs);
      
      const status = calculateVerificationStatus(docs);
      setVerificationStatus(status);
      
    } catch (err) {
      console.error('Error fetching documents for verification:', err);
      setError(err.message || 'Failed to verify documents');
      setVerificationStatus({
        canBook: false,
        hasDocuments: false,
        allApproved: false,
        hasPending: false,
        hasRejected: false,
        approvedCount: 0,
        pendingCount: 0,
        rejectedCount: 0,
        totalCount: 0,
        message: 'Unable to verify document status',
        statusType: 'error'
      });
    } finally {
      setLoading(false);
    }
  };

  // Calculate verification status based on documents
  const calculateVerificationStatus = (docs) => {
    const approvedDocs = docs.filter(doc => doc.status === 'approved');
    const pendingDocs = docs.filter(doc => doc.status === 'pending');
    const rejectedDocs = docs.filter(doc => doc.status === 'rejected');
    
    const totalCount = docs.length;
    const approvedCount = approvedDocs.length;
    const pendingCount = pendingDocs.length;
    const rejectedCount = rejectedDocs.length;
    
    const hasDocuments = totalCount > 0;
    const allApproved = hasDocuments && approvedCount === totalCount;
    const hasPending = pendingCount > 0;
    const hasRejected = rejectedCount > 0;
    
    // Determine if user can book
    let canBook = false;
    let message = '';
    let statusType = 'error';

    if (!hasDocuments) {
      message = 'You need to upload at least one document before booking';
      statusType = 'warning';
    } else if (hasRejected) {
      message = `${rejectedCount} document(s) rejected. Please re-upload to continue booking`;
      statusType = 'error';
    } else if (hasPending) {
      message = `${pendingCount} document(s) pending approval. Wait for approval to start booking`;
      statusType = 'warning';
    } else if (allApproved) {
      message = 'All documents verified. You can now book rooms!';
      statusType = 'success';
      canBook = true;
    } else {
      message = 'Document verification incomplete';
      statusType = 'error';
    }

    return {
      canBook,
      hasDocuments,
      allApproved,
      hasPending,
      hasRejected,
      approvedCount,
      pendingCount,
      rejectedCount,
      totalCount,
      message,
      statusType
    };
  };

  // Refresh documents (useful after upload/update)
  const refreshDocuments = () => {
    fetchDocuments();
  };

  // Initial fetch
  useEffect(() => {
    fetchDocuments();
  }, []);

  return {
    documents,
    verificationStatus,
    loading,
    error,
    refreshDocuments
  };
};

export default useDocumentVerification;
