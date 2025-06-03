import { useState } from 'react';
import { createBookingPayload } from '../utils/bookingUtils';
import bookingService from '../services/bookingService';

export const useBookingForm = (tenantId, roomId, navigate, toast) => {
  const [submitting, setSubmitting] = useState(false);

  const handleBookingSubmit = async (values) => {
    try {
      setSubmitting(true);
      
      // Validate dates before proceeding
      if (!values.startDate) {
        throw new Error('Please select a check-in date');
      }
      
      if (!values.endDate) {
        throw new Error('Please select a check-out date');
      }
      
      // Use utility to create payload with safe date handling
      const bookingData = createBookingPayload(
        tenantId,
        roomId,
        values.startDate,
        values.endDate
      );
      
      console.log('Prepared booking data:', bookingData);
      
      const response = await bookingService.createBooking(bookingData);
      
      toast({
        title: 'Booking successful',
        description: 'Your booking has been submitted and is awaiting approval.',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      // Navigate to booking details or list
      if (response?.booking?.booking_id) {
        navigate(`/tenant/bookings/${response.booking.booking_id}`);
      } else {
        navigate('/tenant/bookings');
      }
    } catch (error) {
      console.error('Booking error:', error);
      toast({
        title: 'Booking failed',
        description: error.message || 'An unexpected error occurred. Please try again.',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setSubmitting(false);
    }
  };
  
  return { handleBookingSubmit, submitting };
};
