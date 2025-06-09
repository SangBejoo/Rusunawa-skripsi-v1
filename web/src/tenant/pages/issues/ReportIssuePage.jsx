import React, { useState, useEffect } from 'react';
import {
  Box, Container, Heading, Text, VStack, FormControl, FormLabel, 
  Input, Textarea, Select, Button, Alert, AlertIcon, useToast,
  FormHelperText, Image, useColorModeValue
} from '@chakra-ui/react';
import { FaArrowLeft, FaUpload, FaExclamationTriangle } from 'react-icons/fa';
import { useNavigate } from 'react-router-dom';
import TenantLayout from '../../components/layout/TenantLayout';
import issueService from '../../services/issueService';
import bookingService from '../../services/bookingService';
import { useTenantAuth } from '../../context/tenantAuthContext';

const ReportIssuePage = () => {
  const { tenant } = useTenantAuth();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [bookings, setBookings] = useState([]);
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState(null);
  
  // Form state
  const [selectedBooking, setSelectedBooking] = useState('');
  const [description, setDescription] = useState('');
  const [issueImage, setIssueImage] = useState(null);
  const [imagePreview, setImagePreview] = useState(null);
  
  // Colors for UI
  const bgColor = useColorModeValue('white', 'gray.800');
  
  useEffect(() => {
    fetchActiveBookings();
  }, [tenant?.id]);
  
  const fetchActiveBookings = async () => {
    if (!tenant?.id) return;
    
    setLoading(true);
    setError(null);
    
    try {
      const response = await bookingService.getTenantBookings(tenant.id, 'active');
      setBookings(response.bookings || []);
      
      // If there's only one active booking, select it automatically
      if (response.bookings?.length === 1) {
        setSelectedBooking(response.bookings[0].booking_id.toString());
      }
    } catch (err) {
      console.error('Failed to fetch bookings:', err);
      setError(err.message || 'Failed to load your active bookings. Please try again later.');
    } finally {
      setLoading(false);
    }
  };
  
  const handleImageChange = (e) => {
    if (e.target.files && e.target.files[0]) {
      const file = e.target.files[0];
      
      // Check file size (max 5MB)
      if (file.size > 5 * 1024 * 1024) {
        toast({
          title: 'File too large',
          description: 'Image must be less than 5MB',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        return;
      }
      
      // Check file type
      if (!file.type.startsWith('image/')) {
        toast({
          title: 'Invalid file type',
          description: 'Only image files are allowed',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        return;
      }
      
      setIssueImage(file);
      setImagePreview(URL.createObjectURL(file));
    }
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!selectedBooking || !description) {
      toast({
        title: 'Missing required fields',
        description: 'Please select a room and provide a description of the issue',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    try {
      setSubmitting(true);
      
      // Create FormData object to handle file upload
      const formData = new FormData();
      formData.append('booking_id', selectedBooking);
      formData.append('description', description);
      formData.append('reported_by_user_id', tenant.user_id);
      
      if (issueImage) {
        formData.append('file', issueImage);
        formData.append('file_name', issueImage.name);
        formData.append('file_type', issueImage.type);
      }
      
      const response = await issueService.reportIssue(formData);
      
      toast({
        title: 'Issue reported',
        description: 'Your maintenance issue has been successfully reported',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      // Redirect to issue details page
      navigate(`/tenant/issues/${response.issue.issue_id}`);
      
    } catch (err) {
      console.error('Failed to report issue:', err);
      toast({
        title: 'Error',
        description: err.message || 'Failed to report issue. Please try again.',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setSubmitting(false);
    }
  };
  
  return (
    <TenantLayout>
      <Container maxW="container.md" py={8}>
        <Button
          leftIcon={<FaArrowLeft />}
          variant="outline"
          mb={6}
          onClick={() => navigate('/tenant/issues')}
        >
          Back to Issues
        </Button>
        
        <Box bg={bgColor} p={6} borderRadius="lg" boxShadow="md">
          <Heading size="lg" mb={4}>Report Maintenance Issue</Heading>
          
          {error && (
            <Alert status="error" mb={6} borderRadius="md">
              <AlertIcon />
              {error}
            </Alert>
          )}
          
          {bookings.length === 0 && !loading ? (
            <Alert status="warning" borderRadius="md">
              <AlertIcon as={FaExclamationTriangle} />
              <Box>
                <Text fontWeight="bold">No Active Bookings Found</Text>
                <Text>You need an active booking to report an issue.</Text>
              </Box>
            </Alert>
          ) : (
            <form onSubmit={handleSubmit}>
              <VStack spacing={6} align="stretch">
                <FormControl isRequired>
                  <FormLabel>Select Room</FormLabel>
                  <Select
                    placeholder="Select your room"
                    value={selectedBooking}
                    onChange={(e) => setSelectedBooking(e.target.value)}
                    isDisabled={loading || submitting}
                  >
                    {bookings.map(booking => (
                      <option key={booking.booking_id} value={booking.booking_id}>
                        {booking.room?.name || `Room #${booking.room_id}`}
                      </option>
                    ))}
                  </Select>
                  <FormHelperText>
                    Select the room where the issue is located
                  </FormHelperText>
                </FormControl>
                
                <FormControl isRequired>
                  <FormLabel>Issue Description</FormLabel>
                  <Textarea
                    placeholder="Please describe the issue in detail"
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                    rows={5}
                    isDisabled={submitting}
                  />
                  <FormHelperText>
                    Be specific about the problem location and nature
                  </FormHelperText>
                </FormControl>
                
                <FormControl>
                  <FormLabel>Upload Photo (Optional)</FormLabel>
                  <Input
                    type="file"
                    accept="image/*"
                    onChange={handleImageChange}
                    py={1.5}
                    isDisabled={submitting}
                  />
                  <FormHelperText>
                    Upload a photo of the issue (max 5MB)
                  </FormHelperText>
                  
                  {imagePreview && (
                    <Box mt={3}>
                      <Image
                        src={imagePreview}
                        alt="Issue preview"
                        maxH="200px"
                        borderRadius="md"
                        objectFit="contain"
                      />
                    </Box>
                  )}
                </FormControl>
                
                <Button
                  type="submit"
                  colorScheme="brand"
                  size="lg"
                  leftIcon={<FaUpload />}
                  isLoading={submitting}
                  loadingText="Submitting..."
                >
                  Submit Issue Report
                </Button>
              </VStack>
            </form>
          )}
        </Box>
      </Container>
    </TenantLayout>
  );
};

export default ReportIssuePage;
