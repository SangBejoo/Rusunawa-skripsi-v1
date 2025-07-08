# Alur Booking Penyewa - Detail Implementation

## Overview
Alur booking mengintegrasikan validasi komprehensif, rate calculation real-time, dan transaction management yang robust. Sistem memastikan data consistency dan user experience yang smooth dari pemilihan tanggal hingga konfirmasi booking.

## 1. Booking Initiation Flow

### A. Date Selection & Validation
Proses booking dimulai dengan pemilihan tanggal check-in dan check-out menggunakan calendar widget yang intelligent:

```javascript
const BookingDatePicker = ({ onDatesChange, roomId }) => {
  const [checkIn, setCheckIn] = useState(null);
  const [checkOut, setCheckOut] = useState(null);
  const [blockedDates, setBlockedDates] = useState([]);
  
  useEffect(() => {
    // Fetch blocked dates for the room
    const fetchBlockedDates = async () => {
      try {
        const response = await api.get(`/rooms/${roomId}/blocked-dates`);
        setBlockedDates(response.data.dates.map(date => new Date(date)));
      } catch (error) {
        console.error('Failed to fetch blocked dates:', error);
      }
    };
    
    fetchBlockedDates();
  }, [roomId]);
  
  const handleDateSelection = (date, type) => {
    if (type === 'checkIn') {
      setCheckIn(date);
      // Auto-suggest checkout date (minimum 1 day)
      if (!checkOut || checkOut <= date) {
        const suggestedCheckOut = new Date(date);
        suggestedCheckOut.setDate(date.getDate() + 1);
        setCheckOut(suggestedCheckOut);
      }
    } else {
      setCheckOut(date);
    }
    
    if (checkIn && checkOut) {
      onDatesChange({ checkIn, checkOut });
    }
  };
  
  return (
    <DateRangeCalendar
      startDate={checkIn}
      endDate={checkOut}
      onStartDateChange={(date) => handleDateSelection(date, 'checkIn')}
      onEndDateChange={(date) => handleDateSelection(date, 'checkOut')}
      blockedDates={blockedDates}
      minDate={new Date()}
      maxDate={new Date(Date.now() + 365 * 24 * 60 * 60 * 1000)} // 1 year ahead
    />
  );
};
```

### B. Real-time Price Calculator
Sistem menghitung harga secara real-time dengan breakdown detail:

