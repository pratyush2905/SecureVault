import axios from 'axios'

const api = axios.create()

api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  const userId = localStorage.getItem('user_id')
  if (token) config.headers.Authorization = `Bearer ${token}`
  if (userId) (config.headers as any)['X-User-ID'] = userId
  return config
})

export default api


