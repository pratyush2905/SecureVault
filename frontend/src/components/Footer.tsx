// src/components/Footer.tsx

import React from 'react';
import { Box, Typography, Link, Container } from '@mui/material';

const Footer: React.FC = () => {
  return (
    <Box sx={{ bgcolor: 'primary.dark', color: 'white', py: 3, mt: 'auto' }}>
      <Container maxWidth="lg">
        <Typography variant="body2" align="center" sx={{ mb: 1 }}>
          © {new Date().getFullYear()} Secure Vault. All rights reserved.
        </Typography>
        <Typography variant="body2" align="center">
          <Link href="#" color="inherit" sx={{ mx: 1 }}>Privacy Policy</Link>
          <Link href="#" color="inherit" sx={{ mx: 1 }}>Terms of Service</Link>
        </Typography>
      </Container>
    </Box>
  );
};

export default Footer;