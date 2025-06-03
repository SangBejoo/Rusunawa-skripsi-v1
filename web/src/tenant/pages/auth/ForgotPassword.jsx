import React, { useState } from 'react';
import {
  Box,
  Button,
  Container,
  FormControl,
  FormLabel,
  Heading,
  Input,
  VStack,
  Text,
  Alert,
  AlertIcon,
  Link as ChakraLink,
  useColorModeValue,
  Flex
} from '@chakra-ui/react';
import { Link } from 'react-router-dom';
import tenantAuthService from '../../services/tenantAuthService';

const ForgotPassword = () => {
  const [email, setEmail] = useState('');
  const [isSubmitted, setIsSubmitted] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState('');
  
  const bgColor = useColorModeValue('gray.50', 'gray.800');
  const boxBgColor = useColorModeValue('white', 'gray.700');
  const inputBgColor = useColorModeValue('white', 'gray.700');

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setIsLoading(true);

    try {
      await tenantAuthService.forgotPassword(email);
      setIsSubmitted(true);
    } catch (err) {
      setError('Failed to process your request. Please try again later.');
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <Flex
      minH={'100vh'}
      align={'center'}
      justify={'center'}
      bg={bgColor}
    >
      <Container maxW="md" py={{ base: '12', md: '24' }} px={{ base: '0', sm: '8' }}>
        <Box
          py="8"
          px={{ base: '4', sm: '10' }}
          bg={boxBgColor}
          boxShadow={'lg'}
          borderRadius={'xl'}
        >
          <VStack spacing="6">
            <Heading as="h1" size="xl">
              Forgot Password
            </Heading>
            
            {isSubmitted ? (
              <Box textAlign="center">
                <Alert status="success" borderRadius="md" mb={4}>
                  <AlertIcon />
                  Password reset link has been sent to your email.
                </Alert>
                <Text mb={4}>
                  Please check your inbox and follow the instructions to reset your password.
                </Text>
                <Button as={Link} to="/tenant/login" colorScheme="brand" width="full">
                  Return to Login
                </Button>
              </Box>
            ) : (
              <>
                <Text textAlign="center">
                  Enter your email address and we'll send you a link to reset your password.
                </Text>
                
                {error && (
                  <Alert status="error" borderRadius="md">
                    <AlertIcon />
                    {error}
                  </Alert>
                )}
                
                <form onSubmit={handleSubmit} style={{ width: '100%' }}>
                  <VStack spacing="5" align="flex-start">
                    <FormControl isRequired>
                      <FormLabel htmlFor="email">Email Address</FormLabel>
                      <Input
                        id="email"
                        type="email"
                        value={email}
                        onChange={(e) => setEmail(e.target.value)}
                        bg={inputBgColor}
                      />
                    </FormControl>
                    
                    <Button
                      type="submit"
                      colorScheme="brand"
                      size="lg"
                      fontSize="md"
                      isLoading={isLoading}
                      width="full"
                    >
                      Reset Password
                    </Button>
                  </VStack>
                </form>
                
                <Text align="center">
                  Remember your password?{' '}
                  <ChakraLink as={Link} to="/tenant/login" color="brand.500">
                    Sign in
                  </ChakraLink>
                </Text>
              </>
            )}
          </VStack>
        </Box>
      </Container>
    </Flex>
  );
};

export default ForgotPassword;
