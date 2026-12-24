<script setup lang="ts">
import { onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { filtered, insurer, insurers, keyword, load, reservations, status, statusClass } from '../stores/admin'

const router = useRouter()
const route = useRoute()

function exportFiltered() {
  const header = ['预约编号', '申请人', '手机号', '车辆类型', '使用性质', '状态', '保险公司', '受理日期', '提交时间', '更新时间']
  const rows = filtered.value.map(item => [item.id, item.applicant, item.phone, item.vehicleType, item.vehicleUse, item.status, item.insurer, item.acceptedFor, item.submittedAt, item.updatedAt])
  const csv = [header, ...rows].map(row => row.map(value => `"${String(value ?? '').replace(/"/g, '""')}"`).join(',')).join('\n')
  const blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = `中山市特殊车辆投保工单-${new Date().toISOString().slice(0, 10)}.csv`
  anchor.click()
  URL.revokeObjectURL(url)
}
onMounted(() => {
  if (typeof route.query.insurer === 'string' && insurers.includes(route.query.insurer)) insurer.value = route.query.insurer
  load()
})
watch(() => route.query.insurer, value => {
  if (typeof value === 'string' && insurers.includes(value)) { insurer.value = value; load() }
})
</script>

<template>
  <section class="page-section-head"><div><h2>预约工单</h2><p>集中查看审核、分派、保险公司处理和回传结果。</p></div><div class="head-actions"><button class="export-button" :disabled="!filtered.length" @click="exportFiltered">导出当前结果</button><button class="refresh-button" @click="load">刷新数据</button></div></section>
  <div class="card table-card"><div class="table-head"><div><h2>全部预约</h2><p>点击详情进入独立工单处理页</p></div><div class="filters"><input v-model="keyword" placeholder="编号或申请人" @keyup.enter="load" /><select v-model="status" @change="load"><option>全部状态</option><option>待审核</option><option>待补充资料</option><option>审核通过待分派</option><option>已分派待处理</option><option>保险公司处理中</option><option>挂起</option><option>人工复核</option><option>申诉中</option><option>承保成功</option><option>不予承保</option><option>已关闭</option></select><select v-model="insurer" @change="load"><option>全部保险公司</option><option v-for="item in insurers" :key="item">{{ item }}</option></select></div></div><div class="table-wrap"><table><thead><tr><th>申请人</th><th>预约编号</th><th>车辆信息</th><th>状态</th><th>保险公司</th><th>提交时间</th><th></th></tr></thead><tbody><tr v-for="item in filtered" :key="item.id"><td><strong>{{ item.applicant }}</strong><small>{{ item.phone }}</small></td><td>{{ item.id }}</td><td>{{ item.vehicleType }} · {{ item.vehicleUse }}</td><td><span class="status" :class="statusClass(item.status)">{{ item.status }}</span><span v-if="item.overdue" class="overdue-badge">已超时</span></td><td>{{ item.insurer }}</td><td>{{ item.submittedAt }}</td><td><button class="link" @click="router.push({ name: 'reservation-detail', params: { id: item.id } })">详情</button></td></tr><tr v-if="!filtered.length"><td colspan="7" class="empty">暂无符合条件的预约</td></tr></tbody></table></div></div>
  <p class="list-footnote">当前加载 {{ reservations.length }} 笔工单，筛选结果 {{ filtered.length }} 笔。</p>
</template>
