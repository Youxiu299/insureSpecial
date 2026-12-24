import { computed, reactive, ref } from 'vue'
import { api, type InsurerConfig, type Notice, type Reservation } from '../api'

export const reservations = ref<Reservation[]>([])
export const stats = ref({ today: 0, pendingReview: 0, processing: 0, success: 0, supplement: 0 })
export const notifications = ref<Notice[]>([])
export const selected = ref<Reservation | null>(null)
export const status = ref('全部状态')
export const insurer = ref('全部保险公司')
export const keyword = ref('')
export const message = ref('')
export const insurers = reactive(['中国人民财产保险', '中国平安财产保险', '中国太平洋财产保险'])
export const insurerCatalog = ref<InsurerConfig[]>([])
export const editing = ref({ insurer: '中国人民财产保险', assignee: '', reason: '', policyNo: '', premium: '', policyStart: '', policyEnd: '' })

export const filtered = computed(() => {
  let result = reservations.value
  if (status.value !== '全部状态') result = result.filter(item => item.status === status.value)
  if (insurer.value !== '全部保险公司') result = result.filter(item => item.insurer === insurer.value)
  const query = keyword.value.trim()
  if (query) result = result.filter(item => `${item.id}${item.applicant}${item.phone}`.includes(query))
  return result
})

export function choose(item: Reservation) {
  selected.value = item
  editing.value = { insurer: item.insurer === '待分派' ? insurers[0] : (item.insurer || insurers[0]), assignee: item.assignee || '', reason: item.reviewReason || '', policyNo: item.policyNo || '', premium: item.premium ? String(item.premium) : '', policyStart: item.policyStart || '', policyEnd: item.policyEnd || '' }
}

export async function loadInsurers() {
  const result = await api.get<InsurerConfig[]>('/insurers')
  insurerCatalog.value = result.data
  const names = result.data.filter(item => item.enabled).map(item => item.name)
  insurers.splice(0, insurers.length, ...names)
  return result.data
}

export async function load() {
  const params = { status: status.value, insurer: insurer.value, keyword: keyword.value }
  const [list, summary, notice] = await Promise.all([api.get<Reservation[]>('/reservations', { params }), api.get('/stats'), api.get('/notifications'), loadInsurers()])
  reservations.value = list.data
  stats.value = summary.data
  notifications.value = notice.data
  if (selected.value) {
    const current = list.data.find(item => item.id === selected.value?.id)
    if (current) choose(current)
  } else if (list.data.length) choose(list.data[0])
}

export async function loadNotices() {
  const result = await api.get<Notice[]>('/notices')
  notifications.value = result.data
  return result.data
}

export async function markNoticeRead(id: string) {
  const result = await api.patch<Notice>(`/notices/${id}/read`)
  notifications.value = notifications.value.map(item => item.id === id ? result.data : item)
  return result.data
}

export async function markAllNoticesRead() {
  await api.patch('/notices/read-all')
  notifications.value = notifications.value.map(item => ({ ...item, read: true }))
}

export async function loadDetail(id: string) {
  await loadInsurers()
  const result = await api.get<Reservation>(`/reservations/${id}`)
  choose(result.data)
  return result.data
}

export async function update(nextStatus: string) {
  if (!selected.value) return
  if ((nextStatus === '待补充资料' || nextStatus === '不予承保') && !editing.value.reason.trim()) {
    message.value = '退回补充或不予承保必须填写原因'
    return
  }
  try {
    const result = await api.patch<Reservation>(`/reservations/${selected.value.id}`, { status: nextStatus, ...editing.value, premium: Number(editing.value.premium) || 0 })
    choose(result.data)
    message.value = '工单状态已更新'
    await load()
  } catch (error: any) {
    message.value = error?.response?.data?.error || '更新失败'
  }
}

export async function updatePolicy() {
  if (!selected.value) return
  try {
    const result = await api.patch<Reservation>(`/reservations/${selected.value.id}/policy`, {
      policyNo: editing.value.policyNo,
      premium: Number(editing.value.premium) || 0,
      policyStart: editing.value.policyStart,
      policyEnd: editing.value.policyEnd,
    })
    choose(result.data)
    message.value = '承保信息已保存'
    await load()
  } catch (error: any) {
    message.value = error?.response?.data?.error || '承保信息保存失败'
  }
}

export async function remind() {
  if (!selected.value) return
  try {
    const result = await api.post<Reservation>(`/reservations/${selected.value.id}/remind`)
    choose(result.data)
    message.value = '已记录人工催办'
    await load()
  } catch (error: any) {
    message.value = error?.response?.data?.error || '催办失败'
  }
}

export function canTransition(from: string, to: string) {
  const transitions: Record<string, string[]> = {
    '待审核': ['待补充资料', '审核通过待分派', '承保成功', '不予承保', '挂起', '人工复核', '已作废'],
    '待补充资料': ['待审核', '承保成功', '挂起', '人工复核', '已作废'],
    '审核通过待分派': ['已分派待处理', '挂起', '人工复核', '已作废'],
    '已分派待处理': ['保险公司处理中', '承保成功', '不予承保', '待补充资料', '挂起', '人工复核', '申诉中', '已作废'],
    '保险公司处理中': ['承保成功', '不予承保', '待补充资料', '挂起', '人工复核', '申诉中', '已作废'],
    '承保成功': [],
    '不予承保': ['已关闭', '人工复核', '申诉中'],
    '挂起': ['待审核', '已分派待处理', '保险公司处理中', '人工复核', '已关闭'],
    '人工复核': ['待审核', '已分派待处理', '保险公司处理中', '承保成功', '不予承保', '申诉中', '已关闭'],
    '申诉中': ['人工复核', '已关闭', '已作废'],
    '已关闭': ['人工复核'],
    '已作废': [],
  }
  return transitions[from]?.includes(to) ?? false
}

export function statusClass(value: string) {
  if (value === '承保成功') return 'success'
  if (value === '待审核' || value === '待补充资料' || value === '不予承保') return 'pending'
  return 'processing'
}
