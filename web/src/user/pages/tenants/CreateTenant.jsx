import React, { useState } from 'react';
import { 
  Box, 
  Heading, 
  Container, 
  Breadcrumb, 
  BreadcrumbItem, 
  BreadcrumbLink, 
  useToast,
  Alert,
  AlertIcon,
} from '@chakra-ui/react';
import { ChevronRightIcon } from '@chakra-ui/icons';
import { Link, useNavigate } from 'react-router-dom';
import AdminLayout from '../../components/layout/AdminLayout';
import CreateTenantForm from '../../components/tenants/CreateTenantForm';
import tenantService from '../../services/tenantService';

const CreateTenant = () => {
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState(null);
  const navigate = useNavigate();
  const toast = useToast();

  const handleSubmit = async (formData) => {
    setIsSubmitting(true);
    setError(null);

    try {
      const response = await tenantService.createTenant(formData);
      
      toast({
        title: 'Success',
        description: 'Tenant created successfully',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });

      // Redirect to tenant details page
      navigate(`/admin/tenants/${response.data.id}`);
    } catch (err) {
      console.error('Error creating tenant:', err);
      setError(err.message || 'Failed to create tenant. Please try again.');
      
      toast({
        title: 'Error',
        description: err.message || 'Failed to create tenant',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
      
      setIsSubmitting(false);
    }
  };

  return (
    <AdminLayout>
      <Container maxW="container.lg" py={8}>
        <Breadcrumb separator={<ChevronRightIcon color="gray.500" />} mb={6}>
          <BreadcrumbItem>
            <BreadcrumbLink as={Link} to="/admin/dashboard">Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem>
            <BreadcrumbLink as={Link} to="/admin/tenants">Tenants</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem isCurrentPage>
            <BreadcrumbLink>Create Tenant</BreadcrumbLink>
          </BreadcrumbItem>
        </Breadcrumb>

        <Heading size="lg" mb={6}>Create New Tenant</Heading>
        
        {error && (
          <Alert status="error" mb={6}>
            <AlertIcon />
            {error}
          </Alert>
        )}
        
        <Box bg="white" p={6} shadow="md" borderRadius="lg">
          <CreateTenantForm onSubmit={handleSubmit} isSubmitting={isSubmitting} />
        </Box>
      </Container>
    </AdminLayout>
  );
};

export default CreateTenant;
