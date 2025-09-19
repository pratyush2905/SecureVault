import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/api/auth': 'http://localhost:8081',
      '/api/files': 'http://localhost:8080',
      '/api/search': 'http://localhost:8083',
      '/api/admin': 'http://localhost:8084'
    }
  }
})
