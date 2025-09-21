import React, { useState, useEffect } from "react";
import axios from "axios";
import {
  Box, Typography, Card, CardContent, Switch, Button, CircularProgress,
  IconButton, Snackbar, Alert, Chip
} from "@mui/material";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { useAuth } from "../context/AuthContext";
import { useAppTheme } from '../context/ThemeContext'; // Import the theme hook

// API Services
import { getUserProfile, updateUserSettings, getUserQuota } from "../api/userService";
import { getUserFiles, deleteFile, downloadFile, updateFileSharing, type UploadedFile, getStorageStats, type StorageStats } from "../api/uploadService";

// Components
import SearchComponent from "../components/SearchComponent";
import FileUpload from "../components/FileUpload";
import RateLimitToast from "../components/RateLimitToast";

// Utils & Icons
import { formatFileSize } from "../utils/formatSize";
import FileDownloadIcon from "@mui/icons-material/FileDownload";
import LinkIcon from "@mui/icons-material/Link";
import LinkOffIcon from '@mui/icons-material/LinkOff';
import ContentCopyIcon from "@mui/icons-material/ContentCopy";
import DeleteIcon from "@mui/icons-material/Delete";

const DashboardPage: React.FC = () => {
  const queryClient = useQueryClient();
  const { user, logout } = useAuth();
  const { mode, toggleTheme } = useAppTheme();

  // --- STATE ---
  const [copiedFileId, setCopiedFileId] = useState<string | null>(null);
  const [snackbarOpen, setSnackbarOpen] = useState(false);
  const [rateLimitError, setRateLimitError] = useState<{ open: boolean; retryAfter: number | null }>({ open: false, retryAfter: null });

  // --- API Error Handler ---
  const handleApiError = (error: unknown) => {
    if (axios.isAxiosError(error) && error.response?.status === 429) {
      const retryAfter = error.response.data.retry_after || null;
      setRateLimitError({ open: true, retryAfter });
    } else {
      console.error("An API error occurred:", error);
    }
  };

  // --- QUERIES ---
  const { data: profile, isLoading: isProfileLoading, error: profileError } = useQuery({ queryKey: ["profile"], queryFn: getUserProfile });
  const { data: quota, isLoading: isQuotaLoading, error: quotaError } = useQuery({ queryKey: ["quota"], queryFn: getUserQuota });
  const { data: files = [], isLoading: filesLoading, error: filesError } = useQuery({ queryKey: ["files"], queryFn: getUserFiles });
  
  // NEW QUERY for storage savings stats
  const { data: storageStats, isLoading: isStatsLoading, error: storageStatsError } = useQuery<StorageStats>({
    queryKey: ["storageStats"],
    queryFn: getStorageStats,
  });

  useEffect(() => {
    if (storageStatsError) handleApiError(storageStatsError);
  }, [storageStatsError]);
  
  // --- Error Handling Effects for Queries ---
  useEffect(() => { if (profileError) handleApiError(profileError); }, [profileError]);
  useEffect(() => { if (quotaError) handleApiError(quotaError); }, [quotaError]);
  useEffect(() => { if (filesError) handleApiError(filesError); }, [filesError]);

  // --- MUTATIONS ---
  const settingsMutation = useMutation({
    mutationFn: updateUserSettings,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["profile"] }),
    onError: handleApiError,
  });

  const deleteMutation = useMutation({
    mutationFn: deleteFile,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['quota'] });
      queryClient.invalidateQueries({ queryKey: ['files'] });
      queryClient.invalidateQueries({ queryKey: ['storageStats'] });
    },
    onError: handleApiError,
  });

  const togglePublicMutation = useMutation({
    mutationFn: updateFileSharing,
    onMutate: async (variables) => {
      await queryClient.cancelQueries({ queryKey: ['files'] });
      const previousFiles = queryClient.getQueryData<UploadedFile[]>(['files']);
      queryClient.setQueryData<UploadedFile[]>(['files'], (old = []) =>
        old.map(file => file.id === variables.fileId ? { ...file, is_public: variables.isPublic } : file)
      );
      return { previousFiles };
    },
    onError: (err, variables, context) => {
      if (context?.previousFiles) queryClient.setQueryData(['files'], context.previousFiles);
      handleApiError(err);
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: ['files'] });
    },
  });

  // --- HANDLERS ---
  const handleToggleTheme = () => {
    const newTheme = mode === 'light' ? 'dark' : 'light';
    toggleTheme();
    if (profile) {
      settingsMutation.mutate({ ...profile.settings, theme: newTheme });
    }
  };
  
  const handleDeleteFile = (fileId: string) => {
    if (window.confirm("Are you sure you want to delete this file permanently?")) {
        deleteMutation.mutate(fileId);
    }
  };
  
  const handleTogglePublic = (fileId: string, currentStatus: boolean) => {
    togglePublicMutation.mutate({ fileId, isPublic: !currentStatus });
  };

  const handleCopyLink = (fileId: string) => {
    const publicUrl = `http://localhost:8080/public/download/${fileId}`;
    navigator.clipboard.writeText(publicUrl);
    setCopiedFileId(fileId);
    setSnackbarOpen(true);
  };

  const handleLogout = () => {
    logout();
  };
  useEffect(() => {
    if (profile && profile.settings.theme !== mode) {
      toggleTheme();
    }
  }, [profile, mode, toggleTheme]);

  // Update loading check to include isStatsLoading
  if (isProfileLoading || isQuotaLoading || isStatsLoading) {
    return ( <Box display="flex" justifyContent="center" alignItems="center" height="100vh"><CircularProgress /></Box> );
  }

  return (
    <Box p={3}>
      <RateLimitToast
        open={rateLimitError.open}
        onClose={() => setRateLimitError({ open: false, retryAfter: null })}
        retryAfter={rateLimitError.retryAfter}
      />

      <Typography variant="h4" mb={3}>Welcome, {profile?.full_name || user?.name}!</Typography>

      <Box display="flex" flexDirection={{ xs: 'column', md: 'row' }} gap={2} mb={3}>
        <Card sx={{ flex: 1 }}>
          <CardContent>
            <Typography variant="h6">Storage Stats</Typography>
            <Typography>Total Used: {formatFileSize(quota?.used_storage_bytes || 0)}</Typography>
            <Typography>Max Storage: {formatFileSize(quota?.max_storage_bytes || 0)}</Typography>
            <Typography>
              Usage:
              {quota && quota.usage_percentage > 0 && quota.usage_percentage < 0.01
                ? ' < 0.01%'
                : ` ${quota?.usage_percentage?.toFixed(2) || 0}%`}
            </Typography>
          </CardContent>
        </Card>

        {/* NEW STORAGE SAVINGS CARD */}
        <Card sx={{ flex: 1 }}>
          <CardContent>
            <Typography variant="h6">Storage Savings</Typography>
            <Typography color="text.secondary">
              Original Size: {formatFileSize(storageStats?.original_storage || 0)}
            </Typography>
            <Typography color="text.secondary">
              Actual Used: {formatFileSize(storageStats?.total_storage_used || 0)}
            </Typography>
            <Typography color="success.main" sx={{ mt: 1, fontWeight: 'bold' }}>
              You've Saved: {formatFileSize(storageStats?.storage_saved || 0)} ({storageStats?.storage_saved_percent?.toFixed(1) || 0}%)
            </Typography>
          </CardContent>
        </Card>

        <Card sx={{ flex: 1 }}>
          <CardContent>
            <Typography variant="h6">Settings</Typography>
            <Box display="flex" justifyContent="space-between" alignItems="center" mt={1}>
              <Typography>Dark Mode</Typography>
              <Switch 
                checked={mode === "dark"} 
                onChange={handleToggleTheme} 
                disabled={settingsMutation.isPending}
              />
            </Box>
          </CardContent>
        </Card>
      </Box>
      
      <SearchComponent/>
      
      <Box mt={4}><FileUpload /></Box>

      <Box mt={4}>
        <Typography variant="h6" mb={2}>Your Files</Typography>
        {filesLoading ? ( <CircularProgress /> ) : files && files.length > 0 ? (
          <Box overflow="auto">
            <table style={{ width: "100%", borderCollapse: "collapse" }}>
              <thead>
                <tr>
                  <th style={{ textAlign: "left", padding: "8px" }}>File Name</th>
                  <th style={{ textAlign: "right", padding: "8px" }}>Size</th>
                  <th style={{ textAlign: "left", padding: "8px" }}>Uploaded At</th>
                  <th style={{ textAlign: "center", padding: "8px" }}>Actions</th>
                </tr>
              </thead>
              <tbody>
                {files.map((file) => (
                  <tr key={file.id} style={{ borderBottom: "1px solid #ddd" }}>
                    <td style={{ padding: "8px" }}>
                      <Box display="flex" alignItems="center" gap={1}>
                        {file.original_name}
                        {file.is_public && <Chip label="Public" color="success" size="small" variant="outlined" />}
                      </Box>
                    </td>
                    <td style={{ padding: "8px", textAlign: "right" }}>{formatFileSize(file.content.size)}</td>
                    <td style={{ padding: "8px" }}>{new Date(file.uploaded_at).toLocaleString()}</td>
                    <td style={{ padding: "8px", textAlign: "center" }}>
                      <IconButton size="small" title="Download" onClick={() => downloadFile(file.id, file.original_name)}><FileDownloadIcon /></IconButton>
                      <IconButton
                        size="small"
                        title={file.is_public ? "Make Private" : "Make Public"}
                        onClick={() => handleTogglePublic(file.id, file.is_public || false)}
                        color={file.is_public ? "primary" : "default"}
                      >
                        {file.is_public ? <LinkOffIcon /> : <LinkIcon />}
                      </IconButton>
                      {file.is_public && (
                        <IconButton size="small" title="Copy public link" onClick={() => handleCopyLink(file.id)}><ContentCopyIcon /></IconButton>
                      )}
                      <IconButton
                        size="small"
                        onClick={() => handleDeleteFile(file.id)}
                        title="Delete File"
                        color="error"
                        disabled={deleteMutation.isPending && deleteMutation.variables === file.id}
                      >
                        {deleteMutation.isPending && deleteMutation.variables === file.id ? <CircularProgress size={20} /> : <DeleteIcon />}
                      </IconButton>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </Box>
        ) : ( <Typography>No files uploaded yet.</Typography> )}
      </Box>

      <Snackbar open={snackbarOpen} autoHideDuration={2000} onClose={() => setSnackbarOpen(false)}>
        <Alert severity="success" onClose={() => setSnackbarOpen(false)}>Link copied to clipboard!</Alert>
      </Snackbar>

      <Button variant="contained" color="secondary" onClick={handleLogout} sx={{ mt: 3 }}>
        Logout
      </Button>
    </Box>
  );
};

export default DashboardPage;