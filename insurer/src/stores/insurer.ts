import { computed, ref } from 'vue'
import { api, type Reservation } from '../api'

export const insurerName = import.meta.env.VITE_INSURER_NAME || '中国人民财产保险'
export const reservations = ref<Reservation[]>([])
export const selected = ref<Reservation | null>(null)
export const keyword = ref('')
export const status = ref('全部状态')
export const message = ref('')
export const editing = ref({ assignee: '', reason: '', policyNo: '', premium: '', policyStart: '', policyEnd: '' })

export const filtered = computed(() => {
  const query = keyword.value.trim()
  return reservations.value.filter(item => {
    if (status.value !== '全部状态' && item.status !== status.value) return false
    return !query || `${item.id}${item.applicant}${item.phone}`.includes(query)
  })
})

export function choose(item: Reservation) {
  selected.value = item
  editing.value = { assignee: item.assignee || '', reason: item.reviewReason || '', policyNo: item.policyNo || '', premium: item.premium ? String(item.premium) : '', policyStart: item.policyStart || '', policyEnd: item.policyEnd || '' }
}

export async function load() {
  const result = await api.get<Reservation[]>('/reservations', { params: { insurer: insurerName } })
  reservations.value = result.data
  if (selected.value) {
    const current = result.data.find(item => item.id === selected.value?.id)
    if (current) choose(current)
  } else if (result.data.length) choose(result.data[0])
}

export async function loadDetail(id: string) {
  const result = await api.get<Reservation>(`/reservations/${id}`)
  if (result.data.insurer !== insurerName) throw new Error('该工单不属于当前保险公司')
  choose(result.data)
  return result.data
}

export async function update(nextStatus: string) {
  if (!selected.value) return
  if (nextStatus === '不予承保' && !editing.value.reason.trim()) {
    message.value = '不予承保必须填写原因'
    return
  }
  try {
    const result = await api.patch<Reservation>(`/reservations/${selected.value.id}`, { status: nextStatus, insurer: insurerName, ...editing.value, premium: Number(editing.value.premium) || 0 })
    choose(result.data)
    message.value = '保险公司处理结果已回传'
    await load()
  } catch (error: any) {
    message.value = error?.response?.data?.error || '处理失败，请稍后重试'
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
  if (value === '不予承保' || value === '待补充资料') return 'pending'
  return 'processing'
}
