import React from 'react';
import {
  Box,
  Flex,
  Step,
  StepDescription,
  StepIcon,
  StepIndicator,
  StepNumber,
  StepSeparator,
  StepStatus,
  StepTitle,
  Stepper,
  useColorModeValue
} from '@chakra-ui/react';
import { FaRegClipboard, FaCheckCircle, FaCreditCard, FaBed, FaDoorOpen } from 'react-icons/fa';

const BookingTimeline = ({ currentStep = 'BOOKING', orientation = 'horizontal' }) => {
  const steps = [
    { title: 'Booking', description: 'Select Room', icon: FaRegClipboard, status: 'BOOKING' },
    { title: 'Payment', description: 'Complete Payment', icon: FaCreditCard, status: 'PAYMENT' },
    { title: 'Confirmation', description: 'Booking Confirmed', icon: FaCheckCircle, status: 'CONFIRMATION' },
    { title: 'Check-in', description: 'Room Occupancy', icon: FaBed, status: 'CHECK_IN' },
    { title: 'Check-out', description: 'Complete Stay', icon: FaDoorOpen, status: 'CHECK_OUT' }
  ];

  // Find current step index
  const currentIndex = steps.findIndex(step => step.status === currentStep);

  // Check if the step is active, completed, or inactive
  const getStepState = (index) => {
    if (index < currentIndex) return 'completed';
    if (index === currentIndex) return 'active';
    return 'incomplete';
  };

  const activeColor = useColorModeValue('brand.500', 'brand.300');
  const completedColor = useColorModeValue('green.500', 'green.300');

  return (
    <Stepper 
      index={currentIndex} 
      orientation={orientation} 
      colorScheme="brand"
      size="sm"
      gap="0"
    >
      {steps.map((step, index) => (
        <Step key={index} state={getStepState(index)}>
          <StepIndicator>
            <StepStatus 
              complete={<Box as={step.icon} color={completedColor} />}
              incomplete={<StepNumber />}
              active={<Box as={step.icon} color={activeColor} />}
            />
          </StepIndicator>

          <Box flexShrink="0">
            <StepTitle fontSize="sm">{step.title}</StepTitle>
            <StepDescription fontSize="xs">{step.description}</StepDescription>
          </Box>

          {index < steps.length - 1 && <StepSeparator />}
        </Step>
      ))}
    </Stepper>
  );
};

export default BookingTimeline;
