import React from "react";
import {
  Container,
  Box,
  Typography,
  Button,
  Paper,
  List,
  ListItem,
  ListItemText,
  Avatar,
  Divider,
  CircularProgress,
  Alert,
} from "@mui/material";
import LockOpenIcon from "@mui/icons-material/LockOpen";
import CloudUploadIcon from "@mui/icons-material/CloudUpload";
import DownloadIcon from "@mui/icons-material/Download";
import PersonIcon from "@mui/icons-material/Person"; // For uploader avatars
import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { getPublicFiles } from "../api/fileService";
import type { PublicFile } from "../api/fileService";
import { useAuth } from "../context/AuthContext";
import { useTheme } from "@mui/material/styles"; // Import useTheme
import { useAppTheme } from "../context/ThemeContext";

const HomePage: React.FC = () => {
  const { isAuthenticated } = useAuth();
  const theme = useTheme();
  const { mode } = useAppTheme();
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

  const getDownloadLink = (fileId: string) => {
    return `http://localhost:8080/public/download/${fileId}`;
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
      {/* Hero Section */}
      <Box
        sx={{
          bgcolor: "primary.main",
          color: "white",
          py: 8,
          textAlign: "center",
          background: mode === 'light' 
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
          sx={{ fontWeight: 600, color: "primary.dark" }}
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

        <Paper elevation={3} sx={{ p: 3, borderRadius: 3 }}>
          {isLoading && (
            <Box sx={{ display: "flex", justifyContent: "center", py: 4 }}>
              <CircularProgress />
            </Box>
          )}
          {isError && (
            <Alert severity="error" sx={{ my: 2 }}>
              Error loading public files: {error?.message || "Unknown error"}
            </Alert>
          )}
          {!isLoading &&
          !isError &&
          (publicFiles === null || publicFiles.length === 0) ? (
            <Typography
              variant="body1"
              align="center"
              color="text.secondary"
              sx={{ py: 4 }}
            >
              No public files available yet.
            </Typography>
          ) : (
            <List sx={{ bgcolor: "background.paper" }}>
              {(publicFiles ?? []).map((file) => (
                <React.Fragment key={file.id}>
                  <ListItem alignItems="flex-start" sx={{ py: 2 }}>
                    <Avatar sx={{ bgcolor: "primary.light", mr: 2 }}>
                      <PersonIcon />
                    </Avatar>
                    <ListItemText
                      primary={
                        <Typography
                          component="span"
                          variant="h6"
                          color="text.primary"
                          sx={{ fontWeight: 600 }}
                        >
                          {file.original_name}
                        </Typography>
                      }
                      secondary={
                        <Box
                          sx={{
                            display: "flex",
                            flexDirection: { xs: "column", sm: "row" },
                            alignItems: { xs: "flex-start", sm: "center" },
                            mt: 1, // Add margin to the top of the secondary content
                            "& > *": { mr: { xs: 0, sm: 2 } }, // Spacing for child elements
                          }}
                        >
                          <Typography
                            component="span"
                            variant="body2"
                            color="text.secondary"
                          >
                            by{" "}
                            <Typography
                              component="span"
                              variant="body2"
                              fontWeight="bold"
                            >
                              {file.uploader_name || "Anonymous"}
                            </Typography>
                          </Typography>
                          <Typography
                            component="span"
                            variant="body2"
                            color="text.secondary"
                          >
                            Type: {file.mime_type}
                          </Typography>
                          <Typography
                            component="span"
                            variant="body2"
                            color="text.secondary"
                          >
                            Downloads: {file.download_count}
                          </Typography>
                          <Button
                            variant="outlined"
                            size="small"
                            startIcon={<DownloadIcon />}
                            href={getDownloadLink(file.id)}
                            target="_blank"
                            rel="noopener noreferrer"
                            sx={{
                              mt: { xs: 1, sm: 0 },
                              textTransform: "none",
                              borderRadius: 2,
                            }}
                          >
                            Download
                          </Button>
                        </Box>
                      }
                    />
                  </ListItem>
                  <Divider variant="inset" component="li" />
                </React.Fragment>
              ))}
            </List>
          )}
        </Paper>
      </Container>
    </Box>
  );
};

export default HomePage;