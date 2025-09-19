import { useCallback, useEffect, useState } from 'react'
import { useSelector } from 'react-redux'
import type { RootState } from '../store'
import api from '../lib/api'
import { useDropzone } from 'react-dropzone'
import { AppBar, Toolbar, Typography, Container, Paper, Box, IconButton, Button, TextField, Table, TableBody, TableCell, TableHead, TableRow, Dialog, DialogTitle, DialogContent, DialogActions, Snackbar, Alert } from '@mui/material'
import DeleteIcon from '@mui/icons-material/Delete'
import PublicIcon from '@mui/icons-material/Public'
import PublicOffIcon from '@mui/icons-material/PublicOff'
import DownloadIcon from '@mui/icons-material/Download'

type FileRow = {
  id: string
  original_name: string
  mime_type: string
  uploaded_at: string
  is_public: boolean
  download_count: number
}

export default function Dashboard() {
  useSelector((s: RootState) => s.auth.userId)
  const [files, setFiles] = useState<FileRow[]>([])
  const [, setLoading] = useState(false)
  const [query, setQuery] = useState('')
  const [deleteId, setDeleteId] = useState<string | null>(null)
  const [shareLink, setShareLink] = useState<string | null>(null)
  const [snack, setSnack] = useState<{ msg: string; sev: 'success'|'error'|'info' } | null>(null)

  const refresh = useCallback(async () => {
    setLoading(true)
    try {
      const { data } = await api.get(`${import.meta.env.VITE_API_FILES}`)
      setFiles(Array.isArray(data.files) ? data.files : [])
    } catch (e) {
      setSnack({ msg: 'Failed to load files', sev: 'error' })
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => { refresh() }, [refresh])

  const onDrop = useCallback(async (accepted: File[]) => {
    if (!accepted.length) return
    const form = new FormData()
    accepted.forEach(f => form.append('file', f))
    try {
      await api.post(`${import.meta.env.VITE_API_FILES}`, form, { headers: { 'Content-Type': 'multipart/form-data' } })
      setSnack({ msg: 'Upload complete', sev: 'success' })
      refresh()
    } catch (e: any) {
      setSnack({ msg: e?.response?.data?.error || 'Upload failed', sev: 'error' })
    }
  }, [refresh])

  const { getRootProps, getInputProps, isDragActive } = useDropzone({ onDrop, multiple: true })

  const download = async (id: string, name: string) => {
    try {
      const res = await api.get(`${import.meta.env.VITE_API_FILES}/${id}/download`, { responseType: 'blob' })
      const url = window.URL.createObjectURL(new Blob([res.data]))
      const a = document.createElement('a')
      a.href = url; a.download = name; a.click();
      setSnack({ msg: 'Downloaded', sev: 'success' })
      refresh()
    } catch (e: any) {
      setSnack({ msg: e?.response?.data?.error || 'Download failed', sev: 'error' })
    }
  }

  const toggleShare = async (id: string, isPublic: boolean) => {
    try {
      try {
        await api.patch(`${import.meta.env.VITE_API_FILES}/${id}/share`, { is_public: !isPublic })
      } catch (e: any) {
        if (e?.response?.status === 404) {
          try { await api.post(`${import.meta.env.VITE_API_FILES}/${id}/share`, { is_public: !isPublic }) }
          catch { await api.put(`${import.meta.env.VITE_API_FILES}/${id}/share`, { is_public: !isPublic }) }
        } else { throw e }
      }
      if (!isPublic) setShareLink(`${window.location.origin}${import.meta.env.VITE_API_FILES}/${id}/download`)
      setSnack({ msg: `Made ${!isPublic ? 'public' : 'private'}`, sev: 'success' })
      refresh()
    } catch (e: any) {
      setSnack({ msg: e?.response?.data?.error || 'Failed to update sharing', sev: 'error' })
    }
  }

  const confirmDelete = async () => {
    if (!deleteId) return
    try {
      await api.delete(`${import.meta.env.VITE_API_FILES}/${deleteId}`)
      setSnack({ msg: 'Deleted', sev: 'success' })
      setDeleteId(null)
      refresh()
    } catch (e: any) {
      setSnack({ msg: e?.response?.data?.error || 'Delete failed', sev: 'error' })
    }
  }

  useEffect(() => {
    const t = setTimeout(async () => {
      if (!query) { refresh(); return }
      try {
        const { data } = await api.get(`${import.meta.env.VITE_API_SEARCH}`, { params: { q: query, page: 1, page_size: 20 } })
        setFiles(Array.isArray(data.results) ? data.results : [])
      } catch {
        setSnack({ msg: 'Search failed', sev: 'error' })
      }
    }, 400)
    return () => clearTimeout(t)
  }, [query, refresh])

  return (
    <>
      <AppBar position="static">
        <Toolbar>
          <Typography variant="h6" sx={{ flexGrow: 1 }}>File Vault</Typography>
        </Toolbar>
      </AppBar>
      <Container sx={{ mt: 3 }}>
        <Paper sx={{ p: 2, mb: 2 }}>
          <Box {...getRootProps()} sx={{ p: 3, border: '2px dashed', borderColor: isDragActive ? 'primary.main' : 'grey.400', textAlign: 'center', borderRadius: 2 }}>
            <input {...getInputProps()} />
            <Typography>{isDragActive ? 'Drop the files here…' : 'Drag & drop files here, or click to select'}</Typography>
          </Box>
        </Paper>
        <Paper sx={{ p: 2, mb: 2, display: 'flex', gap: 2 }}>
          <TextField fullWidth placeholder="Search files" value={query} onChange={e => setQuery(e.target.value)} />
        </Paper>
        <Paper>
          <Table>
            <TableHead>
              <TableRow>
                <TableCell>Name</TableCell>
                <TableCell>Type</TableCell>
                <TableCell>Uploaded</TableCell>
                <TableCell>Downloads</TableCell>
                <TableCell align="right">Actions</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {files.map(f => (
                <TableRow key={f.id}>
                  <TableCell>{f.original_name}</TableCell>
                  <TableCell>{f.mime_type}</TableCell>
                  <TableCell>{new Date(f.uploaded_at).toLocaleString()}</TableCell>
                  <TableCell>{f.download_count ?? 0}</TableCell>
                  <TableCell align="right">
                    <IconButton color="primary" onClick={() => download(f.id, f.original_name)}><DownloadIcon /></IconButton>
                    <IconButton color={f.is_public ? 'success' : 'default'} onClick={() => toggleShare(f.id, f.is_public)}>
                      {f.is_public ? <PublicIcon /> : <PublicOffIcon />}
                    </IconButton>
                    <IconButton color="error" onClick={() => setDeleteId(f.id)}><DeleteIcon /></IconButton>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </Paper>
      </Container>

      <Dialog open={!!deleteId} onClose={() => setDeleteId(null)}>
        <DialogTitle>Delete file?</DialogTitle>
        <DialogActions>
          <Button onClick={() => setDeleteId(null)}>Cancel</Button>
          <Button color="error" variant="contained" onClick={confirmDelete}>Delete</Button>
        </DialogActions>
      </Dialog>

      <Dialog open={!!shareLink} onClose={() => setShareLink(null)}>
        <DialogTitle>Public link</DialogTitle>
        <DialogContent>
          <TextField fullWidth value={shareLink || ''} InputProps={{ readOnly: true }} />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => { navigator.clipboard.writeText(shareLink || ''); setShareLink(null) }}>Copy</Button>
        </DialogActions>
      </Dialog>

      {snack && (
        <Snackbar open autoHideDuration={2500} onClose={() => setSnack(null)}>
          <Alert severity={snack.sev} onClose={() => setSnack(null)}>{snack.msg}</Alert>
        </Snackbar>
      )}
    </>
  )
}


