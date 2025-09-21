// src/theme.ts
import { createTheme } from '@mui/material/styles';
import type { PaletteMode } from '@mui/material';

// Function to get design tokens based on mode
const getDesignTokens = (mode: PaletteMode) => ({
  palette: {
    mode,
    ...(mode === 'light'
      ? {
          // Light mode palette
          primary: { 
            main: '#2575fc', 
            light: '#6d7efc',
            dark: '#004cb8',
            contrastText: '#ffffff',
          },
          secondary: { 
            main: '#6a11cb',
            light: '#9e47ff',
            dark: '#30009a',
            contrastText: '#ffffff',
          },
          error: { main: '#f44336' },
          warning: { main: '#ff9800' },
          info: { main: '#2196f3' },
          success: { main: '#4caf50' },
          background: { 
            default: '#f8f9fa', 
            paper: '#ffffff',
          },
          text: { 
            primary: '#343a40',
            secondary: '#6c757d',
          },
          avoid: {
            main: '#ff5c5cff', 
            light: '#ff5656ff',
            dark: '#fd4c4cff',
            contrastText: '#ffffff',
          },
        }
      : {
          // Dark mode palette - Enhanced for better contrast
          primary: { 
            main: '#4dabf5',
            light: '#80c1f7',
            dark: '#1a77c2',
            contrastText: '#000000',
          },
          secondary: { 
            main: '#b39ddb',
            light: '#e6ceff',
            dark: '#836fa9',
            contrastText: '#000000',
          },
          error: { main: '#f44336' },
          warning: { main: '#ff9800' },
          info: { main: '#2196f3' },
          success: { main: '#4caf50' },
          background: { 
            default: '#121212', 
            paper: '#1e1e1e',
          },
          text: { 
            primary: '#e0e0e0',
            secondary: '#a0a0a0',
          },
          avoid: {
            main: '#ff5c5cff', 
            light: '#ff5656ff',
            dark: '#fd4c4cff',
            contrastText: '#000000',
          },
        }),
  },
  typography: {
    fontFamily: 'Inter, sans-serif',
    h1: { 
      fontSize: '3.5rem', 
      '@media (max-width:600px)': { fontSize: '2.5rem' } 
    },
    h2: { 
      fontSize: '2.8rem', 
      '@media (max-width:600px)': { fontSize: '2rem' } 
    },
    h3: { 
      fontSize: '2.2rem', 
      '@media (max-width:600px)': { fontSize: '1.8rem' } 
    },
    h4: { 
      fontSize: '1.8rem', 
      '@media (max-width:600px)': { fontSize: '1.5rem' } 
    },
    h5: { 
      fontSize: '1.5rem', 
      '@media (max-width:600px)': { fontSize: '1.2rem' } 
    },
    h6: { 
      fontSize: '1.2rem', 
      '@media (max-width:600px)': { fontSize: '1rem' } 
    },
    button: {
      textTransform: 'none' as const,
      fontWeight: 700,
    },
  },
  components: {
    MuiButton: {
      styleOverrides: {
        root: {
          borderRadius: 50,
          padding: '10px 24px',
          boxShadow: '0 4px 15px 0 rgba(0, 0, 0, 0.1)',
          transition: 'all 0.3s ease-in-out',
        },
        containedPrimary: {
          background: 'linear-gradient(45deg, #2196F3 30%, #21CBF3 90%)',
          color: 'white',
          '&:hover': {
            boxShadow: '0 6px 20px 0 rgba(33, 150, 243, 0.4)',
            transform: 'translateY(-2px)',
          },
        },
        containedSecondary: {
          background: 'linear-gradient(45deg, #6a11cb 30%, #2575fc 90%)',
          color: 'white',
          '&:hover': {
            boxShadow: '0 6px 20px 0 rgba(106, 17, 203, 0.4)',
            transform: 'translateY(-2px)',
          },
        },
      },
    },
    MuiAppBar: {
      styleOverrides: {
        root: {
          background: 'linear-gradient(90deg, #6a11cb 0%, #2575fc 100%)',
          borderRadius: 0,
          outline: 'solid 1px #2575fc',
        },
      },
    },
    MuiPaper: {
      styleOverrides: {
        root: {
          borderRadius: 16,
          backgroundImage: 'none', // Remove default gradient in dark mode
        },
      },
    },
    MuiCard: {
      styleOverrides: {
        root: {
          borderRadius: 16,
          boxShadow: '0 8px 32px 0 rgba(0, 0, 0, 0.1)',
        },
      },
    },
    MuiCssBaseline: {
      styleOverrides: {
        body: {
          backgroundColor: (theme: any) => 
            theme.palette.mode === 'dark' ? '#121212' : '#f8f9fa',
          color: (theme: any) => 
            theme.palette.mode === 'dark' ? '#e0e0e0' : '#343a40',
          minHeight: '100vh',
        },
      },
    },
  },
});

// Create a theme instance
const theme = (mode: PaletteMode = 'light') => createTheme(getDesignTokens(mode));

export default theme;