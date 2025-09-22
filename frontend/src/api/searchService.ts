import axiosInstance from './axiosInstance';
export interface FileDocument {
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

export interface SearchParams {
  q?: string;
  type?: string;
  uploader?: string;
  page?: number;
}

export interface SearchResponse {
  results: FileDocument[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
  took_ms: number;
}

export interface FilterOptions {
  mime_types: string[];
  uploaders: string[];
  size_ranges: string[];
}

export interface SearchFilters {
  query?: string;
  mime_type?: string;
  uploader?: string;
  min_size?: number;
  max_size?: number;
  start_date?: string;
  end_date?: string;
  page?: number;
  tags?: string[];
}
const API_BASE = 'http://localhost:8083/api/search';


// Update the searchFiles function to accept all filter parameters
export const searchFiles = async (filters: SearchFilters): Promise<SearchResponse> => {
  try {
    const params: Record<string, any> = {};
    if (filters.query) params.q = filters.query;
    if (filters.mime_type) params.type = filters.mime_type;
    if (filters.uploader) params.uploader = filters.uploader;
    if (filters.min_size !== undefined) params.min_size = filters.min_size;
    if (filters.max_size !== undefined) params.max_size = filters.max_size;
    if (filters.start_date) params.start_date = filters.start_date;
    if (filters.end_date) params.end_date = filters.end_date;
    if (filters.page) params.page = filters.page;
    if (filters.tags) params.tags = filters.tags.join(',');

    const { data } = await axiosInstance.get(API_BASE, { params });
    return data;
  } catch (error: any) {
    throw error;
  }
};

export const getFilterOptions = async (): Promise<FilterOptions> => {
  try{
    const { data } = await axiosInstance.get(`${API_BASE}/filters`);
  return data;}
  catch (error: any) {
    throw error;
  }
};