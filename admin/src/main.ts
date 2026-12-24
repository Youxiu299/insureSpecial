import { createApp } from 'vue'
import { ElButton, ElDialog, ElForm, ElFormItem, ElInput, ElSwitch } from 'element-plus'
import 'element-plus/dist/index.css'
import App from './App.vue'
import { router } from './router'
import './style.css'

const app = createApp(App)
app.use(router)
app.use(ElButton)
app.use(ElDialog)
app.use(ElForm)
app.use(ElFormItem)
app.use(ElInput)
app.use(ElSwitch)
app.mount('#app')
