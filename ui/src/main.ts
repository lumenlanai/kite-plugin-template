import { createApp } from 'vue'
import { createKiteApp } from '@lumenlanai/kite-app-ui'
import App from './App.vue'

// 加载即握手；样式库的样式随上面的 import 一起进单文件产物。
// 在云鸢里跟随宿主主题与语言；单独打开时只回主题，工具不可用，界面照常显示。
const app = createKiteApp(undefined, { name: 'peeknote', version: '1.0.0' })
createApp(App, { app }).mount('#app')