```go
func CalculateBookingCost(req *BookingCostRequest) (*BookingCostResponse, error) {
    // Parse dates
    checkIn, err := time.Parse("2006-01-02", req.CheckInDate)
    if err != nil {
        return nil, fmt.Errorf("invalid check-in date: %w", err)
    }
    
    checkOut, err := time.Parse("2006-01-02", req.CheckOutDate)
    if err != nil {
        return nil, fmt.Errorf("invalid check-out date: %w", err)
    }
    
    // Calculate duration
    duration := checkOut.Sub(checkIn)
    
    var breakdown []CostItem
    var totalCost float64
    
    // Base room cost calculation
    if req.RentalType == "harian" {
        days := int(math.Ceil(duration.Hours() / 24))
        dailyRate, err := GetDynamicRate(req.TenantType, req.RoomClassification, "harian")
        if err != nil {
            return nil, err
        }
        
        baseCost := dailyRate * float64(days)
        breakdown = append(breakdown, CostItem{
            Description: fmt.Sprintf("Sewa kamar %d hari", days),
            Quantity:    days,
            UnitPrice:   dailyRate,
            Total:       baseCost,
        })
        totalCost += baseCost
        
        // Weekend surcharge (if applicable)
        weekendDays := countWeekendDays(checkIn, checkOut)
        if weekendDays > 0 {
            surcharge := dailyRate * 0.1 * float64(weekendDays) // 10% weekend surcharge
            breakdown = append(breakdown, CostItem{
                Description: fmt.Sprintf("Biaya weekend (%d hari)", weekendDays),
                Quantity:    weekendDays,
                UnitPrice:   dailyRate * 0.1,
                Total:       surcharge,
            })
            totalCost += surcharge
        }
        
    } else if req.RentalType == "bulanan" {
        months := int(math.Ceil(duration.Hours() / (24 * 30)))
        monthlyRate, err := GetDynamicRate(req.TenantType, req.RoomClassification, "bulanan")
        if err != nil {
            return nil, err
        }
        
        baseCost := monthlyRate * float64(months)
        
        // Apply long-term discount
        discount := calculateLongTermDiscount(months)
        discountAmount := baseCost * discount
        finalCost := baseCost - discountAmount
        
        breakdown = append(breakdown, CostItem{
            Description: fmt.Sprintf("Sewa kamar %d bulan", months),
            Quantity:    months,
            UnitPrice:   monthlyRate,
            Total:       baseCost,
        })
        
        if discount > 0 {
            breakdown = append(breakdown, CostItem{
                Description: fmt.Sprintf("Diskon jangka panjang (%.0f%%)", discount*100),
                Quantity:    1,
                UnitPrice:   -discountAmount,
                Total:       -discountAmount,
            })
        }
        
        totalCost = finalCost
    }
    
    // Additional services
    for _, service := range req.AdditionalServices {
        serviceCost := calculateServiceCost(service, duration)
        breakdown = append(breakdown, CostItem{
            Description: service.Name,
            Quantity:    1,
            UnitPrice:   serviceCost,
            Total:       serviceCost,
        })
        totalCost += serviceCost
    }
    
    // Taxes and fees
    tax := totalCost * 0.11 // 11% tax
    breakdown = append(breakdown, CostItem{
        Description: "Pajak (11%)",
        Quantity:    1,
        UnitPrice:   tax,
        Total:       tax,
    })
    totalCost += tax
    
    return &BookingCostResponse{
        Breakdown:   breakdown,
        SubTotal:    totalCost - tax,
        Tax:         tax,
        TotalCost:   totalCost,
        Currency:    "IDR",
    }, nil
}

func calculateLongTermDiscount(months int) float64 {
    switch {
    case months >= 12:
        return 0.15 // 15% discount for 12+ months
    case months >= 6:
        return 0.10 // 10% discount for 6+ months
    case months >= 3:
        return 0.05 // 5% discount for 3+ months
    default:
        return 0.0
    }
}

func countWeekendDays(start, end time.Time) int {
    count := 0
    for d := start; d.Before(end); d = d.AddDate(0, 0, 1) {
        if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
            count++
        }
    }
    return count
}
```

## 2. Comprehensive Booking Validation

### A. Multi-layer Validation System
```go
func ValidateBookingRequest(req *CreateBookingRequest) error {
    // 1. Date validation
    if err := validateBookingDates(req.CheckIn, req.CheckOut); err != nil {
        return fmt.Errorf("date validation failed: %w", err)
    }
    
    // 2. Room availability validation
    if available, err := IsRoomAvailable(req.RoomID, req.CheckIn, req.CheckOut); err != nil {
        return fmt.Errorf("availability check failed: %w", err)
    } else if !available {
        return errors.New("room not available for selected dates")
    }
    
    // 3. Capacity validation
    room, err := GetRoomByID(req.RoomID)
    if err != nil {
        return fmt.Errorf("room not found: %w", err)
    }
    
    if req.GuestCount > room.Capacity {
        return fmt.Errorf("guest count (%d) exceeds room capacity (%d)", req.GuestCount, room.Capacity)
    }
    
    // 4. Gender compatibility validation
    tenant, err := GetTenantByID(req.TenantID)
    if err != nil {
        return fmt.Errorf("tenant not found: %w", err)
    }
    
    if compatible, err := ValidateGenderMatch(tenant.Gender, room.Classification); err != nil {
        return fmt.Errorf("gender validation failed: %w", err)
    } else if !compatible {
        return errors.New("room classification not compatible with tenant gender")
    }
    
    // 5. Tenant verification status
    if !tenant.IsVerified {
        return errors.New("tenant email must be verified before booking")
    }
    
    // 6. Existing active bookings check
    if hasActiveBooking, err := HasActiveBooking(req.TenantID); err != nil {
        return fmt.Errorf("active booking check failed: %w", err)
    } else if hasActiveBooking && !room.AllowMultipleBookings {
        return errors.New("tenant already has an active booking")
    }
    
    // 7. Special restrictions validation
    if err := validateSpecialRestrictions(req, room, tenant); err != nil {
        return fmt.Errorf("special restrictions validation failed: %w", err)
    }
    
    return nil
}

func validateBookingDates(checkIn, checkOut time.Time) error {
    now := time.Now()
    
    // Check-in cannot be in the past
    if checkIn.Before(now.Truncate(24 * time.Hour)) {
        return errors.New("check-in date cannot be in the past")
    }
    
    // Check-out must be after check-in
    if checkOut.Before(checkIn) || checkOut.Equal(checkIn) {
        return errors.New("check-out date must be after check-in date")
    }
    
    // Minimum stay validation
    minStay := 24 * time.Hour // 1 day minimum
    if checkOut.Sub(checkIn) < minStay {
        return errors.New("minimum stay is 1 day")
    }
    
    // Maximum advance booking validation
    maxAdvance := 365 * 24 * time.Hour // 1 year maximum
    if checkIn.Sub(now) > maxAdvance {
        return errors.New("booking too far in advance (maximum 1 year)")
    }
    
    return nil
}

func validateSpecialRestrictions(req *CreateBookingRequest, room *Room, tenant *Tenant) error {
    // Age restrictions for certain room types
    if room.Classification == "mahasiswa_only" && tenant.Type != "mahasiswa" {
        return errors.New("room restricted to students only")
    }
    
    // Blacklist check
    if isBlacklisted, err := IstenantBlacklisted(tenant.ID); err != nil {
        return fmt.Errorf("blacklist check failed: %w", err)
    } else if isBlacklisted {
        return errors.New("tenant is blacklisted")
    }
    
    // Payment history check for high-value bookings
    totalCost := req.EstimatedCost
    if totalCost > 5000000 { // 5 million IDR threshold
        if reliable, err := CheckTenantPaymentReliability(tenant.ID); err != nil {
            return fmt.Errorf("payment reliability check failed: %w", err)
        } else if !reliable {
            return errors.New("additional verification required for high-value booking")
        }
    }
    
    return nil
}
```

