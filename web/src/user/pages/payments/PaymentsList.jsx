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
  Spinner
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
import paymentService from '../../services/paymentService';
import { Pagination } from '../../components/common/Pagination';

const PaymentsList = () => {
  const [payments, setPayments] = useState([]);
  const [searchText, setSearchText] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [methodFilter, setMethodFilter] = useState('');
  const [currentPage, setCurrentPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [loading, setLoading] = useState(true);
  const [selectedReceipt, setSelectedReceipt] = useState(null);
  
  const navigate = useNavigate();
  const toast = useToast();
  const { isOpen, onOpen, onClose } = useDisclosure();
  
  // Fetch payments from API
  useEffect(() => {
    const fetchPayments = async () => {
      setLoading(true);
      try {
        const params = {
          page: currentPage,
          limit: 10,
          status: statusFilter || undefined,
          paymentMethod: methodFilter || undefined,
          search: searchText || undefined
        };
        
        const response = await paymentService.getPayments(params);
        setPayments(response.data || []);
        setTotalPages(response.metadata?.totalPages || 1);
      } catch (error) {
        console.error('Error fetching payments:', error);
        toast({
          title: 'Error',
          description: error.message || 'Failed to load payments',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
      } finally {
        setLoading(false);
      }
    };
    
    fetchPayments();
  }, [toast, currentPage, statusFilter, methodFilter, searchText]);
  
  const handleViewPayment = (id) => {
    navigate(`/admin/payments/${id}`);
  };
  
  const handleViewReceipt = (payment) => {
    setSelectedReceipt(payment);
    onOpen();
  };
  
  const handleApprovePayment = async (id) => {
    try {
      await paymentService.approvePayment(id);
      
      // Update local state
      setPayments(prevPayments => 
        prevPayments.map(payment => 
          payment.id === id ? { ...payment, status: 'success' } : payment
        )
      );
      
      toast({
        title: 'Payment approved',
        description: `Payment #${id} has been approved.`,
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
    } catch (error) {
      console.error('Error approving payment:', error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to approve payment',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
  };
  
  const handleRejectPayment = async (id) => {
    try {
      await paymentService.rejectPayment(id);
      
      // Update local state
      setPayments(prevPayments => 
        prevPayments.map(payment => 
          payment.id === id ? { ...payment, status: 'failed' } : payment
        )
      );
      
      toast({
        title: 'Payment rejected',
        description: `Payment #${id} has been rejected.`,
        status: 'info',
        duration: 3000,
        isClosable: true,
      });
    } catch (error) {
      console.error('Error rejecting payment:', error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to reject payment',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    }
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
                    <Spinner size="md" color="blue.500" />
                    <Text mt={2}>Loading payments...</Text>
                  </Td>
                </Tr>
              ) : payments.length > 0 ? (
                payments.map(payment => (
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
                    <Text>No payments found matching the filters.</Text>
                  </Td>
                </Tr>
              )}
            </Tbody>
          </Table>
        </Box>
        
        {/* Pagination */}
        {totalPages > 1 && (
          <Flex justify="flex-end" mt={4}>
            <Pagination
              currentPage={currentPage}
              totalPages={totalPages}
              onPageChange={setCurrentPage}
            />
          </Flex>
        )}
        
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
