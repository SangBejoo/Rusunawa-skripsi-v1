-- Booking race guard: partial exclusion constraint for active bookings.
-- Enforces one active booking per room per overlapping DATE pair is NOT
-- expressible without capacity semantics; capacity is enforced atomically
-- in BookingRepository.Create (SELECT ... FOR UPDATE on rooms). This index
-- backs the overlap predicate so the capacity count is cheap under load.
CREATE INDEX IF NOT EXISTS idx_bookings_room_active_dates
  ON bookings (room_id, check_in, check_out)
  WHERE status NOT IN ('rejected','cancelled','completed');