### B. Frontend Validation Feedback
```javascript
const BookingValidationFeedback = ({ validationErrors, warnings }) => {
  if (!validationErrors.length && !warnings.length) return null;
  
  return (
    <div className="validation-feedback space-y-3">
      {/* Errors */}
      {validationErrors.map((error, index) => (
        <div key={index} className="bg-red-50 border border-red-200 rounded-md p-4">
          <div className="flex">
            <div className="flex-shrink-0">
              <XCircleIcon className="h-5 w-5 text-red-400" />
            </div>
            <div className="ml-3">
              <p className="text-sm text-red-800">{error.message}</p>
              {error.suggestion && (
                <p className="text-xs text-red-600 mt-1">
                  Saran: {error.suggestion}
                </p>
              )}
            </div>
          </div>
        </div>
      ))}
      
      {/* Warnings */}
      {warnings.map((warning, index) => (
        <div key={index} className="bg-yellow-50 border border-yellow-200 rounded-md p-4">
          <div className="flex">
            <div className="flex-shrink-0">
              <ExclamationTriangleIcon className="h-5 w-5 text-yellow-400" />
            </div>
            <div className="ml-3">
              <p className="text-sm text-yellow-800">{warning.message}</p>
            </div>
          </div>
        </div>
      ))}
    </div>
  );
};
```

## 3. Guest Information & Preferences

