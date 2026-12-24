<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, clearAuth, storedUser, type MenuConfig } from './api'

const route = useRoute()
const router = useRouter()
const isAdmin = storedUser()?.role === 'admin'
const allowedMenuKeys = ref<string[]>([])
const menus = ref<MenuConfig[]>([
  { key: 'dashboard', label: '业务总览', path: '/dashboard', enabled: true },
  { key: 'reservations', label: '预约工单', path: '/reservations', enabled: true },
  { key: 'dispatch', label: '分派管理', path: '/dispatch', enabled: true },
  { key: 'insurers', label: '保险公司', path: '/insurers', enabled: true },
  { key: 'renewals', label: '续保台账', path: '/renewals', enabled: true },
  { key: 'notifications', label: '通知中心', path: '/notifications', enabled: true },
  { key: 'audit-logs', label: '操作审计', path: '/audit-logs', enabled: true },
  { key: 'reports', label: '运营报表', path: '/reports', enabled: true },
  { key: 'settings', label: '系统规则', path: '/settings', enabled: true },
  { key: 'access-control', label: '账号与权限', path: '/access-control', enabled: true },
])
const visibleMenus = computed(() => menus.value.filter(menu => menu.enabled && (isAdmin || allowedMenuKeys.value.includes(menu.key))))

async function loadMenus() {
  try {
    const result = await api.get('/config')
    if (result.data.access?.menus?.length) menus.value = result.data.access.menus
    const role = result.data.access?.roles?.find((item: { key: string; permissions: string[] }) => item.key === storedUser()?.role)
    allowedMenuKeys.value = isAdmin ? menus.value.map(menu => menu.key) : (role?.permissions || menus.value.filter(menu => menu.key !== 'access-control').map(menu => menu.key))
  } catch {
    // Keep the built-in menu list when configuration cannot be loaded.
  }
}
function logout() {
  clearAuth()
  router.replace('/login')
}

onMounted(loadMenus)
</script>

<template>
  <div v-if="route.name === 'login'" class="auth-page"><RouterView /></div>
  <div v-else class="admin-shell">
    <aside class="sidebar">
      <div class="brand"><div class="brand-mark">Z</div><div><strong>特殊车辆投保</strong><small>协会管理后台</small></div></div>
      <nav aria-label="协会后台导航">
        <RouterLink v-for="menu in visibleMenus" :key="menu.key" :to="menu.path">{{ menu.label }}</RouterLink>
      </nav>
      <div class="side-note"><strong>一期收口 · 二期并行</strong><span>预约 · 审核 · 分派 · 承保 · 续保 · 审计</span></div>
    </aside>
    <main class="main">
      <header class="header"><div><span class="eyebrow">ASSOCIATION CONSOLE</span><h1>{{ route.meta.title || '业务总览' }}</h1></div><div class="header-actions"><button class="logout-button" @click="logout">退出登录</button></div></header>
      <RouterView />
    </main>
  </div>
</template>
