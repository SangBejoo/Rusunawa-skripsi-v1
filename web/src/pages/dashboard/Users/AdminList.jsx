import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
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
  MenuItem
} from '@chakra-ui/react';
import { AddIcon, EditIcon, DeleteIcon, ChevronDownIcon } from '@chakra-ui/icons';
import { Link } from 'react-router-dom';
import api from '../../../utils/api';
import adminService from '../../../services/adminService';

const AdminList = () => {
  const [admins, setAdmins] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [adminToDelete, setAdminToDelete] = useState(null);
  const { isOpen, onOpen, onClose } = useDisclosure();
  const cancelRef = React.useRef();
  const toast = useToast();

  useEffect(() => {
    fetchAdmins();
  }, []);

  const fetchAdmins = async () => {
    setLoading(true);
    try {
      // Get only admin users by filtering with role
      const response = await api.get('/v1/users', {
        params: { role: 'admin' }
      });
      setAdmins(response.data.users || []);
    } catch (error) {
      console.error('Failed to fetch admin users:', error);
      setError('Failed to load administrators. Please try again later.');
    } finally {
      setLoading(false);
    }
  };

  const handleDeleteClick = (admin) => {
    setAdminToDelete(admin);
    onOpen();
  };

  const handleDeleteConfirm = async () => {
    try {
      await api.delete(`/v1/users/${adminToDelete.id}`);
      
      setAdmins(admins.filter(admin => admin.id !== adminToDelete.id));
      
      toast({
        title: 'Admin deleted',
        description: `${adminToDelete.name} has been successfully removed.`,
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
    } catch (error) {
      toast({
        title: 'Error',
        description: 'Failed to delete administrator. Please try again.',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      onClose();
      setAdminToDelete(null);
    }
  };

  if (loading) {
    return (
      <Flex justify="center" align="center" height="200px">
        <Spinner size="xl" />
      </Flex>
    );
  }

  if (error) {
    return (
      <Box textAlign="center" py="10">
        <Text color="red.500" mb="4">{error}</Text>
        <Button onClick={fetchAdmins} colorScheme="brand">
          Try Again
        </Button>
      </Box>
    );
  }

  return (
    <Box>
      <Flex justifyContent="space-between" alignItems="center" mb="6">
        <Text fontSize="xl" fontWeight="medium">Administrator Accounts</Text>
        <Button
          leftIcon={<AddIcon />}
          colorScheme="brand"
          as={Link}
          to="/admin/users/create-admin"
        >
          Add Administrator
        </Button>
      </Flex>

      {admins.length === 0 ? (
        <Box textAlign="center" py="10">
          <Text>No administrators found. Click the button above to add your first administrator.</Text>
        </Box>
      ) : (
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
              {admins.map(admin => (
                <Tr key={admin.id}>
                  <Td fontWeight="medium">{admin.name}</Td>
                  <Td>{admin.email}</Td>
                  <Td>
                    <Badge colorScheme={
                      admin.role === 'supervisor' ? 'purple' : 
                      admin.role === 'admin' ? 'blue' : 'green'
                    }>
                      {admin.role || 'admin'}
                    </Badge>
                  </Td>
                  <Td>
                    {/* Fix: Handle both proto timestamp and string date */}
                    {admin.created_at
                      ? (
                          admin.created_at.seconds
                            ? new Date(admin.created_at.seconds * 1000).toLocaleDateString()
                            : (
                                !isNaN(new Date(admin.created_at).getTime())
                                  ? new Date(admin.created_at).toLocaleDateString()
                                  : '-'
                              )
                        )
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
                          to={`/admin/users/edit/${admin.id}`}
                        >
                          Edit
                        </MenuItem>
                        <MenuItem 
                          icon={<DeleteIcon />} 
                          color="red.500"
                          onClick={() => handleDeleteClick(admin)}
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

      {/* Delete Confirmation Dialog */}
      <AlertDialog
        isOpen={isOpen}
        leastDestructiveRef={cancelRef}
        onClose={onClose}
      >
        <AlertDialogOverlay>
          <AlertDialogContent>
            <AlertDialogHeader fontSize="lg" fontWeight="bold">
              Delete Administrator
            </AlertDialogHeader>

            <AlertDialogBody>
              Are you sure you want to delete {adminToDelete?.name}? This action cannot be undone.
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
    </Box>
  );
};

export default AdminList;
