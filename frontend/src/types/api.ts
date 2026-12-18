// Tipos alineados con docs/api/openapi.yaml (SPEC-E2-01 y SPEC-EF-01).

export type ListingMode = "DIRECTORIO" | "SOLICITUD_HABILITADA";

// AccommodationSummary (openapi.yaml, SPEC-EF-04 §4.1).
export type Accommodation = {
  id: string;
  name: string;
  accommodation_type: string;
  address: string | null;
  description: string | null;
  listing_mode: ListingMode;
  is_demo: boolean;
  locality: string | null;
  zone: string | null;
  official_url: string | null;
  verified_at: string | null; // AAAA-MM-DD
  verification_method: "SITIO_OFICIAL" | "CONTACTO_DIRECTO" | null;
};

/** Filtros opcionales de GET /accommodations; la API valida el dominio. */
export type AccommodationFilters = {
  type?: string;
  locality?: string;
  listing_mode?: ListingMode;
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

export type Category = {
  name: string;
  slug: string;
};

export type AttractionImage = {
  image_url: string;
  is_primary: boolean;
  display_order: number;
  author: string | null;
  license: string | null;
  source_url: string | null;
};

export type Attraction = {
  id: string;
  name: string;
  description: string;
  location: string;
  latitude: number | null;
  longitude: number | null;
  categories: Category[];
  images: AttractionImage[];
};

export type Pagination = {
  page: number;
  limit: number;
  total: number;
  total_pages: number;
};

export type AttractionList = {
  data: Attraction[];
  pagination: Pagination;
};

// ---- Administración (SPEC-EF-02, schemas BookingRequestAdmin y LoginResponse) ----
export type BookingStatus = "PENDING" | "CONFIRMED" | "REJECTED";
export type ServiceType = "ACCOMMODATION" | "TOUR";

export type AdminBooking = {
  id: string;
  status: BookingStatus;
  service: { type: ServiceType; id: string; name: string };
  contact_name: string;
  contact_email: string;
  contact_phone: string | null;
  start_date: string;
  end_date: string | null;
  people_count: number;
  observations: string | null;
  created_at: string;
};

export type AdminBookingList = { data: AdminBooking[]; pagination: Pagination };

export type LoginResponse = { access_token: string; token_type: "Bearer"; expires_at: string };
