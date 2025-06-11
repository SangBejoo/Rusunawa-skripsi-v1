import React, { useState, useEffect } from 'react';
import {
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalCloseButton,
  VStack,
  HStack,
  Text,
  Badge,
  Avatar,
  Card,
  CardBody,
  CardHeader,
  Heading,
  Grid,
  GridItem,
  Divider,
  Button,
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
  Progress,
  Skeleton,
  Alert,
  AlertIcon,
  Icon,
  Box,
  Flex,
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
  Image
} from '@chakra-ui/react';
import {
  FiUser,
  FiMail,
  FiPhone,
  FiMapPin,
  FiCalendar,
  FiCreditCard,
  FiFileText,
  FiHome,
  FiCheckCircle,
  FiClock,
  FiAlertCircle,
  FiDownload
} from 'react-icons/fi';
import tenantService from '../../services/tenantService';
import documentService from '../../services/documentService';
import bookingService from '../../services/bookingService';
import paymentService from '../../services/paymentService';

const TenantDetailModal = ({ isOpen, onClose, tenant, onUpdate }) => {
  const [loading, setLoading] = useState(false);
  const [tenantData, setTenantData] = useState(null);
  const [bookings, setBookings] = useState([]);
  const [payments, setPayments] = useState([]);
  const [documents, setDocuments] = useState([]);

  // Progress steps for tenant registration/verification
  const steps = [
    { title: 'Registration', description: 'Basic information submitted' },
    { title: 'Document Upload', description: 'Required documents uploaded' },
    { title: 'Verification', description: 'Documents verified by admin' },
    { title: 'Room Assignment', description: 'Room allocated to tenant' },
    { title: 'Payment', description: 'Initial payment completed' },
    { title: 'Active', description: 'Tenant is active and residing' }
  ];

  const { activeStep } = useSteps({
    index: getStepIndex(tenant?.status),
    count: steps.length,
  });

  function getStepIndex(status) {
    switch (status) {
      case 'registered': return 0;
      case 'documents_uploaded': return 1;
      case 'verified': return 2;
      case 'room_assigned': return 3;
      case 'payment_completed': return 4;
      case 'active': return 5;
      default: return 0;
    }
  }

  useEffect(() => {
    if (tenant && isOpen) {
      fetchTenantDetails();
    }
  }, [tenant, isOpen]);

  const fetchTenantDetails = async () => {
    if (!tenant?.tenant_id) return;

    try {
      setLoading(true);
      
      const [tenantDetails, tenantBookings, tenantPayments, tenantDocuments] = await Promise.all([
        tenantService.getTenantById(tenant.tenant_id),
        tenantService.getTenantBookings(tenant.tenant_id),
        tenantService.getTenantPaymentHistory(tenant.tenant_id),
        tenantService.getTenantDocuments(tenant.tenant_id)
      ]);

      setTenantData(tenantDetails);
      setBookings(tenantBookings.bookings || []);
      setPayments(tenantPayments.payments || []);
      setDocuments(tenantDocuments.documents || []);
    } catch (error) {
      console.error('Error fetching tenant details:', error);
    } finally {
      setLoading(false);
    }
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'active': return 'green';
      case 'pending': return 'yellow';
      case 'inactive': return 'gray';
      case 'suspended': return 'red';
      case 'verified': return 'blue';
      case 'approved': return 'green';
      case 'rejected': return 'red';
      case 'paid': return 'green';
      case 'unpaid': return 'red';
      default: return 'gray';
    }
  };

  const formatCurrency = (amount) => {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      minimumFractionDigits: 0
    }).format(amount);
  };

  const formatDate = (dateString) => {
    return new Date(dateString).toLocaleDateString('id-ID', {
      year: 'numeric',
      month: 'long',
      day: 'numeric'
    });
  };

  if (!tenant) return null;

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="6xl" scrollBehavior="inside">
      <ModalOverlay />
      <ModalContent maxH="90vh">
        <ModalHeader>
          <HStack spacing={4}>
            <Avatar size="md" name={tenant.name} src={tenant.profile_picture} />
            <VStack align="flex-start" spacing={0}>
              <Text fontSize="xl" fontWeight="bold">
                {tenant.name}
              </Text>
              <HStack spacing={2}>
                <Badge colorScheme={getStatusColor(tenant.status)}>
                  {tenant.status}
                </Badge>
                <Badge variant="outline">
                  ID: {tenant.tenant_id}
                </Badge>
                {tenant.nim && (
                  <Badge colorScheme="blue" variant="outline">
                    NIM: {tenant.nim}
                  </Badge>
                )}
              </HStack>
            </VStack>
          </HStack>
        </ModalHeader>
        <ModalCloseButton />

        <ModalBody>
          <VStack spacing={6} align="stretch">
            {/* Registration Progress */}
            <Card>
              <CardHeader>
                <Heading size="md">Registration Progress</Heading>
              </CardHeader>
              <CardBody>
                <Stepper index={activeStep} orientation="horizontal" height="80px" gap="0">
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

            {/* Detailed Information Tabs */}
            <Tabs variant="enclosed" colorScheme="brand">
              <TabList>
                <Tab>Personal Info</Tab>
                <Tab>Bookings ({bookings.length})</Tab>
                <Tab>Payments ({payments.length})</Tab>
                <Tab>Documents ({documents.length})</Tab>
              </TabList>

              <TabPanels>
                {/* Personal Information */}
                <TabPanel px={0}>
                  {loading ? (
                    <VStack spacing={4}>
                      <Skeleton height="100px" />
                      <Skeleton height="100px" />
                    </VStack>
                  ) : (
                    <Grid templateColumns={{ base: '1fr', md: 'repeat(2, 1fr)' }} gap={6}>
                      <Card>
                        <CardHeader>
                          <Heading size="sm">Basic Information</Heading>
                        </CardHeader>
                        <CardBody>
                          <VStack spacing={3} align="stretch">
                            <HStack>
                              <Icon as={FiUser} color="gray.500" />
                              <Text fontSize="sm" color="gray.600" minW="80px">Name:</Text>
                              <Text fontWeight="medium">{tenantData?.name || tenant.name}</Text>
                            </HStack>
                            <HStack>
                              <Icon as={FiMail} color="gray.500" />
                              <Text fontSize="sm" color="gray.600" minW="80px">Email:</Text>
                              <Text>{tenantData?.email || tenant.email}</Text>
                            </HStack>
                            <HStack>
                              <Icon as={FiPhone} color="gray.500" />
                              <Text fontSize="sm" color="gray.600" minW="80px">Phone:</Text>
                              <Text>{tenantData?.phone || 'Not provided'}</Text>
                            </HStack>
                            <HStack>
                              <Icon as={FiCalendar} color="gray.500" />
                              <Text fontSize="sm" color="gray.600" minW="80px">Joined:</Text>
                              <Text>{formatDate(tenantData?.created_at || tenant.created_at)}</Text>
                            </HStack>
                            <HStack>
                              <Icon as={FiUser} color="gray.500" />
                              <Text fontSize="sm" color="gray.600" minW="80px">Gender:</Text>
                              <Text>{tenantData?.gender || 'Not specified'}</Text>
                            </HStack>
                            <HStack>
                              <Icon as={FiUser} color="gray.500" />
                              <Text fontSize="sm" color="gray.600" minW="80px">Type:</Text>
                              <Badge colorScheme={tenant.type === 'mahasiswa' ? 'blue' : 'purple'}>
                                {tenant.type === 'mahasiswa' ? 'Student' : 'Non-Student'}
                              </Badge>
                            </HStack>
                          </VStack>
                        </CardBody>
                      </Card>

                      <Card>
                        <CardHeader>
                          <Heading size="sm">Address & Location</Heading>
                        </CardHeader>
                        <CardBody>
                          <VStack spacing={3} align="stretch">
                            <HStack align="flex-start">
                              <Icon as={FiMapPin} color="gray.500" mt={1} />
                              <VStack align="flex-start" spacing={1}>
                                <Text fontSize="sm" color="gray.600">Address:</Text>
                                <Text fontSize="sm">
                                  {tenantData?.address || 'Not provided'}
                                </Text>
                              </VStack>
                            </HStack>
                            {tenantData?.distance && (
                              <HStack>
                                <Icon as={FiMapPin} color="gray.500" />
                                <Text fontSize="sm" color="gray.600" minW="80px">Distance:</Text>
                                <Text>{tenantData.distance} km from campus</Text>
                              </HStack>
                            )}
                            {tenantData?.current_room && (
                              <HStack>
                                <Icon as={FiHome} color="gray.500" />
                                <Text fontSize="sm" color="gray.600" minW="80px">Room:</Text>
                                <VStack align="flex-start" spacing={0}>
                                  <Text fontWeight="medium">
                                    Room {tenantData.current_room.number}
                                  </Text>
                                  <Text fontSize="xs" color="gray.500">
                                    {tenantData.current_room.type}
                                  </Text>
                                </VStack>
                              </HStack>
                            )}
                          </VStack>
                        </CardBody>
                      </Card>
                    </Grid>
                  )}
                </TabPanel>

                {/* Bookings */}
                <TabPanel px={0}>
                  {loading ? (
                    <VStack spacing={3}>
                      <Skeleton height="60px" />
                      <Skeleton height="60px" />
                    </VStack>
                  ) : bookings.length === 0 ? (
                    <Alert status="info">
                      <AlertIcon />
                      No bookings found for this tenant
                    </Alert>
                  ) : (
                    <Table variant="simple" size="sm">
                      <Thead>
                        <Tr>
                          <Th>Room</Th>
                          <Th>Period</Th>
                          <Th>Type</Th>
                          <Th>Amount</Th>
                          <Th>Status</Th>
                        </Tr>
                      </Thead>
                      <Tbody>
                        {bookings.map((booking) => (
                          <Tr key={booking.booking_id}>
                            <Td>
                              <VStack align="flex-start" spacing={0}>
                                <Text fontWeight="medium">Room {booking.room_number}</Text>
                                <Text fontSize="xs" color="gray.500">
                                  {booking.room_type}
                                </Text>
                              </VStack>
                            </Td>
                            <Td>
                              <VStack align="flex-start" spacing={0}>
                                <Text fontSize="sm">
                                  {formatDate(booking.check_in_date)} -
                                </Text>
                                <Text fontSize="sm">
                                  {formatDate(booking.check_out_date)}
                                </Text>
                              </VStack>
                            </Td>
                            <Td>
                              <Badge variant="outline">
                                {booking.rental_type}
                              </Badge>
                            </Td>
                            <Td>{formatCurrency(booking.total_amount)}</Td>
                            <Td>
                              <Badge colorScheme={getStatusColor(booking.status)}>
                                {booking.status}
                              </Badge>
                            </Td>
                          </Tr>
                        ))}
                      </Tbody>
                    </Table>
                  )}
                </TabPanel>

                {/* Payments */}
                <TabPanel px={0}>
                  {loading ? (
                    <VStack spacing={3}>
                      <Skeleton height="60px" />
                      <Skeleton height="60px" />
                    </VStack>
                  ) : payments.length === 0 ? (
                    <Alert status="info">
                      <AlertIcon />
                      No payments found for this tenant
                    </Alert>
                  ) : (
                    <Table variant="simple" size="sm">
                      <Thead>
                        <Tr>
                          <Th>Invoice</Th>
                          <Th>Amount</Th>
                          <Th>Method</Th>
                          <Th>Date</Th>
                          <Th>Status</Th>
                        </Tr>
                      </Thead>
                      <Tbody>
                        {payments.map((payment) => (
                          <Tr key={payment.payment_id}>
                            <Td>
                              <VStack align="flex-start" spacing={0}>
                                <Text fontWeight="medium">
                                  #{payment.invoice_number}
                                </Text>
                                <Text fontSize="xs" color="gray.500">
                                  {payment.description}
                                </Text>
                              </VStack>
                            </Td>
                            <Td>{formatCurrency(payment.amount)}</Td>
                            <Td>
                              <Badge variant="outline">
                                {payment.payment_method}
                              </Badge>
                            </Td>
                            <Td>{formatDate(payment.payment_date)}</Td>
                            <Td>
                              <Badge colorScheme={getStatusColor(payment.status)}>
                                {payment.status}
                              </Badge>
                            </Td>
                          </Tr>
                        ))}
                      </Tbody>
                    </Table>
                  )}
                </TabPanel>

                {/* Documents */}
                <TabPanel px={0}>
                  {loading ? (
                    <VStack spacing={3}>
                      <Skeleton height="60px" />
                      <Skeleton height="60px" />
                    </VStack>
                  ) : documents.length === 0 ? (
                    <Alert status="warning">
                      <AlertIcon />
                      No documents uploaded by this tenant
                    </Alert>
                  ) : (
                    <Grid templateColumns={{ base: '1fr', md: 'repeat(2, 1fr)' }} gap={4}>
                      {documents.map((document) => (
                        <Card key={document.doc_id} size="sm">
                          <CardBody>
                            <VStack spacing={3} align="stretch">
                              <HStack justify="space-between">
                                <VStack align="flex-start" spacing={0}>
                                  <Text fontWeight="medium" fontSize="sm">
                                    {document.doc_type_name}
                                  </Text>
                                  <Text fontSize="xs" color="gray.500">
                                    {document.file_name}
                                  </Text>
                                </VStack>
                                <Badge colorScheme={getStatusColor(document.status)}>
                                  {document.status}
                                </Badge>
                              </HStack>
                              
                              {document.is_image && document.thumbnail_url && (
                                <Image
                                  src={document.thumbnail_url}
                                  alt={document.file_name}
                                  borderRadius="md"
                                  maxH="100px"
                                  objectFit="cover"
                                />
                              )}
                              
                              <HStack justify="space-between" fontSize="xs" color="gray.500">
                                <Text>Uploaded: {formatDate(document.uploaded_at)}</Text>
                                <Button size="xs" leftIcon={<FiDownload />} variant="outline">
                                  Download
                                </Button>
                              </HStack>
                            </VStack>
                          </CardBody>
                        </Card>
                      ))}
                    </Grid>
                  )}
                </TabPanel>
              </TabPanels>
            </Tabs>
          </VStack>
        </ModalBody>
      </ModalContent>
    </Modal>
  );
};

export default TenantDetailModal;
