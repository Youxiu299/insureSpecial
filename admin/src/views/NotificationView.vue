<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, type Notice } from '../api'
import { downloadCsv } from '../utils/csv'

const router = useRouter()
const notices = ref<Notice[]>([])
const type = ref('全部类型')
const readFilter = ref('未读')
const loading = ref(false)
const error = ref('')
const keyword = ref('')

const filtered = computed(() => notices.value.filter(item => {
  if (type.value !== '全部类型' && item.type !== type.value) return false
  if (readFilter.value === '未读' && item.read) return false
  if (readFilter.value === '已读' && !item.read) return false
  const query = keyword.value.trim()
  return !query || `${item.title}${item.detail}${item.reservationId || ''}${item.channel}`.includes(query)
}))
const unreadCount = computed(() => notices.value.filter(item => !item.read).length)

async function load() {
  loading.value = true
  error.value = ''
  try {
    notices.value = (await api.get<Notice[]>('/notices')).data
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '通知加载失败'
  } finally {
    loading.value = false
  }
}

async function markRead(item: Notice) {
  if (item.read) return
  try {
    const result = (await api.patch<Notice>(`/notices/${item.id}/read`)).data
    notices.value = notices.value.map(current => current.id === item.id ? result : current)
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '通知状态更新失败'
  }
}

async function markAllRead() {
  try {
    await api.patch('/notices/read-all')
    notices.value = notices.value.map(item => ({ ...item, read: true }))
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '通知状态更新失败'
  }
}

function openNotice(item: Notice) {
  void markRead(item)
  if (item.type === '续保') {
    router.push('/renewals')
    return
  }
  if (item.reservationId) router.push(`/reservations/${item.reservationId}`)
}

function exportNotices() {
  const header = ['时间', '类型', '标题', '详情', '预约编号', '渠道', '状态']
  const rows = filtered.value.map(item => [item.createdAt, item.type, item.title, item.detail, item.reservationId || '', item.channel, item.read ? '已读' : '未读'])
  downloadCsv(`通知列表-${new Date().toISOString().slice(0, 10)}.csv`, header, rows)
}

function typeClass(value: string) {
  if (value === '超时') return 'notice-type overdue'
  if (value === '续保') return 'notice-type renewal'
  return 'notice-type workflow'
}

onMounted(load)
</script>

<template>
  <section class="page-section-head"><div><h2>通知中心</h2><p>集中查看工单待办、超时工单和续保提醒。通知状态会保存在当前系统中。</p></div><div class="head-actions"><button class="export-button" :disabled="!filtered.length" @click="exportNotices">导出当前结果</button><button class="export-button" :disabled="!unreadCount" @click="markAllRead">全部标记已读</button><button class="refresh-button" @click="load">刷新通知</button></div></section>
  <div v-if="error" class="notice-bar error-notice">{{ error }}</div>
  <section class="notice-summary"><div class="card"><span>通知总数</span><strong>{{ notices.length }}</strong><small>当前待办和提醒</small></div><div class="card"><span>未读通知</span><strong class="amber">{{ unreadCount }}</strong><small>需要优先处理</small></div><div class="card"><span>工单通知</span><strong>{{ notices.filter(item => item.type === '工单').length }}</strong><small>审核、补充、分派</small></div><div class="card"><span>续保提醒</span><strong class="green">{{ notices.filter(item => item.type === '续保').length }}</strong><small>90天内或已过期</small></div></section>
  <div class="card notification-card"><div class="table-head"><div><h2>消息列表</h2><p>{{ loading ? '正在加载…' : `当前显示 ${filtered.length} 条通知` }}</p></div><div class="filters"><input v-model="keyword" placeholder="标题、详情或预约编号" /><select v-model="readFilter"><option>未读</option><option>全部</option><option>已读</option></select><select v-model="type"><option>全部类型</option><option>工单</option><option>超时</option><option>续保</option></select></div></div><div class="notification-list"><button v-for="item in filtered" :key="item.id" class="notification-item" :class="{ unread: !item.read }" @click="openNotice(item)"><span :class="typeClass(item.type)">{{ item.type }}</span><span class="notification-content"><strong>{{ item.title }}</strong><span>{{ item.detail }}</span><small>{{ item.createdAt }} · {{ item.channel }}</small></span><span class="notification-action">{{ item.read ? '已读' : '查看' }}</span></button><p v-if="!filtered.length" class="empty">暂无匹配通知</p></div></div>
</template>
