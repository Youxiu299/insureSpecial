<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { filtered, insurerName, keyword, load, status, statusClass } from '../stores/insurer'
import { downloadCsv } from '../utils/csv'

const router = useRouter()

function exportOrders() {
  const header = ['申请人', '手机号', '预约编号', '车辆类型', '使用性质', '状态', '受理日期', '更新时间']
  const rows = filtered.value.map(item => [item.applicant, item.phone, item.id, item.vehicleType, item.vehicleUse, item.status, item.acceptedFor, item.updatedAt])
  downloadCsv(`本公司工单-${new Date().toISOString().slice(0, 10)}.csv`, header, rows)
}

onMounted(load)
</script>

<template>
  <section class="page-section-head"><div><h2>本公司工单</h2><p>只展示分派至 {{ insurerName }} 的预约。</p></div><div class="head-actions"><button class="export-button" :disabled="!filtered.length" @click="exportOrders">导出当前结果</button><button class="refresh-button" @click="load">刷新数据</button></div></section>
  <div class="card table-card"><div class="table-head"><div><h2>任务列表</h2><p>{{ `当前显示 ${filtered.length} 条工单` }}</p></div><div class="filters"><input v-model="keyword" placeholder="编号或申请人" /><select v-model="status" @change="load"><option>全部状态</option><option>已分派待处理</option><option>保险公司处理中</option><option>挂起</option><option>人工复核</option><option>申诉中</option><option>承保成功</option><option>不予承保</option></select></div></div><div class="table-wrap"><table><thead><tr><th>申请人</th><th>预约编号</th><th>车辆</th><th>状态</th><th>受理日期</th><th></th></tr></thead><tbody><tr v-for="item in filtered" :key="item.id"><td><strong>{{ item.applicant }}</strong><small>{{ item.phone }}</small></td><td>{{ item.id }}</td><td>{{ item.vehicleType }} · {{ item.vehicleUse }}</td><td><span class="status" :class="statusClass(item.status)">{{ item.status }}</span></td><td>{{ item.acceptedFor }}</td><td><button class="link" @click="router.push({ name: 'order-detail', params: { id: item.id } })">处理</button></td></tr><tr v-if="!filtered.length"><td colspan="6" class="empty">暂无本公司工单</td></tr></tbody></table></div></div>
</template>
