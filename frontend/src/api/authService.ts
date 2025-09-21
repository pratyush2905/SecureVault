import axiosInstance from './axiosInstance';

const API_BASE = 'http://localhost:8081/api/auth';

export interface LoginCredentials {
  email: string;
  password: string;
}

export interface User {
  id: string;
  email: string;
  name: string;
  role: string;
  created_at: string;
  updated_at: string;
  is_active: boolean;
}

interface AuthResponse {
  token: string;
  user: User;
}

export const login = async (credentials: LoginCredentials): Promise<AuthResponse> => {
  // Use the global axios instance for login, as it doesn't need a token yet.
  const response = await axiosInstance.post<AuthResponse>(`${API_BASE}/login`, credentials);
  return response.data;
};

export const getCurrentUser = async (): Promise<User> => {
  // The interceptor will automatically add the token to this request.
  const response = await axiosInstance.get<User>(`${API_BASE}/validate`);
  return response.data;
};

export interface RegisterData extends LoginCredentials {
  name: string;
}

export const register = async (userData: RegisterData): Promise<AuthResponse> => {
  const response = await axiosInstance.post<AuthResponse>(`${API_BASE}/register`, userData);
  return response.data;
};