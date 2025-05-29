package entity

import (
	"time"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// WaitingListEntry represents a tenant on the waiting list for rusunawa
type WaitingListEntry struct {
	ID          int       `db:"waiting_id" json:"waiting_id"`
	TenantID    int       `db:"tenant_id" json:"tenant_id"`
	Rank        int       `db:"rank" json:"rank"`
	Status      string    `db:"status" json:"status"` // waiting, allocated, expired, cancelled
	Notes       string    `db:"notes" json:"notes"`
	RequestedAt time.Time `db:"requested_at" json:"requested_at"`
	ResolvedAt  time.Time `db:"resolved_at" json:"resolved_at"`
	Tenant      *Tenant   `json:"tenant"`
}

// ToProto converts a WaitingListEntry entity to a WaitingListEntry proto message
func (w *WaitingListEntry) ToProto() *base.WaitingListEntry {
	if w == nil {
		return nil
	}

	entry := &base.WaitingListEntry{
		WaitingId:   int32(w.ID),
		TenantId:    int32(w.TenantID),
		Rank:        int32(w.Rank),
		Status:      w.Status,
		Notes:       w.Notes,
		RequestedAt: timestamppb.New(w.RequestedAt),
	}

	if !w.ResolvedAt.IsZero() {
		entry.ResolvedAt = timestamppb.New(w.ResolvedAt)
	}

	if w.Tenant != nil {
		entry.Tenant = w.Tenant.ToProto()
	}

	return entry
}

// WaitingListEntryList represents a list of waiting list entries
type WaitingListEntryList []*WaitingListEntry

// ToProto converts a WaitingListEntryList to a slice of proto WaitingListEntry messages
func (wl WaitingListEntryList) ToProto() []*base.WaitingListEntry {
	if wl == nil {
		return nil
	}

	entries := make([]*base.WaitingListEntry, len(wl))
	for i, entry := range wl {
		entries[i] = entry.ToProto()
	}

	return entries
}
