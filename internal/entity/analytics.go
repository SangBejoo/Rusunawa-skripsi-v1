package entity

import (
	base "github.com/SangBejoo/Rusunawa/gen/proto"
)

// RevenueData represents revenue analytics data
type RevenueData struct {
	Period           string  `json:"period"`
	TotalRevenue     float64 `json:"total_revenue"`
	PaidRevenue      float64 `json:"paid_revenue"`
	PendingRevenue   float64 `json:"pending_revenue"`
	TransactionCount int     `json:"transaction_count"`
	Category         string  `json:"category,omitempty"` // For classification or tenant_type grouping
}

// ToProto converts RevenueData to proto message
func (rd *RevenueData) ToProto() *base.RevenueData {
	return &base.RevenueData{
		Period:           rd.Period,
		TotalRevenue:     rd.TotalRevenue,
		PaidRevenue:      rd.PaidRevenue,
		PendingRevenue:   rd.PendingRevenue,
		TransactionCount: int32(rd.TransactionCount),
		Category:         rd.Category,
	}
}

// FromProto populates RevenueData from proto message
func (rd *RevenueData) FromProto(proto *base.RevenueData) {
	if proto == nil {
		return
	}

	rd.Period = proto.Period
	rd.TotalRevenue = proto.TotalRevenue
	rd.PaidRevenue = proto.PaidRevenue
	rd.PendingRevenue = proto.PendingRevenue
	rd.TransactionCount = int(proto.TransactionCount)
	rd.Category = proto.Category
}

// OccupancyData represents occupancy analytics data
type OccupancyData struct {
	Period        string  `json:"period"`
	OccupancyRate float64 `json:"occupancy_rate"`
	TotalRooms    int     `json:"total_rooms"`
	OccupiedRooms int     `json:"occupied_rooms"`
	Category      string  `json:"category,omitempty"` // For classification grouping
}

// ToProto converts OccupancyData to proto message
func (od *OccupancyData) ToProto() *base.OccupancyData {
	return &base.OccupancyData{
		Period:        od.Period,
		OccupancyRate: od.OccupancyRate,
		TotalRooms:    int32(od.TotalRooms),
		OccupiedRooms: int32(od.OccupiedRooms),
		Category:      od.Category,
	}
}

// FromProto populates OccupancyData from proto message
func (od *OccupancyData) FromProto(proto *base.OccupancyData) {
	if proto == nil {
		return
	}

	od.Period = proto.Period
	od.OccupancyRate = proto.OccupancyRate
	od.TotalRooms = int(proto.TotalRooms)
	od.OccupiedRooms = int(proto.OccupiedRooms)
	od.Category = proto.Category
}

// BookingTrendData represents booking trend analytics data
type BookingTrendData struct {
	Period              string  `json:"period"`
	NewBookings         int     `json:"new_bookings"`
	CompletedBookings   int     `json:"completed_bookings"`
	CancelledBookings   int     `json:"cancelled_bookings"`
	AverageStayDuration float64 `json:"average_stay_duration"`
	Category            string  `json:"category,omitempty"` // For tenant_type grouping
}

// ToProto converts BookingTrendData to proto message
func (btd *BookingTrendData) ToProto() *base.BookingTrendData {
	return &base.BookingTrendData{
		Period:              btd.Period,
		NewBookings:         int32(btd.NewBookings),
		CompletedBookings:   int32(btd.CompletedBookings),
		CancelledBookings:   int32(btd.CancelledBookings),
		AverageStayDuration: btd.AverageStayDuration,
		Category:            btd.Category,
	}
}

// FromProto populates BookingTrendData from proto message
func (btd *BookingTrendData) FromProto(proto *base.BookingTrendData) {
	if proto == nil {
		return
	}

	btd.Period = proto.Period
	btd.NewBookings = int(proto.NewBookings)
	btd.CompletedBookings = int(proto.CompletedBookings)
	btd.CancelledBookings = int(proto.CancelledBookings)
	btd.AverageStayDuration = proto.AverageStayDuration
	btd.Category = proto.Category
}

// ForecastData represents revenue forecasting data
type ForecastData struct {
	Period            string  `json:"period"`
	ForecastedRevenue float64 `json:"forecasted_revenue"`
	ConfidenceLow     float64 `json:"confidence_low"`
	ConfidenceHigh    float64 `json:"confidence_high"`
}

// ToProto converts ForecastData to proto message
func (fd *ForecastData) ToProto() *base.ForecastData {
	return &base.ForecastData{
		Period:            fd.Period,
		ForecastedRevenue: fd.ForecastedRevenue,
		ConfidenceLow:     fd.ConfidenceLow,
		ConfidenceHigh:    fd.ConfidenceHigh,
	}
}

