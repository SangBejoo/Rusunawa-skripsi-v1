import React from 'react';
import { 
  Box, 
  Flex, 
  Text, 
  Stack, 
  IconButton, 
  Button,
  HStack,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  MenuDivider,
  useColorModeValue,
  useDisclosure,
  Collapse,
  Link as ChakraLink,
  Avatar,
  Heading
} from '@chakra-ui/react';
import { Link, useNavigate, useLocation } from 'react-router-dom';
import { 
  HamburgerIcon, 
  CloseIcon, 
  ChevronDownIcon,
  BellIcon
} from '@chakra-ui/icons';
import { useAuth } from '../../context/authContext';

const NavItem = ({ children, to, active, ...rest }) => {
  const activeBg = useColorModeValue('blue.50', 'blue.900');
  const activeColor = useColorModeValue('blue.700', 'blue.200');
  const hoverBg = useColorModeValue('gray.100', 'gray.700');

  return (
    <ChakraLink 
      as={Link}
      to={to}
      px={2}
      py={2}
      rounded={'md'}
      bg={active ? activeBg : 'transparent'}
      color={active ? activeColor : undefined}
      _hover={{
        textDecoration: 'none',
        bg: hoverBg,
      }}
      {...rest}
    >
      {children}
    </ChakraLink>
  );
};

// Consider renaming this component to NavBar for consistency
const Navigation = () => {
  const { isAuthenticated, currentUser, logout } = useAuth();
  const { isOpen, onToggle } = useDisclosure();
  const navigate = useNavigate();
  const location = useLocation();

  const bgColor = useColorModeValue('white', 'gray.800');
  const borderColor = useColorModeValue('gray.200', 'gray.700');

  // Define main navigation items
  const navItems = [
    { label: 'Dashboard', path: '/admin/dashboard' },
    { label: 'Rooms', path: '/admin/rooms' },
    { label: 'Bookings', path: '/admin/bookings' },
    { label: 'Tenants', path: '/admin/tenants' },
    { label: 'Payments', path: '/admin/payments' },
  ];

  const handleLogout = () => {
    logout();
    navigate('/admin/login');
  };

  return (
    <Box>
      <Flex
        bg={bgColor}
        color={useColorModeValue('gray.600', 'white')}
        minH={'60px'}
        py={{ base: 2 }}
        px={{ base: 4, md: 8 }}
        borderBottom={1}
        borderStyle={'solid'}
        borderColor={borderColor}
        align={'center'}
        position="sticky"
        top="0"
        zIndex="1000"
        boxShadow="sm"
      >
        {/* Mobile menu button */}
        <Flex
          flex={{ base: 1, md: 'auto' }}
          ml={{ base: -2 }}
          display={{ base: 'flex', md: 'none' }}
        >
          <IconButton
            onClick={onToggle}
            icon={isOpen ? <CloseIcon w={3} h={3} /> : <HamburgerIcon w={5} h={5} />}
            variant={'ghost'}
            aria-label={'Toggle Navigation'}
          />
        </Flex>

        {/* Logo */}
        <Flex flex={{ base: 1 }} justify={{ base: 'center', md: 'start' }}>
          <Link to="/admin">
            <Heading
              textAlign={{ base: 'center', md: 'left' }}
              fontFamily={'heading'}
              fontSize="xl"
              color={useColorModeValue('blue.700', 'white')}
            >
              Rusunawa Admin
            </Heading>
          </Link>
        </Flex>

        {/* Desktop Navigation */}
        <HStack
          as={'nav'}
          spacing={4}
          display={{ base: 'none', md: 'flex' }}
        >
          {navItems.map((navItem) => (
            <NavItem 
              key={navItem.label} 
              to={navItem.path}
              active={location.pathname.startsWith(navItem.path)}
            >
              {navItem.label}
            </NavItem>
          ))}
        </HStack>

        {/* Authentication */}
        <Flex alignItems={'center'} ml={4}>
          {isAuthenticated ? (
            <Menu>
              <MenuButton
                as={Button}
                rounded={'full'}
                variant={'link'}
                cursor={'pointer'}
                minW={0}
              >
                <Avatar
                  size={'sm'}
                  name={currentUser?.name || 'Admin'}
                  bg="blue.500"
                />
              </MenuButton>
              <MenuList>
                <MenuItem as={Link} to="/admin/profile">Profile</MenuItem>
                <MenuItem as={Link} to="/admin/settings">Settings</MenuItem>
                <MenuDivider />
                <MenuItem onClick={handleLogout}>Logout</MenuItem>
              </MenuList>
            </Menu>
          ) : (
            <Button
              as={Link}
              to="/admin/login"
              display={{ base: 'none', md: 'inline-flex' }}
              fontSize={'sm'}
              fontWeight={600}
              colorScheme="blue"
            >
              Login
            </Button>
          )}
        </Flex>
      </Flex>

      {/* Mobile Menu */}
      <Collapse in={isOpen} animateOpacity>
        <Box
          bg={bgColor}
          p={4}
          display={{ md: 'none' }}
          borderBottom={1}
          borderStyle={'solid'}
          borderColor={borderColor}
        >
          <Stack as={'nav'} spacing={4}>
            {navItems.map((navItem) => (
              <NavItem 
                key={navItem.label} 
                to={navItem.path}
                active={location.pathname.startsWith(navItem.path)}
              >
                {navItem.label}
              </NavItem>
            ))}
            
            {!isAuthenticated && (
              <NavItem to="/admin/login">Login</NavItem>
            )}
          </Stack>
        </Box>
      </Collapse>
    </Box>
  );
};

export default Navigation; // Could be renamed to NavBar
