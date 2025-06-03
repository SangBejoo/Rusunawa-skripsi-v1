import React from 'react';
import { Link as RouterLink, useMatch, useResolvedPath } from 'react-router-dom';
import { Box, Stack, Link, Flex, Icon } from '@chakra-ui/react';
import { 
  FaHome, FaBuilding, FaCalendarAlt, FaUser, 
  FaFileInvoiceDollar, FaCreditCard 
} from 'react-icons/fa';
import { useTenantAuth } from '../../context/tenantAuthContext';

// Helper to determine if a link is active
const NavLink = ({ children, to, icon, ...props }) => {
  const resolved = useResolvedPath(to);
  const isActive = useMatch({ path: resolved.pathname, end: to === '/tenant' });

  return (
    <Link
      as={RouterLink}
      to={to}
      px={2}
      py={2}
      rounded="md"
      display="flex"
      alignItems="center"
      transition="all 0.2s"
      fontWeight={isActive ? 'bold' : 'normal'}
      color={isActive ? 'brand.600' : 'inherit'}
      bg={isActive ? 'brand.50' : 'transparent'}
      _hover={{
        textDecoration: 'none',
        bg: 'brand.50',
      }}
      {...props}
    >
      {icon && <Icon as={icon} mr={3} boxSize={5} />}
      {children}
    </Link>
  );
};

const NavLinks = ({ isMobile = false, onClose = null }) => {
  const { isAuthenticated } = useTenantAuth();

  const handleClick = () => {
    if (isMobile && onClose) {
      onClose();
    }
  };

  return (
    <Stack direction={isMobile ? 'column' : 'row'} spacing={isMobile ? 4 : 6}>
      <NavLink to="/tenant" icon={FaHome} onClick={handleClick}>
        Home
      </NavLink>
      <NavLink to="/tenant/rooms" icon={FaBuilding} onClick={handleClick}>
        Rooms
      </NavLink>
      
      {isAuthenticated && (
        <>
          <NavLink to="/tenant/bookings" icon={FaCalendarAlt} onClick={handleClick}>
            My Bookings
          </NavLink>
          <NavLink to="/tenant/invoices" icon={FaFileInvoiceDollar} onClick={handleClick}>
            Invoices
          </NavLink>
          <NavLink to="/tenant/payments" icon={FaCreditCard} onClick={handleClick}>
            Payments
          </NavLink>
          <NavLink to="/tenant/profile" icon={FaUser} onClick={handleClick}>
            Profile
          </NavLink>
        </>
      )}
    </Stack>
  );
};

export default NavLinks;
