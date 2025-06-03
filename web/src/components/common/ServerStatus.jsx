import React, { useState, useEffect } from 'react';
import {
  Alert,
  AlertIcon,
  AlertTitle,
  AlertDescription,
  Box,
  Button,
  Text
} from '@chakra-ui/react';
import { checkApiConnectivity } from '../../utils/api';

const ServerStatus = () => {
  const [status, setStatus] = useState('checking'); // 'checking', 'connected', 'disconnected'
  const [checkCount, setCheckCount] = useState(0);
  
  useEffect(() => {
    checkServerStatus();
  }, [checkCount]);
  
  const checkServerStatus = async () => {
    setStatus('checking');
    const isConnected = await checkApiConnectivity();
    setStatus(isConnected ? 'connected' : 'disconnected');
  };
  
  if (status === 'connected') {
    return null; // Don't show anything when connected
  }
  
  return (
    <Box position="fixed" top="0" left="0" right="0" zIndex="9999">
      {status === 'checking' ? (
        <Alert status="info">
          <AlertIcon />
          <AlertTitle>Checking server connection...</AlertTitle>
        </Alert>
      ) : (
        <Alert status="error">
          <AlertIcon />
          <Box flex="1">
            <AlertTitle>Server Connection Error</AlertTitle>
            <AlertDescription display="block">
              <Text>Cannot connect to the server. Please check:</Text>
              <Text>1. Your internet connection is working</Text>
              <Text>2. The backend server is running</Text>
              <Button size="sm" mt={2} onClick={() => setCheckCount(c => c + 1)}>
                Try Again
              </Button>
            </AlertDescription>
          </Box>
        </Alert>
      )}
    </Box>
  );
};

export default ServerStatus;
