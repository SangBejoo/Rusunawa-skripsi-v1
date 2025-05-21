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
  Badge,
  Button,
  Card,
  CardHeader,
  CardBody,
  Stack,
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';
import { FiFileText, FiClock, FiCheck, FiX, FiUpload } from 'react-icons/fi';
import { useTenantAuth } from '../../utils/tenantAuthContext';
import documentService from '../../services/documentService';

const StatsCard = ({ title, stat, icon, helpText, accentColor, status }) => {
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
      overflow="hidden"
    >
      {status && (
        <Badge 
          position="absolute" 
          top={0} 
          right={0} 
          colorScheme={
            status === 'approved' ? 'green' : 
            status === 'rejected' ? 'red' : 
            'yellow'
          }
          px={2}
          py={1}
          borderBottomLeftRadius="md"
        >
          {status.toUpperCase()}
        </Badge>
      )}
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

const TenantDashboard = () => {
  const { currentTenant } = useTenantAuth();
  const [documentSummary, setDocumentSummary] = useState({
    total: 0,
    pending: 0,
    approved: 0,
    rejected: 0,
  });
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const fetchDocuments = async () => {
      if (currentTenant?.id) {
        try {
          const response = await documentService.getDocuments(currentTenant.id, '', 1, 100);
          
          if (response && response.documents) {
            const pending = response.documents.filter(doc => doc.status === 'pending').length;
            const approved = response.documents.filter(doc => doc.status === 'approved').length;
            const rejected = response.documents.filter(doc => doc.status === 'rejected').length;
            
            setDocumentSummary({
              total: response.documents.length,
              pending,
              approved,
              rejected
            });
          }
        } catch (error) {
          console.error("Failed to fetch documents:", error);
        } finally {
          setLoading(false);
        }
      }
    };

    fetchDocuments();
  }, [currentTenant]);

  return (
    <Container maxW="container.xl">
      <Box mb={8}>
        <Flex justifyContent="space-between" alignItems="center" mb={4}>
          <Box>
            <Heading as="h1" size="lg">Tenant Dashboard</Heading>
            <Text color="gray.500">Welcome, {currentTenant?.name || 'Tenant'}</Text>
          </Box>
          <Button
            as={RouterLink}
            to="/tenant/upload"
            colorScheme="orange"
            leftIcon={<FiUpload />}
          >
            Upload Document
          </Button>
        </Flex>
      </Box>

      <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing={6} mb={8}>
        <StatsCard
          title="Total Documents"
          stat={documentSummary.total}
          icon={FiFileText}
          helpText="All your documents"
          accentColor="blue"
        />
        <StatsCard
          title="Pending"
          stat={documentSummary.pending}
          icon={FiClock}
          helpText="Awaiting review"
          accentColor="yellow"
          status="pending"
        />
        <StatsCard
          title="Approved"
          stat={documentSummary.approved}
          icon={FiCheck}
          helpText="Documents approved"
          accentColor="green"
          status="approved"
        />
        <StatsCard
          title="Rejected"
          stat={documentSummary.rejected}
          icon={FiX}
          helpText="Documents rejected"
          accentColor="red"
          status="rejected"
        />
      </SimpleGrid>

      <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={6}>
        <Card>
          <CardHeader>
            <Heading size="md">Recent Documents</Heading>
          </CardHeader>
          <CardBody>
            <Text>View your recent document activity here. Check status and upload requirements.</Text>
            <Button
              as={RouterLink}
              to="/tenant/documents"
              colorScheme="blue"
              variant="outline"
              mt={4}
            >
              View All Documents
            </Button>
          </CardBody>
        </Card>
        
        <Card>
          <CardHeader>
            <Heading size="md">Quick Access</Heading>
          </CardHeader>
          <CardBody>
            <Stack spacing={3}>
              <Button
                as={RouterLink}
                to="/tenant/upload"
                leftIcon={<FiUpload />}
                variant="outline"
                justifyContent="flex-start"
              >
                Upload New Document
              </Button>
              <Button
                as={RouterLink}
                to="/tenant/profile"
                leftIcon={<FiFileText />}
                variant="outline"
                justifyContent="flex-start"
              >
                Update Profile Information
              </Button>
            </Stack>
          </CardBody>
        </Card>
      </SimpleGrid>
    </Container>
  );
};

export default TenantDashboard;
