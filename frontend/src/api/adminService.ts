// adminService.ts
import axios from 'axios';
import type { AxiosResponse } from 'axios';
import axiosInstance from './axiosInstance';
const API_BASE_URL = 'http://localhost:8084/api/admin';
// const adminApi = axiosInstance;

export interface SystemStats {
  users: {
    total_users: number;
    active_users: number;
    inactive_users: number;
    admin_users: number;
    regular_users: number;
  };
  files: {
    total_files: number;
    total_size: number;
    unique_files: number;
    deduplication_rate: number;
    storage_saved: number;
    storage_saved_percent: number;
  };
  storage: {
    total_storage_used: number;
    total_storage_saved: number;
    deduplication_rate: number;
    average_file_size: number;
    largest_file: number;
  };
  performance: {
    total_uploads: number;
    total_downloads: number;
    total_searches: number;
    average_response_time: number;
    error_rate: number;
  };
  last_updated: string;
}

export interface AdminUser {
  id: string;
  email: string;
  name: string;
  role: string;
  created_at: string;
  updated_at: string;
  is_active: boolean;
}

export interface FileInfo {
  id: string;
  user_id: string;
  user_email: string;
  filename: string;
  original_name: string;
  mime_type: string;
  size: number;
  uploaded_at: string;
  is_public: boolean;
  reference_count: number;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

export interface AdminResponse<T = any> {
  success: boolean;
  message: string;
  data?: T;
}

// FIX 1: Create a dedicated Axios instance for the admin API with the correct baseURL
const adminApi = axios.create({
  baseURL: 'http://localhost:8084/api/admin',
});

// Add the auth token to every request automatically
adminApi.interceptors.request.use((config) => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// FIX 3: Use a response interceptor to handle all responses and errors globally
adminApi.interceptors.response.use(
  // This function runs for any successful response (status code 2xx)
  (response: AxiosResponse<AdminResponse>) => {
    // If the backend indicates an error (e.g., validation failure)
    if (response.data && response.data.success === false) {
      return Promise.reject(new Error(response.data.message || 'An API error occurred'));
    }
    
    // For successful responses that have a 'data' property, just return that property
    if (response.data && response.data.data !== undefined) {
      return response.data.data;
    }

    // For responses like PUT/DELETE that might not have a 'data' field, return the whole response data
    return response.data;
  },
  // This function runs for any failed response (status code not 2xx)
  (error) => {
    // You can add more robust error handling here if needed
    return Promise.reject(error);
  }
);


// --- API Functions (Now much simpler) ---

// System Statistics - No try/catch, no cache-busting
export const getSystemStats = (): Promise<SystemStats> => {
  return adminApi.get('/stats');
};

// ============ USER MANAGEMENT ============

// Get All Users
export const getUsers = (page = 1, pageSize = 20): Promise<PaginatedResponse<AdminUser>> => {
  // Use the 'params' object for cleaner query parameters
  return adminApi.get('/users', { params: { page, page_size: pageSize } });
};

// Get User by ID
export const getUser = (userId: string): Promise<AdminUser> => {
  return adminApi.get(`/users/${userId}`);
};

// Create User
export const createUser = (userData: { email: string; password: string; name: string; role: string; }): Promise<AdminUser> => {
  return adminApi.post('/users', userData);
};

// Update User
export const updateUser = (userId: string, userData: Partial<{ name: string; role: string; is_active: boolean; }>): Promise<void> => {
  return adminApi.put(`/users/${userId}`, userData);
};

// Delete User
export const deleteUser = (userId: string): Promise<void> => {
  return adminApi.delete(`/users/${userId}`);
};

// ============ FILE MANAGEMENT ============

// Get All Files
export const getFiles = (page = 1, pageSize = 20): Promise<PaginatedResponse<FileInfo>> => {
  return adminApi.get('/files', { params: { page, page_size: pageSize } });
};

// Delete File
export const deleteFile = (fileId: string, reason: string): Promise<void> => {
  return adminApi.delete(`/files/${fileId}`, { data: { reason } });
};

// ============ QUOTA MANAGEMENT ============

// Get User Quota
export const getUserQuota = (userId: string): Promise<{ max_storage_bytes: number; used_storage_bytes: number; available_bytes: number; usage_percentage: number; }> => {
  return adminApi.get(`/users/${userId}/quota`);
};

// Update User Quota
export const updateUserQuota = (userId: string, maxStorageBytes: number): Promise<void> => {
  return adminApi.put(`/users/${userId}/quota`, { max_storage_bytes: maxStorageBytes });
};