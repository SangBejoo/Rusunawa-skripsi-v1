import React from 'react';
import {
  Box,
  Flex,
  Text,
  VStack,
  HStack,
  Circle,
  Divider,
  useColorModeValue
} from '@chakra-ui/react';
import {
  FaUserPlus,
  FaIdCard,
  FaHome,
  FaClipboardCheck,
  FaMoneyBillWave,
  FaReceipt,
  FaCheckCircle,
  FaDoorOpen,
  FaDoorClosed,
  FaFlagCheckered
} from 'react-icons/fa';

// Timeline step component
const TimelineStep = ({ step, current, completed, icon, last }) => {
  const activeColor = useColorModeValue('brand.500', 'brand.300');
  const completedColor = useColorModeValue('green.500', 'green.300');
  const inactiveColor = useColorModeValue('gray.300', 'gray.600');
  const activeBgColor = useColorModeValue('brand.50', 'brand.900');
  const completedBgColor = useColorModeValue('green.50', 'green.900');
  const inactiveBgColor = useColorModeValue('gray.100', 'gray.700');
  
  // Determine colors based on status
  const color = completed ? completedColor : current ? activeColor : inactiveColor;
  const bgColor = completed ? completedBgColor : current ? activeBgColor : inactiveBgColor;
  const textColor = completed || current ? 'inherit' : 'gray.500';
  const fontWeight = completed || current ? 'bold' : 'normal';
  
  return (
    <VStack align="center" spacing={2} w="full">
      <Circle size="40px" bg={bgColor} color={color} borderWidth={2} borderColor={color}>
        {icon}
      </Circle>
      <Text fontSize="sm" color={textColor} fontWeight={fontWeight} textAlign="center">
        {step}
      </Text>
      {!last && (
        <Divider 
          orientation="horizontal" 
          borderColor={completed ? completedColor : inactiveColor} 
          borderWidth={completed ? 2 : 1}
        />
      )}
    </VStack>
  );
};

const BookingTimeline = ({ currentStep }) => {
  // Define all the possible booking steps
  const steps = [
    { name: 'REGISTRATION', icon: <FaUserPlus size="1.2em" /> },
    { name: 'VERIFICATION', icon: <FaIdCard size="1.2em" /> },
    { name: 'BOOKING', icon: <FaHome size="1.2em" /> },
    { name: 'APPROVAL', icon: <FaClipboardCheck size="1.2em" /> },
    { name: 'INVOICE', icon: <FaMoneyBillWave size="1.2em" /> },
    { name: 'PAYMENT', icon: <FaReceipt size="1.2em" /> },
    { name: 'CONFIRMATION', icon: <FaCheckCircle size="1.2em" /> },
    { name: 'CHECK-IN', icon: <FaDoorOpen size="1.2em" /> },
    { name: 'CHECK-OUT', icon: <FaDoorClosed size="1.2em" /> },
    { name: 'COMPLETED', icon: <FaFlagCheckered size="1.2em" /> }
  ];
  
  // Get current step index (0-based)
  const currentIndex = steps.findIndex(step => step.name === currentStep);
  
  // Render a simplified timeline with fewer steps if on small screens
  return (
    <Box overflowX="auto" py={4} width="100%">
      <Flex minWidth="650px" justify="space-between">
        {steps.map((step, index) => (
          <TimelineStep
            key={step.name}
            step={step.name}
            icon={step.icon}
            current={step.name === currentStep}
            completed={currentIndex > index}
            last={index === steps.length - 1}
          />
        ))}
      </Flex>
    </Box>
  );
};

export default BookingTimeline;
