// Tipos alineados con docs/api/openapi.yaml (SPEC-E2-01 y SPEC-EF-01).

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