### A. Dynamic Guest Form
```javascript
const GuestInformationForm = ({ guestCount, onGuestInfoChange }) => {
  const [guests, setGuests] = useState(
    Array.from({ length: guestCount }, () => ({
      name: '',
      relationship: '',
      phone: '',
      id_number: '',
      is_primary: false
    }))
  );
  
  const relationships = [
    { value: 'self', label: 'Diri Sendiri' },
    { value: 'spouse', label: 'Suami/Istri' },
    { value: 'child', label: 'Anak' },
    { value: 'sibling', label: 'Saudara' },
    { value: 'friend', label: 'Teman' },
    { value: 'colleague', label: 'Rekan Kerja' }
  ];
  
  useEffect(() => {
    // Automatically set first guest as primary
    if (guests.length > 0 && !guests.some(g => g.is_primary)) {
      const updatedGuests = [...guests];
      updatedGuests[0].is_primary = true;
      setGuests(updatedGuests);
    }
  }, [guests.length]);
  
  const handleGuestChange = (index, field, value) => {
    const updatedGuests = [...guests];
    updatedGuests[index][field] = value;
    
    // Ensure only one primary guest
    if (field === 'is_primary' && value) {
      updatedGuests.forEach((guest, i) => {
        if (i !== index) guest.is_primary = false;
      });
    }
    
    setGuests(updatedGuests);
    onGuestInfoChange(updatedGuests);
  };
  
  return (
    <div className="guest-information-form space-y-6">
      <h3 className="text-lg font-medium text-gray-900">
        Informasi Tamu ({guestCount} orang)
      </h3>
      
      {guests.map((guest, index) => (
        <div key={index} className="guest-form-section bg-gray-50 p-4 rounded-lg">
          <div className="flex items-center justify-between mb-4">
            <h4 className="font-medium text-gray-700">
              Tamu {index + 1}
              {guest.is_primary && (
                <span className="ml-2 px-2 py-1 text-xs bg-blue-100 text-blue-800 rounded">
                  Utama
                </span>
              )}
            </h4>
            
            {guests.length > 1 && (
              <label className="flex items-center">
                <input
                  type="checkbox"
                  checked={guest.is_primary}
                  onChange={(e) => handleGuestChange(index, 'is_primary', e.target.checked)}
                  className="mr-2"
                />
                <span className="text-sm text-gray-600">Tamu Utama</span>
              </label>
            )}
          </div>
          
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Nama Lengkap *
              </label>
              <input
                type="text"
                value={guest.name}
                onChange={(e) => handleGuestChange(index, 'name', e.target.value)}
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                placeholder="Masukkan nama lengkap"
                required
              />
            </div>
            
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Hubungan
              </label>
              <select
                value={guest.relationship}
                onChange={(e) => handleGuestChange(index, 'relationship', e.target.value)}
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
              >
                <option value="">Pilih hubungan</option>
                {relationships.map(rel => (
                  <option key={rel.value} value={rel.value}>
                    {rel.label}
                  </option>
                ))}
              </select>
            </div>
            
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Nomor Telepon
              </label>
              <input
                type="tel"
                value={guest.phone}
                onChange={(e) => handleGuestChange(index, 'phone', e.target.value)}
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                placeholder="08xxxxxxxxxx"
              />
            </div>
            
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                NIK/Nomor Identitas
              </label>
              <input
                type="text"
                value={guest.id_number}
                onChange={(e) => handleGuestChange(index, 'id_number', e.target.value)}
                className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
                placeholder="Nomor KTP/Paspor"
              />
            </div>
          </div>
        </div>
      ))}
    </div>
  );
};
```

## 4. Special Requests & Add-ons

