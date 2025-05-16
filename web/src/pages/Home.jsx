import React, { useEffect, useState } from 'react';
import {
  Box,
  Button,
  Container,
  Heading,
  Text,
  Stack,
  Flex,
  Image,
  useColorModeValue,
  SimpleGrid,
  Icon
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';
import { FiHome, FiUsers, FiLock } from 'react-icons/fi';
import { useAuth } from '../utils/authContext';
import authService from '../services/authService';

const Feature = ({ icon, title, text }) => {
  return (
    <Box
      p={5}
      shadow="md"
      borderWidth="1px"
      borderRadius="lg"
      bg={useColorModeValue('white', 'gray.700')}
    >
      <Flex
        alignItems="center"
        justifyContent="center"
        w={12}
        h={12}
        mb={4}
        rounded="full"
        bg={useColorModeValue('brand.100', 'brand.900')}
        color={useColorModeValue('brand.600', 'brand.300')}
      >
        <Icon as={icon} fontSize="24px" />
      </Flex>
      <Heading fontSize="xl" mb={2}>{title}</Heading>
      <Text color={useColorModeValue('gray.600', 'gray.400')}>{text}</Text>
    </Box>
  );
};

const Home = () => {
  const { isAuthenticated } = useAuth();
  const [healthStatus, setHealthStatus] = useState(null);
  
  useEffect(() => {
    const checkHealth = async () => {
      try {
        const response = await authService.healthCheck();
        setHealthStatus(response);
      } catch (error) {
        console.error("Health check failed:", error);
      }
    };
    
    checkHealth();
  }, []);
  
  return (
    <Container maxW="container.xl">
      <Box
        bg={useColorModeValue('brand.50', 'gray.800')}
        rounded="xl"
        p={{ base: 6, md: 10 }}
        mb={8}
      >
        <Stack
          direction={{ base: 'column', md: 'row' }}
          spacing={{ base: 8, md: 10 }}
          align="center"
        >
          <Stack flex={1} spacing={5}>
            <Heading
              lineHeight={1.2}
              fontWeight={600}
              fontSize={{ base: '3xl', sm: '4xl', lg: '5xl' }}
            >
              <Text as={'span'}>
                Welcome to Rusunawa
              </Text>
              <br />
              <Text as={'span'} color={'brand.500'}>
                Management System
              </Text>
            </Heading>
            <Text color={useColorModeValue('gray.600', 'gray.400')}>
              An integrated platform for managing residential units, tenants, and services 
              in affordable public housing complexes. Simplify your administrative tasks
              and enhance your services.
            </Text>
            <Stack
              direction={{ base: 'column', sm: 'row' }}
              spacing={4}
              align="center"
            >
              {isAuthenticated ? (
                <Button
                  as={RouterLink}
                  to="/dashboard"
                  rounded="full"
                  size="lg"
                  fontWeight="bold"
                  px={6}
                  colorScheme="blue"
                >
                  Go to Dashboard
                </Button>
              ) : (
                <Button
                  as={RouterLink}
                  to="/login"
                  rounded="full"
                  size="lg"
                  fontWeight="bold"
                  px={6}
                  colorScheme="blue"
                >
                  Get Started
                </Button>
              )}
              
              <Button
                as={RouterLink}
                to="/register"
                rounded="full"
                size="lg"
                fontWeight="bold"
                px={6}
                variant="outline"
              >
                Register
              </Button>
            </Stack>
            
            {healthStatus && (
              <Text color="green.500" fontWeight="medium">
                System Status: {healthStatus.status} - {healthStatus.message}
              </Text>
            )}
          </Stack>
          <Flex
            flex={1}
            justify={'center'}
            align={'center'}
            position={'relative'}
            w={'full'}
          >
            <Box
              position={'relative'}
              height={'300px'}
              width={'full'}
              overflow={'hidden'}
              rounded={'xl'}
            >
              <Image
                alt={'Building Image'}
                fit={'cover'}
                align={'center'}
                w={'100%'}
                h={'100%'}
                src={'https://images.unsplash.com/photo-1486406146926-c627a92ad1ab?ixlib=rb-4.0.3&ixid=MnwxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8&auto=format&fit=crop&w=870&q=80'}
              />
            </Box>
          </Flex>
        </Stack>
      </Box>
      
      <Heading
        as="h2"
        fontSize={{ base: '2xl', sm: '3xl' }}
        textAlign="center"
        mb={8}
      >
        Our Features
      </Heading>
      
      <SimpleGrid columns={{ base: 1, md: 3 }} spacing={10} mb={16}>
        <Feature
          icon={FiHome}
          title="Property Management"
          text="Efficient management of all residential units, maintenance schedules, and facilities in your housing complex."
        />
        <Feature
          icon={FiUsers}
          title="User Management"
          text="Complete control over user accounts, permissions, and roles for staff and residents."
        />
        <Feature
          icon={FiLock}
          title="Secure Authentication"
          text="Industry-standard security protocols to protect user data and system access."
        />
      </SimpleGrid>
    </Container>
  );
};

export default Home;
