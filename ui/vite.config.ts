import { resolve } from 'node:path'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import { viteSingleFile } from 'vite-plugin-singlefile'

// 应用在隔离环境里运行，不能加载任何外部资源：脚本、样式内联进 HTML，图标走 data: 地址，
// 产物只有 com.lumenlan.kite/ui/main.html 一个文件（≤ 2 MiB）。
export default defineConfig({
  root: __dirname,
  base: './',
  plugins: [vue(), viteSingleFile()],
  build: {
    outDir: '../com.lumenlan.kite/ui',
    emptyOutDir: true,
    assetsInlineLimit: Number.MAX_SAFE_INTEGER,
    rollupOptions: { input: resolve(__dirname, 'main.html') },
  },
})
