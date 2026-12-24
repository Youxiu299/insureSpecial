<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, type Reservation } from '../api'

const route = useRoute()
const router = useRouter()
const reservation = ref<Reservation | null>(null)
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  try {
    reservation.value = (await api.get<Reservation>(`/reservations/${route.params.id}`)).data
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '预约记录不存在或暂时无法加载'
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <section class="hero compact-hero"><div class="eyebrow">RESERVATION DETAIL</div><h1>预约详情与处理轨迹</h1><p>查看这笔预约的基础信息、材料清单和每个处理节点。</p></section>
  <div v-if="route.query.submitted === '1'" class="message success">预约已提交，请保存下面的预约编号，并配合投保人手机号查询进度。</div>
  <div v-if="loading" class="card loading-card">正在加载预约详情…</div>
  <div v-else-if="error" class="message">{{ error }} <button class="secondary-button" @click="router.push('/query')">返回查询</button></div>
  <section v-else-if="reservation" class="detail-layout">
    <div class="card detail-main"><div class="card-title"><div><h2>{{ reservation.applicant }}</h2><p>{{ reservation.vehicleType }} · {{ reservation.vehicleUse }}</p></div><b class="status">{{ reservation.status }}</b></div><div class="reservation-number"><span>预约编号</span><strong>{{ reservation.id }}</strong><small>查询进度时，请同时填写这个编号和投保人手机号</small></div><div class="detail-grid"><div><span>手机号</span><strong>{{ reservation.phone }}</strong></div><div><span>投保人类型</span><strong>{{ reservation.holderType }}</strong></div><div><span>号牌</span><strong>{{ reservation.plateType || '未提供' }} {{ reservation.plateNo || '' }}</strong></div><div><span>保险公司</span><strong>{{ reservation.insurer || '待分派' }}</strong></div><div><span>保单号</span><strong>{{ reservation.policyNo || '承保后显示' }}</strong></div><div><span>保费</span><strong>{{ reservation.premium ? `${reservation.premium} 元` : '承保后显示' }}</strong></div></div><div class="timeline-card-inner"><div class="card-title"><div><h2>处理轨迹</h2><p>每个节点都会记录处理时间和责任岗位。</p></div></div><div class="timeline"><div v-for="item in reservation.timeline" :key="item.at + item.title"><i></i><strong>{{ item.title }}</strong><p>{{ item.detail }}</p><small>{{ item.at }} · {{ item.actor }}</small></div></div></div></div>
    <aside class="side-stack"><section class="card info-card"><h3>资料清单</h3><div v-for="document in reservation.documents" :key="document.url || document.name"><span>{{ document.kind }}</span><a :href="document.url" target="_blank" rel="noreferrer">{{ document.name }}</a></div><p v-if="!reservation.documents.length" class="muted">暂无上传材料</p></section><section class="card info-card"><h3>下一步</h3><p class="muted">如状态为“待补充资料”，请回到进度查询页面上传材料。承保成功后，请按保险公司通知办理后续业务。</p><button class="secondary-button full-button" @click="router.push('/query')">返回进度查询</button></section></aside>
  </section>
</template>
