<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, type AuditLog } from '../api'

const logs = ref<AuditLog[]>([])
const action = ref('全部动作')
const targetType = ref('全部对象')
const keyword = ref('')
const loading = ref(false)
const error = ref('')
const actions = ['预约创建', '工单状态更新', '补充材料提交', '系统规则配置更新', '通知标记已读', '全部通知标记已读']
const targetTypes = ['预约', '系统配置', '通知']

const filtered = computed(() => logs.value.filter(item => {
  if (action.value !== '全部动作' && item.action !== action.value) return false
  if (targetType.value !== '全部对象' && item.targetType !== targetType.value) return false
  const query = keyword.value.trim()
  return !query || `${item.targetId || ''}${item.detail}${item.actor}`.includes(query)
}))

async function load() {
  loading.value = true
  error.value = ''
  try {
    logs.value = (await api.get<AuditLog[]>('/audit-logs')).data
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '审计日志加载失败'
  } finally {
    loading.value = false
  }
}

function exportLogs() {
  const header = ['时间', '动作', '对象', '对象编号', '详情', '操作人']
  const rows = filtered.value.map(item => [item.createdAt, item.action, item.targetType, item.targetId || '', item.detail, item.actor])
  const csv = [header, ...rows].map(row => row.map(value => `"${String(value ?? '').replace(/"/g, '""')}"`).join(',')).join('\n')
  const blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = `操作审计-${new Date().toISOString().slice(0, 10)}.csv`
  anchor.click()
  URL.revokeObjectURL(url)
}

onMounted(load)
</script>

<template>
  <section class="page-section-head"><div><h2>操作审计</h2><p>记录预约、工单、规则配置和通知状态的关键操作，便于定位流程节点和责任人。</p></div><div class="head-actions"><button class="export-button" :disabled="!filtered.length" @click="exportLogs">导出日志</button><button class="refresh-button" @click="load">刷新日志</button></div></section>
  <div v-if="error" class="notice-bar error-notice">{{ error }}</div>
  <div class="card table-card"><div class="table-head"><div><h2>操作记录</h2><p>{{ loading ? '正在加载…' : `当前显示 ${filtered.length} 条记录` }}</p></div><div class="filters"><input v-model="keyword" placeholder="编号、详情或操作人" /><select v-model="action"><option>全部动作</option><option v-for="item in actions" :key="item">{{ item }}</option></select><select v-model="targetType"><option>全部对象</option><option v-for="item in targetTypes" :key="item">{{ item }}</option></select></div></div><div class="table-wrap"><table><thead><tr><th>时间</th><th>动作</th><th>对象</th><th>对象编号</th><th>详情</th><th>操作人</th></tr></thead><tbody><tr v-for="item in filtered" :key="item.id"><td>{{ item.createdAt }}</td><td><span class="audit-action">{{ item.action }}</span></td><td>{{ item.targetType }}</td><td>{{ item.targetId || '—' }}</td><td>{{ item.detail }}</td><td>{{ item.actor }}</td></tr><tr v-if="!filtered.length"><td colspan="6" class="empty">暂无操作记录</td></tr></tbody></table></div></div>
</template>
