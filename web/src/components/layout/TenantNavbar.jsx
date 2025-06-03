import React from 'react';
import { Box, Flex, Spacer, Text, Button } from '@chakra-ui/react';
import LogoutButton from './LogoutButton';

const TenantNavbar = () => {
    return (
        <Box as="nav" bg="white" boxShadow="sm" width="100%" px={4} py={2}>
            <Flex align="center">
                <Text fontWeight="bold" fontSize="lg">
                    Rusunawa Tenant Portal
                </Text>
                <Spacer />
                <LogoutButton
                    as={Button}
                    variant="ghost"
                    size="md"
                    label="Sign Out"
                />
            </Flex>
        </Box>
    );
};

export default TenantNavbar;