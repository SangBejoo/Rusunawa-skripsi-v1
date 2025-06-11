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
  NumberInput,
  NumberInputField,
  NumberInputStepper,
  NumberIncrementStepper,
  NumberDecrementStepper
} from '@chakra-ui/react';
import {
  FiUser,
  FiHome,
  FiDollarSign,
  FiCalendar,
  FiCreditCard,
  FiPhone,
  FiMail,
  FiMoreVertical,
  FiEye,
  FiEdit,
  FiCheck,
  FiX,
  FiDownload,
  FiCheckCircle,
  FiAlertCircle,
  FiClock,
  FiFileText,
  FiSend,
  FiMessageSquare,
  FiUpload,
  FiPrinter
} from 'react-icons/fi';
import paymentService from '../../services/paymentService';

const PaymentDetailModal = ({ isOpen, onClose, payment, onPaymentUpdated }) => {
  const [loading, setLoading] = useState(false);
  const [paymentDetails, setPaymentDetails] = useState(null);
  const [paymentHistory, setPaymentHistory] = useState([]);
  const [documents, setDocuments] = useState([]);
  const [comments, setComments] = useState([]);
  const [newComment, setNewComment] = useState('');
  const [adjustmentAmount, setAdjustmentAmount] = useState('');
  const [adjustmentReason, setAdjustmentReason] = useState('');
  const [activeTab, setActiveTab] = useState(0);
  const toast = useToast();

  useEffect(() => {
    if (isOpen && payment) {
      fetchPaymentDetails();
    }
  }, [isOpen, payment]);

  const fetchPaymentDetails = async () => {
    try {
      setLoading(true);
      const [detailsRes, historyRes, documentsRes, commentsRes] = await Promise.all([
        paymentService.getPaymentDetails(payment.id),
        paymentService.getPaymentHistory(payment.id),
        paymentService.getPaymentDocuments(payment.id),
        paymentService.getPaymentComments(payment.id)
      ]);

      setPaymentDetails(detailsRes.data);
      setPaymentHistory(historyRes.data || []);
      setDocuments(documentsRes.data || []);
      setComments(commentsRes.data || []);
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to fetch payment details',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };

  const handleVerifyPayment = async () => {
    try {
      await paymentService.verifyPayment(payment.id);
      toast({
        title: 'Success',
        description: 'Payment verified successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      onPaymentUpdated();
      fetchPaymentDetails();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to verify payment',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleRejectPayment = async () => {
    try {
      await paymentService.rejectPayment(payment.id, { reason: 'Manual rejection' });
      toast({
        title: 'Success',
        description: 'Payment rejected successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      onPaymentUpdated();
      fetchPaymentDetails();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to reject payment',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleSendReminder = async () => {
    try {
      await paymentService.sendPaymentReminder(payment.id);
      toast({
        title: 'Success',
        description: 'Payment reminder sent successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to send reminder',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const handleAddComment = async () => {
    if (!newComment.trim()) return;

    try {
      await paymentService.addPaymentComment(payment.id, {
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
      fetchPaymentDetails();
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

  const handleAdjustPayment = async () => {
    if (!adjustmentAmount || !adjustmentReason.trim()) {
      toast({
        title: 'Error',
        description: 'Please provide adjustment amount and reason',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    try {
      await paymentService.adjustPayment(payment.id, {
        amount: parseFloat(adjustmentAmount),
        reason: adjustmentReason
      });
      toast({
        title: 'Success',
        description: 'Payment adjusted successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      setAdjustmentAmount('');
      setAdjustmentReason('');
      onPaymentUpdated();
      fetchPaymentDetails();
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to adjust payment',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'pending': return 'orange';
      case 'completed': return 'blue';
      case 'verified': return 'green';
      case 'failed': return 'red';
      case 'overdue': return 'red';
      case 'partial': return 'yellow';
      default: return 'gray';
    }
  };

  const getPaymentTypeColor = (type) => {
    switch (type) {
      case 'rent': return 'blue';
      case 'deposit': return 'purple';
      case 'utility': return 'orange';
      case 'maintenance': return 'red';
      case 'late_fee': return 'red';
      default: return 'gray';
    }
  };

  const isOverdue = (dueDate, status) => {
    if (status === 'completed' || status === 'verified') return false;
    const today = new Date();
    const due = new Date(dueDate);
    return due < today;
  };

  if (!payment) return null;

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="6xl">
      <ModalOverlay />
      <ModalContent maxH="90vh" overflowY="auto">
        <ModalHeader>
          <HStack>
            <FiDollarSign />
            <Text>Payment Details - {payment.invoice_number}</Text>
            <Badge colorScheme={getStatusColor(payment.status)} ml={2}>
              {payment.status}
            </Badge>
            {isOverdue(payment.due_date, payment.status) && (
              <Badge colorScheme="red" ml={1}>
                OVERDUE
              </Badge>
            )}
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
              {/* Payment Overview */}
              <Grid templateColumns="repeat(auto-fit, minmax(250px, 1fr))" gap={6}>
                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Payment Amount</StatLabel>
                      <StatNumber color="green.500">
                        ${payment.amount?.toLocaleString()}
                      </StatNumber>
                      <StatHelpText>
                        <Badge colorScheme={getPaymentTypeColor(payment.payment_type)}>
                          {payment.payment_type}
                        </Badge>
                      </StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>

                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Due Date</StatLabel>
                      <StatNumber fontSize="lg" color={isOverdue(payment.due_date, payment.status) ? 'red.500' : 'inherit'}>
                        {new Date(payment.due_date).toLocaleDateString()}
                      </StatNumber>
                      <StatHelpText>
                        {payment.payment_date && (
                          <HStack spacing={1}>
                            <FiCheck />
                            <Text>Paid: {new Date(payment.payment_date).toLocaleDateString()}</Text>
                          </HStack>
                        )}
                      </StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>

                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Tenant Information</StatLabel>
                      <StatNumber fontSize="lg">{payment.tenant_name}</StatNumber>
                      <StatHelpText>
                        Room {payment.room_number}
                      </StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>

                <Card>
                  <CardBody>
                    <Stat>
                      <StatLabel>Payment Method</StatLabel>
                      <StatNumber fontSize="lg">{paymentDetails?.payment_method || 'N/A'}</StatNumber>
                      <StatHelpText>
                        {paymentDetails?.transaction_id && (
                          <Text fontSize="xs">ID: {paymentDetails.transaction_id}</Text>
                        )}
                      </StatHelpText>
                    </Stat>
                  </CardBody>
                </Card>
              </Grid>

              {/* Quick Actions */}
              <Card>
                <CardHeader>
                  <Heading size="md">Quick Actions</Heading>
                </CardHeader>
                <CardBody>
                  <HStack spacing={4} wrap="wrap">
                    {payment.status === 'completed' && (
                      <Button
                        leftIcon={<FiCheck />}
                        colorScheme="green"
                        onClick={handleVerifyPayment}
                      >
                        Verify Payment
                      </Button>
                    )}
                    {(payment.status === 'pending' || payment.status === 'overdue') && (
                      <>
                        <Button
                          leftIcon={<FiSend />}
                          colorScheme="blue"
                          variant="outline"
                          onClick={handleSendReminder}
                        >
                          Send Reminder
                        </Button>
                        <Button
                          leftIcon={<FiX />}
                          colorScheme="red"
                          variant="outline"
                          onClick={handleRejectPayment}
                        >
                          Mark as Failed
                        </Button>
                      </>
                    )}
                    <Button
                      leftIcon={<FiDownload />}
                      variant="outline"
                      onClick={() => {/* TODO: Download invoice */}}
                    >
                      Download Invoice
                    </Button>
                    <Button
                      leftIcon={<FiPrinter />}
                      variant="outline"
                      onClick={() => window.print()}
                    >
                      Print
                    </Button>
                  </HStack>
                </CardBody>
              </Card>

              {/* Payment Adjustment */}
              {payment.status !== 'verified' && payment.status !== 'failed' && (
                <Card>
                  <CardHeader>
                    <Heading size="md">Payment Adjustment</Heading>
                  </CardHeader>
                  <CardBody>
                    <Grid templateColumns="repeat(auto-fit, minmax(200px, 1fr))" gap={4}>
                      <FormControl>
                        <FormLabel>Adjustment Amount ($)</FormLabel>
                        <NumberInput
                          value={adjustmentAmount}
                          onChange={(value) => setAdjustmentAmount(value)}
                          precision={2}
                          step={0.01}
                        >
                          <NumberInputField placeholder="0.00" />
                          <NumberInputStepper>
                            <NumberIncrementStepper />
                            <NumberDecrementStepper />
                          </NumberInputStepper>
                        </NumberInput>
                      </FormControl>

                      <FormControl>
                        <FormLabel>Reason</FormLabel>
                        <Input
                          placeholder="Reason for adjustment"
                          value={adjustmentReason}
                          onChange={(e) => setAdjustmentReason(e.target.value)}
                        />
                      </FormControl>

                      <Box display="flex" alignItems="end">
                        <Button
                          colorScheme="orange"
                          onClick={handleAdjustPayment}
                          isDisabled={!adjustmentAmount || !adjustmentReason.trim()}
                        >
                          Apply Adjustment
                        </Button>
                      </Box>
                    </Grid>
                  </CardBody>
                </Card>
              )}

              {/* Detailed Information Tabs */}
              <Tabs index={activeTab} onChange={setActiveTab}>
                <TabList>
                  <Tab>Payment Details</Tab>
                  <Tab>Payment History</Tab>
                  <Tab>Documents ({documents.length})</Tab>
                  <Tab>Comments & Notes</Tab>
                </TabList>

                <TabPanels>
                  {/* Payment Details */}
                  <TabPanel px={0}>
                    <VStack spacing={6} align="stretch">
                      <Card>
                        <CardHeader>
                          <Heading size="md">Invoice Information</Heading>
                        </CardHeader>
                        <CardBody>
                          <Grid templateColumns="repeat(auto-fit, minmax(250px, 1fr))" gap={6}>
                            <VStack align="start" spacing={3}>
                              <Box>
                                <Text fontWeight="bold">Invoice Number</Text>
                                <Text>{payment.invoice_number}</Text>
                              </Box>
                              <Box>
                                <Text fontWeight="bold">Billing Period</Text>
                                <Text>{paymentDetails?.billing_period || 'N/A'}</Text>
                              </Box>
                              <Box>
                                <Text fontWeight="bold">Generated Date</Text>
                                <Text>{new Date(payment.created_at).toLocaleDateString()}</Text>
                              </Box>
                            </VStack>

                            <VStack align="start" spacing={3}>
                              <Box>
                                <Text fontWeight="bold">Payment Method</Text>
                                <Text>{paymentDetails?.payment_method || 'N/A'}</Text>
                              </Box>
                              <Box>
                                <Text fontWeight="bold">Transaction ID</Text>
                                <Text>{paymentDetails?.transaction_id || 'N/A'}</Text>
                              </Box>
                              <Box>
                                <Text fontWeight="bold">Reference Number</Text>
                                <Text>{paymentDetails?.reference_number || 'N/A'}</Text>
                              </Box>
                            </VStack>
                          </Grid>
                        </CardBody>
                      </Card>

                      <Card>
                        <CardHeader>
                          <Heading size="md">Breakdown</Heading>
                        </CardHeader>
                        <CardBody>
                          <Table variant="simple">
                            <Thead>
                              <Tr>
                                <Th>Description</Th>
                                <Th isNumeric>Amount</Th>
                              </Tr>
                            </Thead>
                            <Tbody>
                              <Tr>
                                <Td>Base Amount</Td>
                                <Td isNumeric>${payment.amount?.toLocaleString()}</Td>
                              </Tr>
                              {paymentDetails?.late_fee && (
                                <Tr>
                                  <Td>Late Fee</Td>
                                  <Td isNumeric color="red.500">
                                    ${paymentDetails.late_fee.toLocaleString()}
                                  </Td>
                                </Tr>
                              )}
                              {paymentDetails?.discount && (
                                <Tr>
                                  <Td>Discount</Td>
                                  <Td isNumeric color="green.500">
                                    -${paymentDetails.discount.toLocaleString()}
                                  </Td>
                                </Tr>
                              )}
                              <Tr fontWeight="bold">
                                <Td>Total Amount</Td>
                                <Td isNumeric>
                                  ${((payment.amount || 0) + 
                                     (paymentDetails?.late_fee || 0) - 
                                     (paymentDetails?.discount || 0)).toLocaleString()}
                                </Td>
                              </Tr>
                            </Tbody>
                          </Table>
                        </CardBody>
                      </Card>
                    </VStack>
                  </TabPanel>

                  {/* Payment History */}
                  <TabPanel px={0}>
                    {paymentHistory.length === 0 ? (
                      <Center py={8}>
                        <VStack>
                          <FiClock size={48} color="gray.300" />
                          <Text color="gray.500">No payment history</Text>
                        </VStack>
                      </Center>
                    ) : (
                      <Table variant="simple">
                        <Thead>
                          <Tr>
                            <Th>Date</Th>
                            <Th>Action</Th>
                            <Th>Amount</Th>
                            <Th>Status</Th>
                            <Th>Notes</Th>
                          </Tr>
                        </Thead>
                        <Tbody>
                          {paymentHistory.map((record) => (
                            <Tr key={record.id}>
                              <Td>{new Date(record.date).toLocaleString()}</Td>
                              <Td>{record.action}</Td>
                              <Td>{record.amount ? `$${record.amount.toLocaleString()}` : '-'}</Td>
                              <Td>
                                <Badge colorScheme={getStatusColor(record.status)}>
                                  {record.status}
                                </Badge>
                              </Td>
                              <Td>{record.notes || '-'}</Td>
                            </Tr>
                          ))}
                        </Tbody>
                      </Table>
                    )}
                  </TabPanel>

                  {/* Documents */}
                  <TabPanel px={0}>
                    {documents.length === 0 ? (
                      <Center py={8}>
                        <VStack>
                          <FiFileText size={48} color="gray.300" />
                          <Text color="gray.500">No documents available</Text>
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
                                  <Text fontSize="sm" color="gray.500">
                                    Uploaded: {new Date(doc.uploaded_at).toLocaleDateString()}
                                  </Text>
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
                              placeholder="Add a comment or note about this payment..."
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
          <Button colorScheme="blue" onClick={() => {/* TODO: Export payment details */}}>
            Export Details
          </Button>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
};

export default PaymentDetailModal;
