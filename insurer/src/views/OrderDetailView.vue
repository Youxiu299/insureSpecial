<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { canTransition, editing, loadDetail, message, selected, statusClass, update, updatePolicy } from '../stores/insurer'

const route = useRoute()
const router = useRouter()
onMounted(async () => {
  try { await loadDetail(String(route.params.id)) } catch (error: any) { message.value = error?.response?.data?.error || '工单详情加载失败' }
})
</script>

<template>
  <div v-if="message" class="notice">{{ message }}</div>
  <section v-if="selected" class="workspace detail-workspace"><div class="card detail-card"><div class="detail-title"><h2>承保处理</h2><span class="status" :class="statusClass(selected.status)">{{ selected.status }}</span></div><b class="id">{{ selected.id }}</b><div class="rows"><div><span>申请人</span><strong>{{ selected.applicant }}</strong></div><div><span>车辆</span><strong>{{ selected.vehicleType }} · {{ selected.vehicleUse }}</strong></div><div><span>号牌</span><strong>{{ selected.plateType || '未提供' }} {{ selected.plateNo }}</strong></div><div><span>受理日期</span><strong>{{ selected.acceptedFor }}</strong></div><div><span>材料</span><strong>{{ selected.documents.length }} 份</strong></div></div><div class="documents"><h3>材料清单</h3><a v-for="document in selected.documents" :key="document.url || document.name" :href="document.url" target="_blank" rel="noreferrer">{{ document.kind }} · {{ document.name }} <small v-if="document.url">查看</small></a><p v-if="!selected.documents.length" class="empty">暂无材料</p></div><div class="timeline-mini"><h3>处理时间线</h3><div v-for="item in selected.timeline" :key="item.at + item.title"><b>{{ item.title }}</b><span>{{ item.at }} · {{ item.actor }}</span><p>{{ item.detail }}</p></div></div></div><aside class="right-stack"><div class="card detail-card"><h2>回传结果</h2><div class="operation"><input v-model="editing.assignee" placeholder="经办人姓名" /><textarea v-model="editing.reason" placeholder="处理备注或不予承保原因"></textarea><div class="two"><input v-model="editing.policyNo" placeholder="保单号" /><input v-model="editing.premium" type="number" placeholder="保费" /></div><div class="two"><input v-model="editing.policyStart" type="date" /><input v-model="editing.policyEnd" type="date" /></div><div class="actions"><button v-if="canTransition(selected.status, '保险公司处理中')" class="primary" @click="update('保险公司处理中')">标记处理中</button><button v-if="canTransition(selected.status, '承保成功')" class="green-button" @click="update('承保成功')">回传承保成功</button><button v-if="selected.status === '承保成功'" class="primary" @click="updatePolicy">保存承保信息</button><button v-if="canTransition(selected.status, '不予承保')" class="red-button" @click="update('不予承保')">回传不予承保</button><span v-if="selected.status === '承保成功'" class="operation-complete">承保成功已锁定，仅可保存承保信息</span><span v-else-if="selected.status === '不予承保'" class="operation-complete">当前工单已完成承保处理</span></div></div></div><div class="card back-card"><button class="secondary-button" @click="router.push('/orders')">返回本公司工单</button></div></aside></section>
  <div v-else class="card loading-card">正在加载工单详情…</div>
</template>
