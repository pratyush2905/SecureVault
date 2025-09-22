import React, { useState } from "react";
import {
  Box,
  Button,
  Card,
  CardContent,
  TextField,
  Typography,
  Snackbar,
  Alert,
  Link,
  CircularProgress,
} from "@mui/material";
import { Link as RouterLink } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { register as registerUser } from "../api/authService";

const RegisterPage: React.FC = () => {
  const { login } = useAuth();

  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  
  // State for API-level errors (e.g., "User already exists")
  const [apiError, setApiError] = useState("");
  
  // State specifically for password field validation
  const [passwordError, setPasswordError] = useState("");
  const [isLoading, setIsLoading] = useState(false);
  const validatePassword = (pass: string): string => {
    if (pass.length < 8) {
      return "Password must be at least 8 characters long.";
    }
    if (!/[A-Z]/.test(pass)) {
      return "Password must contain at least one uppercase letter.";
    }
    if (!/[a-z]/.test(pass)) {
      return "Password must contain at least one lowercase letter.";
    }
    if (!/[!@#$%^&*(),.?":{}|<>]/.test(pass)) {
      return "Password must contain at least one special character.";
    }
    return ""; // Return an empty string if valid
  };

  const handlePasswordChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const newPassword = e.target.value;
    setPassword(newPassword);
    if (newPassword) {
      setPasswordError(validatePassword(newPassword));
    } else {
      setPasswordError("");
    }
  };

  const handleRegister = async () => {
    setApiError("");
    const validationError = validatePassword(password);
    if (validationError) {
      setPasswordError(validationError);
      return;
    }
    if (!name || !email) {
      setApiError("Please fill in all fields.");
      return;
    }
    // ---

    setIsLoading(true);
    try {
      await registerUser({ name, email, password });
      await login({ email, password });
    } catch (err: any) {
      setApiError(err.response?.data?.error || "Registration failed. Please try again.");
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <Box
      display="flex"
      justifyContent="center"
      alignItems="center"
      height="100vh"
      bgcolor="background.default"
    >
      <Card sx={{ minWidth: 400, p: 3, borderRadius: 3 }}>
        <CardContent>
          <Typography variant="h5" mb={3} align="center" fontWeight="bold">
            Create Your Account
          </Typography>
          <TextField
            label="Full Name"
            fullWidth
            margin="normal"
            value={name}
            onChange={(e) => setName(e.target.value)}
            disabled={isLoading}
          />
          <TextField
            label="Email"
            type="email"
            fullWidth
            margin="normal"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            disabled={isLoading}
          />
          <TextField
            label="Password"
            type="password"
            fullWidth
            margin="normal"
            value={password}
            onChange={handlePasswordChange} // <-- Use the new handler
            onKeyDown={(e) => e.key === 'Enter' && handleRegister()}
            disabled={isLoading}
            // --- ADDED: Real-time error feedback ---
            error={!!passwordError}
            helperText={passwordError || "8+ characters, with uppercase, lowercase, and special symbols."}
            // ---
          />
          <Button
            variant="contained"
            color="primary"
            fullWidth
            size="large"
            sx={{ mt: 2, py: 1.5 }}
            onClick={handleRegister}
            disabled={isLoading}
          >
            {isLoading ? <CircularProgress size={24} color="inherit" /> : "Register"}
          </Button>
          <Typography mt={2} align="center">
            Already have an account?{" "}
            <Link component={RouterLink} to="/login" underline="hover">
              Login
            </Link>
          </Typography>
        </CardContent>
      </Card>

      <Snackbar
        open={!!apiError}
        autoHideDuration={6000}
        onClose={() => setApiError("")}
        anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}
      >
        <Alert severity="error" onClose={() => setApiError("")}>
          {apiError}
        </Alert>
      </Snackbar>
    </Box>
  );
};

export default RegisterPage;