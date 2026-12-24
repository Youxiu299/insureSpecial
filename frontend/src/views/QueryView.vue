<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, appendDocuments, type Reservation } from '../api'

const router = useRouter()
const queryId = ref('')
const queryPhone = ref('')
const queryResult = ref<Reservation | null>(null)
const message = ref('')
const success = ref(false)
const supplementUploading = ref(false)

onMounted(() => {
  queryId.value = localStorage.getItem('toubao-last-reservation-id') || ''
})

async function query() {
  if (!queryId.value.trim() || !queryPhone.value.trim()) {
    message.value = '请输入预约编号和投保人手机号'
    success.value = false
    return
  }
  try {
    queryResult.value = (await api.get<Reservation>('/reservations/query', { params: { reservationId: queryId.value.trim(), phone: queryPhone.value.trim() } })).data
    message.value = '已找到预约记录'
    success.value = true
  } catch (error: any) {
    queryResult.value = null
    message.value = error?.response?.data?.error || '查询失败，请稍后重试'
    success.value = false
  }
}

async function onSupplementFiles(event: Event) {
  if (!queryResult.value) return
  const files = Array.from((event.target as HTMLInputElement).files || [])
  if (!files.length) return
  supplementUploading.value = true
  try {
    queryResult.value = await appendDocuments(queryResult.value.id, files, '补充材料')
    message.value = '补充材料已提交，工单已重新进入审核队列'
    success.value = true
  } catch (error: any) {
    message.value = error?.response?.data?.error || '补充材料上传失败，请重试'
    success.value = false
  } finally {
    supplementUploading.value = false
    ;(event.target as HTMLInputElement).value = ''
  }
}
</script>

<template>
  <section class="hero compact-hero"><div class="eyebrow">RESERVATION TRACKING</div><h1>查询预约处理进度</h1><p>请输入提交预约时使用的编号和手机号，系统会返回最新处理节点。</p></section>
  <div v-if="message" class="message" :class="{ success }">{{ message }}</div>
  <section class="query-layout">
    <div class="card query-card"><div class="card-title"><div><h2>进度查询</h2><p>预约编号和手机号需要同时匹配。预约编号在提交成功后的预约详情页顶部。</p></div><span>双重校验</span></div><label>预约编号<input v-model="queryId" placeholder="例如 ZS202612230001" @keyup.enter="query" /></label><label>投保人手机号<input v-model="queryPhone" placeholder="请输入提交预约时的手机号" @keyup.enter="query" /></label><button class="primary-button full-button" @click="query">查询最新进度</button></div>
    <div v-if="queryResult" class="card result-card"><div class="card-title"><div><h2>{{ queryResult.applicant }}</h2><p>{{ queryResult.vehicleType }} · {{ queryResult.vehicleUse }} · {{ queryResult.id }}</p></div><b class="status">{{ queryResult.status }}</b></div><div class="result-grid"><div><span>提交时间</span><strong>{{ queryResult.submittedAt }}</strong></div><div><span>预计受理</span><strong>{{ queryResult.acceptedFor }}</strong></div><div><span>保险公司</span><strong>{{ queryResult.insurer || '待分派' }}</strong></div><div><span>更新时间</span><strong>{{ queryResult.updatedAt }}</strong></div></div><div v-if="queryResult.status === '待补充资料'" class="supplement-box"><strong>需要补充材料</strong><p>{{ queryResult.reviewReason || '请按协会审核意见补充材料。' }}</p><label class="secondary-button">{{ supplementUploading ? '上传中…' : '选择补充材料' }}<input type="file" multiple :disabled="supplementUploading" @change="onSupplementFiles" /></label></div><div class="result-actions"><button class="secondary-button" @click="router.push({ name: 'reservation-detail', params: { id: queryResult?.id } })">查看完整详情</button></div></div>
    <div v-else class="card empty-query"><div class="empty-icon">⌕</div><h3>输入信息后查询</h3><p>提交预约后，协会审核、分派和承保结果都会在这里显示。</p></div>
  </section>
</template>
