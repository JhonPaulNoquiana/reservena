import { fileURLToPath, URL } from 'node:url';
import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';
import { parseEnvironment } from './src/lib/env.ts';

export default defineConfig(({ mode }) => {
  parseEnvironment(
    loadEnv(mode, process.cwd(), 'VITE_'),
    mode === 'development',
  );
  return {
    plugins: [react(), tailwindcss()],
    server: {
      watch: {
        usePolling: process.env.DOCKER_WATCH_POLLING === 'true',
        interval: 250,
      },
    },
    resolve: {
      alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) },
    },
  };
});
