import axios from 'axios'

export const api = axios.create({ baseURL: '/api', timeout: 8000 })
export const authTokenKey = 'toubao.admin.auth.token'
export type AuthUser = { username: string; displayName: string; role: string; insurer?: string }
export type LoginResponse = { token: string; user: AuthUser }

api.interceptors.request.use(config => {
  const token = localStorage.getItem(authTokenKey)
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

api.interceptors.response.use(response => response, error => {
  if (error?.response?.status === 401) {
    clearAuth()
    if (window.location.pathname !== '/login') window.location.assign('/login')
  }
  return Promise.reject(error)
})

export function saveAuth(result: LoginResponse) {
  localStorage.setItem(authTokenKey, result.token)
  localStorage.setItem(`${authTokenKey}.user`, JSON.stringify(result.user))
}

export function clearAuth() {
  localStorage.removeItem(authTokenKey)
  localStorage.removeItem(`${authTokenKey}.user`)
}

export function hasAuth() {
  return Boolean(localStorage.getItem(authTokenKey))
}
export function storedUser(): AuthUser | null {
  const raw = localStorage.getItem(`${authTokenKey}.user`)
  if (!raw) return null
  try { return JSON.parse(raw) as AuthUser } catch { return null }
}
export type Reservation = {
  id: string; applicant: string; phone: string; vehicleUse: string; vehicleType: string; holderType: string; plateType: string; plateNo: string; status: string; overdue: boolean; insurer: string; assignee: string; acceptedFor: string; reviewReason: string; policyNo: string; premium: number; policyStart: string; policyEnd: string; submittedAt: string; updatedAt: string; documents: Array<{ name: string; kind: string; uploadedAt: string; url?: string; size?: number; contentType?: string }>; timeline: Array<{ title: string; detail: string; at: string; actor: string }>
}

export type RenewalRecord = {
  reservationId: string
  applicant: string
  phone: string
  vehicleType: string
  plateNo: string
  insurer: string
  policyNo: string
  policyStart: string
  policyEnd: string
  premium: number
  daysRemaining: number
  reminderLevel: string
  updatedAt: string
  renewalStatus?: string
  renewalNote?: string
  renewalNextContactAt?: string
}

export type Notice = {
  id: string
  type: '工单' | '超时' | '续保' | string
  title: string
  detail: string
  reservationId?: string
  recipient: string
  channel: string
  status: string
  read: boolean
  createdAt: string
}

export type AuditLog = {
  id: string
  action: string
  targetType: string
  targetId?: string
  detail: string
  actor: string
  createdAt: string
}

export type ReportBucket = { name: string; count: number }
export type ReportOverview = {
  generatedAt: string
  total: number
  today: number
  pending: number
  processing: number
  success: number
  overdue: number
  completionRate: number
  byStatus: ReportBucket[]
  byInsurer: ReportBucket[]
  byVehicleType: ReportBucket[]
}

export type SystemConfig = {
  cutoffTime: string
  annualLimit: number
  queryAfterWorkdays: number
  vehicleTypes: string[]
  vehicleUses: string[]
  holderTypes: string[]
  plateTypes: string[]
  sources: string[]
  insurers?: string[]
  vehicleTypes?: string[]
  access?: AccessControlConfig
  insurerCatalog?: InsurerConfig[]
}

export type MenuConfig = { key: string; label: string; path: string; enabled: boolean }
export type RoleConfig = { key: string; label: string; permissions: string[] }
export type AccessControlConfig = { menus: MenuConfig[]; roles: RoleConfig[] }
export type Account = { username: string; displayName: string; role: string; insurer?: string; active: boolean; createdAt: string; updatedAt: string }
export type InsurerConfig = { name: string; code: string; enabled: boolean; createdAt: string; updatedAt: string }

export type IntegrationLog = {
  id: string
  reservationId: string
  insurer: string
  direction: string
  event: string
  status: string
  idempotencyKey?: string
  detail: string
  createdAt: string
}
