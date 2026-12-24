<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api, type ReportOverview } from '../api'

const report = ref<ReportOverview | null>(null)
const loading = ref(false)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    report.value = (await api.get<ReportOverview>('/reports/overview')).data
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '运营报表加载失败'
  } finally {
    loading.value = false
  }
}

function exportReport() {
  if (!report.value) return
  const rows: Array<[string, string | number]> = [
    ['生成时间', report.value.generatedAt], ['工单总数', report.value.total], ['今日新增', report.value.today], ['待处理', report.value.pending], ['处理中', report.value.processing], ['承保成功', report.value.success], ['超时工单', report.value.overdue], ['承保成功率', `${report.value.completionRate.toFixed(1)}%`],
  ]
  const csv = rows.map(row => row.map(value => `"${String(value).replace(/"/g, '""')}"`).join(',')).join('\n')
  const blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = `运营报表-${new Date().toISOString().slice(0, 10)}.csv`
  anchor.click()
  URL.revokeObjectURL(url)
}

onMounted(load)
</script>

<template>
  <section class="page-section-head"><div><h2>运营报表</h2><p>查看预约处理、承保结果、保险公司分布和车型分布，作为二期运营分析基础。</p></div><div class="head-actions"><button class="export-button" :disabled="!report" @click="exportReport">导出概览</button><button class="refresh-button" @click="load">刷新报表</button></div></section>
  <div v-if="error" class="notice-bar error-notice">{{ error }}</div>
  <div v-if="report" class="report-page"><section class="report-metrics"><div class="card"><span>工单总数</span><strong>{{ report.total }}</strong><small>全部预约工单</small></div><div class="card"><span>待处理</span><strong class="amber">{{ report.pending }}</strong><small>待审核、补充、待分派</small></div><div class="card"><span>处理中</span><strong>{{ report.processing }}</strong><small>已分派和保险公司处理中</small></div><div class="card"><span>承保成功率</span><strong class="green">{{ report.completionRate.toFixed(1) }}%</strong><small>承保成功 {{ report.success }} 笔</small></div><div class="card"><span>超时工单</span><strong class="red">{{ report.overdue }}</strong><small>需要优先跟进</small></div><div class="card"><span>今日新增</span><strong>{{ report.today }}</strong><small>今日提交申请</small></div></section><section class="report-columns"><div class="card report-panel"><h2>按状态分布</h2><div v-for="item in report.byStatus" :key="item.name" class="report-row"><span>{{ item.name }}</span><strong>{{ item.count }}</strong><i><b :style="{ width: `${Math.min(100, item.count / Math.max(report.total, 1) * 100)}%` }"></b></i></div></div><div class="card report-panel"><h2>按保险公司分布</h2><div v-for="item in report.byInsurer" :key="item.name" class="report-row"><span>{{ item.name }}</span><strong>{{ item.count }}</strong><i><b :style="{ width: `${Math.min(100, item.count / Math.max(report.total, 1) * 100)}%` }"></b></i></div><p v-if="!report.byInsurer.length" class="empty">暂无保险公司数据</p></div><div class="card report-panel"><h2>按车型分布</h2><div v-for="item in report.byVehicleType" :key="item.name" class="report-row"><span>{{ item.name }}</span><strong>{{ item.count }}</strong><i><b :style="{ width: `${Math.min(100, item.count / Math.max(report.total, 1) * 100)}%` }"></b></i></div></div></section></div><div v-else class="card loading-card">{{ loading ? '正在加载报表…' : '暂无报表数据' }}</div>
</template>
