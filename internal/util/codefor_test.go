package util

import (
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
)

func TestCodeFor(t *testing.T) {
	if c := CodeFor(errors.New("room not found")); c != codes.NotFound {
		t.Fatalf("want NotFound got %v", c)
	}
	if c := CodeFor(errors.New("booking required")); c != codes.InvalidArgument {
		t.Fatalf("want InvalidArgument got %v", c)
	}
	if c := CodeFor(errors.New("already booked")); c != codes.AlreadyExists {
		t.Fatalf("want AlreadyExists got %v", c)
	}
	if c := CodeFor(errors.New("boom")); c != codes.Internal {
		t.Fatalf("want Internal got %v", c)
	}
	if c := CodeFor(nil); c != codes.OK {
		t.Fatalf("want OK got %v", c)
	}
}
