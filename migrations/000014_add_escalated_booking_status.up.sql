-- Add ESCALATED status for bookings where all therapist attempts have been exhausted
-- and the booking needs manual admin intervention.
ALTER TYPE booking_request_status ADD VALUE IF NOT EXISTS 'ESCALATED';
