import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'
import tailwindcss from '@tailwindcss/vite'

// https://vite.dev/config/
export default defineConfig({
  // VITE_* читаются из единого корневого .env проекта
  envDir: '..',
  plugins: [react(), tailwindcss()],
})
