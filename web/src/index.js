import React from 'react';
import ReactDOM from 'react-dom/client';
import { ChakraProvider } from '@chakra-ui/react';
import App from './App';
import theme from './styles/theme';
import { AuthProvider } from './utils/authContext';
import { TenantAuthProvider } from './utils/tenantAuthContext';

const root = ReactDOM.createRoot(document.getElementById('root'));
root.render(
  <React.StrictMode>
    <ChakraProvider theme={theme}>
      <AuthProvider>
        <TenantAuthProvider>
          <App />
        </TenantAuthProvider>
      </AuthProvider>
    </ChakraProvider>
  </React.StrictMode>
);
