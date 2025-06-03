import React, { useState, useEffect, useCallback } from 'react';
import {
  Box,
  Button,
  Heading,
  Text,
  Flex,
  HStack,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Avatar,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  IconButton,
  InputGroup,
  Input,
  InputLeftElement,
  Select,
  Tabs,
  TabList,
  Tab,
  Stack,
  useDisclosure,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  FormControl,
  FormLabel,
  Textarea,
  useToast,
  Spinner,
  Alert,
  AlertIcon
} from '@chakra-ui/react';
import { Link, useNavigate } from 'react-router-dom';
import { FiSearch, FiMoreVertical, FiFilter, FiCalendar, FiCheck, FiX } from 'react-icons/fi';
import { AiOutlineEye, AiOutlineCheck, AiOutlineClose } from 'react-icons/ai';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import bookingService from '../../../services/bookingService';
import DatePicker from 'react-datepicker';
import "react-datepicker/dist/react-datepicker.css";
import { isValidBookingId, getBookingDetailUrl } from '../../../utils/bookingUtils';

const BookingsList = () => {
  const [bookings, setBookings] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [tabIndex, setTabIndex] = useState(0);
  const [page, setPage] = useState(1);
  const [totalCount, setTotalCount] = useState(0);
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedBooking, setSelectedBooking] = useState(null);
  const [approvalComment, setApprovalComment] = useState('');
  const [processingApproval, setProcessingApproval] = useState(false);
  const [dateRange, setDateRange] = useState([null, null]);
  
  const [startDate, endDate] = dateRange;
  
  const { isOpen, onOpen, onClose } = useDisclosure();
  const toast = useToast();
  const navigate = useNavigate();
  
  // Status filter based on tab index
  const statusFilters = ['', 'pending', 'approved', 'completed', 'cancelled', 'rejected'];
  const limit = 10;
  
  useEffect(() => {
    fetchBookings();
  }, [tabIndex, page, dateRange]);
  
  const fetchBookings = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const status = statusFilters[tabIndex];
      const response = await bookingService.getBookings(
        page, 
        limit, 
        status, 
        startDate, 
        endDate
      );
      
      console.log("Admin BookingsList: Raw API response from getBookings:", JSON.stringify(response, null, 2));

      if (response && Array.isArray(response.bookings)) {
        // Log each booking to check for bookingId
        response.bookings.forEach((b, index) => {
          console.log(`Admin BookingsList: Booking item [${index}]:`, JSON.stringify(b, null, 2));
          if (b.bookingId === undefined) {
            console.warn(`Admin BookingsList: Booking item [${index}] has undefined bookingId. Full object:`, b);
          }
        });

        setBookings(response.bookings);
        setTotalCount(response.total_count || response.bookings.length); // Ensure totalCount is correctly used
        setPage(page);
      } else {
        console.error("Admin BookingsList: Invalid or unexpected response structure from getBookings:", response);
        setBookings([]);
        setTotalCount(0);
        setError("Failed to load bookings: Unexpected response format.");
      }
    } catch (error) {
      console.error("Admin BookingsList: Error fetching bookings:", error);
      const errorMessage = error.message || 'Could not retrieve bookings.';
      toast({
        title: 'Error fetching bookings',
        description: errorMessage,
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
      setError(errorMessage);
      setBookings([]);
      setTotalCount(0);
    } finally {
      setLoading(false);
    }
  }, [toast, tabIndex, page, startDate, endDate]); // Added dependencies used in fetchBookings

  const handleSearch = () => {
    // Currently this is just a placeholder for future implementation
    // You would typically add tenant name or booking ID to the search
    fetchBookings();
  };
  
  const handlePageChange = (newPage) => {
    setPage(newPage);
  };
  
  const handleOpenApprovalModal = (booking, approve) => {
    setSelectedBooking({ ...booking, approve });
    onOpen();
  };
  
  const handleSubmitApproval = async () => {
    if (!selectedBooking) return;
    
    setProcessingApproval(true);
    try {
      await bookingService.approveBooking(
        selectedBooking.booking_id,
        "admin-user-id", // This would be the actual admin's ID in production
        selectedBooking.approve,
        approvalComment
      );
      
      toast({
        title: `Booking ${selectedBooking.approve ? 'approved' : 'rejected'}`,
        status: selectedBooking.approve ? 'success' : 'info',
        duration: 5000,
        isClosable: true,
      });
      
      // Refresh the list
      fetchBookings();
      onClose();
      setApprovalComment('');
      setSelectedBooking(null);
    } catch (error) {
      console.error('Failed to approve/reject booking:', error);
      toast({
        title: 'Action failed',
        description: error.message || 'Please try again later',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setProcessingApproval(false);
    }
  };
  
  // Format currency
  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0
    }).format(amount);
  };
  
  // Format date for display
  const formatDate = (timestamp) => {
    if (!timestamp) return 'N/A';
    
    const date = timestamp.seconds 
      ? new Date(timestamp.seconds * 1000) 
      : new Date(timestamp);
      
    return date.toLocaleDateString();
  };
  
  // Get status badge color
  const getStatusColor = (status) => {
    switch (status) {
      case 'pending': return 'yellow';
      case 'approved': return 'green';
      case 'completed': return 'blue';
      case 'rejected': return 'red';
      case 'cancelled': return 'gray';
      default: return 'gray';
    }
  };
  
  // Calculate total pages
  const totalPages = Math.ceil(totalCount / limit);
  
  // Pagination component
  const Pagination = () => (
    <HStack spacing={2} justifyContent="center" mt={6}>
      <Button 
        onClick={() => handlePageChange(1)} 
        disabled={page === 1}
        size="sm"
      >
        First
      </Button>
      <Button 
        onClick={() => handlePageChange(page - 1)} 
        disabled={page === 1}
        size="sm"
      >
        Previous
      </Button>
      
      <Text mx={2}>
        Page {page} of {totalPages || 1}
      </Text>
      
      <Button 
        onClick={() => handlePageChange(page + 1)} 
        disabled={page >= totalPages}
        size="sm"
      >
        Next
      </Button>
      <Button 
        onClick={() => handlePageChange(totalPages)} 
        disabled={page >= totalPages}
        size="sm"
      >
        Last
      </Button>
    </HStack>
  );

  return (
    <DashboardLayout>
      <Box p={4}>
        <Flex justifyContent="space-between" alignItems="center" mb={6}>
          <Heading as="h1" size="lg">
            Bookings Management
          </Heading>
          <HStack>
            <Button
              as={Link}
              to="/admin/reports/bookings"
              colorScheme="brand"
              variant="outline"
              size="sm"
            >
              Export Report
            </Button>
          </HStack>
        </Flex>
        
        {/* Filters Row */}
        <Flex 
          direction={{ base: 'column', md: 'row' }} 
          justify="space-between" 
          align={{ base: 'stretch', md: 'center' }}
          mb={4}
          gap={4}
        >
          {/* Search box */}
          <InputGroup maxW={{ base: '100%', md: '300px' }}>
            <InputLeftElement pointerEvents="none">
              <FiSearch color="gray.300" />
            </InputLeftElement>
            <Input 
              placeholder="Search by tenant or ID"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              onKeyPress={(e) => {
                if (e.key === 'Enter') handleSearch();
              }}
            />
          </InputGroup>
          
          {/* Date range filter */}
          <HStack spacing={2}>
            <Box>
              <DatePicker
                selectsRange={true}
                startDate={startDate}
                endDate={endDate}
                onChange={(update) => setDateRange(update)}
                placeholderText="Filter by date range"
                customInput={
                  <Button 
                    variant="outline" 
                    rightIcon={<FiCalendar />}
                    size="md"
                  >
                    {startDate && endDate
                      ? `${startDate.toLocaleDateString()} - ${endDate.toLocaleDateString()}`
                      : "Date Range"
                    }
                  </Button>
                }
              />
            </Box>
            
            {(startDate || endDate) && (
              <Button 
                size="sm" 
                variant="ghost" 
                onClick={() => setDateRange([null, null])}
              >
                Clear
              </Button>
            )}
          </HStack>
        </Flex>
        
        {/* Tabs for status filtering */}
        <Tabs 
          colorScheme="brand" 
          index={tabIndex} 
          onChange={(index) => {
            setTabIndex(index);
            setPage(1); // Reset to first page on tab change
          }}
          mb={4}
        >
          <TabList overflowX="auto" overflowY="hidden" py={1}>
            <Tab>All</Tab>
            <Tab>Pending</Tab>
            <Tab>Approved</Tab>
            <Tab>Completed</Tab>
            <Tab>Cancelled</Tab>
            <Tab>Rejected</Tab>
          </TabList>
        </Tabs>

        {/* Main content */}
        {loading ? (
          <Flex justify="center" my={10}>
            <Spinner size="xl" color="brand.500" />
          </Flex>
        ) : error ? (
          <Alert status="error" borderRadius="md">
            <AlertIcon />
            {error}
          </Alert>
        ) : bookings.length === 0 ? (
          <Box textAlign="center" py={10}>
            <Text fontSize="lg">No bookings found matching your criteria.</Text>
          </Box>
        ) : (
          <>
            <Box overflowX="auto">
              <Table variant="simple">
                <Thead>
                  <Tr>
                    <Th>Booking ID</Th>
                    <Th>Tenant</Th>
                    <Th>Room</Th>
                    <Th>Dates</Th>
                    <Th>Status</Th>
                    <Th>Invoice</Th>
                    <Th>Actions</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {bookings.map((booking, index) => (
                    <Tr 
                      key={booking.bookingId || index} 
                      _hover={{ bg: useColorModeValue('gray.50', 'gray.900') }}
                      cursor="pointer"
                      onClick={() => {
                        console.log("Admin BookingsList: Clicked booking object:", booking); // Log the whole booking object
                        if (isValidBookingId(booking.bookingId)) { // Use bookingId
                          navigate(getBookingDetailUrl(booking.bookingId, true)); // Use bookingId
                        } else {
                          console.error("Admin BookingsList: Invalid bookingId for navigation:", booking.bookingId);
                          toast({
                            title: "Error",
                            description: "Cannot view booking details with invalid ID.",
                            status: "error",
                            duration: 3000,
                            isClosable: true
                          });
                        }
                      }}
                    >
                      <Td fontWeight="medium">#{booking.bookingId || booking.booking_id || booking.id || 'N/A'}</Td>
                      <Td>
                        <HStack>
                          <Avatar size="sm" name={booking.tenant?.name || booking.tenant?.full_name || 'Unknown tenant'} src="" />
                          <Stack spacing={0}>
                            <Text fontWeight="medium">{booking.tenant?.name || booking.tenant?.full_name || 'Unknown tenant'}</Text>
                            <Text fontSize="xs" color="gray.500">{booking.tenant?.email || 'N/A'}</Text>
                          </Stack>
                        </HStack>
                      </Td>
                      <Td>{booking.room?.name || 'Unknown room'}</Td>
                      <Td fontSize="sm">
                        {(booking.start_date || booking.startDate) ? formatDate(booking.start_date || booking.startDate) : 'N/A'} to<br />
                        {(booking.end_date || booking.endDate) ? formatDate(booking.end_date || booking.endDate) : 'N/A'}
                      </Td>
                      <Td>
                        <Badge colorScheme={getStatusColor(booking.status)}>
                          {booking.status || 'N/A'}
                        </Badge>
                      </Td>
                      <Td>
                        {booking.invoice ? (
                          <HStack>
                            <Badge colorScheme={
                              booking.invoice.status === 'paid' ? 'green' : 
                              booking.invoice.status === 'pending' ? 'yellow' : 'gray'
                            }>
                              {booking.invoice.status || 'N/A'}
                            </Badge>
                            <Button 
                              as={Link}
                              to={`/admin/invoices/${booking.invoice.invoice_id || booking.invoice.id || ''}`}
                              size="xs"
                              variant="link"
                              colorScheme="brand"
                              isDisabled={!booking.invoice.invoice_id && !booking.invoice.id}
                            >
                              View
                            </Button>
                          </HStack>
                        ) : (
                          <Text fontSize="sm" color="gray.500">No invoice</Text>
                        )}
                      </Td>
                      <Td>
                        <Menu>
                          <MenuButton
                            as={IconButton}
                            icon={<FiMoreVertical />}
                            variant="ghost"
                            size="sm"
                          />
                          <MenuList>
                            <MenuItem 
                              icon={<FiEye />}
                              onClick={(e) => {
                                e.stopPropagation();
                                console.log("Admin BookingsList: Action menu view details for booking object:", booking); // Log the whole booking object
                                if (isValidBookingId(booking.bookingId)) { // Use bookingId
                                  navigate(getBookingDetailUrl(booking.bookingId, true)); // Use bookingId
                                } else {
                                  console.error("Admin BookingsList: Invalid bookingId for action menu:", booking.bookingId);
                                  toast({
                                    title: "Error",
                                    description: "Cannot view booking details with invalid ID.",
                                    status: "error",
                                    duration: 3000,
                                    isClosable: true
                                  });
                                }
                              }}
                            >
                              View Details
                            </MenuItem>
                            
                            {booking.status === 'pending' && (
                              <>
                                <MenuItem 
                                  icon={<AiOutlineCheck color="green" />}
                                  onClick={() => handleOpenApprovalModal(booking, true)}
                                >
                                  Approve Booking
                                </MenuItem>
                                <MenuItem 
                                  icon={<AiOutlineClose color="red" />}
                                  onClick={() => handleOpenApprovalModal(booking, false)}
                                >
                                  Reject Booking
                                </MenuItem>
                              </>
                            )}
                          </MenuList>
                        </Menu>
                      </Td>
                    </Tr>
                  ))}
                </Tbody>
              </Table>
            </Box>
            
            <Pagination />
          </>
        )}
      </Box>
      
      {/* Approval/Rejection Modal */}
      <Modal isOpen={isOpen} onClose={onClose}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>
            {selectedBooking?.approve ? 'Approve Booking' : 'Reject Booking'}
          </ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            {selectedBooking && (
              <>
                <Box mb={4}>
                  <Text fontWeight="bold">Booking Details:</Text>
                  <Text>Room: {selectedBooking.room?.name}</Text>
                  <Text>Tenant: {selectedBooking.tenant?.name}</Text>
                  <Text>
                    Dates: {formatDate(selectedBooking.start_date)} to {formatDate(selectedBooking.end_date)}
                  </Text>
                </Box>
                
                <FormControl>
                  <FormLabel>Comments {selectedBooking.approve ? '(optional)' : '(required)'}</FormLabel>
                  <Textarea
                    value={approvalComment}
                    onChange={(e) => setApprovalComment(e.target.value)}
                    placeholder={selectedBooking.approve 
                      ? "Add any notes about this approval..."
                      : "Please provide a reason for rejection..."
                    }
                  />
                </FormControl>
                
                {!selectedBooking.approve && (
                  <Alert status="warning" mt={4} borderRadius="md">
                    <AlertIcon />
                    <Text fontSize="sm">
                      The tenant will be notified about this rejection with your comments.
                    </Text>
                  </Alert>
                )}
              </>
            )}
          </ModalBody>

          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              Cancel
            </Button>
            <Button 
              colorScheme={selectedBooking?.approve ? "green" : "red"}
              onClick={handleSubmitApproval}
              isLoading={processingApproval}
              isDisabled={!selectedBooking?.approve && !approvalComment} // Require comment for rejection
            >
              {selectedBooking?.approve ? 'Approve' : 'Reject'}
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </DashboardLayout>
  );
};

export default BookingsList;
