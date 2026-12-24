<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, saveAuth, type LoginResponse } from '../api'

const router = useRouter()
const username = ref('admin')
const password = ref('admin123')
const loading = ref(false)
const error = ref('')

async function submit() {
  loading.value = true
  error.value = ''
  try {
    const result = (await api.post<LoginResponse>('/auth/login', { username: username.value, password: password.value })).data
    if (!['admin', 'reviewer', 'dispatcher'].includes(result.user.role)) {
      error.value = '当前账号不是协会后台账号'
      return
    }
    saveAuth(result)
    router.replace('/dashboard')
  } catch (reason: any) {
    if (!reason?.response) {
      error.value = '无法连接后端服务，请先启动 server（端口 8088）'
    } else {
      error.value = reason?.response?.data?.error || `登录失败（${reason.response.status}）`
    }
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <main class="login-card"><div class="brand-mark login-mark">Z</div><span class="eyebrow">ASSOCIATION CONSOLE</span><h1>协会管理后台</h1><p>登录后处理预约审核、分派、续保和运营数据。</p><form @submit.prevent="submit"><label>账号<input v-model="username" autocomplete="username" /></label><label>密码<input v-model="password" type="password" autocomplete="current-password" /></label><div v-if="error" class="login-error">{{ error }}</div><button class="login-button" :disabled="loading">{{ loading ? '登录中…' : '登录后台' }}</button></form><small>演示账号：admin / admin123</small></main>
</template>
