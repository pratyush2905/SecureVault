import React from 'react';
import { AppBar, Toolbar, Typography, Button, IconButton, Stack } from '@mui/material';
import { Link as RouterLink, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import LockOpenIcon from '@mui/icons-material/LockOpen';
import HomeIcon from '@mui/icons-material/Home';
import DashboardIcon from '@mui/icons-material/Dashboard';
import LoginIcon from '@mui/icons-material/Login';
import LogoutIcon from '@mui/icons-material/Logout';
import AppRegistrationIcon from '@mui/icons-material/AppRegistration';

const Navbar: React.FC = () => {
  const { isAuthenticated, logout } = useAuth();
  const navigate = useNavigate();

  const handleLogout = () => {
    logout();
    navigate('/');
  };

  const navButtonStyles = {
    color: 'white',
    textTransform: 'none',
    fontWeight: 600,
    '&:hover': {
      backgroundColor: 'rgba(255, 255, 255, 0.1)',
    },
  };

  const logoutButtonStyles = {
    color: 'white',
    textTransform: 'none',
    fontWeight: 600,
    '&:hover': {
      backgroundColor: 'rgba(255, 93, 93, 1)',
    },
  };

  return (
    <AppBar 
      position="sticky" 
      sx={{ 
        backgroundColor: 'rgba(25, 118, 210, 0.8)',
        backdropFilter: 'blur(10px)',
        boxShadow: '0 4px 30px rgba(0, 0, 0, 0.1)',
        border: '1px solid rgba(255, 255, 255, 0.2)',
      }}
    >
      <Toolbar>
        <IconButton edge="start" color="inherit" aria-label="home" component={RouterLink} to="/">
          <LockOpenIcon sx={{ fontSize: 30 }} />
        </IconButton>
        <Typography variant="h6" component="div" sx={{ flexGrow: 1, ml: 1, fontWeight: 700 }}>
          Secure Vault
        </Typography>

        {/* Use a Stack for consistent spacing and layout */}
        <Stack direction="row" spacing={1}>
          <Button sx={navButtonStyles} component={RouterLink} to="/" startIcon={<HomeIcon />}>
            Home
          </Button>

          {isAuthenticated ? (
            <>
              <Button sx={navButtonStyles} component={RouterLink} to="/dashboard" startIcon={<DashboardIcon />}>
                Dashboard
              </Button>
              <Button sx={logoutButtonStyles} onClick={handleLogout} startIcon={<LogoutIcon />}>
                Logout
              </Button>
            </>
          ) : (
            <>
              <Button sx={navButtonStyles} component={RouterLink} to="/login" startIcon={<LoginIcon />}>
                Login
              </Button>
              <Button 
                variant="contained" 
                color="secondary" 
                component={RouterLink} 
                to="/register"
                startIcon={<AppRegistrationIcon />}
                sx={{ 
                  fontWeight: 700,
                  borderRadius: 50, // Pill shape
                }}
              >
                Register
              </Button>
            </>
          )}
        </Stack>
      </Toolbar>
    </AppBar>
  );
};

export default Navbar;