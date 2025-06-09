import React, { useState } from 'react';
import {
  Box,
  Button,
  FormControl,
  FormLabel,
  Input,
  Select,
  Stack,
  Heading,
  useToast,
  FormErrorMessage,
  RadioGroup,
  Radio,
  HStack,
  Textarea,
  Divider,
  VStack,
  Switch,
  Text,
} from '@chakra-ui/react';
import { useNavigate } from 'react-router-dom';

const CreateTenantForm = ({ onSubmit, isSubmitting = false }) => {
  const initialState = {
    name: '',
    email: '',
    phone: '',
    gender: 'L', // L for Laki-laki (Male), P for Perempuan (Female)
    tenantType: 'mahasiswa', // 'mahasiswa' or 'non_mahasiswa'
    nim: '', // Student ID - only for students
    address: '',
    createAccount: true,
  };

  const [formData, setFormData] = useState(initialState);
  const [errors, setErrors] = useState({});
  const navigate = useNavigate();
  const toast = useToast();

  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }));

    // Clear error when field is edited
    if (errors[name]) {
      setErrors((prev) => ({
        ...prev,
        [name]: null,
      }));
    }
  };

  const handleRadioChange = (name, value) => {
    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }));
  };

  const handleSwitchChange = (name) => {
    setFormData((prev) => ({
      ...prev,
      [name]: !prev[name],
    }));
  };

  const validate = () => {
    const newErrors = {};

    if (!formData.name.trim()) {
      newErrors.name = 'Name is required';
    }

    if (!formData.email.trim()) {
      newErrors.email = 'Email is required';
    } else if (!/\S+@\S+\.\S+/.test(formData.email)) {
      newErrors.email = 'Email is invalid';
    }

    if (!formData.phone.trim()) {
      newErrors.phone = 'Phone number is required';
    }

    if (formData.tenantType === 'mahasiswa' && !formData.nim.trim()) {
      newErrors.nim = 'Student ID (NIM) is required for student tenants';
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e) => {
    e.preventDefault();

    if (!validate()) {
      toast({
        title: 'Form error',
        description: 'Please fill in all required fields correctly',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    try {
      await onSubmit(formData);
    } catch (error) {
      console.error('Error submitting form:', error);
    }
  };

  return (
    <Box as="form" onSubmit={handleSubmit} width="100%">
      <VStack spacing={6} align="stretch">
        <Box>
          <Heading size="md" mb={4}>
            Personal Information
          </Heading>
          <Stack spacing={4}>
            <FormControl isRequired isInvalid={errors.name}>
              <FormLabel>Full Name</FormLabel>
              <Input name="name" value={formData.name} onChange={handleChange} />
              <FormErrorMessage>{errors.name}</FormErrorMessage>
            </FormControl>

            <FormControl isRequired>
              <FormLabel>Gender</FormLabel>
              <RadioGroup
                value={formData.gender}
                onChange={(value) => handleRadioChange('gender', value)}
              >
                <HStack spacing={4}>
                  <Radio value="L">Male (Laki-laki)</Radio>
                  <Radio value="P">Female (Perempuan)</Radio>
                </HStack>
              </RadioGroup>
            </FormControl>

            <FormControl isRequired isInvalid={errors.email}>
              <FormLabel>Email</FormLabel>
              <Input
                name="email"
                type="email"
                value={formData.email}
                onChange={handleChange}
              />
              <FormErrorMessage>{errors.email}</FormErrorMessage>
            </FormControl>

            <FormControl isRequired isInvalid={errors.phone}>
              <FormLabel>Phone Number</FormLabel>
              <Input name="phone" value={formData.phone} onChange={handleChange} />
              <FormErrorMessage>{errors.phone}</FormErrorMessage>
            </FormControl>

            <FormControl>
              <FormLabel>Address</FormLabel>
              <Textarea
                name="address"
                value={formData.address}
                onChange={handleChange}
                rows={3}
              />
            </FormControl>

            <Divider my={2} />

            <FormControl isRequired>
              <FormLabel>Tenant Type</FormLabel>
              <RadioGroup
                value={formData.tenantType}
                onChange={(value) => handleRadioChange('tenantType', value)}
              >
                <HStack spacing={4}>
                  <Radio value="mahasiswa">Student (Mahasiswa)</Radio>
                  <Radio value="non_mahasiswa">Non-Student</Radio>
                </HStack>
              </RadioGroup>
            </FormControl>

            {formData.tenantType === 'mahasiswa' && (
              <FormControl isRequired isInvalid={errors.nim}>
                <FormLabel>Student ID (NIM)</FormLabel>
                <Input name="nim" value={formData.nim} onChange={handleChange} />
                <FormErrorMessage>{errors.nim}</FormErrorMessage>
              </FormControl>
            )}

            <Divider my={2} />

            <FormControl display="flex" alignItems="center">
              <Switch
                id="create-account"
                isChecked={formData.createAccount}
                onChange={() => handleSwitchChange('createAccount')}
                colorScheme="blue"
                mr={3}
              />
              <FormLabel htmlFor="create-account" mb={0}>
                Create user account for this tenant
              </FormLabel>
            </FormControl>

            {formData.createAccount && (
              <Text fontSize="sm" color="gray.500">
                An account will be created with the provided email. The tenant will receive
                a welcome email with instructions to set their password.
              </Text>
            )}
          </Stack>
        </Box>

        <Box>
          <Stack direction="row" justifyContent="flex-end" spacing={4} mt={4}>
            <Button
              variant="outline"
              onClick={() => navigate('/admin/tenants')}
            >
              Cancel
            </Button>
            <Button
              type="submit"
              colorScheme="blue"
              isLoading={isSubmitting}
              loadingText="Creating..."
            >
              Create Tenant
            </Button>
          </Stack>
        </Box>
      </VStack>
    </Box>
  );
};

export default CreateTenantForm;