### A. Additional Services Selection
```javascript
const AdditionalServicesSelector = ({ onServicesChange, roomType }) => {
  const [selectedServices, setSelectedServices] = useState([]);
  const [customRequests, setCustomRequests] = useState('');
  
  const availableServices = useMemo(() => {
    const baseServices = [
      { id: 'cleaning', name: 'Layanan Kebersihan Harian', price: 50000, unit: 'per hari' },
      { id: 'laundry', name: 'Layanan Laundry', price: 15000, unit: 'per kg' },
      { id: 'breakfast', name: 'Sarapan', price: 25000, unit: 'per orang/hari' },
      { id: 'parking', name: 'Tempat Parkir', price: 10000, unit: 'per hari' },
      { id: 'wifi_premium', name: 'WiFi Premium', price: 100000, unit: 'per bulan' },
      { id: 'airport_pickup', name: 'Penjemputan Bandara', price: 150000, unit: 'sekali' }
    ];
    
    // Filter services based on room type
    if (roomType === 'ruang_rapat') {
      return baseServices.filter(s => 
        ['wifi_premium', 'parking', 'cleaning'].includes(s.id)
      );
    }
    
    return baseServices;
  }, [roomType]);
  
  const handleServiceToggle = (service) => {
    const isSelected = selectedServices.some(s => s.id === service.id);
    let updatedServices;
    
    if (isSelected) {
      updatedServices = selectedServices.filter(s => s.id !== service.id);
    } else {
      updatedServices = [...selectedServices, { ...service, quantity: 1 }];
    }
    
    setSelectedServices(updatedServices);
    onServicesChange({
      services: updatedServices,
      customRequests: customRequests
    });
  };
  
  const handleQuantityChange = (serviceId, quantity) => {
    const updatedServices = selectedServices.map(service =>
      service.id === serviceId ? { ...service, quantity: Math.max(1, quantity) } : service
    );
    
    setSelectedServices(updatedServices);
    onServicesChange({
      services: updatedServices,
      customRequests: customRequests
    });
  };
  
  return (
    <div className="additional-services space-y-6">
      <h3 className="text-lg font-medium text-gray-900">
        Layanan Tambahan
      </h3>
      
      <div className="services-grid space-y-4">
        {availableServices.map(service => {
          const isSelected = selectedServices.some(s => s.id === service.id);
          const selectedService = selectedServices.find(s => s.id === service.id);
          
          return (
            <div key={service.id} className={`service-item p-4 border rounded-lg cursor-pointer transition-colors ${
              isSelected ? 'border-blue-500 bg-blue-50' : 'border-gray-200 hover:border-gray-300'
            }`}>
              <div className="flex items-center justify-between">
                <div className="flex items-center">
                  <input
                    type="checkbox"
                    checked={isSelected}
                    onChange={() => handleServiceToggle(service)}
                    className="mr-3"
                  />
                  <div>
                    <p className="font-medium text-gray-900">{service.name}</p>
                    <p className="text-sm text-gray-600">
                      Rp {service.price.toLocaleString()} {service.unit}
                    </p>
                  </div>
                </div>
                
                {isSelected && (
                  <div className="flex items-center space-x-2">
                    <label className="text-sm text-gray-600">Jumlah:</label>
                    <input
                      type="number"
                      min="1"
                      value={selectedService?.quantity || 1}
                      onChange={(e) => handleQuantityChange(service.id, parseInt(e.target.value))}
                      className="w-16 px-2 py-1 border border-gray-300 rounded text-center"
                    />
                  </div>
                )}
              </div>
            </div>
          );
        })}
      </div>
      
      <div className="custom-requests">
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Permintaan Khusus
        </label>
        <textarea
          value={customRequests}
          onChange={(e) => {
            setCustomRequests(e.target.value);
            onServicesChange({
              services: selectedServices,
              customRequests: e.target.value
            });
          }}
          rows={4}
          className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
          placeholder="Masukkan permintaan khusus Anda (opsional)..."
        />
        <p className="text-xs text-gray-500 mt-1">
          Contoh: Lantai tinggi, jauh dari elevator, kamar yang tenang, dll.
        </p>
      </div>
    </div>
  );
};
```

## 5. Booking Transaction Management

