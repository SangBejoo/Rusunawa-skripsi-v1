import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Heading,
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
  Input,
  Select,
  useToast,
  Flex,
  Spinner,
  Text
} from '@chakra-ui/react';
import { FiMoreVertical, FiEdit, FiTrash2, FiPlus } from 'react-icons/fi';
import api from '../utils/api';

const UserManagement = () => {
  const [users, setUsers] = useState([]);
  const [selectedUser, setSelectedUser] = useState(null);
  const [isLoading, setIsLoading] = useState(true);
  const [formData, setFormData] = useState({
    name: '',
    email: '',
    role: 'admin',
    password: ''
  });
  
  const toast = useToast();
  const { isOpen, onOpen, onClose } = useDisclosure();
  const deleteModalDisclosure = useDisclosure();
  
  // Mock data for demonstration
  const mockUsers = [
    { id: '1', name: 'Admin User', email: 'admin@example.com', role: 'admin', created_at: '2023-01-15T08:00:00Z' },
    { id: '2', name: 'Super Admin', email: 'superadmin@example.com', role: 'super_admin', created_at: '2023-01-15T08:30:00Z' },
    { id: '3', name: 'Wakil Direktorat', email: 'wakil@example.com', role: 'wakil_direktorat', created_at: '2023-02-10T10:15:00Z' },
  ];
  
  useEffect(() => {
    fetchUsers();
  }, []);
  
  const fetchUsers = async () => {
    setIsLoading(true);
    try {
      // In a real app, you would fetch users from your API
      // const response = await api.get('/v1/users');
      // setUsers(response.data);
      
      // Using mock data for now
      setTimeout(() => {
        setUsers(mockUsers);
        setIsLoading(false);
      }, 1000);
    } catch (error) {
      console.error('Error fetching users:', error);
      toast({
        title: 'Error',
        description: 'Failed to load users',
        status: 'error',
        duration: 5000,
        isClosable: true
      });
      setIsLoading(false);
    }
  };
  
  const handleAddUser = () => {
    setSelectedUser(null);
    setFormData({
      name: '',
      email: '',
      role: 'admin',
      password: ''
    });
    onOpen();
  };
  
  const handleEditUser = (user) => {
    setSelectedUser(user);
    setFormData({
      name: user.name,
      email: user.email,
      role: user.role,
      password: '' // Don't populate password field for security reasons
    });
    onOpen();
  };
  
  const handleDeleteUser = (user) => {
    setSelectedUser(user);
    deleteModalDisclosure.onOpen();
  };
  
  const confirmDeleteUser = async () => {
    try {
      // In a real app, you would delete the user via API
      // await api.delete(`/v1/users/${selectedUser.id}`);
      
      // For now, just remove from local state
      setUsers(users.filter(user => user.id !== selectedUser.id));
      
      toast({
        title: 'User deleted',
        description: `${selectedUser.name} has been deleted`,
        status: 'success',
        duration: 5000,
        isClosable: true
      });
      
      deleteModalDisclosure.onClose();
    } catch (error) {
      toast({
        title: 'Delete failed',
        description: error.message || 'There was an error deleting the user',
        status: 'error',
        duration: 5000,
        isClosable: true
      });
    }
  };
  
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: value
    }));
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    try {
      if (selectedUser) {
        // Update existing user
        // In a real app: await api.put(`/v1/users/${selectedUser.id}`, formData);
        
        // Update local state
        setUsers(users.map(user => 
          user.id === selectedUser.id ? { ...user, ...formData } : user
        ));
        
        toast({
          title: 'User updated',
          description: `${formData.name} has been updated`,
          status: 'success',
          duration: 5000,
          isClosable: true
        });
      } else {
        // Create new user
        // In a real app: const response = await api.post('/v1/users', formData);
        
        // Add to local state with a mock ID
        const newUser = {
          id: String(Date.now()),
          ...formData,
          created_at: new Date().toISOString()
        };
        setUsers([...users, newUser]);
        
        toast({
          title: 'User created',
          description: `${formData.name} has been created`,
          status: 'success',
          duration: 5000,
          isClosable: true
        });
      }
      
      onClose();
    } catch (error) {
      toast({
        title: selectedUser ? 'Update failed' : 'Creation failed',
        description: error.message || 'There was an error processing your request',
        status: 'error',
        duration: 5000,
        isClosable: true
      });
    }
  };
  
  // Get role badge color
  const getRoleBadgeColor = (role) => {
    switch(role) {
      case 'super_admin':
        return 'red';
      case 'admin':
        return 'blue';
      case 'wakil_direktorat':
        return 'green';
      default:
        return 'gray';
    }
  };

  if (isLoading) {
    return (
      <Flex justify="center" align="center" minH="500px">
        <Spinner size="xl" color="brand.500" />
      </Flex>
    );
  }

  return (
    <Box p={4}>
      <Flex justify="space-between" align="center" mb={6}>
        <Heading size="lg">User Management</Heading>
        <Button
          leftIcon={<FiPlus />}
          colorScheme="brand"
          onClick={handleAddUser}
        >
          Add User
        </Button>
      </Flex>
      
      {users.length === 0 ? (
        <Box textAlign="center" py={10}>
          <Text>No users found</Text>
        </Box>
      ) : (
        <Box overflowX="auto">
          <Table variant="simple">
            <Thead>
              <Tr>
                <Th>Name</Th>
                <Th>Email</Th>
                <Th>Role</Th>
                <Th>Created At</Th>
                <Th width="50px">Actions</Th>
              </Tr>
            </Thead>
            <Tbody>
              {users.map(user => (
                <Tr key={user.id}>
                  <Td>{user.name}</Td>
                  <Td>{user.email}</Td>
                  <Td>
                    <Badge colorScheme={getRoleBadgeColor(user.role)}>
                      {user.role}
                    </Badge>
                  </Td>
                  <Td>{new Date(user.created_at).toLocaleDateString()}</Td>
                  <Td>
                    <Menu placement="bottom-end">
                      <MenuButton
                        as={IconButton}
                        icon={<FiMoreVertical />}
                        variant="ghost"
                        size="sm"
                      />
                      <MenuList>
                        <MenuItem 
                          icon={<FiEdit />} 
                          onClick={() => handleEditUser(user)}
                        >
                          Edit
                        </MenuItem>
                        <MenuItem 
                          icon={<FiTrash2 />} 
                          onClick={() => handleDeleteUser(user)}
                          color="red.500"
                        >
                          Delete
                        </MenuItem>
                      </MenuList>
                    </Menu>
                  </Td>
                </Tr>
              ))}
            </Tbody>
          </Table>
        </Box>
      )}
      
      {/* Add/Edit User Modal */}
      <Modal isOpen={isOpen} onClose={onClose}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>
            {selectedUser ? 'Edit User' : 'Add New User'}
          </ModalHeader>
          <ModalCloseButton />
          <form onSubmit={handleSubmit}>
            <ModalBody pb={6}>
              <FormControl mb={4}>
                <FormLabel>Name</FormLabel>
                <Input
                  name="name"
                  value={formData.name}
                  onChange={handleChange}
                  placeholder="Full name"
                  required
                />
              </FormControl>

              <FormControl mb={4}>
                <FormLabel>Email</FormLabel>
                <Input
                  name="email"
                  type="email"
                  value={formData.email}
                  onChange={handleChange}
                  placeholder="Email address"
                  required
                />
              </FormControl>

              <FormControl mb={4}>
                <FormLabel>Role</FormLabel>
                <Select
                  name="role"
                  value={formData.role}
                  onChange={handleChange}
                  required
                >
                  <option value="admin">Admin</option>
                  <option value="super_admin">Super Admin</option>
                  <option value="wakil_direktorat">Wakil Direktorat</option>
                </Select>
              </FormControl>

              <FormControl>
                <FormLabel>
                  {selectedUser ? 'New Password (leave blank to keep current)' : 'Password'}
                </FormLabel>
                <Input
                  name="password"
                  type="password"
                  value={formData.password}
                  onChange={handleChange}
                  placeholder="Password"
                  required={!selectedUser}
                />
              </FormControl>
            </ModalBody>

            <ModalFooter>
              <Button colorScheme="brand" type="submit" mr={3}>
                {selectedUser ? 'Save Changes' : 'Add User'}
              </Button>
              <Button onClick={onClose}>Cancel</Button>
            </ModalFooter>
          </form>
        </ModalContent>
      </Modal>
      
      {/* Delete Confirmation Modal */}
      <Modal isOpen={deleteModalDisclosure.isOpen} onClose={deleteModalDisclosure.onClose}>
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>Confirm Deletion</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            Are you sure you want to delete <strong>{selectedUser?.name}</strong>? This action cannot be undone.
          </ModalBody>

          <ModalFooter>
            <Button colorScheme="red" mr={3} onClick={confirmDeleteUser}>
              Delete
            </Button>
            <Button onClick={deleteModalDisclosure.onClose}>Cancel</Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </Box>
  );
};

export default UserManagement;
