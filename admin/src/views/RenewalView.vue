<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api, type RenewalRecord } from '../api'

const records = ref<RenewalRecord[]>([])
const level = ref('全部状态')
const insurer = ref('全部保险公司')
const keyword = ref('')
const loading = ref(false)
const error = ref('')
const followUpTarget = ref<RenewalRecord | null>(null)
const followUpStatus = ref('跟进中')
const followUpNote = ref('')
const followUpNextContactAt = ref('')
const insurers = ['中国人民财产保险', '中国平安财产保险', '中国太平洋财产保险']

const filtered = computed(() => records.value.filter(item => {
  if (level.value !== '全部状态' && item.reminderLevel !== level.value) return false
  if (insurer.value !== '全部保险公司' && item.insurer !== insurer.value) return false
  const query = keyword.value.trim()
  return !query || `${item.reservationId}${item.applicant}${item.policyNo}`.includes(query)
}))
const dueSoon = computed(() => records.value.filter(item => item.daysRemaining >= 0 && item.daysRemaining <= 30).length)
const dueLater = computed(() => records.value.filter(item => item.daysRemaining > 30 && item.daysRemaining <= 90).length)
const expired = computed(() => records.value.filter(item => item.daysRemaining < 0).length)

async function load() {
  loading.value = true
  error.value = ''
  try {
    records.value = (await api.get<RenewalRecord[]>('/renewals')).data
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '续保台账加载失败'
  } finally {
    loading.value = false
  }
}

function openFollowUp(item: RenewalRecord) {
  followUpTarget.value = item
  followUpStatus.value = item.renewalStatus || '跟进中'
  followUpNote.value = item.renewalNote || ''
  followUpNextContactAt.value = item.renewalNextContactAt || ''
}

async function saveFollowUp() {
  if (!followUpTarget.value) return
  try {
    await api.patch(`/renewals/${followUpTarget.value.reservationId}/follow-up`, { status: followUpStatus.value, note: followUpNote.value, nextContactAt: followUpNextContactAt.value })
    const target = followUpTarget.value.reservationId
    records.value = records.value.map(item => item.reservationId === target ? { ...item, renewalStatus: followUpStatus.value, renewalNote: followUpNote.value, renewalNextContactAt: followUpNextContactAt.value } : item)
    followUpTarget.value = records.value.find(item => item.reservationId === target) || null
  } catch (reason: any) {
    error.value = reason?.response?.data?.error || '续保跟进保存失败'
  }
}

function levelClass(value: string) {
  if (value === '已过期') return 'expired'
  if (value === '30天内到期') return 'urgent'
  if (value === '90天内到期') return 'soon'
  return 'normal'
}

function exportRenewals() {
  const header = ['预约编号', '投保人', '手机号', '保险公司', '保单号', '车辆类型', '车牌号', '保单到期日', '剩余天数', '提醒状态']
  const rows = filtered.value.map(item => [item.reservationId, item.applicant, item.phone, item.insurer, item.policyNo, item.vehicleType, item.plateNo, item.policyEnd, item.daysRemaining, item.reminderLevel])
  const csv = [header, ...rows].map(row => row.map(value => `"${String(value ?? '').replace(/"/g, '""')}"`).join(',')).join('\n')
  const blob = new Blob(['\ufeff' + csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = `续保台账-${new Date().toISOString().slice(0, 10)}.csv`
  anchor.click()
  URL.revokeObjectURL(url)
}

onMounted(load)
</script>

<template>
  <section class="page-section-head"><div><h2>续保台账</h2><p>承保成功后的保单进入台账，支持按到期状态、保险公司和关键词筛选。</p></div><div class="head-actions"><button class="export-button" :disabled="!filtered.length" @click="exportRenewals">导出台账</button><button class="refresh-button" @click="load">刷新数据</button></div></section>
  <div v-if="error" class="notice-bar">{{ error }}</div>
  <section class="renewal-metrics"><div class="card"><span>台账总数</span><strong>{{ records.length }}</strong><small>承保成功保单</small></div><div class="card"><span>30天内到期</span><strong class="red">{{ dueSoon }}</strong><small>需要优先跟进</small></div><div class="card"><span>90天内到期</span><strong class="amber">{{ dueLater }}</strong><small>可提前触达</small></div><div class="card"><span>已过期</span><strong class="muted-number">{{ expired }}</strong><small>需要核查状态</small></div></section>
  <div class="card table-card"><div class="table-head"><div><h2>保单台账</h2><p>{{ loading ? '正在加载…' : `当前显示 ${filtered.length} 条记录` }}</p></div><div class="filters"><input v-model="keyword" placeholder="编号、投保人或保单号" /><select v-model="level"><option>全部状态</option><option>30天内到期</option><option>90天内到期</option><option>已过期</option><option>正常</option></select><select v-model="insurer"><option>全部保险公司</option><option v-for="item in insurers" :key="item">{{ item }}</option></select></div></div><div class="table-wrap"><table><thead><tr><th>投保人</th><th>保险公司</th><th>保单号</th><th>车辆</th><th>到期日</th><th>剩余天数</th><th>提醒状态</th><th>跟进</th></tr></thead><tbody><tr v-for="item in filtered" :key="item.reservationId"><td><strong>{{ item.applicant }}</strong><small>{{ item.reservationId }}</small></td><td>{{ item.insurer }}</td><td>{{ item.policyNo || '—' }}</td><td>{{ item.vehicleType }} · {{ item.plateNo || '未提供' }}</td><td>{{ item.policyEnd }}</td><td :class="{ 'renewal-days': true, 'days-danger': item.daysRemaining <= 30 }">{{ item.daysRemaining < 0 ? `已过期 ${Math.abs(item.daysRemaining)} 天` : `${item.daysRemaining} 天` }}</td><td><span class="renewal-badge" :class="levelClass(item.reminderLevel)">{{ item.reminderLevel }}</span><small v-if="item.renewalStatus" class="follow-up-status">{{ item.renewalStatus }}</small></td><td><button class="link" @click="openFollowUp(item)">跟进</button></td></tr><tr v-if="!filtered.length"><td colspan="8" class="empty">暂无续保台账</td></tr></tbody></table></div></div>
  <section v-if="followUpTarget" class="card follow-up-panel"><div><h2>续保跟进</h2><p>{{ followUpTarget.applicant }} · {{ followUpTarget.policyNo || '未填写保单号' }}</p></div><div class="follow-up-fields"><select v-model="followUpStatus"><option>未联系</option><option>跟进中</option><option>已续保</option><option>暂不续保</option></select><input v-model="followUpNextContactAt" type="date" /><input v-model="followUpNote" placeholder="跟进记录" /></div><div class="head-actions"><button class="refresh-button" @click="followUpTarget = null">取消</button><button class="primary-button" @click="saveFollowUp">保存跟进</button></div></section>
</template>
