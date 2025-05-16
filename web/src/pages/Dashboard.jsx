import React, { useEffect, useState } from 'react';
import {
  Box,
  Heading,
  Text,
  SimpleGrid,
  Stat,
  StatLabel,
  StatNumber,
  StatHelpText,
  useColorModeValue,
  Container,
  Flex,
  Icon,
  Badge
} from '@chakra-ui/react';
import { FiUsers, FiHome, FiActivity, FiCalendar } from 'react-icons/fi';
import { useAuth } from '../utils/authContext';
import userService from '../services/userService';

const StatsCard = ({ title, stat, icon, helpText, accentColor }) => {
  const bgColor = useColorModeValue('white', 'gray.700');
  const textColor = useColorModeValue('gray.700', 'white');
  const iconBg = useColorModeValue(`${accentColor}.100`, `${accentColor}.900`);
  const iconColor = useColorModeValue(`${accentColor}.500`, `${accentColor}.200`);

  return (
    <Stat
      px={4}
      py={5}
      bg={bgColor}
      shadow="base"
      borderRadius="lg"
      position="relative"
    >
      <Flex justifyContent="space-between">
        <Box pl={2}>
          <StatLabel fontWeight="medium" isTruncated color="gray.500">
            {title}
          </StatLabel>
          <StatNumber fontSize="2xl" fontWeight="medium" color={textColor}>
            {stat}
          </StatNumber>
          {helpText && (
            <StatHelpText mb={0} color="gray.500">
              {helpText}
            </StatHelpText>
          )}
        </Box>
        <Box
          my="auto"
          alignContent="center"
          borderRadius="full"
          bg={iconBg}
          p={2}
          color={iconColor}
        >
          <Icon as={icon} w={6} h={6} />
        </Box>
      </Flex>
    </Stat>
  );
};

const Dashboard = () => {
  const { currentUser } = useAuth();
  const [usersCount, setUsersCount] = useState(0);

  useEffect(() => {
    const fetchUserData = async () => {
      try {
        const response = await userService.getUsers(1, 1);
        if (response && response.total_count) {
          setUsersCount(response.total_count);
        }
      } catch (error) {
        console.error("Failed to fetch users data:", error);
      }
    };

    fetchUserData();
  }, []);

  return (
    <Container maxW="container.xl">
      <Box mb={8}>
        <Flex justifyContent="space-between" alignItems="center" mb={4}>
          <Box>
            <Heading as="h1" size="lg">Dashboard</Heading>
            <Text color="gray.500">Welcome back, {currentUser?.name || 'User'}</Text>
          </Box>
          <Badge colorScheme="green" fontSize="sm" p={2} borderRadius="md">
            System Online
          </Badge>
        </Flex>
      </Box>

      <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing={6} mb={8}>
        <StatsCard
          title="Total Users"
          stat={usersCount}
          icon={FiUsers}
          helpText="Active system users"
          accentColor="blue"
        />
        <StatsCard
          title="Available Units"
          stat="124"
          icon={FiHome}
          helpText="Ready for occupancy"
          accentColor="orange"
        />
        <StatsCard
          title="System Health"
          stat="Good"
          icon={FiActivity}
          helpText="All systems operational"
          accentColor="green"
        />
        <StatsCard
          title="Today"
          stat={(new Date()).toLocaleDateString()}
          icon={FiCalendar}
          accentColor="purple"
        />
      </SimpleGrid>

      <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={6}>
        <Box
          bg={useColorModeValue('white', 'gray.700')}
          shadow="base"
          borderRadius="lg"
          p={5}
          height="300px"
        >
          <Heading size="md" mb={4}>Recent Activities</Heading>
          <Text color="gray.500">No recent activities to display.</Text>
        </Box>
        
        <Box
          bg={useColorModeValue('white', 'gray.700')}
          shadow="base"
          borderRadius="lg"
          p={5}
          height="300px"
        >
          <Heading size="md" mb={4}>Quick Actions</Heading>
          <Text color="gray.500">Quick actions will be available soon.</Text>
        </Box>
      </SimpleGrid>
    </Container>
  );
};

export default Dashboard;
