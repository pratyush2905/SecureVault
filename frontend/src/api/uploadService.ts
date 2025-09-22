import axiosInstance from './axiosInstance';

const API_BASE = 'http://localhost:8080/api';

// --- TYPE DEFINITIONS ---
export interface UploadedFile {
  id: string;
  user_id: string;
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

export const uploadFiles = async (files: FileList): Promise<any> => {
  if (!files || files.length === 0) {
    return Promise.reject(new Error("No files selected."));
  }
  const formData = new FormData();
  for (let i = 0; i < files.length; i++) {
    formData.append("files", files[i]);
  }
  const { data } = await axiosInstance.post(`${API_BASE}/files`, formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });
  return data;
};

export const getUserFiles = async (): Promise<UploadedFile[]> => {
  const { data } = await axiosInstance.get<UploadedFile[]>(`${API_BASE}/files`);
  return data;
};

export const getStorageStats = async (): Promise<StorageStats> => {
  const { data } = await axiosInstance.get<StorageStats>(`${API_BASE}/stats`);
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