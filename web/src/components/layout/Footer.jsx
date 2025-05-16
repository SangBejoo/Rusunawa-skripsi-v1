import React from 'react';
import { Box, Text, Flex, useColorModeValue } from '@chakra-ui/react';

const Footer = () => {
  const bg = useColorModeValue('gray.50', 'gray.900');
  const borderColor = useColorModeValue('gray.200', 'gray.700');

  return (
    <Box
      as="footer"
      bg={bg}
      borderTop="1px"
      borderColor={borderColor}
      py={4}
      mt="auto"
    >
      <Flex
        direction={{ base: 'column', md: 'row' }}
        maxW="container.lg"
        mx="auto"
        px={4}
        justifyContent="space-between"
        alignItems="center"
      >
        <Text fontSize="sm">© {new Date().getFullYear()} Rusunawa Management. All rights reserved.</Text>
        <Text fontSize="sm" mt={{ base: 2, md: 0 }}>
          Created by: Skripsi Project Team
        </Text>
      </Flex>
    </Box>
  );
};

export default Footer;
