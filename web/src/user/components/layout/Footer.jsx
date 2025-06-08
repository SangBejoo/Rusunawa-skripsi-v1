import React from 'react';
import {
  Box,
  Container,
  Stack,
  Text,
  Link,
  useColorModeValue,
  Flex,
  Divider,
} from '@chakra-ui/react';

const Footer = () => {
  return (
    <Box
      bg={useColorModeValue('gray.50', 'gray.900')}
      color={useColorModeValue('gray.700', 'gray.200')}
      mt="auto"
      py={4}
    >
      <Divider mb={4} />
      <Container 
        as={Stack}
        maxW={'container.xl'}
        py={2}
        spacing={4}
        justify={{ base: 'center', md: 'space-between' }}
        align={{ base: 'center', md: 'center' }}
      >
        <Flex direction={{ base: 'column', md: 'row' }} alignItems="center">
          <Text>© 2024 Rusunawa Admin. All rights reserved.</Text>
          <Text mx={{ base: 0, md: 2 }} display={{ base: 'none', md: 'block' }}>|</Text>
          <Text fontSize="sm">Version 1.0.0</Text>
        </Flex>
        <Stack direction={'row'} spacing={6}>
          <Link href={'#'}>Privacy Policy</Link>
          <Link href={'#'}>Terms of Service</Link>
          <Link href={'#'}>Contact Support</Link>
        </Stack>
      </Container>
    </Box>
  );
};

export default Footer;
