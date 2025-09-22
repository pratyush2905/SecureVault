import axiosInstance from './axiosInstance';
import { extractErrorMessage } from '../utils/errorHandler';

const API_BASE = 'http://localhost:8085';

export interface PublicFile {
  id: string;
  original_name: string;
  mime_type: string;
  download_count: number;
  uploaded_at: string;
  uploader_name: string;
}

export const getPublicFiles = async (): Promise<PublicFile[]> => {
  try {
    const response = await axiosInstance.get<PublicFile[]>(`${API_BASE}/public-files`);
    return response.data;
  } catch (error: any) {
    const errorMessage = extractErrorMessage(error);
    throw new Error(`Failed to load public files: ${errorMessage}`);
  }
};