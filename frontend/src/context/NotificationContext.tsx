// src/context/NotificationContext.tsx
import React, { createContext, useState, useContext, useEffect, useCallback } from 'react';
import type { ReactNode } from 'react';
import { Snackbar, Alert, AlertTitle } from '@mui/material';
import QuotaExceededDialog from '../components/QuotaExceededDialog';
import RateLimitToast from '../components/RateLimitToast';
import {
  extractErrorMessage,
  extractErrorDetails,
  shouldShowErrorDetails,
  isRateLimitError,
  getRetryAfterTime,
} from "../utils/errorHandler";

interface Notification {
  message: string;
  severity: "success" | "error" | "warning" | "info";
  details?: any;
  duration?: number;
}

interface NotificationContextType {
  showNotification: (notification: Notification | string) => void;
  showError: (error: any, title?: string) => void;
}

const NotificationContext = createContext<NotificationContextType | undefined>(
  undefined
);

export const useNotifier = () => {
  const context = useContext(NotificationContext);
  if (!context) {
    throw new Error("useNotifier must be used within a NotificationProvider");
  }
  return context;
};

export const NotificationProvider = ({ children }: { children: ReactNode }) => {
  // State for regular notifications (snackbar)
  const [notification, setNotification] = useState<Notification | null>(null);
  const [open, setOpen] = useState(false);
  
  // State for quota exceeded dialog
  const [quotaDetails, setQuotaDetails] = useState<any | null>(null);
  
  // State for rate limit toast
  const [rateLimit, setRateLimit] = useState<{
    open: boolean;
    retryAfter: number;
  }>({ open: false, retryAfter: 60 });

  useEffect(() => {
    const handleRateLimit = (event: CustomEvent) => {
      const { retryAfter } = event.detail;
      setRateLimit({ open: true, retryAfter: retryAfter || 60 });
    };

    window.addEventListener(
      "rate-limit-error",
      handleRateLimit as EventListener
    );

    return () => {
      window.removeEventListener(
        "rate-limit-error",
        handleRateLimit as EventListener
      );
    };
  }, []);

  const showNotification = useCallback(
    (notificationInput: Notification | string) => {
      if (typeof notificationInput === "string") {
        setNotification({ 
          message: notificationInput, 
          severity: "info" 
        });
      } else {
        setNotification(notificationInput);
      }
      setOpen(true);
    },
    []
  );

  const showError = useCallback((error: any, title: string = "Error") => {
    const message = extractErrorMessage(error);

    // Special handling for rate limit errors
    if (isRateLimitError(error)) {
      const retryAfter = getRetryAfterTime(error);
      const rateLimitMessage = retryAfter
        ? `${message} Please wait ${retryAfter} seconds before trying again.`
        : message;

      setNotification({
        message: rateLimitMessage,
        severity: "warning", // Use warning instead of error for rate limits
        duration: 10000, // Show for longer (10 seconds)
      });
    } else {
      const details = extractErrorDetails(error);

      setNotification({
        message,
        severity: "error",
        details: shouldShowErrorDetails(error) ? details : undefined,
      });
    }

    setOpen(true);
  }, []);

  const handleClose = () => {
    setOpen(false);
    // Don't clear notification immediately to avoid flash during fade-out
    setTimeout(() => setNotification(null), 300);
  };

  return (
    <NotificationContext.Provider value={{ showNotification, showError }}>
      {children}
      
      {/* Regular notification snackbar */}
      <Snackbar
        open={open && !!notification}
        autoHideDuration={notification?.duration || 6000}
        onClose={handleClose}
        anchorOrigin={{ vertical: "top", horizontal: "right" }}
      >
        <Alert
          onClose={handleClose}
          severity={notification?.severity || "info"}
          variant="filled"
          sx={{ width: "100%", maxWidth: 400 }}
        >
          <AlertTitle>
            {notification?.severity === "error" 
              ? "Error" 
              : notification?.severity === "warning"
                ? "Warning"
                : "Notification"
            }
          </AlertTitle>
          {notification?.message}
          {notification?.details && (
            <div style={{ marginTop: 8, fontSize: "0.8rem", opacity: 0.8 }}>
              <strong>Details:</strong>{" "}
              {JSON.stringify(notification.details, null, 2)}
            </div>
          )}
        </Alert>
      </Snackbar>

      {/* Quota exceeded dialog - FIXED PROP NAME */}
      <QuotaExceededDialog
        open={!!quotaDetails}
        onClose={() => setQuotaDetails(null)}
        quota={quotaDetails}
      />

      {/* Rate limit toast */}
      <RateLimitToast
        open={rateLimit.open}
        retryAfter={rateLimit.retryAfter}
        onClose={() => setRateLimit({ ...rateLimit, open: false })}
      />
    </NotificationContext.Provider>
  );
};