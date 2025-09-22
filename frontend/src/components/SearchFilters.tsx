import React from "react";
import {
  Box,
  FormControl,
  InputLabel,
  Select,
  MenuItem,
  TextField,
  Typography,
  Button,
} from "@mui/material";
import { Clear as ClearIcon } from "@mui/icons-material";

export type FilterOptions = {
  mime_types?: string[] | null;
  uploaders?: string[] | null;
};

export type SearchFilters = {
  [key: string]: any;
  q?: string;
  page?: number;
  mime_type?: string;
  uploader?: string;
  start_date?: string;
  end_date?: string;
  min_size?: number;
  max_size?: number;
  tags?: string[];
};

interface Props {
  filters: SearchFilters;
  setFilters: React.Dispatch<React.SetStateAction<SearchFilters>>;
  options?: FilterOptions;
}

const SearchFilter: React.FC<Props> = ({ filters, setFilters, options }) => {
  const handleFilterChange = (field: keyof SearchFilters, value: string | number | undefined) => {
    setFilters(prev => {
      const newFilters = { ...prev };

      if (value === '' || value === undefined) {
        delete newFilters[field];
      } else {
        if ((field === 'start_date' || field === 'end_date') && typeof value === 'string') {
          const localDate = new Date(value + 'T00:00:00');
          
          if (field === 'start_date') {
            newFilters[field] = localDate.toISOString();
          } else {
            const endOfDay = new Date(localDate.getTime() + (24 * 60 * 60 * 1000 - 1));
            newFilters[field] = endOfDay.toISOString();
          }
        } else {
          newFilters[field] = value;
        }
      }
      return newFilters;
    });
  };

  const clearFilters = () => {
    setFilters((prev) => {
      const kept: SearchFilters = {};
      if (prev.q) kept.q = prev.q;
      kept.page = 1;
      return kept;
    });
  };

  return (
    <Box
      sx={{
        p: 2,
        border: "1px solid",
        borderColor: "divider",
        borderRadius: 2,
        bgcolor: "background.paper",
        mt: 1,
      }}
    >
      <Box
        display="flex"
        justifyContent="space-between"
        alignItems="center"
        mb={2}
      >
        <Typography variant="h6">Advanced Filters</Typography>
        <Button
          variant="text"
          size="small"
          color="error"
          startIcon={<ClearIcon />}
          onClick={clearFilters}
        >
          Clear Filters
        </Button>
      </Box>

      <Box
        sx={{
          display: "flex",
          flexWrap: "wrap",
          gap: 2,
          alignItems: "center",
        }}
      >
        {/* MIME Type */}
        <Box sx={{ flex: "1 1 200px", minWidth: 0 }}>
          <FormControl fullWidth variant="outlined">
            <InputLabel id="mime-type-label">MIME Type</InputLabel>
            <Select
              labelId="mime-type-label"
              label="MIME Type"
              value={filters.mime_type ?? ""}
              onChange={(e) =>
                handleFilterChange("mime_type", e.target.value as string)
              }
            >
              <MenuItem value="">
                <em>All Types</em>
              </MenuItem>
              {(options?.mime_types ?? []).map((type) => (
                <MenuItem key={type} value={type}>
                  {type}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
        </Box>

        {/* Uploader */}
        <Box sx={{ flex: "1 1 200px", minWidth: 0 }}>
          <FormControl fullWidth variant="outlined">
            <InputLabel id="uploader-label">Uploader</InputLabel>
            <Select
              labelId="uploader-label"
              label="Uploader"
              value={filters.uploader ?? ""}
              onChange={(e) =>
                handleFilterChange("uploader", e.target.value as string)
              }
            >
              <MenuItem value="">
                <em>All Uploaders</em>
              </MenuItem>
              {(options?.uploaders ?? []).map((name) => (
                <MenuItem key={name} value={name}>
                  {name}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
        </Box>

        {/* Start Date */}
        <Box sx={{ flex: "1 1 200px", minWidth: 0 }}>
          <TextField
            fullWidth
            label="Start Date"
            type="date"
            value={filters.start_date ?? ""}
            onChange={(e) => handleFilterChange("start_date", e.target.value)}
            InputLabelProps={{ shrink: true }}
          />
        </Box>

        {/* End Date */}
        <Box sx={{ flex: "1 1 200px", minWidth: 0 }}>
          <TextField
            fullWidth
            label="End Date"
            type="date"
            value={filters.end_date ?? ""}
            onChange={(e) => handleFilterChange("end_date", e.target.value)}
            InputLabelProps={{ shrink: true }}
          />
        </Box>
      </Box>
    </Box>
  );
};

export default SearchFilter;
