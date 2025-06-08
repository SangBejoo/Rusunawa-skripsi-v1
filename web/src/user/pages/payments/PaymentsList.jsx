import React, { useState, useEffect } from 'react';
import {
  Box,
  Text,
  Heading,
  Flex,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  IconButton,
  Input,
  InputGroup,
  InputLeftElement,
  Select,
  HStack,
  Image,
  Button,
  useDisclosure,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalCloseButton,
  useToast,
} from '@chakra-ui/react';
import { 
  FiSearch, 
  FiMoreVertical, 
  FiEye, 
  FiCheck, 
  FiX,
  FiDownload,
  FiFilter 
} from 'react-icons/fi';
import { useNavigate } from 'react-router-dom';
import { format } from 'date-fns';
import AdminLayout from '../../components/layout/AdminLayout';

// Sample data for payments
const samplePayments = [
  {
    id: 1,
    invoiceId: 101,
    tenant: { id: 201, name: 'John Doe' },
    amount: 350000,
    paymentMethod: 'midtrans',
    paymentChannel: 'bank_transfer',
    status: 'success',
    transactionId: 'MID-TRX-123456',
    paymentDate: '2023-07-10T14:30:00Z',
    receiptUrl: 'https://via.placeholder.com/150',
  },
  {
    id: 2,
    invoiceId: 102,
    tenant: { id: 202, name: 'Jane Smith' },
    amount: 350000,
    paymentMethod: 'manual_upload',
    paymentChannel: 'bank_transfer',
    status: 'waiting_approval',
    transactionId: 'MAN-TRX-123457',
    paymentDate: '2023-07-12T10:15:00Z',
    receiptUrl: 'https://via.placeholder.com/150',
  },
  {
    id: 3,
    invoiceId: 103,
    tenant: { id: 203, name: 'Michael Brown' },
    amount: 750000,
    paymentMethod: 'midtrans',
    paymentChannel: 'credit_card',
    status: 'pending',
    transactionId: 'MID-TRX-123458',
    paymentDate: '2023-07-15T09:45:00Z',
    receiptUrl: '',
  },
  {
    id: 4,
    invoiceId: 104,
    tenant: { id: 204, name: 'Robert Johnson' },
    amount: 300000,
    paymentMethod: 'manual_upload',
    paymentChannel: 'bank_transfer',
    status: 'failed',
    transactionId: 'MAN-TRX-123459',
    paymentDate: '2023-07-18T16:20:00Z',
    receiptUrl: 'https://via.placeholder.com/150',
  },
  {
    id: 5,
    invoiceId: 105,
    tenant: { id: 205, name: 'Sarah Williams' },
    amount: 500000,
    paymentMethod: 'midtrans',
    paymentChannel: 'gopay',
    status: 'success',
    transactionId: 'MID-TRX-123460',
    paymentDate: '2023-07-20T11:30:00Z',
    receiptUrl: '',
  },
];

