import React from 'react';
import { Snackbar, Alert, AlertTitle } from '@mui/material';

interface Props {
  open: boolean;
  onClose: () => void;
  retryAfter: number | null; // Add this prop
}

const RateLimitToast: React.FC<Props> = ({ open, onClose, retryAfter }) => {
  return (
    <Snackbar
      open={open}
      autoHideDuration={6000} // Increased duration to allow users to read
      onClose={onClose}
      anchorOrigin={{ vertical: "top", horizontal: "center" }} // Centered for better visibility
    >
      <Alert severity="warning" onClose={onClose} sx={{ width: '100%' }}>
        <AlertTitle>Rate Limit Reached</AlertTitle>
        Too many requests.
        {retryAfter ? ` Please try again in ${retryAfter} seconds.` : ' Please try again later.'}
      </Alert>
    </Snackbar>
  );
};

export default RateLimitToast;