// FromProto populates ForecastData from proto message
func (fd *ForecastData) FromProto(proto *base.ForecastData) {
	if proto == nil {
		return
	}

	fd.Period = proto.Period
	fd.ForecastedRevenue = proto.ForecastedRevenue
	fd.ConfidenceLow = proto.ConfidenceLow
	fd.ConfidenceHigh = proto.ConfidenceHigh
}

// RoomPopularityData represents popular room analytics
type RoomPopularityData struct {
	RoomID         int     `json:"room_id"`
	RoomName       string  `json:"room_name"`
	Classification string  `json:"classification"`
	BookingCount   int     `json:"booking_count"`
	OccupancyRate  float64 `json:"occupancy_rate"`
	Revenue        float64 `json:"revenue"`
}

// ToProto converts RoomPopularityData to proto message
func (rpd *RoomPopularityData) ToProto() *base.RoomPopularityData {
	return &base.RoomPopularityData{
		RoomId:         int32(rpd.RoomID),
		RoomName:       rpd.RoomName,
		Classification: rpd.Classification,
		BookingCount:   int32(rpd.BookingCount),
		OccupancyRate:  rpd.OccupancyRate,
		Revenue:        rpd.Revenue,
	}
}

// FromProto populates RoomPopularityData from proto message
func (rpd *RoomPopularityData) FromProto(proto *base.RoomPopularityData) {
	if proto == nil {
		return
	}

	rpd.RoomID = int(proto.RoomId)
	rpd.RoomName = proto.RoomName
	rpd.Classification = proto.Classification
	rpd.BookingCount = int(proto.BookingCount)
	rpd.OccupancyRate = proto.OccupancyRate
	rpd.Revenue = proto.Revenue
}

// DemographicData represents tenant demographic information
type DemographicData struct {
	Category   string  `json:"category"` // Gender, tenant_type
	Label      string  `json:"label"`    // Category value (male, female, student, etc)
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

// ToProto converts DemographicData to proto message
func (dd *DemographicData) ToProto() *base.DemographicData {
	return &base.DemographicData{
		Category:   dd.Category,
		Label:      dd.Label,
		Count:      int32(dd.Count),
		Percentage: dd.Percentage,
	}
}

// FromProto populates DemographicData from proto message
func (dd *DemographicData) FromProto(proto *base.DemographicData) {
	if proto == nil {
		return
	}

	dd.Category = proto.Category
	dd.Label = proto.Label
	dd.Count = int(proto.Count)
	dd.Percentage = proto.Percentage
}

// DashboardSummary represents the dashboard summary data
type DashboardSummary struct {
	TotalRevenue     float64 `json:"total_revenue"`
	TotalBookings    int     `json:"total_bookings"`
	ActiveTenants    int     `json:"active_tenants"`
	OccupancyRate    float64 `json:"occupancy_rate"`
	PendingApprovals int     `json:"pending_approvals"`
	RevenueChange    float64 `json:"revenue_change"`   // Percent change from previous period
	OccupancyChange  float64 `json:"occupancy_change"` // Percent change from previous period
	BookingsChange   int     `json:"bookings_change"`  // Percent change from previous period
}

// ToProto converts DashboardSummary to proto message
func (ds *DashboardSummary) ToProto() *base.DashboardSummaryResponse {
	return &base.DashboardSummaryResponse{
		TotalRevenue:     ds.TotalRevenue,
		TotalBookings:    int32(ds.TotalBookings),
		ActiveTenants:    int32(ds.ActiveTenants),
		OccupancyRate:    ds.OccupancyRate,
		PendingApprovals: int32(ds.PendingApprovals),
		RevenueChange:    ds.RevenueChange,
		OccupancyChange:  ds.OccupancyChange,
		BookingsChange:   int32(ds.BookingsChange),
		Status: &base.MessageStatusResponse{
			Status:  "success",
			Message: "Dashboard summary retrieved successfully",
		},
	}
}

// FromProto populates DashboardSummary from proto message
func (ds *DashboardSummary) FromProto(proto *base.DashboardSummaryResponse) {
	if proto == nil {
		return
	}

	ds.TotalRevenue = proto.TotalRevenue
	ds.TotalBookings = int(proto.TotalBookings)
	ds.ActiveTenants = int(proto.ActiveTenants)
	ds.OccupancyRate = proto.OccupancyRate
	ds.PendingApprovals = int(proto.PendingApprovals)
	ds.RevenueChange = proto.RevenueChange
	ds.OccupancyChange = proto.OccupancyChange
	ds.BookingsChange = int(proto.BookingsChange)
}
