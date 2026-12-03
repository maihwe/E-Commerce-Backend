import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

const backend = process.env.MART_API_ORIGIN ?? 'http://localhost:8080';

export default defineConfig({
  base: '/store/',
  plugins: [react()],
  server: {
    proxy: {
      '^/orders(/[0-9]+/chat|\\?|$)': {
        target: backend,
        changeOrigin: false,
        ws: true,
      },
      '^/(products|categories|cart|me|register|login|logout|shop|study-kit)(/|\\?|$)':
        {
          target: backend,
          // The Go forms compare the Host header with the browser's Origin.
          changeOrigin: false,
        },
    },
  },
});
