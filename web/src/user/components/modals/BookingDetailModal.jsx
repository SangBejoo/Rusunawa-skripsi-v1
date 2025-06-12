import React, { useState, useEffect } from 'react';
import {
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalFooter,
  ModalCloseButton,
  Button,
  VStack,
  HStack,
  Text,
  Badge,
  Divider,
  Grid,
  GridItem,
  Box,
  Avatar,
  Progress,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  IconButton,
  useToast,
  Alert,
  AlertIcon,
  Spinner,
  Center,
  Card,
  CardHeader,
  CardBody,
  Heading,
  Image,
  SimpleGrid,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  useDisclosure,
  Textarea,
  FormControl,
  FormLabel,
  Input,
  Select,
  Step,
  StepDescription,
  StepIcon,
  StepIndicator,
  StepNumber,
  StepSeparator,
  StepStatus,
  StepTitle,
  Stepper,
  useSteps,
  Flex
} from '@chakra-ui/react';
import {
  FiUser,
  FiHome,
  FiDollarSign,
  FiCalendar,
  FiMapPin,
  FiPhone,
  FiMail,
  FiMoreVertical,
  FiEye,
  FiEdit,
  FiCheck,
  FiX,
  FiSettings,
  FiCheckCircle,
  FiAlertCircle,
  FiClock,
  FiFileText,
  FiDownload,
  FiSend,
  FiMessageSquare
} from 'react-icons/fi';
import bookingService from '../../services/bookingService';

