<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { insurer, insurers, keyword, load, reservations, status, statusClass } from '../stores/admin'
import { downloadCsv } from '../utils/csv'

const router = useRouter()
const dispatchKeyword = ref('')
const dispatchStatus = ref('全部状态')
const dispatchInsurer = ref('全部保险公司')
const dispatchStatuses = ['审核通过待分派', '已分派待处理', '保险公司处理中']
const dispatchList = computed(() => reservations.value.filter(item => dispatchStatuses.includes(item.status)))
const filteredDispatchList = computed(() => dispatchList.value.filter(item => {
  if (dispatchStatus.value !== '全部状态' && item.status !== dispatchStatus.value) return false
  if (dispatchInsurer.value !== '全部保险公司' && item.insurer !== dispatchInsurer.value) return false
  const query = dispatchKeyword.value.trim()
  return !query || `${item.id}${item.applicant}${item.phone}`.includes(query)
}))

function exportDispatch() {
  const header = ['申请人', '手机号', '预约编号', '状态', '保险公司', '受理日期', '更新时间']
  const rows = filteredDispatchList.value.map(item => [item.applicant, item.phone, item.id, item.status, item.insurer, item.acceptedFor, item.updatedAt])
  downloadCsv(`分派工单-${new Date().toISOString().slice(0, 10)}.csv`, header, rows)
}

onMounted(async () => {
  status.value = '全部状态'
  insurer.value = '全部保险公司'
  keyword.value = ''
  await load()
})
</script>

<template>
  <section class="page-section-head">
    <div><h2>分派管理</h2><p>优先处理审核通过待分派的工单，并查看各保险公司的任务量。</p></div>
    <div class="head-actions"><button class="export-button" :disabled="!filteredDispatchList.length" @click="exportDispatch">导出当前结果</button><button class="refresh-button" @click="load">刷新数据</button></div>
  </section>
  <section class="dispatch-grid"><div class="card dispatch-summary"><h3>待分派 {{ reservations.filter(item => item.status === '审核通过待分派').length }} 笔</h3><p>从工单详情中选择保险公司和经办人后，点击“分派任务”。</p><RouterLink to="/reservations">进入工单列表</RouterLink></div><div v-for="name in insurers" :key="name" class="card insurer-load"><span>{{ name }}</span><strong>{{ reservations.filter(item => item.insurer === name).length }}</strong><small>当前关联工单</small></div></section>
  <div class="card table-card dispatch-table">
    <div class="table-head"><div><h2>流转中的工单</h2><p>{{ `当前显示 ${filteredDispatchList.length} 条，共 ${dispatchList.length} 条` }}</p></div><div class="filters"><input v-model="dispatchKeyword" placeholder="编号、申请人或手机号" /><select v-model="dispatchStatus"><option>全部状态</option><option v-for="item in dispatchStatuses" :key="item">{{ item }}</option></select><select v-model="dispatchInsurer"><option>全部保险公司</option><option v-for="item in insurers" :key="item">{{ item }}</option></select></div></div>
    <div class="table-wrap"><table><thead><tr><th>申请人</th><th>编号</th><th>状态</th><th>保险公司</th><th>受理日期</th><th></th></tr></thead><tbody><tr v-for="item in filteredDispatchList" :key="item.id"><td><strong>{{ item.applicant }}</strong><small>{{ item.phone }}</small></td><td>{{ item.id }}</td><td><span class="status" :class="statusClass(item.status)">{{ item.status }}</span></td><td>{{ item.insurer }}</td><td>{{ item.acceptedFor }}</td><td><button class="link" @click="router.push({ name: 'reservation-detail', params: { id: item.id } })">打开</button></td></tr><tr v-if="!filteredDispatchList.length"><td colspan="6" class="empty">暂无符合条件的流转工单</td></tr></tbody></table></div>
  </div>
</template>
