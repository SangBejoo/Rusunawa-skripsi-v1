import notificationService from '../services/notificationService';

/**
 * Helper function to send a notification after an admin action
 * @param {string} type Notification type (BOOKING, PAYMENT, DOCUMENT, ISSUE, SYSTEM)
 * @param {string} title Notification title
 * @param {string} message Notification message
 * @param {number} userId User ID who should receive the notification
 * @param {number} referenceId Related entity ID (optional)
 * @param {string} referenceType Related entity type (optional)
 * @returns {Promise} The created notification
 */
export const sendAdminNotification = async (
  type,
  title,
  message,
  userId,
  referenceId = null,
  referenceType = null
) => {
  try {
    const notificationData = {
      type,
      title,
      message,
      userId,
      referenceId,
      referenceType
    };
    
    const response = await notificationService.createNotification(notificationData);
    return response.data;
  } catch (error) {
    console.error('Failed to send notification:', error);
    // Don't throw the error to prevent disrupting the main flow
    return null;
  }
};

/**
 * Helper for booking approval notifications
 */
export const sendBookingApprovalNotification = async (bookingId, tenantId, approved) => {
  const type = 'BOOKING';
  const title = approved ? 'Booking Approved' : 'Booking Rejected';
  const message = approved 
    ? `Your booking #${bookingId} has been approved. You can now proceed with payment.`
    : `Your booking #${bookingId} has been rejected. Please contact admin for more information.`;
    
  return sendAdminNotification(type, title, message, tenantId, bookingId, 'booking');
};

/**
 * Helper for payment verification notifications
 */
export const sendPaymentVerificationNotification = async (paymentId, tenantId, approved) => {
  const type = 'PAYMENT';
  const title = approved ? 'Payment Verified' : 'Payment Rejected';
  const message = approved 
    ? `Your payment #${paymentId} has been verified successfully.`
    : `Your payment #${paymentId} has been rejected. Please contact admin for more information.`;
    
  return sendAdminNotification(type, title, message, tenantId, paymentId, 'payment');
};

/**
 * Helper for document approval notifications
 */
export const sendDocumentApprovalNotification = async (documentId, tenantId, approved) => {
  const type = 'DOCUMENT';
  const title = approved ? 'Document Approved' : 'Document Rejected';
  const message = approved 
    ? `Your document has been approved.`
    : `Your document has been rejected. Please check the comments and resubmit if necessary.`;
    
  return sendAdminNotification(type, title, message, tenantId, documentId, 'document');
};

/**
 * Helper for issue status update notifications
 */
export const sendIssueStatusNotification = async (issueId, tenantId, status) => {
  const type = 'ISSUE';
  const statusMap = {
    'in_progress': 'In Progress',
    'resolved': 'Resolved',
    'closed': 'Closed'
  };
  
  const title = `Issue Update: ${statusMap[status] || status}`;
  const message = `Your issue #${issueId} status has been updated to ${statusMap[status] || status}.`;
    
  return sendAdminNotification(type, title, message, tenantId, issueId, 'issue');
};
