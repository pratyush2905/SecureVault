// src/api/apiClients.ts
import axios from 'axios';
import type { AxiosError, InternalAxiosRequestConfig } from 'axios';
import { extractErrorMessage } from '../utils/errorHandler';

// This is our global error handler for all API responses
const errorHandler = (error: AxiosError) => {
  const defaultError = new Error('An unexpected error occurred. Please try again.');

  if (error.response) {
    // Server responded with a status code outside the 2xx range
    const data: any = error.response.data;
    if (error.response.status === 429) {
            const retryAfter = data?.retry_after || error.response.headers['retry-after'] || 60;
            
            // Fire a global event that our NotificationContext can listen for
            const rateLimitEvent = new CustomEvent('rate-limit-error', {
              detail: { retryAfter: parseInt(String(retryAfter), 10) }
            });
            window.dispatchEvent(rateLimitEvent);
        }
    // Use our enhanced error message extraction
    const message = extractErrorMessage(error);
    const customError = new Error(message);

    // Attach the full response data to the error object for specific handling
    (customError as any).details = data?.details;
    (customError as any).status = error.response.status;
    (customError as any).data = data; 
    
    // Special case for 401: trigger logout
    if (error.response.status === 401) {
      window.dispatchEvent(new Event('auth-error'));
    }

    return Promise.reject(customError);
  } else if (error.request) {
    // Network error (no response received)
    return Promise.reject(new Error('Network error. Please check your internet connection.'));
  }
  
  return Promise.reject(defaultError);
};
// Define the request interceptor function
const requestInterceptor = (config: InternalAxiosRequestConfig): InternalAxiosRequestConfig => {
    const token = localStorage.getItem('token');
    if (token) {
        config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
};

// --- API Client Factory ---
// A function to create a new client with our default interceptors
const createApiClient = (baseURL: string) => {
    const client = axios.create({ baseURL });
    client.interceptors.request.use(requestInterceptor);
    client.interceptors.response.use(response => response.data, errorHandler);
    return client;
};

// --- Create and Export a Client for Each Microservice ---
export const authApiClient = createApiClient('http://localhost:8081/api/auth');
export const userApiClient = createApiClient('http://localhost:8082/api/users');
export const uploadApiClient = createApiClient('http://localhost:8080/api/files');
export const adminApiClient = createApiClient('http://localhost:8084/api/admin');
export const publicFilesApiClient = createApiClient('http://localhost:8085');