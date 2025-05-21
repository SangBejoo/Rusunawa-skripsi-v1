import React from 'react';
import { 
  Box, 
  Flex, 
  Text, 
  HStack, 
  Button, 
  Menu, 
  MenuButton, 
  MenuList, 
  MenuItem, 
  Avatar,
  IconButton,
  useColorModeValue 
} from '@chakra-ui/react';
import { Link as RouterLink, useNavigate } from 'react-router-dom';
import { ChevronDownIcon, HamburgerIcon } from '@chakra-ui/icons';
import { useAuth } from '../../utils/authContext';

const Navbar = () => {
  const { isAuthenticated, currentUser, logout } = useAuth();
  const navigate = useNavigate();
  
  const handleLogout = () => {
    logout();
    navigate('/admin/login');
  };
  
  const bg = useColorModeValue('white', 'gray.800');
  const borderColor = useColorModeValue('gray.200', 'gray.700');
  
  return (
    <Box bg={bg} px={4} boxShadow="sm" position="sticky" top={0} zIndex={100}>
      <Flex h={16} alignItems="center" justifyContent="space-between">
        <HStack spacing={8} alignItems="center">
          <Text
            as={RouterLink}
            to="/admin"
            fontWeight="bold"
            fontSize="xl"
            color="brand.500"
          >
            RUSUNAWA ADMIN
          </Text>
        </HStack>
        
        <Flex alignItems="center">
          {isAuthenticated ? (
            <Menu>
              <MenuButton
                as={Button}
                variant="ghost"
                rightIcon={<ChevronDownIcon />}
                padding="2"
              >
                <HStack>
                  <Avatar size="sm" name={currentUser?.name || 'User'} />
                  <Text display={{ base: 'none', md: 'block' }}>
                    {currentUser?.name || 'User'}
                  </Text>
                </HStack>
              </MenuButton>
              <MenuList>
                <MenuItem as={RouterLink} to="/profile">Profile</MenuItem>
                <MenuItem onClick={handleLogout}>Logout</MenuItem>
              </MenuList>
            </Menu>
          ) : (
            <HStack spacing={2}>
              <Button as={RouterLink} to="/login" variant="ghost">Login</Button>
              <Button as={RouterLink} to="/register" colorScheme="blue">Register</Button>
            </HStack>
          )}
        </Flex>
      </Flex>
    </Box>
  );
};

export default Navbar;
