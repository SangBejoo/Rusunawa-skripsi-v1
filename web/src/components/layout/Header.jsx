import React from 'react';
import {
  Box,
  Flex,
  IconButton,
  Text,
  HStack,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  Avatar,
  useColorModeValue,
  useBreakpointValue
} from '@chakra-ui/react';
import { FiMenu, FiBell, FiChevronDown } from 'react-icons/fi';
import { useAuth } from '../../utils/authContext';

const Header = ({ onOpenSidebar }) => {
  const { user, logout } = useAuth();
  const showMobileNav = useBreakpointValue({ base: true, md: false });
  
  return (
    <Flex
      as="header"
      align="center"
      justify="space-between"
      w="full"
      px="4"
      bg={useColorModeValue('white', 'gray.800')}
      borderBottomWidth="1px"
      borderBottomColor={useColorModeValue('gray.200', 'gray.700')}
      h="16"
      boxShadow="sm"
    >
      {showMobileNav && (
        <IconButton
          aria-label="Open menu"
          variant="ghost"
          mr="2"
          icon={<FiMenu />}
          onClick={onOpenSidebar}
        />
      )}
      
      <Text 
        fontSize="lg" 
        fontWeight="semibold"
        display={{ base: 'none', md: 'block' }}
      >
        Admin Dashboard
      </Text>

      <HStack spacing={{ base: '2', md: '4' }}>
        <IconButton
          aria-label="Notifications"
          icon={<FiBell />}
          variant="ghost"
          size="md"
        />

        <Menu>
          <MenuButton 
            py={2}
            transition="all 0.3s"
            _focus={{ boxShadow: 'none' }}
          >
            <HStack>
              <Avatar
                size="sm"
                name={user?.name || 'Admin User'}
              />
              <Text 
                fontSize="sm" 
                display={{ base: 'none', md: 'block' }}
              >
                {user?.name || 'Admin User'}
              </Text>
              <FiChevronDown />
            </HStack>
          </MenuButton>
          <MenuList fontSize="sm">
            <MenuItem>Profile</MenuItem>
            <MenuItem>Settings</MenuItem>
            <MenuItem onClick={logout}>Sign out</MenuItem>
          </MenuList>
        </Menu>
      </HStack>
    </Flex>
  );
};

export default Header;