const PaymentsList = () => {
  const [payments, setPayments] = useState([]);
  const [searchText, setSearchText] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [methodFilter, setMethodFilter] = useState('');
  const [loading, setLoading] = useState(true);
  const [selectedReceipt, setSelectedReceipt] = useState(null);
  
  const navigate = useNavigate();
  const toast = useToast();
  const { isOpen, onOpen, onClose } = useDisclosure();
  
  // Fetch payments (simulated)
  useEffect(() => {
    const fetchPayments = async () => {
      setLoading(true);
      try {
        // This would be an API call in a real application
        setTimeout(() => {
          setPayments(samplePayments);
          setLoading(false);
        }, 500);
      } catch (error) {
        console.error('Error fetching payments:', error);
        toast({
          title: 'Error',
          description: 'Failed to load payments',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        setLoading(false);
      }
    };
    
    fetchPayments();
  }, [toast]);
  
  // Filter payments based on search and filters
  const filteredPayments = payments.filter(payment => {
    // Search text filter (tenant name, transaction ID)
    const matchesSearch = 
      payment.tenant.name.toLowerCase().includes(searchText.toLowerCase()) ||
      payment.transactionId.toLowerCase().includes(searchText.toLowerCase());
    
    // Status filter
    const matchesStatus = statusFilter ? payment.status === statusFilter : true;
    
    // Method filter
    const matchesMethod = methodFilter ? payment.paymentMethod === methodFilter : true;
    
    return matchesSearch && matchesStatus && matchesMethod;
  });
  
  const handleViewPayment = (id) => {
    navigate(`/admin/payments/${id}`);
  };
  
  const handleViewReceipt = (payment) => {
    setSelectedReceipt(payment);
    onOpen();
  };
  
  const handleApprovePayment = (id) => {
    // This would call an API to approve the payment
    const updatedPayments = payments.map(payment => 
      payment.id === id ? { ...payment, status: 'success' } : payment
    );
    setPayments(updatedPayments);
    
    toast({
      title: 'Payment approved',
      description: `Payment #${id} has been approved.`,
      status: 'success',
      duration: 3000,
      isClosable: true,
    });
  };
  
  const handleRejectPayment = (id) => {
    // This would call an API to reject the payment
    const updatedPayments = payments.map(payment => 
      payment.id === id ? { ...payment, status: 'failed' } : payment
    );
    setPayments(updatedPayments);
    
    toast({
      title: 'Payment rejected',
      description: `Payment #${id} has been rejected.`,
      status: 'error',
      duration: 3000,
      isClosable: true,
    });
  };
  
  const getStatusColor = (status) => {
    switch (status) {
      case 'success':
        return 'green';
      case 'pending':
        return 'yellow';
      case 'waiting_approval':
        return 'blue';
      case 'failed':
        return 'red';
      case 'refunded':
        return 'purple';
      default:
        return 'gray';
    }
  };
  
  const getStatusText = (status) => {
    switch (status) {
      case 'waiting_approval':
        return 'Waiting Approval';
      default:
        return status.charAt(0).toUpperCase() + status.slice(1);
    }
  };
  
  const getMethodText = (method) => {
    switch (method) {
      case 'midtrans':
        return 'Midtrans';
      case 'manual_upload':
        return 'Manual Upload';
      default:
        return method;
    }
  };
  
  return (
    <AdminLayout>
      <Box>
        <Heading mb={5} size="lg">Payment Management</Heading>
        
        {/* Filters */}
        <Flex 
          direction={{ base: "column", md: "row" }} 
          mb={6} 
          gap={4} 
          justify="space-between"
        >
          <InputGroup maxW={{ md: "320px" }}>
            <InputLeftElement pointerEvents="none">
              <FiSearch color="gray.300" />
            </InputLeftElement>
            <Input
              placeholder="Search tenant or transaction ID"
              value={searchText}
              onChange={(e) => setSearchText(e.target.value)}
              bg="white"
            />
          </InputGroup>
          
          <HStack spacing={4}>
            <Select
              bg="white"
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              placeholder="All Statuses"
              maxW="200px"
            >
              <option value="success">Success</option>
              <option value="pending">Pending</option>
              <option value="waiting_approval">Waiting Approval</option>
              <option value="failed">Failed</option>
              <option value="refunded">Refunded</option>
            </Select>
            
            <Select
              bg="white"
              value={methodFilter}
              onChange={(e) => setMethodFilter(e.target.value)}
              placeholder="All Methods"
              maxW="200px"
            >
              <option value="midtrans">Midtrans</option>
              <option value="manual_upload">Manual Upload</option>
            </Select>
          </HStack>
        </Flex>
        
        {/* Payments Table */}
        <Box 
          bg="white" 
          shadow="sm" 
          borderRadius="lg"
          overflowX="auto"
        >
          <Table variant="simple">
            <Thead bg="gray.50">
              <Tr>
                <Th>ID</Th>
                <Th>Tenant</Th>
                <Th>Amount</Th>
                <Th>Method</Th>
                <Th>Status</Th>
                <Th>Transaction ID</Th>
                <Th>Date</Th>
                <Th>Actions</Th>
              </Tr>
            </Thead>
            <Tbody>
              {loading ? (
                <Tr>
                  <Td colSpan={8} textAlign="center" py={4}>
                    Loading payments...
                  </Td>
                </Tr>
              ) : filteredPayments.length > 0 ? (
                filteredPayments.map(payment => (
                  <Tr key={payment.id}>
                    <Td>#{payment.id}</Td>
                    <Td>{payment.tenant.name}</Td>
                    <Td>Rp {payment.amount.toLocaleString()}</Td>
                    <Td>{getMethodText(payment.paymentMethod)}</Td>
                    <Td>
                      <Badge 
                        colorScheme={getStatusColor(payment.status)} 
                        borderRadius="full"
                        px={2}
                        py={1}
                      >
                        {getStatusText(payment.status)}
                      </Badge>
                    </Td>
                    <Td>
                      <Text fontSize="sm" fontFamily="mono">
                        {payment.transactionId}
                      </Text>
                    </Td>
                    <Td>{format(new Date(payment.paymentDate), 'MMM d, yyyy')}</Td>
                    <Td>
                      <Menu>
                        <MenuButton
                          as={IconButton}
                          icon={<FiMoreVertical />}
                          variant="ghost"
                          size="sm"
                        />
                        <MenuList>
                          <MenuItem icon={<FiEye />} onClick={() => handleViewPayment(payment.id)}>
                            View Details
                          </MenuItem>
                          
                          {payment.receiptUrl && (
                            <MenuItem 
                              icon={<FiEye />} 
                              onClick={() => handleViewReceipt(payment)}
                            >
                              View Receipt
                            </MenuItem>
                          )}
                          
                          {payment.status === 'waiting_approval' && (
                            <>
                              <MenuItem 
                                icon={<FiCheck />} 
                                color="green.500" 
                                onClick={() => handleApprovePayment(payment.id)}
                              >
                                Approve
                              </MenuItem>
                              <MenuItem 
                                icon={<FiX />} 
                                color="red.500" 
                                onClick={() => handleRejectPayment(payment.id)}
                              >
                                Reject
                              </MenuItem>
                            </>
                          )}
                        </MenuList>
                      </Menu>
                    </Td>
                  </Tr>
                ))
              ) : (
                <Tr>
                  <Td colSpan={8} textAlign="center" py={4}>
                    No payments found matching the filters.
                  </Td>
                </Tr>
              )}
            </Tbody>
          </Table>
        </Box>
        
        {/* Receipt Modal */}
        <Modal isOpen={isOpen} onClose={onClose} size="lg">
          <ModalOverlay />
          <ModalContent>
            <ModalHeader>Payment Receipt</ModalHeader>
            <ModalCloseButton />
            <ModalBody pb={6}>
              {selectedReceipt && (
                <Box>
                  <Flex direction="column" align="center">
                    <Image 
                      src={selectedReceipt.receiptUrl} 
                      alt="Payment receipt" 
                      maxH="500px"
                      mb={4}
                    />
                    <Button 
                      leftIcon={<FiDownload />} 
                      colorScheme="brand" 
                      mt={2} 
                      mb={4}
                    >
                      Download Receipt
                    </Button>
                  </Flex>
                  <Box>
                    <Text fontWeight="bold">Payment Details:</Text>
                    <Text>Transaction ID: {selectedReceipt.transactionId}</Text>
                    <Text>Amount: Rp {selectedReceipt.amount.toLocaleString()}</Text>
                    <Text>Date: {format(new Date(selectedReceipt.paymentDate), 'PPpp')}</Text>
                    <Text>Method: {getMethodText(selectedReceipt.paymentMethod)}</Text>
                    <Text>Status: {getStatusText(selectedReceipt.status)}</Text>
                  </Box>
                  
                  {selectedReceipt.status === 'waiting_approval' && (
                    <Flex mt={4} justify="space-between">
                      <Button 
                        colorScheme="green" 
                        leftIcon={<FiCheck />}
                        onClick={() => {
                          handleApprovePayment(selectedReceipt.id);
                          onClose();
                        }}
                      >
                        Approve Payment
                      </Button>
                      <Button 
                        colorScheme="red" 
                        leftIcon={<FiX />}
                        onClick={() => {
                          handleRejectPayment(selectedReceipt.id);
                          onClose();
                        }}
                      >
                        Reject Payment
                      </Button>
                    </Flex>
                  )}
                </Box>
              )}
            </ModalBody>
          </ModalContent>
        </Modal>
      </Box>
    </AdminLayout>
  );
};

export default PaymentsList;
