import { useState } from 'react'
import { useDispatch } from 'react-redux'
import { setAuth } from '../store/slices/authSlice'
import api from '../lib/api'
import { Box, Button, Container, TextField, Typography, Paper } from '@mui/material'
import { Link, useNavigate } from 'react-router-dom'

export default function Login() {
  const dispatch = useDispatch()
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)

  async function submit(e: React.FormEvent) {
    e.preventDefault()
    setError(null)
    try {
      const { data } = await api.post(`${import.meta.env.VITE_API_AUTH}/login`, { email, password })
      dispatch(setAuth({ token: data.token, userId: data.user.id, name: data.user.name }))
      navigate('/')
    } catch (err: any) {
      setError(err?.response?.data?.error || 'Login failed')
    }
  }

  return (
    <Container maxWidth="sm" sx={{ mt: 8 }}>
      <Paper elevation={3} sx={{ p: 4 }}>
        <Typography variant="h5" gutterBottom>Sign in</Typography>
        <Box component="form" onSubmit={submit} sx={{ display: 'grid', gap: 2 }}>
          <TextField label="Email" type="email" value={email} onChange={e => setEmail(e.target.value)} required />
          <TextField label="Password" type="password" value={password} onChange={e => setPassword(e.target.value)} required />
          {error && <Typography color="error">{error}</Typography>}
          <Button type="submit" variant="contained">Login</Button>
          <Typography variant="body2">No account? <Link to="/register">Register</Link></Typography>
        </Box>
      </Paper>
    </Container>
  )
}


