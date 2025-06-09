import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Container,
  Divider,
  Flex,
  FormControl,
  FormLabel,
  FormErrorMessage,
  Heading,
  Input,
  Select,
  Stack,
  useToast,
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  Alert,
  AlertIcon,
  Spinner,
  Text,
  HStack,
  NumberInput,
  NumberInputField,
} from '@chakra-ui/react';
import { ChevronRightIcon } from '@chakra-ui/icons';
import { useNavigate, Link as RouterLink, useSearchParams } from 'react-router-dom';
import { format, addDays, differenceInDays } from 'date-fns';
import AdminLayout from '../../components/layout/AdminLayout';
import bookingService from '../../services/bookingService';
import tenantService from '../../services/tenantService';
import roomService from '../../services/roomService';

const CreateBooking = () => {
  const navigate = useNavigate();
  const toast = useToast();
  const [searchParams] = useSearchParams();
  
  // Get tenant ID from URL if provided
  const tenantIdFromUrl = searchParams.get('tenantId');
  
  const [formData, setFormData] = useState({
    tenantId: tenantIdFromUrl || '',
    roomId: '',
    checkInDate: format(new Date(), 'yyyy-MM-dd'),
    checkOutDate: format(addDays(new Date(), 30), 'yyyy-MM-dd'),
    rentalTypeId: '',
    totalAmount: 0,
    notes: '',
  });
  
  const [errors, setErrors] = useState({});
  const [isLoading, setIsLoading] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [tenants, setTenants] = useState([]);
  const [rooms, setRooms] = useState([]);
  const [rentalTypes, setRentalTypes] = useState([]);
  const [rates, setRates] = useState({});
  const [fetchError, setFetchError] = useState(null);
  
  // Fetch tenants, rooms, and rental types on component mount
  useEffect(() => {
    const fetchData = async () => {
      setIsLoading(true);
      try {
        // Fetch tenants
        const tenantsResponse = await tenantService.getTenants();
        setTenants(tenantsResponse.data || []);
        
        // Fetch available rooms
        const roomsResponse = await roomService.getRooms({ status: 'available' });
        setRooms(roomsResponse.data || []);
        
        // Fetch rental types
        const rentalTypesResponse = await roomService.getRentalTypes();
        setRentalTypes(rentalTypesResponse.data || []);
        
        setFetchError(null);
      } catch (error) {
        console.error('Error fetching data:', error);
        setFetchError(error.message || 'Failed to load required data');
      } finally {
        setIsLoading(false);
      }
    };
    
    fetchData();
  }, []);
  
  // Calculate total amount when relevant fields change
  useEffect(() => {
    const calculateAmount = async () => {
      if (formData.roomId && formData.checkInDate && formData.checkOutDate && formData.rentalTypeId) {
        try {
          // Get room details to get the rate based on room classification
          const room = rooms.find(r => r.id === parseInt(formData.roomId));
          
          if (!room) return;
          
          const rentalType = rentalTypes.find(t => t.id === parseInt(formData.rentalTypeId));
          
          if (!rentalType) return;
          
          // Calculate days between check-in and check-out
          const days = differenceInDays(
            new Date(formData.checkOutDate), 
            new Date(formData.checkInDate)
          );
          
          // For daily rental, multiply by days
          if (rentalType.name === 'harian') {
            // Assuming the rate is stored per day
            const rate = room.rate || 0;
            setFormData(prev => ({
              ...prev,
              totalAmount: rate * Math.max(1, days)
            }));
          } 
          // For monthly rental, calculate based on months or fraction of month
          else if (rentalType.name === 'bulanan') {
            const monthlyRate = room.rate || 0;
            const months = Math.ceil(days / 30); // Approximate month calculation
            setFormData(prev => ({
              ...prev,
              totalAmount: monthlyRate * Math.max(1, months)
            }));
          }
        } catch (error) {
          console.error('Error calculating amount:', error);
        }
      }
    };
    
    calculateAmount();
  }, [formData.roomId, formData.checkInDate, formData.checkOutDate, formData.rentalTypeId, rooms, rentalTypes]);
  
  // Handle change for form inputs
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
    
    // Clear error when field is edited
    if (errors[name]) {
      setErrors((prev) => ({ ...prev, [name]: null }));
    }
  };
  
  // Form validation
  const validateForm = () => {
    const newErrors = {};
    
    if (!formData.tenantId) {
      newErrors.tenantId = 'Tenant is required';
    }
    
    if (!formData.roomId) {
      newErrors.roomId = 'Room is required';
    }
    
    if (!formData.checkInDate) {
      newErrors.checkInDate = 'Check-in date is required';
    }
    
    if (!formData.checkOutDate) {
      newErrors.checkOutDate = 'Check-out date is required';
    } else if (new Date(formData.checkOutDate) <= new Date(formData.checkInDate)) {
      newErrors.checkOutDate = 'Check-out date must be after check-in date';
    }
    
    if (!formData.rentalTypeId) {
      newErrors.rentalTypeId = 'Rental type is required';
    }
    
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };
  
  // Handle form submission
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) {
      toast({
        title: 'Form Error',
        description: 'Please check the form for errors.',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    setIsSubmitting(true);
    
    try {
      // Format data for API request
      const bookingData = {
        tenant_id: parseInt(formData.tenantId),
        room_id: parseInt(formData.roomId),
        check_in_date: formData.checkInDate,
        check_out_date: formData.checkOutDate,
        rental_type_id: parseInt(formData.rentalTypeId),
        total_amount: formData.totalAmount,
        notes: formData.notes,
      };
      
      const response = await bookingService.createBooking(bookingData);
      
      toast({
        title: 'Success',
        description: 'Booking created successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      navigate('/admin/bookings');
    } catch (error) {
      console.error('Error creating booking:', error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to create booking',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };
  
  if (isLoading) {
    return (
      <AdminLayout>
        <Box textAlign="center" py={10}>
          <Spinner size="xl" color="blue.500" />
          <Heading mt={4} size="md">Loading data...</Heading>
        </Box>
      </AdminLayout>
    );
  }
  
  return (
    <AdminLayout>
      <Container maxW="container.md" py={8}>
        <Breadcrumb separator={<ChevronRightIcon color="gray.500" />} mb={6}>
          <BreadcrumbItem>
            <BreadcrumbLink as={RouterLink} to="/admin/dashboard">Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem>
            <BreadcrumbLink as={RouterLink} to="/admin/bookings">Bookings</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem isCurrentPage>
            <BreadcrumbLink>Create Booking</BreadcrumbLink>
          </BreadcrumbItem>
        </Breadcrumb>
        
        <Heading size="lg" mb={6}>Create New Booking</Heading>
        
        {fetchError && (
          <Alert status="error" mb={6} borderRadius="md">
            <AlertIcon />
            {fetchError}
          </Alert>
        )}
        
        <Box
          as="form"
          onSubmit={handleSubmit}
          bg="white"
          p={6}
          borderRadius="lg"
          shadow="md"
        >
          <Stack spacing={6}>
            {/* Tenant Selection */}
            <FormControl isRequired isInvalid={errors.tenantId}>
              <FormLabel>Tenant</FormLabel>
              <Select
                name="tenantId"
                value={formData.tenantId}
                onChange={handleChange}
                placeholder="Select tenant"
              >
                {tenants.map(tenant => (
                  <option key={tenant.id} value={tenant.id}>
                    {tenant.name} - {tenant.email}
                  </option>
                ))}
              </Select>
              <FormErrorMessage>{errors.tenantId}</FormErrorMessage>
            </FormControl>
            
            {/* Room Selection */}
            <FormControl isRequired isInvalid={errors.roomId}>
              <FormLabel>Room</FormLabel>
              <Select
                name="roomId"
                value={formData.roomId}
                onChange={handleChange}
                placeholder="Select room"
              >
                {rooms.map(room => (
                  <option key={room.id} value={room.id}>
                    {room.name} - {room.classification} - Rp {room.rate?.toLocaleString()}
                  </option>
                ))}
              </Select>
              <FormErrorMessage>{errors.roomId}</FormErrorMessage>
            </FormControl>
            
            {/* Check-in Date */}
            <FormControl isRequired isInvalid={errors.checkInDate}>
              <FormLabel>Check-in Date</FormLabel>
              <Input
                name="checkInDate"
                type="date"
                value={formData.checkInDate}
                onChange={handleChange}
              />
              <FormErrorMessage>{errors.checkInDate}</FormErrorMessage>
            </FormControl>
            
            {/* Check-out Date */}
            <FormControl isRequired isInvalid={errors.checkOutDate}>
              <FormLabel>Check-out Date</FormLabel>
              <Input
                name="checkOutDate"
                type="date"
                value={formData.checkOutDate}
                onChange={handleChange}
              />
              <FormErrorMessage>{errors.checkOutDate}</FormErrorMessage>
            </FormControl>
            
            {/* Rental Type */}
            <FormControl isRequired isInvalid={errors.rentalTypeId}>
              <FormLabel>Rental Type</FormLabel>
              <Select
                name="rentalTypeId"
                value={formData.rentalTypeId}
                onChange={handleChange}
                placeholder="Select rental type"
              >
                {rentalTypes.map(type => (
                  <option key={type.id} value={type.id}>
                    {type.name === 'harian' ? 'Daily' : 'Monthly'}
                  </option>
                ))}
              </Select>
              <FormErrorMessage>{errors.rentalTypeId}</FormErrorMessage>
            </FormControl>
            
            {/* Total Amount */}
            <FormControl>
              <FormLabel>Total Amount</FormLabel>
              <NumberInput
                value={formData.totalAmount}
                isReadOnly
              >
                <NumberInputField
                  name="totalAmount"
                  placeholder="0"
                  textAlign="right"
                  pr={12}
                />
              </NumberInput>
              <Text mt={1} fontSize="sm" color="gray.500" textAlign="right">
                Calculated based on room rate and duration
              </Text>
            </FormControl>
            
            {/* Notes */}
            <FormControl>
              <FormLabel>Notes</FormLabel>
              <Input
                name="notes"
                value={formData.notes}
                onChange={handleChange}
                placeholder="Add any special notes or requests"
              />
            </FormControl>
            
            <Divider my={2} />
            
            <Flex justify="flex-end">
              <Button 
                variant="outline" 
                mr={3} 
                onClick={() => navigate('/admin/bookings')}
              >
                Cancel
              </Button>
              <Button
                colorScheme="blue"
                type="submit"
                isLoading={isSubmitting}
                loadingText="Creating..."
              >
                Create Booking
              </Button>
            </Flex>
          </Stack>
        </Box>
      </Container>
    </AdminLayout>
  );
};

export default CreateBooking;
