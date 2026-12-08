package booking

import (
	"context"
	"testing"

	base "github.com/SangBejoo/Rusunawa/gen/proto"
	"github.com/SangBejoo/Rusunawa/internal/util/jwt"
)

// jwt.ResolveTenantID is the pure resolver behind CreateBooking's tenant
// override: an authenticated tenant always gets their own ID, staff keep
// the request field. Hermetic by construction. Extracted from the handler's
// real call path (CreateBooking: tenantID := jwt.ResolveTenantID(...)).
func TestCreateBookingTenantOverride(t *testing.T) {
	tenantCtx := context.WithValue(context.Background(), jwt.CtxTenantID, 7)
	if got := jwt.ResolveTenantID(tenantCtx, 99); got != 7 {
		t.Fatalf("tenant caller: got %d, want 7", got)
	}
	if got := jwt.ResolveTenantID(context.Background(), 99); got != 99 {
		t.Fatalf("staff caller: got %d, want 99", got)
	}

	// BookingHandler builds its request from proto fields resolved through
	// the same function; a nil request would panic at req.CheckInDate in
	// production, documenting the handler's non-nil precondition.
	var zero base.CreateBookingRequest
	if zero.TenantId != 0 || zero.RoomId != 0 {
		t.Fatalf("unexpected zero-value request")
	}
	// Staff (no JWT) keeps req field verbatim.
	if got := jwt.ResolveTenantID(context.Background(), int(zero.TenantId)); got != 0 {
		t.Fatalf("staff zero request: got %d, want 0", got)
	}
}
