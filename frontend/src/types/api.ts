// Tipos alineados con docs/api/openapi.yaml (solo las operaciones de SPEC-E2-01).

export type Accommodation = {
  id: string;
  name: string;
  accommodation_type: string;
  address: string | null;
  description: string | null;
};

export type AccommodationBookingRequest = {
  accommodation_id: string;
  contact_name: string;
  contact_email: string;
  contact_phone?: string;
  start_date: string;
  end_date: string;
  people_count: number;
  observations?: string;
};

export type BookingCreated = {
  id: string;
  status: "PENDING";
  message: string;
  created_at: string;
};

export type ApiError = {
  error: string;
  message: string;
  details?: Record<string, string>;
};
