import { defineConfig } from 'vite';
const proxy = Object.fromEntries(['/api', '/data', '/tool/sse'].map(path => [path, { target: 'http://127.0.0.1:8088', changeOrigin: false }]));
export default defineConfig({
  server: { proxy },
  preview: { proxy },
  build: { sourcemap: true },
});
