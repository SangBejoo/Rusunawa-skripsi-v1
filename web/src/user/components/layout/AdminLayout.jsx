import React, { useState } from 'react';
import {
  Box,
  Flex,
  HStack,
  VStack,
  Icon,
  Text,
  Avatar,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  MenuDivider,
  Button,
  IconButton,
  useDisclosure,
  Drawer,
  DrawerBody,
  DrawerHeader,
  DrawerOverlay,
  DrawerContent,
  DrawerCloseButton,
  Badge,
  Collapse,
  useColorModeValue
} from '@chakra-ui/react';
import {
  FiHome,
  FiUsers,
  FiCalendar,
  FiDollarSign,
  FiAlertCircle,
  FiSettings,
  FiLogOut,
  FiMenu,
  FiChevronDown,
  FiChevronRight,
  FiBarChart,
  FiFile
} from 'react-icons/fi';
import { MdApartment as FiBuilding } from 'react-icons/md';
import { Link as RouterLink, useLocation, useNavigate } from 'react-router-dom';
import { useAuth } from '../../context/AuthContext';

const navigation = [
  {
    name: 'Dashboard',
    href: '/admin/dashboard',
    icon: FiHome,
    badge: null
  },
  {
    name: 'Analytics',
    href: '/admin/analytics',
    icon: FiBarChart,
    badge: null
  },
  {
    name: 'Tenant Management',
    icon: FiUsers,
    badge: null,
    children: [
      { name: 'All Tenants', href: '/admin/tenants' },
      { name: 'Applications', href: '/admin/tenants/applications', badge: 'New' },
      { name: 'Waiting List', href: '/admin/tenants/waiting-list' },
    ]
  },
  {
    name: 'Room Management',
    icon: FiBuilding,
    badge: null,
    children: [
      { name: 'All Rooms', href: '/admin/rooms' },
      { name: 'Room Types', href: '/admin/rooms/types' },
      { name: 'Availability', href: '/admin/rooms/availability' },
    ]
  },
  {
    name: 'Booking Management',
    icon: FiCalendar,
    badge: null,
    children: [
      { name: 'All Bookings', href: '/admin/bookings' },
      { name: 'Pending Approval', href: '/admin/bookings/pending', badge: 'New' },
      { name: 'Booking Calendar', href: '/admin/bookings/calendar' },
    ]
  },
  {
    name: 'Payment Management',
    icon: FiDollarSign,
    badge: null,
    children: [
      { name: 'All Payments', href: '/admin/payments' },
      { name: 'Pending Verification', href: '/admin/payments/pending', badge: 'New' },
      { name: 'Invoices', href: '/admin/invoices' },
      { name: 'Payment Reports', href: '/admin/payments/reports' },
    ]
  },
  {
    name: 'Document Management',
    icon: FiFile,
    badge: null,
    children: [
      { name: 'All Documents', href: '/admin/documents' },
      { name: 'Pending Review', href: '/admin/documents/pending', badge: 'New' },
      { name: 'Document Types', href: '/admin/documents/types' },
    ]
  },
  {
    name: 'Issue Management',
    icon: FiAlertCircle,
    badge: null,
    children: [
      { name: 'All Issues', href: '/admin/issues' },
      { name: 'Open Issues', href: '/admin/issues/open', badge: 'High' },
      { name: 'Issue Categories', href: '/admin/issues/categories' },
    ]
  },
  {
    name: 'Settings',
    href: '/admin/settings',
    icon: FiSettings,
    badge: null
  }
];

