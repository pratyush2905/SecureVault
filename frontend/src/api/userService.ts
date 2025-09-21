import axios from 'axios';
import type { Profile, Quota, Settings } from '../types';

const API_BASE = 'http://localhost:8082/api/users';

// 1. Re-add the helper function to get the header
const getAuthHeader = () => {
  const token = localStorage.getItem('token');
  if (!token) throw new Error('No auth token found');
  return { Authorization: `Bearer ${token}` };
};

// 2. Manually add the headers config to every function
export const getUserProfile = async (): Promise<Profile> => {
  const { data } = await axios.get<Profile>(`${API_BASE}/profile`, {
    headers: { ...getAuthHeader() },
  });
  return data;
};

export const getUserQuota = async (): Promise<Quota> => {
  const { data } = await axios.get<Quota>(`${API_BASE}/quota`, {
    headers: { ...getAuthHeader() },
  });
  return data;
};

export const updateUserSettings = async (settings: Settings) => {
  const { data } = await axios.put(`${API_BASE}/settings`, settings, {
    headers: { ...getAuthHeader() },
  });
  return data;
};