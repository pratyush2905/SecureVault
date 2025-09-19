import { useEffect, useState } from 'react'
import api from '../lib/api'
import { Container, Paper, Typography, Box, Card, CardContent } from '@mui/material'
import { ResponsiveContainer, LineChart, Line, XAxis, YAxis, Tooltip, CartesianGrid } from 'recharts'

export default function Admin() {
  const [stats, setStats] = useState<any>(null)

  useEffect(() => {
    (async () => {
      try {
        const { data } = await api.get(`${import.meta.env.VITE_API_ADMIN}/stats`)
        setStats(data)
      } catch {}
    })()
  }, [])

  const chartData = (stats?.downloads_over_time || []).map((d: any) => ({
    date: d.date,
    downloads: d.count,
  }))

  return (
    <Container sx={{ mt: 3 }}>
      <Typography variant="h5" gutterBottom>Admin Dashboard</Typography>
      <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr', md: 'repeat(3,1fr)' } }}>
        <Card>
          <CardContent>
            <Typography variant="subtitle2">Total Users</Typography>
            <Typography variant="h4">{stats?.total_users ?? '-'}</Typography>
          </CardContent>
        </Card>
        <Card>
          <CardContent>
            <Typography variant="subtitle2">Total Files</Typography>
            <Typography variant="h4">{stats?.total_files ?? '-'}</Typography>
          </CardContent>
        </Card>
        <Card>
          <CardContent>
            <Typography variant="subtitle2">Storage Used</Typography>
            <Typography variant="h4">{stats?.storage_used_human ?? '-'}</Typography>
          </CardContent>
        </Card>
      </Box>
      <Box sx={{ mt: 2 }}>
        <Paper sx={{ p: 2 }}>
          <Typography variant="subtitle1" gutterBottom>Downloads Over Time</Typography>
          <ResponsiveContainer width="100%" height={300}>
            <LineChart data={chartData}>
              <CartesianGrid strokeDasharray="3 3" />
              <XAxis dataKey="date" />
              <YAxis />
              <Tooltip />
              <Line type="monotone" dataKey="downloads" stroke="#1976d2" strokeWidth={2} />
            </LineChart>
          </ResponsiveContainer>
        </Paper>
      </Box>
    </Container>
  )
}


