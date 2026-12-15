import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  server: {
    // Forward /api to a locally running operator (make run) so dev needs no CORS.
    proxy: { '/api': 'http://localhost:8080' },
  },
})
