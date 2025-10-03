import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// Конфиг чтобы Vite воспринимал файлы с расширением .PNG (в верхнем регистре) как ассеты.
export default defineConfig({
  plugins: [react()],
  assetsInclude: ['**/*.PNG'],
  // Настройки dev-сервера для локальной разработки
  server: {
    port: 5173, // Явно фиксируем порт фронта
    host: 'localhost',
    // Proxy позволяет не прописывать полный URL в fetch и избегать CORS в dev
    proxy: {
      '/generate': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/healthz': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      }
    }
  }
});
