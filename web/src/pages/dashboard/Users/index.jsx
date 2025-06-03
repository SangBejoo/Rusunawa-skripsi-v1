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
  HStack,
  IconButton,
  useDisclosure,
  AlertDialog,
  AlertDialogBody,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogContent,
  AlertDialogOverlay,
  useToast,
  Text,
  Flex,
  Spinner,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel
} from '@chakra-ui/react';
import { AddIcon, EditIcon, DeleteIcon, ChevronDownIcon } from '@chakra-ui/icons';
import { Link } from 'react-router-dom';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import api from '../../../utils/api';
import { getRoleString } from '../../../utils/stringUtils';
import AdminList from './AdminList';
import TenantList from './TenantList';

const UserManagement = () => {
  const [users, setUsers] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [userToDelete, setUserToDelete] = useState(null);
  const { isOpen, onOpen, onClose } = useDisclosure();
  const cancelRef = React.useRef();
  const toast = useToast();

  useEffect(() => {
    fetchUsers();
  }, []);

  const fetchUsers = async () => {
    setLoading(true);
    try {
      const response = await api.get('/v1/users');
      setUsers(response.data.users || []);
    } catch (error) {
      console.error('Failed to fetch users:', error);
      setError('Failed to load users. Please try again later.');
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteClick = (user) => {
    setUserToDelete(user);
    onOpen();
  };

  const handleDeleteConfirm = async () => {
    try {
      await api.delete(`/v1/users/${userToDelete.id}`);
      
      setUsers(users.filter(user => user.id !== userToDelete.id));
      
      toast({
        title: 'User deleted',
        description: `${userToDelete.name} has been successfully removed.`,
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to delete user. Please try again.',        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      onClose();
      setUserToDelete(null);
    }
  };

  if (loading) {
    return (
      <DashboardLayout>
        <Flex justify="center" align="center" height="200px">
          <Spinner size="xl" />
        </Flex>
      </DashboardLayout>
    );
  }

  if (error) {
    return (
      <DashboardLayout>
        <Box textAlign="center" py="10">
          <Text color="red.500" mb="4">{error}</Text>
          <Button onClick={fetchUsers} colorScheme="brand">
            Try Again
          </Button>
        </Box>
      </DashboardLayout>
    );
  }

  return (
    <DashboardLayout>
      <Box>
        <Heading as="h1" size="lg" mb="6">User Management</Heading>
        
        <Tabs colorScheme="brand" variant="enclosed-colored">
          <TabList>
            <Tab>Administrators</Tab>
            <Tab>Tenants</Tab>
          </TabList>
          
          <TabPanels>
            <TabPanel px={0}>
              <Box overflowX="auto">
                <Table variant="simple">
                  <Thead>
                    <Tr>
                      <Th>Name</Th>
                      <Th>Email</Th>
                      <Th>Role</Th>
                      <Th>Created</Th>
                      <Th width="100px">Actions</Th>
                    </Tr>
                  </Thead>
                  <Tbody>
                    {users.filter(user => {
                      const role = getRoleString(user.role);
                      return role === 'admin' || role === 'super_admin' || role === 'wakil_direktorat';
                    }).map(user => {
                      const role = getRoleString(user.role);
                      return (
                        <Tr key={user.id}>
                          <Td fontWeight="medium">{user.name}</Td>
                          <Td>{user.email}</Td>
                          <Td>
                            <Badge colorScheme={
                              role === 'super_admin' ? 'red' :
                              role === 'wakil_direktorat' ? 'blue' :
                              role === 'admin' ? 'purple' : 'green'
                            }>
                              {role || 'user'}
                            </Badge>
                          </Td>
                          <Td>
                            {user.created_at && !isNaN(new Date(user.created_at).getTime())
                              ? new Date(user.created_at).toLocaleDateString()
                              : '-'}
                          </Td>
                          <Td>
                            <Menu>
                              <MenuButton as={Button} rightIcon={<ChevronDownIcon />} size="sm">
                                Actions
                              </MenuButton>
                              <MenuList>
                                <MenuItem 
                                  icon={<EditIcon />} 
                                  as={Link} 
                                  to={`/admin/users/edit/${user.id}`}
                                >
                                  Edit
                                </MenuItem>
                                <MenuItem 
                                  icon={<DeleteIcon />} 
                                  color="red.500"
                                  onClick={() => handleDeleteClick(user)}
                                >
                                  Delete
                                </MenuItem>
                              </MenuList>
                            </Menu>
                          </Td>
                        </Tr>
                      );
                    })}
                  </Tbody>
                </Table>
              </Box>
            </TabPanel>
            <TabPanel px={0}>
              <Box overflowX="auto">
                <Table variant="simple">
                  <Thead>
                    <Tr>
                      <Th>Name</Th>
                      <Th>Email</Th>
                      <Th>Role</Th>
                      <Th>Created</Th>
                      <Th width="100px">Actions</Th>
                    </Tr>
                  </Thead>
                  <Tbody>
                    {users.filter(user => {
                      const role = getRoleString(user.role);
                      return role !== 'admin' && role !== 'super_admin' && role !== 'wakil_direktorat';
                    }).map(user => {
                      const role = getRoleString(user.role);
                      return (
                        <Tr key={user.id}>
                          <Td fontWeight="medium">{user.name}</Td>
                          <Td>{user.email}</Td>
                          <Td>
                            <Badge colorScheme={role === 'penyewa' ? 'green' : 'gray'}>
                              {role || 'user'}
                            </Badge>
                          </Td>
                          <Td>
                            {user.created_at && !isNaN(new Date(user.created_at).getTime())
                              ? new Date(user.created_at).toLocaleDateString()
                              : '-'}
                          </Td>
                          <Td>
                            <Menu>
                              <MenuButton as={Button} rightIcon={<ChevronDownIcon />} size="sm">
                                Actions
                              </MenuButton>
                              <MenuList>
                                <MenuItem 
                                  icon={<EditIcon />} 
                                  as={Link} 
                                  to={`/admin/users/edit/${user.id}`}
                                >
                                  Edit
                                </MenuItem>
                                <MenuItem 
                                  icon={<DeleteIcon />} 
                                  color="red.500"
                                  onClick={() => handleDeleteClick(user)}
                                >
                                  Delete
                                </MenuItem>
                              </MenuList>
                            </Menu>
                          </Td>
                        </Tr>
                      );
                    })}
                  </Tbody>
                </Table>
              </Box>
            </TabPanel>
          </TabPanels>
        </Tabs>
      </Box>

      {/* Delete Confirmation Dialog */}
      <AlertDialog
        isOpen={isOpen}
        leastDestructiveRef={cancelRef}
        onClose={onClose}
      >
        <AlertDialogOverlay>
          <AlertDialogContent>
            <AlertDialogHeader fontSize="lg" fontWeight="bold">
              Delete User
            </AlertDialogHeader>

            <AlertDialogBody>
              Are you sure you want to delete {userToDelete?.name}? This action cannot be undone.
            </AlertDialogBody>

            <AlertDialogFooter>
              <Button ref={cancelRef} onClick={onClose}>
                Cancel
              </Button>
              <Button colorScheme="red" onClick={handleDeleteConfirm} ml={3}>
                Delete
              </Button>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialogOverlay>
      </AlertDialog>
    </DashboardLayout>
  );
};

export default UserManagement;
