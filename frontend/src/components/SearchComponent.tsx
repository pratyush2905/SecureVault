import React, { useState, useEffect } from 'react';
import { useQuery, keepPreviousData } from '@tanstack/react-query';
import { searchFiles, getFilterOptions } from '../api/searchService';
import type { SearchParams } from '../api/searchService';
import {
  Box, TextField, CircularProgress, Typography, Paper, List,
  ListItem, ListItemText, Divider, Select, MenuItem, InputLabel, FormControl, Pagination
} from '@mui/material';

// --- TYPE DEFINITIONS ---
interface FileDocument {
  id: string;
  original_name: string;
  mime_type: string;
  size: number;
}

interface SearchResponse {
  results: FileDocument[] | null;
  total: number;
  total_pages: number;
  took_ms: number;
}

interface FilterOptions {
    mime_types: string[] | null;
    uploaders: string[] | null;
}
// --- END OF TYPE DEFINITIONS ---


const SearchComponent: React.FC = () => {
  const [filters, setFilters] = useState<SearchParams>({ page: 1 });
  const [debouncedFilters, setDebouncedFilters] = useState<SearchParams>(filters);
  const [showResults, setShowResults] = useState(false); // New state to control visibility

  // Debouncing effect
  useEffect(() => {
    // Only show results if there's a search query
    if (filters.q && filters.q.trim() !== '') {
      setShowResults(true);
    } else {
      setShowResults(false);
    }

    const handler = setTimeout(() => {
      setDebouncedFilters(filters);
    }, 500); // 500ms delay

    return () => {
      clearTimeout(handler);
    };
  }, [filters]);

  // Fetch filter options (no changes here)
  const { data: filterOptions, isLoading: filtersLoading } = useQuery<FilterOptions>({
    queryKey: ['searchFilters'],
    queryFn: getFilterOptions,
  });

  // Fetch search results. `enabled` option prevents initial fetch.
  const { data: searchResults, isLoading: searchLoading } = useQuery<SearchResponse>({
    queryKey: ['searchResults', debouncedFilters],
    queryFn: () => searchFiles(debouncedFilters),
    placeholderData: keepPreviousData,
    enabled: !!debouncedFilters.q && debouncedFilters.q.trim() !== '', // Only search if there's a query
  });

  const handlePageChange = (event: React.ChangeEvent<unknown>, value: number) => {
    setFilters(prev => ({ ...prev, page: value }));
  };

  return (
    <Paper sx={{ p: 3, mt: 4 }}>
      <Typography variant="h5" mb={2}>Search Your Files</Typography>
      <Box display="flex" gap={2} mb={2} flexWrap="wrap" alignItems="center">
        <TextField
          label="Search by filename, tag, or content..."
          variant="outlined"
          value={filters.q || ''}
          onChange={(e) => setFilters(prev => ({ ...prev, q: e.target.value, page: 1 }))}
          sx={{ flexGrow: 1, minWidth: '300px' }}
        />
        {/* The filter dropdown is now only visible when searching */}
        {showResults && (
            <FormControl sx={{ minWidth: 200 }}>
              <InputLabel>MIME Type</InputLabel>
              <Select
                value={filters.type || ''}
                label="MIME Type"
                onChange={(e) => setFilters(prev => ({ ...prev, type: e.target.value, page: 1 }))}
                disabled={filtersLoading}
              >
                <MenuItem value=""><em>All Types</em></MenuItem>
                {(filterOptions?.mime_types ?? []).map(type => (
                  <MenuItem key={type} value={type}>{type}</MenuItem>
                ))}
              </Select>
            </FormControl>
        )}
      </Box>

      {/* The results section is now only visible when you've started a search */}
      {showResults && (
        <>
            <Divider sx={{ my: 2 }} />
            {searchLoading && <CircularProgress />}
            {!searchLoading && searchResults && (
                <>
                <Typography variant="body2" color="text.secondary" mb={1}>
                    Found {searchResults.total} results (took {searchResults.took_ms}ms)
                </Typography>
                <List>
                    {(searchResults.results ?? []).map(file => (
                    <ListItem key={file.id} divider>
                        <ListItemText
                        primary={file.original_name}
                        secondary={`Type: ${file.mime_type} | Size: ${file.size} bytes`}
                        />
                    </ListItem>
                    ))}
                </List>
                {searchResults.total_pages > 1 && (
                    <Box display="flex" justifyContent="center" mt={2}>
                    <Pagination
                        count={searchResults.total_pages}
                        page={filters.page}
                        onChange={handlePageChange}
                        color="primary"
                    />
                    </Box>
                )}
                </>
            )}
        </>
      )}
    </Paper>
  );
};

export default SearchComponent;