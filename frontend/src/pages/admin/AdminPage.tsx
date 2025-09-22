import React from "react";
import { useQuery } from "@tanstack/react-query";
import { getSystemStats } from "../../api/adminService";
import { Box, Typography, Card, CircularProgress, Alert } from "@mui/material";
import PeopleIcon from "@mui/icons-material/People";
import FolderIcon from "@mui/icons-material/Folder";
import StorageIcon from "@mui/icons-material/Storage";
import SpeedIcon from "@mui/icons-material/Speed";
import { formatFileSize } from "../../utils/formatSize";

const StatCard = ({
  title,
  value,
  icon,
}: {
  title: string;
  value: string | number;
  icon: React.ReactNode;
}) => (
  <Card sx={{ display: "flex", alignItems: "center", p: 2, height: "100%" }}>
    <Box sx={{ mr: 2 }}>{icon}</Box>
    <Box>
      <Typography color="text.secondary" noWrap>
        {title}
      </Typography>
      <Typography variant="h5" component="div" fontWeight="bold">
        {value}
      </Typography>
    </Box>
  </Card>
);

const AdminDashboardPage: React.FC = () => {
  const {
    data: stats,
    isLoading,
    isError,
    error,
  } = useQuery({
    queryKey: ["systemStats"],
    queryFn: getSystemStats,
    retry: 2,
    refetchOnWindowFocus: false,
    // onSuccess: (data) => {
    //   console.log("System stats response:", data); // Add this to see actual structure
    // },
  });

  if (isLoading) {
    return (
      <Box
        display="flex"
        justifyContent="center"
        alignItems="center"
        height="50vh"
      >
        <CircularProgress />
      </Box>
    );
  }

  if (isError) {
    return (
      <Alert severity="error" sx={{ mt: 2 }}>
        Error loading system stats: {(error as Error).message}
      </Alert>
    );
  }

  // Provide fallback values in case the API response structure is different
  const userStats = stats?.users || {
    total_users: 0,
    active_users: 0,
    admin_users: 0,
    regular_users: 0,
  };

  const fileStats = stats?.files || {
    total_files: 0,
    unique_files: 0,
  };

  const storageStats = stats?.storage || {
    total_storage_used: 0,
    total_storage_saved: 0,
    deduplication_rate: 0,
    average_file_size: 0,
  };

  return (
    <Box>
      <Typography variant="h4" gutterBottom>
        System Statistics
      </Typography>

      {/* Using Box with flexbox for layout instead of Grid */}
      <Box
        sx={{
          display: "flex",
          flexWrap: "wrap",
          gap: 3,
          "& > *": {
            flex: "1 1 calc(25% - 24px)",
            minWidth: "250px",
          },
        }}
      >
        {/* User Stats */}
        <Box>
          <StatCard
            title="Total Users"
            value={userStats.total_users}
            icon={<PeopleIcon fontSize="large" color="primary" />}
          />
        </Box>
        <Box>
          <StatCard
            title="Active Users"
            value={userStats.active_users}
            icon={<PeopleIcon fontSize="large" color="success" />}
          />
        </Box>
        <Box>
          <StatCard
            title="Admin Users"
            value={userStats.admin_users}
            icon={<PeopleIcon fontSize="large" color="secondary" />}
          />
        </Box>
        <Box>
          <StatCard
            title="Regular Users"
            value={userStats.regular_users}
            icon={<PeopleIcon fontSize="large" color="info" />}
          />
        </Box>

        {/* File & Storage Stats */}
        <Box>
          <StatCard
            title="Total Files"
            value={fileStats.total_files.toLocaleString()}
            icon={<FolderIcon fontSize="large" color="secondary" />}
          />
        </Box>
        <Box>
          <StatCard
            title="Unique Files"
            value={fileStats.unique_files.toLocaleString()}
            icon={<FolderIcon fontSize="large" color="info" />}
          />
        </Box>
        <Box>
          <StatCard
            title="Storage Used"
            value={formatFileSize(storageStats.total_storage_used)}
            icon={<StorageIcon fontSize="large" color="warning" />}
          />
        </Box>
        <Box>
          <StatCard
            title="Storage Saved"
            value={formatFileSize(storageStats.total_storage_saved)}
            icon={<StorageIcon fontSize="large" color="success" />}
          />
        </Box>

        {/* Performance & Other Stats */}
        <Box>
          <StatCard
            title="Deduplication"
            value={
              storageStats.deduplication_rate === 0
                ? "0%"
                : storageStats.deduplication_rate < 0.01
                ? "< 0.01%"
                : storageStats.deduplication_rate < 1
                ? `${storageStats.deduplication_rate.toFixed(2)}%`
                : `${Math.round(storageStats.deduplication_rate)}%`
            }
            icon={<SpeedIcon fontSize="large" color="error" />}
          />
        </Box>
        <Box>
          <StatCard
            title="Avg. File Size"
            value={formatFileSize(storageStats.average_file_size)}
            icon={<StorageIcon fontSize="large" color="info" />}
          />
        </Box>
      </Box>
    </Box>
  );
};

export default AdminDashboardPage;