### A. Atomic Booking Creation
```go
func CreateBooking(ctx context.Context, req *CreateBookingRequest) (*Booking, error) {
    // Begin database transaction
    tx, err := db.BeginTx(ctx, &sql.TxOptions{
        Isolation: sql.LevelSerializable, // Highest isolation level
    })
    if err != nil {
        return nil, fmt.Errorf("failed to begin transaction: %w", err)
    }
    defer tx.Rollback() // Will be ignored if tx.Commit() is called
    
    // 1. Lock the room to prevent concurrent bookings
    _, err = tx.ExecContext(ctx, `
        SELECT room_id FROM rooms 
        WHERE room_id = $1 FOR UPDATE NOWAIT
    `, req.RoomID)
    if err != nil {
        return nil, fmt.Errorf("failed to lock room: %w", err)
    }
    
    // 2. Re-check availability within transaction
    var conflictCount int
    err = tx.QueryRowContext(ctx, `
        SELECT COUNT(*) FROM bookings
        WHERE room_id = $1 
        AND status IN ('approved', 'pending', 'checked_in')
        AND (
            (check_in <= $2 AND check_out > $2) OR
            (check_in < $3 AND check_out >= $3) OR
            (check_in >= $2 AND check_out <= $3)
        )
    `, req.RoomID, req.CheckIn, req.CheckOut).Scan(&conflictCount)
    
    if err != nil {
        return nil, fmt.Errorf("availability check failed: %w", err)
    }
    
    if conflictCount > 0 {
        return nil, errors.New("room no longer available for selected dates")
    }
    
    // 3. Calculate final pricing
    costResponse, err := CalculateBookingCost(&BookingCostRequest{
        RoomID:              req.RoomID,
        TenantType:          req.TenantType,
        RoomClassification:  req.RoomClassification,
        RentalType:          req.RentalType,
        CheckInDate:         req.CheckIn.Format("2006-01-02"),
        CheckOutDate:        req.CheckOut.Format("2006-01-02"),
        AdditionalServices:  req.AdditionalServices,
    })
    if err != nil {
        return nil, fmt.Errorf("cost calculation failed: %w", err)
    }
    
    // 4. Create booking record
    var bookingID int
    err = tx.QueryRowContext(ctx, `
        INSERT INTO bookings (
            tenant_id, room_id, rental_type_id, 
            check_in, check_out, guest_count,
            total_amount, status, special_requests,
            created_at, updated_at
        ) VALUES (
            $1, $2, $3, $4, $5, $6, $7, 'pending', $8, NOW(), NOW()
        ) RETURNING booking_id
    `, req.TenantID, req.RoomID, getRentalTypeID(req.RentalType),
       req.CheckIn, req.CheckOut, req.GuestCount,
       costResponse.TotalCost, req.SpecialRequests).Scan(&bookingID)
    
    if err != nil {
        return nil, fmt.Errorf("failed to create booking: %w", err)
    }
    
    // 5. Create guest records
    for _, guest := range req.Guests {
        _, err = tx.ExecContext(ctx, `
            INSERT INTO booking_guests (
                booking_id, name, relationship, phone, id_number, is_primary
            ) VALUES ($1, $2, $3, $4, $5, $6)
        `, bookingID, guest.Name, guest.Relationship, guest.Phone, guest.IDNumber, guest.IsPrimary)
        
        if err != nil {
            return nil, fmt.Errorf("failed to create guest record: %w", err)
        }
    }
    
    // 6. Create additional services records
    for _, service := range req.AdditionalServices {
        _, err = tx.ExecContext(ctx, `
            INSERT INTO booking_services (
                booking_id, service_name, quantity, unit_price, total_price
            ) VALUES ($1, $2, $3, $4, $5)
        `, bookingID, service.Name, service.Quantity, service.UnitPrice, service.Total)
        
        if err != nil {
            return nil, fmt.Errorf("failed to create service record: %w", err)
        }
    }
    
    // 7. Generate invoice
    invoiceID, err := GenerateBookingInvoice(tx, ctx, bookingID, costResponse)
    if err != nil {
        return nil, fmt.Errorf("failed to generate invoice: %w", err)
    }
    
    // 8. Create audit log
    _, err = tx.ExecContext(ctx, `
        INSERT INTO booking_audit_logs (
            booking_id, action, performed_by, details, created_at
        ) VALUES ($1, 'created', $2, $3, NOW())
    `, bookingID, req.TenantID, fmt.Sprintf("Booking created for room %d", req.RoomID))
    
    if err != nil {
        return nil, fmt.Errorf("failed to create audit log: %w", err)
    }
    
    // 9. Commit transaction
    if err = tx.Commit(); err != nil {
        return nil, fmt.Errorf("failed to commit transaction: %w", err)
    }
    
    // 10. Get complete booking data
    booking, err := GetBookingByID(ctx, bookingID)
    if err != nil {
        return nil, fmt.Errorf("failed to retrieve created booking: %w", err)
    }
    
    // 11. Send confirmation notifications (async)
    go func() {
        if err := SendBookingConfirmation(ctx, booking); err != nil {
            log.Printf("Failed to send booking confirmation: %v", err)
        }
    }()
    
    return booking, nil
}
```

