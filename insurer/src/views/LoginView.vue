<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, saveAuth, type LoginResponse } from '../api'
import { insurerName } from '../stores/insurer'

const router = useRouter()
const username = ref(insurerName.includes('平安') ? 'pingan' : insurerName.includes('太平洋') ? 'cpic' : 'pic')
const password = ref(username.value === 'pingan' ? 'pingan123' : username.value === 'cpic' ? 'cpic123' : 'pic123')
const loading = ref(false)
const error = ref('')

async function submit() {
  loading.value = true
  error.value = ''
  try {
    const result = (await api.post<LoginResponse>('/auth/login', { username: username.value, password: password.value })).data
    if (result.user.role !== 'insurer' || result.user.insurer !== insurerName) {
      error.value = `当前账号不属于${insurerName}`
      return
    }
    saveAuth(result)
    router.replace('/workbench')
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
  <main class="login-card"><div class="brand-mark login-mark">Z</div><span class="eyebrow">INSURER WORKSPACE</span><h1>{{ insurerName }}</h1><p>登录后查看协会分派的本公司工单，核验材料并回传承保结果。</p><form @submit.prevent="submit"><label>账号<input v-model="username" autocomplete="username" /></label><label>密码<input v-model="password" type="password" autocomplete="current-password" /></label><div v-if="error" class="login-error">{{ error }}</div><button class="login-button" :disabled="loading">{{ loading ? '登录中…' : '登录协同后台' }}</button></form><small>演示账号：{{ username }} / {{ password }}</small></main>
</template>
