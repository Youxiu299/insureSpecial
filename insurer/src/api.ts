import axios from 'axios'

export const api = axios.create({ baseURL: '/api', timeout: 8000 })
export const authTokenKey = 'toubao.insurer.auth.token'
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
export type Reservation = {
  id: string; applicant: string; phone: string; vehicleUse: string; vehicleType: string; holderType: string; plateType: string; plateNo: string; status: string; overdue: boolean; insurer: string; assignee: string; acceptedFor: string; reviewReason: string; policyNo: string; premium: number; policyStart: string; policyEnd: string; submittedAt: string; updatedAt: string; documents: Array<{ name: string; kind: string; uploadedAt: string; url?: string; size?: number; contentType?: string }>; timeline: Array<{ title: string; detail: string; at: string; actor: string }>
}
