import React from 'react';
import {
  Box,
  Flex,
  IconButton,
  Button,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  MenuDivider,
  useColorModeValue,
  Text,
  HStack,
  Avatar,
  useColorMode,
  Badge
} from '@chakra-ui/react';
import { FiMenu, FiChevronDown, FiBell, FiSun, FiMoon, FiUser, FiSettings, FiLogOut } from 'react-icons/fi';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../../utils/authContext';

const AdminHeader = () => {
  const { user, logout } = useAuth();
  const { colorMode, toggleColorMode } = useColorMode();
  const navigate = useNavigate();
  
  const bgColor = useColorModeValue('white', 'gray.800');
  const borderColor = useColorModeValue('gray.200', 'gray.700');

  const handleLogout = () => {
    logout();
    navigate('/admin/login');
  };

  return (
    <Box
      position="fixed"
      as="header"
      top="0"
      left={{ base: 0, md: 60 }}
      right="0"
      zIndex="2"
      bg={bgColor}
      borderBottomWidth="1px"
      borderBottomColor={borderColor}
      boxShadow="sm"
    >
      <Flex
        h="16"
        alignItems="center"
        justifyContent="space-between"
        px={{ base: 4, md: 6 }}
      >
        <IconButton
          display={{ base: 'flex', md: 'none' }}
          variant="outline"
          aria-label="open menu"
          icon={<FiMenu />}
        />

        <Text
          fontSize="lg"
          fontWeight="bold"
          display={{ base: 'flex', md: 'none' }}
        >
          Rusunawa Admin
        </Text>

        <Flex alignItems="center">
          <Menu>
            <MenuButton
              as={IconButton}
              size="lg"
              variant="ghost"
              aria-label="notifications"
              icon={
                <>
                  <FiBell />
                  <Badge
                    colorScheme="red"
                    position="absolute"
                    top="0"
                    right="0"
                    borderRadius="full"
                    boxSize="1.25em"
                    fontSize="0.8em"
                  >
                    3
                  </Badge>
                </>
              }
              mr={2}
            />
            <MenuList>
              <MenuItem>New booking request</MenuItem>
              <MenuItem>Document approval needed</MenuItem>
              <MenuItem>Payment confirmation</MenuItem>
            </MenuList>
          </Menu>

          <IconButton
            icon={colorMode === 'light' ? <FiMoon /> : <FiSun />}
            onClick={toggleColorMode}
            aria-label="Toggle color mode"
            variant="ghost"
            mr={2}
          />

          <Menu>
            <MenuButton
              as={Button}
              rounded="full"
              variant="link"
              cursor="pointer"
              minW={0}
            >
              <HStack>
                <Avatar
                  size="sm"
                  name={user?.name || 'Admin User'}
                  src={user?.avatarUrl}
                />
                <Box display={{ base: 'none', md: 'flex' }} alignItems="flex-start">
                  <Text fontSize="sm" fontWeight="500">
                    {user?.name || 'Admin User'}
                  </Text>
                  <Text fontSize="xs" color="gray.500">
                    {user?.role || 'Admin'}
                  </Text>
                </Box>
                <Box display={{ base: 'none', md: 'block' }}>
                  <FiChevronDown />
                </Box>
              </HStack>
            </MenuButton>
            <MenuList>
              <MenuItem icon={<FiUser />} onClick={() => navigate('/admin/profile')}>
                Profile
              </MenuItem>
              <MenuItem icon={<FiSettings />} onClick={() => navigate('/admin/settings')}>
                Settings
              </MenuItem>
              <MenuDivider />
              <MenuItem icon={<FiLogOut />} onClick={handleLogout}>
                Logout
              </MenuItem>
            </MenuList>
          </Menu>
        </Flex>
      </Flex>
    </Box>
  );
};

export default AdminHeader;
