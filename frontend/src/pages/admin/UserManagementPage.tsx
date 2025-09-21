import React, { useState, useMemo } from 'react';
import { useQuery, useMutation, useQueryClient, keepPreviousData } from '@tanstack/react-query';
import { getUsers, deleteUser, createUser } from '../../api/adminService';
import type { PaginatedResponse,AdminUser } from '../../api/adminService';
import { useNavigate } from 'react-router-dom';
import {
  Box, Typography, CircularProgress, Alert, Table, TableBody, TableCell, TableContainer,
  TableHead, TableRow, Paper, IconButton, Chip, TablePagination, Button, Dialog, DialogTitle,
  DialogContent, DialogActions, TextField, MenuItem, Snackbar
} from '@mui/material';
import DeleteIcon from '@mui/icons-material/Delete';
import AddIcon from '@mui/icons-material/Add';
import VisibilityIcon from '@mui/icons-material/Visibility';

const UserManagementPage: React.FC = () => {
    const queryClient = useQueryClient();
    const navigate = useNavigate();
    const [page, setPage] = useState(0);
    const [rowsPerPage, setRowsPerPage] = useState(10);
    const [createDialog, setCreateDialog] = useState(false);
    const [searchTerm, setSearchTerm] = useState('');
    const [formData, setFormData] = useState({ name: '', email: '', password: '', role: 'user' as 'user' | 'admin' });
    const [notification, setNotification] = useState({ open: false, message: '', severity: 'success' as 'success' | 'error' });

    const { data, isLoading, isError, error } = useQuery<PaginatedResponse<AdminUser>>({
        queryKey: ['adminUsers', page, rowsPerPage],
        queryFn: () => getUsers(page + 1, rowsPerPage),
        placeholderData: keepPreviousData,
    });

    const filteredUsers = useMemo(() => {
        if (!data?.data) return [];
        return data.data.filter(user =>
            user.name.toLowerCase().includes(searchTerm.toLowerCase()) ||
            user.email.toLowerCase().includes(searchTerm.toLowerCase())
        );
    }, [data, searchTerm]);

    const deleteUserMutation = useMutation({
        mutationFn: deleteUser,
        onSuccess: () => {
            setNotification({ open: true, message: 'User deleted successfully', severity: 'success' });
            queryClient.invalidateQueries({ queryKey: ['adminUsers'] });
        },
        onError: (err: Error) => setNotification({ open: true, message: err.message, severity: 'error' }),
    });

    const createUserMutation = useMutation({
        mutationFn: createUser,
        onSuccess: () => {
            setNotification({ open: true, message: 'User created successfully', severity: 'success' });
            queryClient.invalidateQueries({ queryKey: ['adminUsers'] });
            setCreateDialog(false);
            setFormData({ name: '', email: '', password: '', role: 'user' });
        },
        onError: (err: Error) => setNotification({ open: true, message: err.message, severity: 'error' }),
    });

    const handleDelete = (userId: string, userName: string) => {
        if (window.confirm(`Are you sure you want to delete "${userName}"?`)) {
            deleteUserMutation.mutate(userId);
        }
    };

    const handleCreateSubmit = () => {
        createUserMutation.mutate(formData);
    };

    if (isLoading && !data) {
        return <Box display="flex" justifyContent="center" mt={5}><CircularProgress /></Box>;
    }
    
    if (isError) {
        return <Alert severity="error">{(error as Error).message}</Alert>;
    }

    return (
        <Box>
            <Box display="flex" justifyContent="space-between" alignItems="center" mb={2}>
                <Typography variant="h4">User Management</Typography>
                <Button variant="contained" startIcon={<AddIcon />} onClick={() => setCreateDialog(true)}>
                    Create User
                </Button>
            </Box>
            <Paper>
                <Box p={2}>
                    <TextField fullWidth label="Search by name or email..." variant="outlined" onChange={(e) => setSearchTerm(e.target.value)} />
                </Box>
                <TableContainer>
                    <Table>
                        <TableHead>
                            <TableRow>
                                <TableCell>Name</TableCell><TableCell>Email</TableCell><TableCell>Role</TableCell>
                                <TableCell>Status</TableCell><TableCell>Joined</TableCell><TableCell align="center">Actions</TableCell>
                            </TableRow>
                        </TableHead>
                        <TableBody>
                            {filteredUsers.map((user) => (
                                <TableRow key={user.id} hover>
                                    <TableCell>{user.name}</TableCell>
                                    <TableCell>{user.email}</TableCell>
                                    <TableCell><Chip label={user.role} size="small" /></TableCell>
                                    <TableCell><Chip label={user.is_active ? 'Active' : 'Inactive'} color={user.is_active ? 'success' : 'error'} size="small" /></TableCell>
                                    <TableCell>{new Date(user.created_at).toLocaleDateString()}</TableCell>
                                    <TableCell align="center">
                                        <IconButton title="View Details" color="primary" onClick={() => navigate(`/admin/users/${user.id}`)}><VisibilityIcon /></IconButton>
                                        <IconButton title="Delete User" color="error" onClick={() => handleDelete(user.id, user.name)}><DeleteIcon /></IconButton>
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </TableContainer>
                <TablePagination
                    rowsPerPageOptions={[5, 10, 25]}
                    component="div"
                    count={data?.total || 0}
                    rowsPerPage={rowsPerPage}
                    page={page}
                    onPageChange={(e, newPage) => setPage(newPage)}
                    onRowsPerPageChange={(e) => { setRowsPerPage(parseInt(e.target.value, 10)); setPage(0); }}
                />
            </Paper>

            {/* Create Dialog */}
            <Dialog open={createDialog} onClose={() => setCreateDialog(false)}>
                <DialogTitle>Create New User</DialogTitle>
                <DialogContent>
                    <TextField autoFocus margin="dense" label="Full Name" fullWidth required value={formData.name} onChange={(e) => setFormData({ ...formData, name: e.target.value })} />
                    <TextField margin="dense" label="Email" type="email" fullWidth required value={formData.email} onChange={(e) => setFormData({ ...formData, email: e.target.value })} />
                    <TextField margin="dense" label="Password" type="password" fullWidth required value={formData.password} onChange={(e) => setFormData({ ...formData, password: e.target.value })} />
                    <TextField margin="dense" label="Role" select fullWidth value={formData.role} onChange={(e) => setFormData({ ...formData, role: e.target.value as 'user' | 'admin' })}>
                        <MenuItem value="user">User</MenuItem>
                        <MenuItem value="admin">Admin</MenuItem>
                    </TextField>
                </DialogContent>
                <DialogActions>
                    <Button onClick={() => setCreateDialog(false)}>Cancel</Button>
                    <Button onClick={handleCreateSubmit} disabled={createUserMutation.isPending}>
                        {createUserMutation.isPending ? <CircularProgress size={24} /> : 'Create'}
                    </Button>
                </DialogActions>
            </Dialog>

            <Snackbar open={notification.open} autoHideDuration={6000} onClose={() => setNotification({...notification, open: false})} anchorOrigin={{ vertical: 'bottom', horizontal: 'center' }}>
                <Alert severity={notification.severity} sx={{ width: '100%' }}>{notification.message}</Alert>
            </Snackbar>
        </Box>
    );
};

export default UserManagementPage;