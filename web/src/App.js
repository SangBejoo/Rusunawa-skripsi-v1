import React from 'react';
import { BrowserRouter as Router } from 'react-router-dom';
import { ChakraProvider, extendTheme } from '@chakra-ui/react';
import UserRoutes from './user/userRoutes';
import { AuthProvider } from './user/context/authContext';

// Define theme with brand colors for Rusunawa
const theme = extendTheme({
  colors: {
    brand: {
      50: '#e6f7ff',
      100: '#b3e0ff',
      200: '#80caff',
      300: '#4db3ff',
      400: '#1a9cff',
      500: '#0080e6', // Primary brand color
      600: '#0066b8',
      700: '#004d8a',
      800: '#00335c',
      900: '#001a2e',
    },
  },
  fonts: {
    heading: "'Inter', sans-serif",
    body: "'Inter', sans-serif",
  },
  config: {
    initialColorMode: 'light',
    useSystemColorMode: false,
  }
});

function App() {
  return (
    <ChakraProvider theme={theme}>
      <Router>
        <AuthProvider>
          <UserRoutes />
        </AuthProvider>
      </Router>
    </ChakraProvider>
  );
}

export default App;
