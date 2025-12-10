import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [vue({
    template: {
      compilerOptions: {
        // 将 GridLayout 和 GridItem 排除在组件解析之外
        isCustomElement: (tag) => {
          return tag === 'GridLayout' || tag === 'GridItem'
        }
      }
    }
  })],
  server: {
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8000',
        changeOrigin: true,
        // 不再移除/api前缀，保留完整路径
      }
    }
  },
  resolve: {
    alias: {
      '@': '/src'
    }
  }
})