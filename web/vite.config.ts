import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react()],
  // The site's security policy refuses files written inside the CSS.
  build: { assetsDir: 'static', assetsInlineLimit: 0 },
  server: { proxy: { '/api': process.env.CLOSET_URL ?? 'http://127.0.0.1:8080' } },
})
