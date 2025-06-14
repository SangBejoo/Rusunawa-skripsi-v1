import React from 'react';
import {
  Card,
  CardHeader,
  CardBody,
  Heading,
  VStack,
  HStack,
  Text,
  Icon,
  Badge,
  Skeleton,
  Button,
  useColorModeValue
} from '@chakra-ui/react';
import {
  FiTrendingUp,
  FiBarChart2,
  FiAlertCircle,
  FiRefreshCw
} from 'react-icons/fi';

const ForecastCard = ({ 
  loading, 
  forecastData, 
  forecastError, 
  onRetry,
  title = "Revenue Forecast" 
}) => {
  const cardBg = useColorModeValue('white', 'gray.700');

  const renderForecastContent = () => {
    if (loading) {
      return <Skeleton height="200px" />;
    }

    if (forecastError) {
      return (
        <VStack spacing={4} align="center" py={8}>
          <Icon 
            as={forecastError.includes('insufficient') ? FiBarChart2 : FiAlertCircle} 
            w={12} h={12} 
            color="gray.400" 
          />
          <VStack spacing={2} align="center">
            <Text fontSize="md" fontWeight="medium" color="gray.600">
              Forecast Unavailable
            </Text>
            <Text fontSize="sm" color="gray.500" textAlign="center" maxW="280px">
              {forecastError.includes('insufficient historical data') 
                ? 'Need at least 3 months of payment history to generate accurate forecasts. Continue adding bookings and payments to enable this feature.'
                : forecastError.includes('Failed to get revenue forecasting')
                ? 'Unable to generate forecast due to insufficient data. Please ensure you have regular payment transactions.'
                : `Error: ${forecastError}`
              }
            </Text>
          </VStack>
          <VStack spacing={2}>
            <Badge colorScheme="orange" variant="subtle" px={3} py={1}>
              {forecastError.includes('insufficient') ? 'Requires 3+ months data' : 'Forecast Error'}
            </Badge>
            {onRetry && (
              <Button
                size="sm"
                variant="outline"
                colorScheme="blue"
                leftIcon={<FiRefreshCw />}
                onClick={onRetry}
              >
                Retry
              </Button>
            )}
          </VStack>
        </VStack>
      );
    }

    if (!forecastData?.forecast?.length && !forecastData?.monthly?.length) {
      return (
        <VStack spacing={3} align="center" py={6}>
          <Icon as={FiTrendingUp} w={8} h={8} color="gray.400" />
          <Text color="gray.500" textAlign="center">
            No forecast data available
          </Text>
        </VStack>
      );
    }

    // Display forecast data
    const forecastItems = forecastData.forecast || forecastData.monthly || [];
    
    return (
      <VStack spacing={3} align="stretch">        {forecastData.model_type && (
          <HStack justify="space-between" pb={2} borderBottom="1px" borderColor="gray.200">
            <VStack align="flex-start" spacing={0}>
              <Text fontSize="xs" color="gray.500">
                Model: {forecastData.model_type.replace('_', ' ')}
              </Text>
              {forecastData.model_type.includes('fallback') && (
                <Text fontSize="xs" color="orange.500">
                  Using fallback model due to limited data
                </Text>
              )}
            </VStack>
            {forecastData.accuracy_score && (
              <VStack align="flex-end" spacing={0}>
                <Badge 
                  colorScheme={forecastData.accuracy_score >= 0.7 ? "green" : "yellow"} 
                  variant="subtle"
                >
                  {Math.round(forecastData.accuracy_score * 100)}% accuracy
                </Badge>
                {forecastData.accuracy_score < 0.7 && (
                  <Text fontSize="xs" color="orange.500">
                    Low confidence
                  </Text>
                )}
              </VStack>
            )}
          </HStack>
        )}
        
        {/* Show warning for fallback models */}
        {forecastData.model_type?.includes('fallback') && (
          <HStack spacing={2} p={3} bg="orange.50" borderRadius="md" borderColor="orange.200" borderWidth="1px">
            <Icon as={FiAlertCircle} color="orange.500" />
            <VStack align="flex-start" spacing={0}>
              <Text fontSize="xs" fontWeight="medium" color="orange.700">
                Limited Historical Data
              </Text>
              <Text fontSize="xs" color="orange.600">
                Forecast based on estimated trends. Add more payment history for better accuracy.
              </Text>
            </VStack>
          </HStack>
        )}
        
        {forecastItems.slice(0, 6).map((item, index) => (
          <HStack key={index} justify="space-between">
            <Text fontSize="sm">
              {item.period || item.month || `Month ${index + 1}`}
            </Text>
            <VStack align="flex-end" spacing={0}>
              <Text fontSize="sm" fontWeight="medium">
                Rp {(item.forecasted_revenue || item.projected || 0).toLocaleString()}
              </Text>
              {(item.confidence_low !== undefined && item.confidence_high !== undefined) ? (
                <Text fontSize="xs" color="gray.500">
                  Rp {item.confidence_low.toLocaleString()} - Rp {item.confidence_high.toLocaleString()}
                </Text>
              ) : item.confidence ? (
                <Text fontSize="xs" color="gray.500">
                  {item.confidence}% confidence
                </Text>
              ) : null}
            </VStack>
          </HStack>
        ))}
        
        {forecastItems.length === 0 && (
          <Text color="gray.500" textAlign="center" fontSize="sm">
            Forecast calculation in progress...
          </Text>
        )}
      </VStack>
    );
  };

  return (
    <Card bg={cardBg}>
      <CardHeader>
        <HStack justify="space-between" align="center">
          <Heading size="md">{title}</Heading>
          <Icon as={FiTrendingUp} w={5} h={5} color="blue.500" />
        </HStack>
      </CardHeader>
      <CardBody>
        {renderForecastContent()}
      </CardBody>
    </Card>
  );
};

export default ForecastCard;
