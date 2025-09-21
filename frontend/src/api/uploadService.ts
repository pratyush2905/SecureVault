import axiosInstance from './axiosInstance';

const API_BASE = 'http://localhost:8080/api';

// --- TYPE DEFINITIONS ---
export interface UploadedFile {
  id: string;
  original_name: string;
  mime_type: string;
  uploaded_at: string;
  download_count: number;
  content: {
    size: number;
  };
  is_public?: boolean;
}

export interface StorageStats {
  total_storage_used: number;
  original_storage: number;
  storage_saved: number;
  storage_saved_percent: number;
}

// Helper to get user ID from token (still needed if used in URL)
const getUserIdFromToken = (): string => {
  const token = localStorage.getItem('token');
  if (!token) throw new Error('No token found');
  try {
    const payload = JSON.parse(atob(token.split('.')[1]));
    if (!payload.user_id) throw new Error("User ID not found in token");
    return payload.user_id;
  } catch (error) {
    console.error("Failed to decode token:", error);
    throw new Error("Invalid token");
  }
};

export const uploadFiles = async (files: FileList): Promise<any> => {
  if (!files || files.length === 0) {
    return Promise.reject(new Error("No files selected."));
  }
  const formData = new FormData();
  for (let i = 0; i < files.length; i++) {
    formData.append("files", files[i]);
  }
  const url = `${API_BASE}/files`;
  // Interceptor automatically adds the token
  const { data } = await axiosInstance.post(url, formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });
  return data;
};

export const getUserFiles = async (): Promise<UploadedFile[]> => {
  const userId = getUserIdFromToken();
  const { data } = await axiosInstance.get<UploadedFile[]>(`${API_BASE}/files?user_id=${userId}`);
  return data;
};

export const getStorageStats = async (): Promise<StorageStats> => {
  const userId = getUserIdFromToken();
  const { data } = await axiosInstance.get<StorageStats>(`${API_BASE}/stats?user_id=${userId}`);
  return data;
};

export const deleteFile = async (fileId: string): Promise<any> => {
  const { data } = await axiosInstance.delete(`${API_BASE}/files/${fileId}`);
  return data;
};

export const updateFileSharing = async ({ fileId, isPublic }: { fileId: string; isPublic: boolean }): Promise<UploadedFile> => {
  const { data } = await axiosInstance.patch<UploadedFile>(
    `${API_BASE}/files/${fileId}/share`,
    { is_public: isPublic }
  );
  return data;
};

export const downloadFile = async (fileId: string, fileName: string) => {
  const response = await axiosInstance.get(`${API_BASE}/files/${fileId}/download`, {
    responseType: 'blob',
  });
  const url = window.URL.createObjectURL(new Blob([response.data]));
  const link = document.createElement("a");
  link.href = url;
  link.setAttribute("download", fileName);
  document.body.appendChild(link);
  link.click();
  link.remove();
};