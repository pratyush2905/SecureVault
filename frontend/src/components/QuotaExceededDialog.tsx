import React from 'react';
import { Dialog, DialogTitle, DialogContent, Typography, Box, LinearProgress, DialogActions, Button } from '@mui/material';

interface QuotaDetails {
  used_storage_bytes: number;
  max_storage_bytes: number;
  usage_percentage: number;
  used_human_readable: string;
  max_human_readable: string;
}

interface Props {
  open: boolean;
  onClose: () => void;
  quota: QuotaDetails | null;
}

const QuotaExceededDialog: React.FC<Props> = ({ open, onClose, quota }) => {
  if (!quota) return null;

  return (
    <Dialog open={open} onClose={onClose}>
      <DialogTitle>Storage Quota Exceeded</DialogTitle>
      <DialogContent>
        <Typography gutterBottom>
          You don't have enough space to complete this action.
        </Typography>
        <Box sx={{ mt: 2 }}>
          <Box display="flex" justifyContent="space-between">
            <Typography variant="body2">{quota.used_human_readable} used</Typography>
            <Typography variant="body2">Limit: {quota.max_human_readable}</Typography>
          </Box>
          <LinearProgress variant="determinate" value={quota.usage_percentage} color="error" sx={{ my: 1, height: 8, borderRadius: 4 }} />
          <Typography variant="caption" color="text.secondary">{quota.usage_percentage.toFixed(1)}% full</Typography>
        </Box>
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose} color="primary" autoFocus>
          OK
        </Button>
      </DialogActions>
    </Dialog>
  );
};

export default QuotaExceededDialog;