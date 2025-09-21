
interface FileDocument {
  id: string;
  user_id: string;
  filename: string;
  original_name: string;
  mime_type: string;
  size: number;
  uploaded_at: string; // Dates are typically strings in JSON (ISO 8601 format)
  is_public: boolean;
  uploader_name?: string;
  tags?: string[];
  content?: string;
}

// Corresponds to the SearchResponse struct
export interface SearchResponse {
  results: FileDocument[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
  took_ms: number;
}

// Corresponds to the FilterOptions struct
export interface FilterOptions {
  mime_types: string[];
  uploaders: string[];
  size_ranges: string[];
}
import axiosInstance from './axiosInstance';

const API_BASE = 'http://localhost:8083/api/search';
export interface SearchParams {
  q?: string;
  type?: string;
  uploader?: string;
  page?: number;
}

export const searchFiles = async (params: SearchParams): Promise<SearchResponse> => {
  const { data } = await axiosInstance.get(API_BASE, {
    params: params,
  });
  return data;
};

export const getFilterOptions = async (): Promise<FilterOptions> => {
  const { data } = await axiosInstance.get(`${API_BASE}/filters`);
  return data;
};