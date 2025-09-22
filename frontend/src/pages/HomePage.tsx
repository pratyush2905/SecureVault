import React, { useState, useEffect } from "react";
import {
  Container,
  Box,
  Typography,
  Button,
  Paper,
  Chip,
  Avatar,
  Divider,
  CircularProgress,
  Alert,
  Tooltip,
} from "@mui/material";
import LockOpenIcon from "@mui/icons-material/LockOpen";
import CloudUploadIcon from "@mui/icons-material/CloudUpload";
import DownloadIcon from "@mui/icons-material/Download";
import PersonIcon from "@mui/icons-material/Person";
import InsertDriveFileIcon from "@mui/icons-material/InsertDriveFile";
import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { getPublicFiles } from "../api/fileService";
import type { PublicFile } from "../api/fileService";
import { useAuth } from "../context/AuthContext";
import { useAppTheme } from "../context/ThemeContext";
import axios from "axios";
import RateLimitToast from "../components/RateLimitToast";

const HomePage: React.FC = () => {
  const { isAuthenticated } = useAuth();
  const { mode } = useAppTheme();
  const [rateLimitError, setRateLimitError] = useState<{ open: boolean; retryAfter: number | null }>({ open: false, retryAfter: null });

  // API Error Handler
  const handleApiError = (error: unknown) => {
    if (axios.isAxiosError(error) && error.response?.status === 429) {
      const retryAfter = error.response.data.retry_after || null;
      setRateLimitError({ open: true, retryAfter });
    } else {
      console.error("An API error occurred:", error);
    }
  };

  const {
    data: publicFiles = [],
    isLoading,
    isError,
    error,
  } = useQuery<PublicFile[], Error>({
    queryKey: ["publicFiles"],
    queryFn: getPublicFiles,
    staleTime: 5 * 60 * 1000, // 5 minutes
  });

  useEffect(() => {
    if (error) handleApiError(error);
  }, [error]);

  const getDownloadLink = (fileId: string) => {
    return `http://localhost:8080/public/download/${fileId}`;
  };

  // Function to get file icon based on mime type
  const getFileIcon = (mimeType: string) => {
    if (mimeType.includes("image")) return "🖼️";
    if (mimeType.includes("audio")) return "🎵";
    if (mimeType.includes("video")) return "🎬";
    if (mimeType.includes("pdf")) return "📄";
    if (mimeType.includes("text")) return "📝";
    if (mimeType.includes("zip")) return "📦";
    return "📁";
  };

  return (
    <Box
      sx={{
        display: "flex",
        flexDirection: "column",
        minHeight: "100vh",
        bgcolor: "background.default",
        color: "text.primary",
      }}
    >
      <RateLimitToast
        open={rateLimitError.open}
        onClose={() => setRateLimitError({ open: false, retryAfter: null })}
        retryAfter={rateLimitError.retryAfter}
      />

      {/* Hero Section */}
      <Box
        sx={{
          bgcolor: "primary.main",
          color: "white",
          py: 8,
          textAlign: "center",
          background:
            mode === "light"
              ? "linear-gradient(135deg, #6a11cb 0%, #2575fc 100%)"
              : "linear-gradient(135deg, #4dabf5 0%, #1a77c2 100%)",
          boxShadow: "0px 4px 20px rgba(0, 0, 0, 0.2)",
        }}
      >
        <Container maxWidth="md">
          <LockOpenIcon sx={{ fontSize: 80, mb: 2 }} />
          <Typography
            variant="h2"
            component="h1"
            gutterBottom
            sx={{ fontWeight: 700, textShadow: "2px 2px 4px rgba(0,0,0,0.3)" }}
          >
            Secure Vault
          </Typography>
          <Typography variant="h5" component="p" sx={{ mb: 4, opacity: 0.9 }}>
            Your secure and efficient storage vault solution. Store, share, and
            manage your files with ease.
          </Typography>
          {!isAuthenticated && (
            <Box>
              <Button
                variant="contained"
                color="secondary"
                size="large"
                component={Link}
                to="/register"
                startIcon={<CloudUploadIcon />}
                sx={{
                  mr: 2,
                  px: 4,
                  py: 1.5,
                  borderRadius: 50,
                  fontWeight: 700,
                  "&:hover": { transform: "translateY(-2px)" },
                  transition: "transform 0.2s ease-in-out",
                }}
              >
                Get Started - It's Free!
              </Button>
              <Button
                variant="outlined"
                color="inherit"
                size="large"
                component={Link}
                to="/login"
                sx={{
                  px: 4,
                  py: 1.5,
                  borderRadius: 50,
                  fontWeight: 700,
                  borderColor: "white",
                  color: "white",
                  "&:hover": { bgcolor: "rgba(255,255,255,0.1)" },
                  transition: "background-color 0.2s ease-in-out",
                }}
              >
                Login
              </Button>
            </Box>
          )}
          {isAuthenticated && (
            <Button
              variant="contained"
              color="secondary"
              size="large"
              component={Link}
              to="/dashboard"
              startIcon={<CloudUploadIcon />}
              sx={{
                px: 4,
                py: 1.5,
                borderRadius: 50,
                fontWeight: 700,
                "&:hover": { transform: "translateY(-2px)" },
                transition: "transform 0.2s ease-in-out",
              }}
            >
              Go to Dashboard
            </Button>
          )}
        </Container>
      </Box>

      {/* Public Files Section */}
      <Container maxWidth="lg" sx={{ my: 6 }}>
        <Typography
          variant="h4"
          component="h2"
          align="center"
          gutterBottom
          sx={{ fontWeight: 600, color: "primary.dark", mb: 2 }}
        >
          Explore Public Files
        </Typography>
        <Typography
          variant="h6"
          align="center"
          color="text.secondary"
          sx={{ mb: 4 }}
        >
          See what others are sharing publicly.
        </Typography>

        {isLoading && (
          <Box sx={{ display: "flex", justifyContent: "center", py: 8 }}>
            <CircularProgress size={60} />
          </Box>
        )}

        {isError && (
          <Alert severity="error" sx={{ my: 2 }}>
            Error loading public files: {error?.message || "Unknown error"}
          </Alert>
        )}

        {!isLoading && !isError && publicFiles.length === 0 && (
          <Paper
            elevation={2}
            sx={{
              p: 6,
              borderRadius: 3,
              textAlign: "center",
              bgcolor: "background.paper",
            }}
          >
            <InsertDriveFileIcon sx={{ fontSize: 60, color: "text.secondary", mb: 2 }} />
            <Typography variant="h6" color="text.secondary" gutterBottom>
              No public files available yet
            </Typography>
            <Typography variant="body2" color="text.secondary">
              Be the first to share a file publicly!
            </Typography>
          </Paper>
        )}

        {!isLoading && !isError && publicFiles.length > 0 && (
          <Box
            sx={{
              display: "flex",
              flexWrap: "wrap",
              gap: 3,
              justifyContent: { xs: "center", sm: "flex-start" },
            }}
          >
            {publicFiles.map((file) => (
              <Paper
                key={file.id}
                elevation={2}
                sx={{
                  width: { xs: "100%", sm: "calc(50% - 12px)", md: "calc(33.333% - 16px)" },
                  maxWidth: 400,
                  display: "flex",
                  flexDirection: "column",
                  transition: "transform 0.2s ease-in-out, box-shadow 0.2s ease-in-out",
                  "&:hover": {
                    transform: "translateY(-4px)",
                    boxShadow: 6,
                  },
                }}
              >
                <Box sx={{ p: 3, flexGrow: 1 }}>
                  <Box sx={{ display: "flex", alignItems: "center", mb: 2 }}>
                    <Avatar
                      sx={{
                        bgcolor: "primary.light",
                        mr: 2,
                        width: 40,
                        height: 40,
                      }}
                    >
                      <PersonIcon />
                    </Avatar>
                    <Box>
                      <Typography variant="body2" fontWeight="medium">
                        {file.uploader_name || "Anonymous"}
                      </Typography>
                      <Typography variant="caption" color="text.secondary">
                        Uploaded{" "}
                        {file.uploaded_at
                          ? new Date(file.uploaded_at).toLocaleDateString()
                          : "recently"}
                      </Typography>
                    </Box>
                  </Box>

                  <Box sx={{ display: "flex", alignItems: "center", mb: 2 }}>
                    <Typography
                      variant="h4"
                      sx={{ mr: 1, fontSize: "2rem" }}
                    >
                      {getFileIcon(file.mime_type)}
                    </Typography>
                    <Tooltip title={file.original_name} placement="top">
                      <Typography
                        variant="h6"
                        component="h3"
                        sx={{
                          fontWeight: 600,
                          overflow: "hidden",
                          textOverflow: "ellipsis",
                          whiteSpace: "nowrap",
                        }}
                      >
                        {file.original_name}
                      </Typography>
                    </Tooltip>
                  </Box>

                  <Box sx={{ mb: 2 }}>
                    <Chip
                      label={file.mime_type}
                      size="small"
                      variant="outlined"
                      sx={{ mr: 1, mb: 1 }}
                    />
                  </Box>

                  <Divider sx={{ my: 2 }} />

                  <Box
                    sx={{
                      display: "flex",
                      justifyContent: "space-between",
                      alignItems: "center",
                    }}
                  >
                    <Box sx={{ display: "flex", alignItems: "center" }}>
                      <DownloadIcon
                        fontSize="small"
                        color="action"
                        sx={{ mr: 0.5 }}
                      />
                      <Typography variant="body2" color="text.secondary">
                        {file.download_count || 0}
                      </Typography>
                    </Box>

                    <Button
                      variant="contained"
                      size="small"
                      startIcon={<DownloadIcon />}
                      href={getDownloadLink(file.id)}
                      target="_blank"
                      rel="noopener noreferrer"
                      sx={{
                        borderRadius: 2,
                        textTransform: "none",
                        fontWeight: 600,
                      }}
                    >
                      Download
                    </Button>
                  </Box>
                </Box>
              </Paper>
            ))}
          </Box>
        )}
      </Container>
    </Box>
  );
};

export default HomePage;