const SidebarContent = ({ onClose, ...rest }) => {
  const location = useLocation();
  const [expandedItems, setExpandedItems] = useState({});

  const toggleExpanded = (index) => {
    setExpandedItems(prev => ({
      ...prev,
      [index]: !prev[index]
    }));
  };

  const isActiveLink = (href) => {
    return location.pathname === href || location.pathname.startsWith(href + '/');
  };

  const isParentActive = (item) => {
    if (item.href) return isActiveLink(item.href);
    return item.children?.some(child => isActiveLink(child.href));
  };

  const NavItem = ({ item, index }) => {
    const hasChildren = item.children && item.children.length > 0;
    const isExpanded = expandedItems[index];
    const isActive = isParentActive(item);

    if (hasChildren) {
      return (
        <Box>
          <Flex
            align="center"
            p="4"
            mx="4"
            borderRadius="lg"
            role="group"
            cursor="pointer"
            bg={isActive ? 'brand.500' : 'transparent'}
            color={isActive ? 'white' : 'gray.600'}
            _hover={{
              bg: isActive ? 'brand.600' : 'gray.100',
              color: isActive ? 'white' : 'gray.900',
            }}
            onClick={() => toggleExpanded(index)}
          >
            <Icon mr="4" fontSize="16" as={item.icon} />
            <Text flex="1" fontSize="sm" fontWeight="medium">
              {item.name}
            </Text>
            {item.badge && (
              <Badge ml="2" colorScheme={item.badge === 'New' ? 'blue' : 'red'} fontSize="xs">
                {item.badge}
              </Badge>
            )}
            <Icon
              as={isExpanded ? FiChevronDown : FiChevronRight}
              fontSize="12"
              transition="transform 0.2s"
            />
          </Flex>
          <Collapse in={isExpanded} animateOpacity>
            <VStack spacing={0} align="stretch" pl="8">
              {item.children.map((child, childIndex) => (
                <Flex
                  key={childIndex}
                  as={RouterLink}
                  to={child.href}
                  align="center"
                  p="3"
                  mx="4"
                  borderRadius="lg"
                  role="group"
                  cursor="pointer"
                  bg={isActiveLink(child.href) ? 'brand.100' : 'transparent'}
                  color={isActiveLink(child.href) ? 'brand.700' : 'gray.600'}
                  _hover={{
                    bg: 'brand.50',
                    color: 'brand.700',
                  }}
                  onClick={onClose}
                >
                  <Text fontSize="sm" fontWeight="medium" flex="1">
                    {child.name}
                  </Text>
                  {child.badge && (
                    <Badge
                      colorScheme={child.badge === 'New' ? 'blue' : 'red'}
                      fontSize="xs"
                    >
                      {child.badge}
                    </Badge>
                  )}
                </Flex>
              ))}
            </VStack>
          </Collapse>
        </Box>
      );
    }

    return (
      <Flex
        as={RouterLink}
        to={item.href}
        align="center"
        p="4"
        mx="4"
        borderRadius="lg"
        role="group"
        cursor="pointer"
        bg={isActive ? 'brand.500' : 'transparent'}
        color={isActive ? 'white' : 'gray.600'}
        _hover={{
          bg: isActive ? 'brand.600' : 'gray.100',
          color: isActive ? 'white' : 'gray.900',
        }}
        onClick={onClose}
      >
        <Icon mr="4" fontSize="16" as={item.icon} />
        <Text fontSize="sm" fontWeight="medium">
          {item.name}
        </Text>
        {item.badge && (
          <Badge
            ml="auto"
            colorScheme={item.badge === 'New' ? 'blue' : 'red'}
            fontSize="xs"
          >
            {item.badge}
          </Badge>
        )}
      </Flex>
    );
  };

  return (
    <Box
      bg="white"
      borderRight="1px"
      borderRightColor="gray.200"
      w={{ base: 'full', md: 60 }}
      pos="fixed"
      h="full"
      {...rest}
    >
      <Flex h="20" alignItems="center" mx="8">
        <Text fontSize="2xl" fontFamily="monospace" fontWeight="bold" color="brand.500">
          Rusunawa Admin
        </Text>
      </Flex>
      <VStack spacing={1} align="stretch">
        {navigation.map((item, index) => (
          <NavItem key={index} item={item} index={index} />
        ))}
      </VStack>
    </Box>
  );
};

const MobileNav = ({ onOpen, ...rest }) => {
  const { user, logout } = useAuth();
  const navigate = useNavigate();

  const handleLogout = () => {
    logout();
    navigate('/admin/login');
  };

  return (
    <Flex
      ml={{ base: 0, md: 60 }}
      px={{ base: 4, md: 4 }}
      height="20"
      alignItems="center"
      bg="white"
      borderBottomWidth="1px"
      borderBottomColor="gray.200"
      justifyContent={{ base: 'space-between', md: 'flex-end' }}
      {...rest}
    >
      <IconButton
        display={{ base: 'flex', md: 'none' }}
        onClick={onOpen}
        variant="outline"
        aria-label="open menu"
        icon={<FiMenu />}
      />

      <Text
        display={{ base: 'flex', md: 'none' }}
        fontSize="2xl"
        fontFamily="monospace"
        fontWeight="bold"
        color="brand.500"
      >
        Rusunawa
      </Text>

      <HStack spacing={{ base: '0', md: '6' }}>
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
                name={user?.name}
                src={user?.avatar}
              />
              <VStack
                display={{ base: 'none', md: 'flex' }}
                alignItems="flex-start"
                spacing="1px"
                ml="2"
              >
                <Text fontSize="sm" fontWeight="semibold">
                  {user?.name}
                </Text>                <Text fontSize="xs" color="gray.600">
                  {user?.role?.name || user?.role || 'User'}
                </Text>
              </VStack>
            </HStack>
          </MenuButton>
          <MenuList>
            <MenuItem icon={<FiSettings />}>
              Profile Settings
            </MenuItem>
            <MenuDivider />
            <MenuItem icon={<FiLogOut />} onClick={handleLogout}>
              Sign out
            </MenuItem>
          </MenuList>
        </Menu>
      </HStack>
    </Flex>
  );
};

const AdminLayout = ({ children }) => {
  const { isOpen, onOpen, onClose } = useDisclosure();

  return (
    <Box minH="100vh" bg="gray.50">
      <SidebarContent
        onClose={() => onClose}
        display={{ base: 'none', md: 'block' }}
      />
      <Drawer
        autoFocus={false}
        isOpen={isOpen}
        placement="left"
        onClose={onClose}
        returnFocusOnClose={false}
        onOverlayClick={onClose}
        size="full"
      >
        <DrawerOverlay />
        <DrawerContent>
          <DrawerCloseButton />
          <SidebarContent onClose={onClose} />
        </DrawerContent>
      </Drawer>
      
      <MobileNav onOpen={onOpen} />
      <Box ml={{ base: 0, md: 60 }} p="4">
        {children}
      </Box>
    </Box>
  );
};

export default AdminLayout;