### B. Booking Confirmation Flow
```javascript
const BookingConfirmation = ({ bookingData, onConfirm, onCancel }) => {
  const [isProcessing, setIsProcessing] = useState(false);
  const [acceptedTerms, setAcceptedTerms] = useState(false);
  
  const handleConfirmBooking = async () => {
    if (!acceptedTerms) {
      toast.error('Silakan setujui syarat dan ketentuan');
      return;
    }
    
    setIsProcessing(true);
    
    try {
      const response = await api.post('/bookings', bookingData);
      
      if (response.data.success) {
        toast.success('Booking berhasil dibuat!');
        onConfirm(response.data.booking);
      }
    } catch (error) {
      const errorMessage = error.response?.data?.message || 'Gagal membuat booking';
      toast.error(errorMessage);
      
      // Handle specific error cases
      if (error.response?.status === 409) {
        // Room no longer available
        toast.warning('Kamar sudah tidak tersedia. Silakan pilih tanggal lain.');
      }
    } finally {
      setIsProcessing(false);
    }
  };
  
  return (
    <div className="booking-confirmation max-w-4xl mx-auto p-6">
      <div className="bg-white rounded-lg shadow-lg">
        <div className="p-6 border-b border-gray-200">
          <h2 className="text-2xl font-bold text-gray-900">
            Konfirmasi Booking
          </h2>
          <p className="text-gray-600 mt-2">
            Silakan review detail booking Anda sebelum melanjutkan ke pembayaran
          </p>
        </div>
        
        <div className="p-6 space-y-6">
          {/* Booking Summary */}
          <BookingSummaryCard booking={bookingData} />
          
          {/* Guest Information */}
          <GuestSummaryCard guests={bookingData.guests} />
          
          {/* Additional Services */}
          {bookingData.additionalServices?.length > 0 && (
            <AdditionalServicesSummary services={bookingData.additionalServices} />
          )}
          
          {/* Cost Breakdown */}
          <CostBreakdownCard breakdown={bookingData.costBreakdown} />
          
          {/* Terms and Conditions */}
          <div className="terms-section">
            <div className="flex items-start">
              <input
                id="accept-terms"
                type="checkbox"
                checked={acceptedTerms}
                onChange={(e) => setAcceptedTerms(e.target.checked)}
                className="mt-1 mr-3"
              />
              <label htmlFor="accept-terms" className="text-sm text-gray-700">
                Saya menyetujui{' '}
                <Link to="/terms" className="text-blue-600 hover:underline">
                  syarat dan ketentuan
                </Link>{' '}
                serta{' '}
                <Link to="/privacy" className="text-blue-600 hover:underline">
                  kebijakan privasi
                </Link>
              </label>
            </div>
          </div>
          
          {/* Action Buttons */}
          <div className="flex space-x-4">
            <button
              onClick={onCancel}
              className="flex-1 px-6 py-3 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 transition-colors"
              disabled={isProcessing}
            >
              Batal
            </button>
            
            <button
              onClick={handleConfirmBooking}
              disabled={!acceptedTerms || isProcessing}
              className={`flex-1 px-6 py-3 rounded-lg text-white font-medium transition-colors ${
                !acceptedTerms || isProcessing
                  ? 'bg-gray-400 cursor-not-allowed'
                  : 'bg-blue-600 hover:bg-blue-700'
              }`}
            >
              {isProcessing ? (
                <div className="flex items-center justify-center">
                  <svg className="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                    <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                    <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                  </svg>
                  Memproses...
                </div>
              ) : (
                'Konfirmasi & Lanjut ke Pembayaran'
              )}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};
```

## 6. Booking Status Management

### A. Status Workflow
Booking mengikuti workflow status yang terstruktur:

```go
const (
    BookingStatusPending    = "pending"     // Menunggu approval
    BookingStatusApproved   = "approved"    // Disetujui, menunggu pembayaran
    BookingStatusPaid       = "paid"        // Sudah dibayar
    BookingStatusCheckedIn  = "checked_in"  // Sudah check-in
    BookingStatusCompleted  = "completed"   // Selesai
    BookingStatusCancelled  = "cancelled"   // Dibatalkan
    BookingStatusRejected   = "rejected"    // Ditolak
)

// Status transition rules
var BookingStatusTransitions = map[string][]string{
    BookingStatusPending:   {BookingStatusApproved, BookingStatusRejected, BookingStatusCancelled},
    BookingStatusApproved:  {BookingStatusPaid, BookingStatusCancelled},
    BookingStatusPaid:      {BookingStatusCheckedIn, BookingStatusCancelled},
    BookingStatusCheckedIn: {BookingStatusCompleted},
    BookingStatusCompleted: {}, // Terminal state
    BookingStatusCancelled: {}, // Terminal state
    BookingStatusRejected:  {}, // Terminal state
}

func ValidateStatusTransition(currentStatus, newStatus string) error {
    validTransitions, exists := BookingStatusTransitions[currentStatus]
    if !exists {
        return fmt.Errorf("invalid current status: %s", currentStatus)
    }
    
    for _, validStatus := range validTransitions {
        if validStatus == newStatus {
            return nil
        }
    }
    
    return fmt.Errorf("invalid status transition from %s to %s", currentStatus, newStatus)
}
```

Alur booking ini memastikan data integrity, user experience yang smooth, dan business logic yang robust untuk menangani berbagai skenario booking yang kompleks.