const BookingDetailModal = ({ isOpen, onClose, booking, onBookingUpdated }) => {
  const [loading, setLoading] = useState(false);
  const [bookingDetails, setBookingDetails] = useState(null);
  const [documents, setDocuments] = useState([]);
  const [payments, setPayments] = useState([]);
  const [comments, setComments] = useState([]);
  const [newComment, setNewComment] = useState('');
  const [rejectionReason, setRejectionReason] = useState('');
  const [activeTab, setActiveTab] = useState(0);
  const toast = useToast();

  const steps = [
    { title: 'Application Submitted', description: 'Tenant submitted booking request' },
    { title: 'Document Review', description: 'Reviewing submitted documents' },
    { title: 'Background Check', description: 'Verifying tenant information' },
    { title: 'Approval Decision', description: 'Final approval or rejection' },
    { title: 'Contract Signing', description: 'Legal agreement execution' },
    { title: 'Payment Processing', description: 'Initial payment collection' },
    { title: 'Move-in Ready', description: 'Ready for occupancy' }
  ];

  const { activeStep, setActiveStep } = useSteps({
    index: getStepIndex(booking?.status),
    count: steps.length,
  });

  function getStepIndex(status) {
    switch (status) {
      case 'pending': return 0;
      case 'document_review': return 1;
      case 'background_check': return 2;
      case 'approved': return 3;
      case 'contract_signed': return 4;
      case 'payment_received': return 5;
      case 'active': return 6;
      default: return 0;
    }
  }

  useEffect(() => {
    if (isOpen && booking) {
      fetchBookingDetails();
    }
  }, [isOpen, booking]);

  const fetchBookingDetails = async () => {
    try {
      setLoading(true);
      const [detailsRes, documentsRes, paymentsRes, commentsRes] = await Promise.all([
        bookingService.getBookingDetails(booking.id),
        bookingService.getBookingDocuments(booking.id),
        bookingService.getBookingPayments(booking.id),
        bookingService.getBookingComments(booking.id)
      ]);

      setBookingDetails(detailsRes.data);
      setDocuments(documentsRes.data || []);
      setPayments(paymentsRes.data || []);
      setComments(commentsRes.data || []);
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to fetch booking details',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };

  const handleApproveBooking = async () => {
    try {
      await bookingService.approveBooking(booking.id);
      toast({
        title: 'Success',
        description: 'Booking approved successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      onBookingUpdated();
      fetchBookingDetails();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to approve booking',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleRejectBooking = async () => {
    if (!rejectionReason.trim()) {
      toast({
        title: 'Error',
        description: 'Please provide a rejection reason',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    try {
      await bookingService.rejectBooking(booking.id, { reason: rejectionReason });
      toast({
        title: 'Success',
        description: 'Booking rejected successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      onBookingUpdated();
      fetchBookingDetails();
      setRejectionReason('');
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to reject booking',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleAddComment = async () => {
    if (!newComment.trim()) return;

    try {
      await bookingService.addBookingComment(booking.id, {
        comment: newComment,
        type: 'admin_note'
      });
      toast({
        title: 'Success',
        description: 'Comment added successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      setNewComment('');
      fetchBookingDetails();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to add comment',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'pending': return 'orange';
      case 'approved': return 'green';
      case 'rejected': return 'red';
      case 'active': return 'blue';
      case 'completed': return 'gray';
      default: return 'gray';
    }
  };

  const getDocumentStatusColor = (status) => {
    switch (status) {
      case 'verified': return 'green';
      case 'pending': return 'orange';
      case 'rejected': return 'red';
      default: return 'gray';
    }
  };

  if (!booking) return null;

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="6xl">
      <ModalOverlay />
      <ModalContent maxH="90vh" overflowY="auto">
        <ModalHeader>
          <HStack>
            <FiFileText />
            <Text>Booking Details - {booking.booking_id}</Text>
            <Badge colorScheme={getStatusColor(booking.status)} ml={2}>
              {booking.status}
            </Badge>
          </HStack>
        </ModalHeader>
        <ModalCloseButton />

        <ModalBody>
          {loading ? (
            <Center py={8}>
              <Spinner size="xl" />
            </Center>
          ) : (
            <VStack spacing={6} align="stretch">
              {/* Booking Progress */}
              <Card>
                <CardHeader>
                  <Heading size="md">Booking Progress</Heading>
                </CardHeader>
                <CardBody>
                  <Stepper index={activeStep} orientation="horizontal" size="sm">
                    {steps.map((step, index) => (
                      <Step key={index}>
                        <StepIndicator>
                          <StepStatus
                            complete={<StepIcon />}
                            incomplete={<StepNumber />}
                            active={<StepNumber />}
                          />
                        </StepIndicator>

                        <Box flexShrink="0">
                          <StepTitle>{step.title}</StepTitle>
                          <StepDescription>{step.description}</StepDescription>
                        </Box>

                        <StepSeparator />
                      </Step>
                    ))}
                  </Stepper>
                </CardBody>
              </Card>

              {/* Booking Overview */}
              <Grid templateColumns="repeat(auto-fit, minmax(250px, 1fr))" gap={6}>
                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Tenant Information</StatLabel>
                      <StatNumber fontSize="lg">{booking.tenant_name}</StatNumber>
                      <StatHelpText>
                        <VStack align="start" spacing={1}>
                          <HStack spacing={1}>
                            <FiMail size={12} />
                            <Text fontSize="xs">{booking.tenant_email}</Text>
                          </HStack>
                          <HStack spacing={1}>
                            <FiPhone size={12} />
                            <Text fontSize="xs">{booking.tenant_phone}</Text>
                          </HStack>
                        </VStack>
                      </StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>

                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Room Details</StatLabel>
                      <StatNumber>{booking.room_number}</StatNumber>
                      <StatHelpText>
                        Floor {booking.room_floor} • {booking.room_type}
                      </StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>

                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Application Date</StatLabel>
                      <StatNumber fontSize="lg">
                        {new Date(booking.created_at).toLocaleDateString()}
                      </StatNumber>
                      <StatHelpText>
                        {new Date(booking.created_at).toLocaleTimeString()}
                      </StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>

                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Monthly Rate</StatLabel>
                      <StatNumber color="green.500">
                        ${booking.monthly_rate?.toLocaleString()}
                      </StatNumber>
                      <StatHelpText>Per month</StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>
              </Grid>

              {/* Quick Actions */}
              {booking.status === 'pending' && (
                <Card>
                  <CardHeader>
                    <Heading size="md">Quick Actions</Heading>
                  </CardHeader>
                  <CardBody>
                    <VStack spacing={4} align="stretch">
                      <HStack spacing={4}>
                        <Button
                          leftIcon={<FiCheck />}
                          colorScheme="green"
                          onClick={handleApproveBooking}
                        >
                          Approve Booking
                        </Button>
                        <Button
                          leftIcon={<FiX />}
                          colorScheme="red"
                          variant="outline"
                        >
                          Reject Booking
                        </Button>
                      </HStack>
                      
                      <FormControl>
                        <FormLabel>Rejection Reason (if rejecting)</FormLabel>
                        <Textarea
                          placeholder="Provide reason for rejection..."
                          value={rejectionReason}
                          onChange={(e) => setRejectionReason(e.target.value)}
                          rows={3}
                        />
                        <Button
                          size="sm"
                          colorScheme="red"
                          mt={2}
                          onClick={handleRejectBooking}
                          isDisabled={!rejectionReason.trim()}
                        >
                          Confirm Rejection
                        </Button>
                      </FormControl>
                    </VStack>
                  </CardBody>
                </Card>
              )}

              {/* Detailed Information Tabs */}
              <Tabs index={activeTab} onChange={setActiveTab}>
                <TabList>
                  <Tab>Tenant Profile</Tab>
                  <Tab>Documents ({documents.length})</Tab>
                  <Tab>Payment History</Tab>
                  <Tab>Comments & Notes</Tab>
                </TabList>

                <TabPanels>
                  {/* Tenant Profile */}
                  <TabPanel px={0}>
                    <Card>
                      <CardBody>
                        <VStack spacing={6} align="stretch">
                          <HStack spacing={4}>
                            <Avatar 
                              size="xl" 
                              name={booking.tenant_name}
                              src={bookingDetails?.tenant_photo}
                            />
                            <VStack align="start" spacing={2}>
                              <Text fontSize="xl" fontWeight="bold">
                                {booking.tenant_name}
                              </Text>
                              <HStack spacing={4}>
                                <Badge colorScheme="blue">
                                  {bookingDetails?.tenant_gender}
                                </Badge>
                                <Text color="gray.600">
                                  Age: {bookingDetails?.tenant_age}
                                </Text>
                              </HStack>
                              <Text color="gray.600">
                                {bookingDetails?.tenant_occupation}
                              </Text>
                            </VStack>
                          </HStack>

                          <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
                            <VStack align="start" spacing={3}>
                              <Text fontWeight="bold">Contact Information</Text>
                              <HStack>
                                <FiMail />
                                <Text>{booking.tenant_email}</Text>
                              </HStack>
                              <HStack>
                                <FiPhone />
                                <Text>{booking.tenant_phone}</Text>
                              </HStack>
                              <HStack>
                                <FiMapPin />
                                <Text>{bookingDetails?.tenant_address}</Text>
                              </HStack>
                            </VStack>

                            <VStack align="start" spacing={3}>
                              <Text fontWeight="bold">Emergency Contact</Text>
                              <Text>{bookingDetails?.emergency_contact_name}</Text>
                              <HStack>
                                <FiPhone />
                                <Text>{bookingDetails?.emergency_contact_phone}</Text>
                              </HStack>
                              <Text color="gray.600">
                                {bookingDetails?.emergency_contact_relationship}
                              </Text>
                            </VStack>
                          </SimpleGrid>
                        </VStack>
                      </CardBody>
                    </Card>
                  </TabPanel>

                  {/* Documents */}
                  <TabPanel px={0}>
                    {documents.length === 0 ? (
                      <Center py={8}>
                        <VStack>
                          <FiFileText size={48} color="gray.300" />
                          <Text color="gray.500">No documents submitted</Text>
                        </VStack>
                      </Center>
                    ) : (
                      <VStack spacing={4} align="stretch">
                        {documents.map((doc) => (
                          <Card key={doc.id}>
                            <CardBody>
                              <Flex justify="space-between" align="start">
                                <VStack align="start" spacing={2}>
                                  <Text fontWeight="bold">{doc.type}</Text>
                                  <Text color="gray.600">{doc.filename}</Text>
                                  <HStack spacing={4}>
                                    <Badge colorScheme={getDocumentStatusColor(doc.status)}>
                                      {doc.status}
                                    </Badge>
                                    <Text fontSize="sm" color="gray.500">
                                      Uploaded: {new Date(doc.uploaded_at).toLocaleDateString()}
                                    </Text>
                                  </HStack>
                                  {doc.notes && (
                                    <Text fontSize="sm" color="gray.600">
                                      Notes: {doc.notes}
                                    </Text>
                                  )}
                                </VStack>
                                <HStack>
                                  <IconButton
                                    icon={<FiDownload />}
                                    size="sm"
                                    variant="outline"
                                    onClick={() => window.open(doc.url, '_blank')}
                                  />
                                  <IconButton
                                    icon={<FiEye />}
                                    size="sm"
                                    colorScheme="blue"
                                    onClick={() => window.open(doc.url, '_blank')}
                                  />
                                </HStack>
                              </Flex>
                            </CardBody>
                          </Card>
                        ))}
                      </VStack>
                    )}
                  </TabPanel>

                  {/* Payment History */}
                  <TabPanel px={0}>
                    {payments.length === 0 ? (
                      <Center py={8}>
                        <VStack>
                          <FiDollarSign size={48} color="gray.300" />
                          <Text color="gray.500">No payment records</Text>
                        </VStack>
                      </Center>
                    ) : (
                      <Table variant="simple">
                        <Thead>
                          <Tr>
                            <Th>Date</Th>
                            <Th>Type</Th>
                            <Th>Amount</Th>
                            <Th>Method</Th>
                            <Th>Status</Th>
                          </Tr>
                        </Thead>
                        <Tbody>
                          {payments.map((payment) => (
                            <Tr key={payment.id}>
                              <Td>{new Date(payment.date).toLocaleDateString()}</Td>
                              <Td>{payment.type}</Td>
                              <Td>${payment.amount.toLocaleString()}</Td>
                              <Td>{payment.method}</Td>
                              <Td>
                                <Badge colorScheme={payment.status === 'completed' ? 'green' : 'orange'}>
                                  {payment.status}
                                </Badge>
                              </Td>
                            </Tr>
                          ))}
                        </Tbody>
                      </Table>
                    )}
                  </TabPanel>

                  {/* Comments & Notes */}
                  <TabPanel px={0}>
                    <VStack spacing={4} align="stretch">
                      <Card>
                        <CardHeader>
                          <Heading size="md">Add Comment</Heading>
                        </CardHeader>
                        <CardBody>
                          <VStack spacing={3} align="stretch">
                            <Textarea
                              placeholder="Add a comment or note about this booking..."
                              value={newComment}
                              onChange={(e) => setNewComment(e.target.value)}
                              rows={3}
                            />
                            <HStack justify="flex-end">
                              <Button
                                leftIcon={<FiSend />}
                                colorScheme="blue"
                                size="sm"
                                onClick={handleAddComment}
                                isDisabled={!newComment.trim()}
                              >
                                Add Comment
                              </Button>
                            </HStack>
                          </VStack>
                        </CardBody>
                      </Card>

                      {comments.length === 0 ? (
                        <Center py={8}>
                          <VStack>
                            <FiMessageSquare size={48} color="gray.300" />
                            <Text color="gray.500">No comments yet</Text>
                          </VStack>
                        </Center>
                      ) : (
                        <VStack spacing={4} align="stretch">
                          {comments.map((comment) => (
                            <Card key={comment.id}>
                              <CardBody>
                                <VStack align="start" spacing={2}>
                                  <HStack justify="space-between" w="100%">
                                    <HStack>
                                      <Avatar size="sm" name={comment.author_name} />
                                      <VStack align="start" spacing={0}>
                                        <Text fontWeight="bold" fontSize="sm">
                                          {comment.author_name}
                                        </Text>
                                        <Text fontSize="xs" color="gray.500">
                                          {new Date(comment.created_at).toLocaleString()}
                                        </Text>
                                      </VStack>
                                    </HStack>
                                    <Badge colorScheme={comment.type === 'admin_note' ? 'blue' : 'gray'}>
                                      {comment.type}
                                    </Badge>
                                  </HStack>
                                  <Text>{comment.comment}</Text>
                                </VStack>
                              </CardBody>
                            </Card>
                          ))}
                        </VStack>
                      )}
                    </VStack>
                  </TabPanel>
                </TabPanels>
              </Tabs>
            </VStack>
          )}
        </ModalBody>

        <ModalFooter>
          <Button variant="ghost" mr={3} onClick={onClose}>
            Close
          </Button>
          <Button colorScheme="blue" onClick={() => {/* TODO: Export booking details */}}>
            Export Details
          </Button>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
};

export default BookingDetailModal;
