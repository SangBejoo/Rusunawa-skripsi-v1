import React from 'react';
import { Routes, Route } from 'react-router-dom';
import { AuthProvider } from './utils/authContext';

// Auth Pages
import Login from './pages/auth/Login';
import Register from './pages/auth/Register';

// Dashboard Pages
import Dashboard from './pages/dashboard/Dashboard';
import UsersList from './pages/dashboard/Users/index';
import RoomsList from './pages/dashboard/Rooms/index';
import RoomDetail from './pages/dashboard/Rooms/RoomDetail';
import CreateRoom from './pages/dashboard/Rooms/CreateRoom';
import EditRoom from './pages/dashboard/Rooms/EditRoom';
import NotImplemented from './pages/dashboard/NotImplemented';

// Booking and Invoice Pages
import BookingsList from './pages/dashboard/Bookings/index';
import BookingDetail from './pages/dashboard/Bookings/BookingDetail';
import InvoicesList from './pages/dashboard/Invoices/index';
import InvoiceDetail from './pages/dashboard/Invoices/InvoiceDetail';

// Not Found Page
import NotFound from './pages/NotFound';

const AdminRoutes = () => {
  return (
    <AuthProvider>
      <Routes>
        {/* Auth Routes */}
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />
        
        {/* Dashboard Routes */}
        <Route path="/dashboard" element={<Dashboard />} />
        
        {/* User Management */}
        <Route path="/users" element={<UsersList />} />
        <Route path="/users/create" element={<NotImplemented title="Create User Form" />} />
        <Route path="/users/edit/:id" element={<NotImplemented title="Edit User Form" />} />
        <Route path="/users/create-admin" element={<NotImplemented title="Create Admin Form" />} />
        <Route path="/users/create-tenant" element={<NotImplemented title="Create Tenant Form" />} />
        
        {/* Room Management */}
        <Route path="/rooms" element={<RoomsList />} />
        <Route path="/rooms/create" element={<CreateRoom />} />
        <Route path="/rooms/edit/:id" element={<EditRoom />} />
        <Route path="/rooms/:id" element={<RoomDetail />} />
        
        {/* Booking Management */}
        <Route path="/bookings" element={<BookingsList />} />
        <Route path="/bookings/:id" element={<BookingDetail />} />
        
        {/* Invoice Management */}
        <Route path="/invoices" element={<InvoicesList />} />
        <Route path="/invoices/:id" element={<InvoiceDetail />} />
        
        {/* Other Management Routes - Not Yet Implemented */}
        <Route path="/tenants" element={<NotImplemented title="Tenant Management" />} />
        <Route path="/tenants/view/:id" element={<NotImplemented title="Tenant Detail" />} />
        <Route path="/tenants/edit/:id" element={<NotImplemented title="Edit Tenant" />} />
        <Route path="/issues" element={<NotImplemented title="Issue Management" />} />
        
        {/* Default route */}
        <Route path="/" element={<Dashboard />} />
        
        {/* 404 Not Found */}
        <Route path="*" element={<NotFound />} />
      </Routes>
    </AuthProvider>
  );
};

export default AdminRoutes;

// DateRangePicker Component (if used)
import React from 'react';
import { Box, FormControl, FormLabel, FormErrorMessage, Stack } from '@chakra-ui/react';
import { RangeDatepicker } from 'chakra-dayzed-datepicker';

const DateRangePickerComponent = ({
  startDate,
  endDate,
  onChange,
  label = 'Select Dates',
  isInvalid,
  errorMessage,
  minDate = new Date(),
  isDisabled = false
}) => {
  // Safely handle date selection
  const handleDateChange = (selectedDates) => {
    if (!selectedDates || selectedDates.length < 2) {
      console.warn('Invalid date selection:', selectedDates);
      return;
    }
    
    const [start, end] = selectedDates;
    
    // Validate dates before passing them to the parent component
    if (!start || !end) {
      console.warn('Missing start or end date');
      return;
    }
    
    onChange && onChange(selectedDates);
  };

  return (
    <FormControl isInvalid={isInvalid} isDisabled={isDisabled}>
      <FormLabel>{label}</FormLabel>
      <Box borderWidth={isInvalid ? '1px' : undefined} borderColor="red.500" rounded="md">
        <RangeDatepicker
          selectedDates={[startDate, endDate].filter(Boolean)}
          onDateChange={handleDateChange}
          minDate={minDate}
          configs={{
            dateFormat: 'dd/MM/yyyy',
          }}
          propsConfigs={{
            dayOfMonthBtnProps: {
              defaultBtnProps: {
                _hover: {
                  background: 'brand.100',
                },
                _active: {
                  background: 'brand.200',
                }
              },
              selectedBtnProps: {
                background: 'brand.500',
                color: 'white',
              },
            },
          }}
        />
      </Box>
      {isInvalid && <FormErrorMessage>{errorMessage}</FormErrorMessage>}
    </FormControl>
  );
};

export default DateRangePickerComponent;

export const DateSelectionWrapper = props => {
  // ...existing code...
};