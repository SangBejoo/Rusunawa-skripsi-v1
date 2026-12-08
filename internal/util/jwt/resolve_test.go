package jwt

import (
	"context"
	"testing"
)

func TestResolveTenantID(t *testing.T) {
	// Tenant caller: JWT wins over request field.
	ctx := context.WithValue(context.Background(), CtxTenantID, 7)
	if got := ResolveTenantID(ctx, 99); got != 7 {
		t.Fatalf("tenant caller: want 7 got %d", got)
	}
	// Staff caller: no tenant identity, req field kept.
	if got := ResolveTenantID(context.Background(), 99); got != 99 {
		t.Fatalf("staff caller: want 99 got %d", got)
	}
	// String tenant ID (legacy ctx shape).
	ctx = context.WithValue(context.Background(), CtxTenantID, "7")
	if got := ResolveTenantID(ctx, 99); got != 7 {
		t.Fatalf("string ctx: want 7 got %d", got)
	}
}
