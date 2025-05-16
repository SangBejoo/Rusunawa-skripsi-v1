import React, { useEffect, useState } from 'react';
import {
  Box,
  Heading,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Button,
  useToast,
  Flex,
  Input,
  InputGroup,
  InputLeftElement,
  Text,
  Badge,
  IconButton,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalFooter,
  ModalCloseButton,
  FormControl,
  FormLabel,
  useDisclosure,
  Select,
  Spinner,
  Alert,
  AlertIcon,
} from '@chakra-ui/react';
import { SearchIcon, EditIcon, DeleteIcon } from '@chakra-ui/icons';
import userService from '../services/userService';

const UserManagement = () => {
  const [users, setUsers] = useState([]);
  const [selectedUser, setSelectedUser] = useState(null);
  const [searchTerm, setSearchTerm] = useState('');
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [totalCount, setTotalCount] = useState(0);
  const [error, setError] = useState(null);
  const { isOpen, onOpen, onClose } = useDisclosure();
  const toast = useToast();
  
  const fetchUsers = async () => {
    setLoading(true);
    setError(null);
    try {
      const response = await userService.getUsers(page, 10);
      
      if (response && response.users) {
        setUsers(response.users);
        setTotalCount(response.total_count);
        setTotalPages(Math.ceil(response.total_count / 10));
      }
    } catch (err) {
      console.error("Failed to fetch users:", err);
      setError("Failed to load users. Please try again.");
    } finally {
      setLoading(false);
    }
  };
  
  useEffect(() => {
    fetchUsers();
  }, [page]);
  
  const handleEdit = (user) => {
    setSelectedUser(user);
    onOpen();
  };
  
  const handleDelete = async (userId) => {
    if (window.confirm("Are you sure you want to delete this user?")) {
      try {
        await userService.deleteUser(userId);
        
        toast({
          title: "User deleted",
          description: "User has been deleted successfully",
          status: "success",
          duration: 3000,
          isClosable: true,
        });
        
        fetchUsers(); // Refresh the list
      } catch (err) {
        toast({
          title: "Error",
          description: err.message || "Failed to delete user",
          status: "error",
          duration: 5000,
          isClosable: true,
        });
      }
    }
  };
  
  const filteredUsers = users.filter(user => 
    user.name?.toLowerCase().includes(searchTerm.toLowerCase()) || 
    user.email?.toLowerCase().includes(searchTerm.toLowerCase())
  );
  
  return (
    <Box>
      <Heading mb={5}>User Management</Heading>
      
      <Flex mb={5} justifyContent="space-between" alignItems="center">
        <InputGroup maxWidth="300px">
          <InputLeftElement pointerEvents="none">
            <SearchIcon color="gray.400" />
          </InputLeftElement>
          <Input 
            placeholder="Search users..." 
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
          />
        </InputGroup>
      </Flex>
      
      {error && (
        <Alert status="error" mb={5}>
          <AlertIcon />
          {error}
        </Alert>
      )}
      
      {loading ? (
        <Flex justifyContent="center" alignItems="center" height="200px">
          <Spinner size="xl" />
        </Flex>
      ) : (
        <>
          {filteredUsers.length === 0 ? (
            <Box p={5} textAlign="center">
              <Text>No users found</Text>
            </Box>
          ) : (
            <Box overflowX="auto">
              <Table variant="simple">
                <Thead>
                  <Tr>
                    <Th>Name</Th>
                    <Th>Email</Th>
                    <Th>Created</Th>
                    <Th width="150px">Actions</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {filteredUsers.map(user => (
                    <Tr key={user.id}>
                      <Td>{user.name}</Td>
                      <Td>{user.email}</Td>
                      <Td>
                        {user.created_at ? new Date(user.created_at).toLocaleDateString() : 'N/A'}
                      </Td>
                      <Td>
                        <IconButton
                          icon={<EditIcon />}
                          size="sm"
                          mr={2}
                          aria-label="Edit user"
                          onClick={() => handleEdit(user)}
                        />
                        <IconButton
                          icon={<DeleteIcon />}
                          size="sm"
                          aria-label="Delete user"
                          colorScheme="red"
                          onClick={() => handleDelete(user.id)}
                        />
                      </Td>
                    </Tr>
                  ))}
                </Tbody>
              </Table>
            </Box>
          )}
          
          {/* Pagination */}
          <Flex mt={5} justifyContent="space-between" alignItems="center">
            <Text>
              Showing {users.length} of {totalCount} users
            </Text>
            <Flex>
              <Button
                size="sm"
                onClick={() => setPage(prev => Math.max(prev - 1, 1))}
                isDisabled={page === 1}
                mr={2}
              >
                Previous
              </Button>
              <Button
                size="sm"
                onClick={() => setPage(prev => Math.min(prev + 1, totalPages))}
                isDisabled={page === totalPages}
              >
                Next
              </Button>
            </Flex>
          </Flex>
        </>
      )}
      
      {/* Edit User Modal */}
      <Modal isOpen={isOpen} onClose={onClose}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Edit User</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            {selectedUser && (
              <Box>
                <FormControl mb={4}>
                  <FormLabel>Name</FormLabel>
                  <Input 
                    value={selectedUser.name || ''}
                    onChange={(e) => setSelectedUser({...selectedUser, name: e.target.value})}
                  />
                </FormControl>
                <FormControl mb={4}>
                  <FormLabel>Email</FormLabel>
                  <Input 
                    value={selectedUser.email || ''}
                    onChange={(e) => setSelectedUser({...selectedUser, email: e.target.value})}
                  />
                </FormControl>
              </Box>
            )}
          </ModalBody>
          <ModalFooter>
            <Button mr={3} onClick={onClose}>
              Cancel
            </Button>
            <Button colorScheme="blue">
              Save Changes
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </Box>
  );
};

export default UserManagement;
