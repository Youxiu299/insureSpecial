<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { load, reservations, statusClass } from '../stores/insurer'
import { downloadCsv } from '../utils/csv'

const router = useRouter()
const keyword = ref('')
const resultFilter = ref('全部结果')
onMounted(load)

const history = computed(() => reservations.value.filter(item => {
  if (!['承保成功', '不予承保'].includes(item.status)) return false
  if (resultFilter.value !== '全部结果' && item.status !== resultFilter.value) return false
  const query = keyword.value.trim()
  return !query || `${item.id}${item.applicant}${item.phone}${item.policyNo || ''}`.includes(query)
}))

function exportHistory() {
  const header = ['申请人', '手机号', '预约编号', '结果', '保单号', '保费', '保险起期', '保险止期', '保险公司', '更新时间']
  const rows = history.value.map(item => [item.applicant, item.phone, item.id, item.status, item.policyNo, item.premium || '', item.policyStart, item.policyEnd, item.insurer, item.updatedAt])
  downloadCsv(`承保记录-${new Date().toISOString().slice(0, 10)}.csv`, header, rows)
}
</script>

<template>
  <section class="page-section-head"><div><h2>承保记录</h2><p>查看本公司已经回传的承保成功和不予承保结果。</p></div><div class="head-actions"><button class="export-button" :disabled="!history.length" @click="exportHistory">导出当前结果</button><button class="refresh-button" @click="load">刷新数据</button></div></section>
  <div class="card table-card"><div class="table-head"><div><h2>结果台账</h2><p>{{ `当前显示 ${history.length} 条记录` }}</p></div><div class="filters"><input v-model="keyword" placeholder="编号、申请人或保单号" /><select v-model="resultFilter"><option>全部结果</option><option>承保成功</option><option>不予承保</option></select></div></div><div class="table-wrap"><table><thead><tr><th>申请人</th><th>预约编号</th><th>结果</th><th>保单号</th><th>保费</th><th>保险期限</th><th></th></tr></thead><tbody><tr v-for="item in history" :key="item.id"><td><strong>{{ item.applicant }}</strong><small>{{ item.phone }}</small></td><td>{{ item.id }}</td><td><span class="status" :class="statusClass(item.status)">{{ item.status }}</span></td><td>{{ item.policyNo || '—' }}</td><td>{{ item.premium ? `${item.premium} 元` : '—' }}</td><td>{{ item.policyStart || '—' }} 至 {{ item.policyEnd || '—' }}</td><td><button class="link" @click="router.push({ name: 'order-detail', params: { id: item.id } })">查看</button></td></tr><tr v-if="!history.length"><td colspan="7" class="empty">暂无符合条件的承保记录</td></tr></tbody></table></div></div>
</template>
