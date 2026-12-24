<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import { insurerName } from './stores/insurer'
import { clearAuth } from './api'

const route = useRoute()
const router = useRouter()
function logout() {
  clearAuth()
  router.replace('/login')
}
</script>

<template>
  <div v-if="route.name === 'login'" class="auth-page"><RouterView /></div>
  <div v-else class="insurer-shell">
    <header class="topbar"><div class="brand-mark">Z</div><div><strong>{{ insurerName }}</strong><small>保险公司承保协同后台</small></div><nav class="insurer-nav" aria-label="保险公司后台导航"><RouterLink to="/workbench">工作台</RouterLink><RouterLink to="/orders">本公司工单</RouterLink><RouterLink to="/history">承保记录</RouterLink></nav><div class="top-actions"><button class="logout-button" @click="logout">退出登录</button></div></header>
    <main class="page"><div class="subpage-heading"><span class="eyebrow">INSURER WORKSPACE</span><h1>{{ route.meta.title || '工作台' }}</h1><p>接收协会分派工单，核验材料并回传承保结果。当前页面只展示分派至本公司的预约。</p></div><RouterView /></main>
  </div>
</template>
