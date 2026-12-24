import axios from 'axios'

export const api = axios.create({ baseURL: '/api', timeout: 8000 })

export type Reservation = {
  id: string
  applicant: string
  phone: string
  vehicleUse: string
  vehicleType: string
  holderType: string
  plateType: string
  plateNo: string
  registered: boolean
  status: string
  reviewReason: string
  insurer: string
  acceptedFor: string
  policyNo: string
  premium: number
  policyStart: string
  policyEnd: string
  documents: Array<{ name: string; kind: string; uploadedAt: string; url?: string; size?: number; contentType?: string }>
  timeline: Array<{ title: string; detail: string; at: string; actor: string }>
  submittedAt: string
  updatedAt: string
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
}

export type UploadedDocument = Reservation['documents'][number]

export async function uploadDocuments(files: File[], kind: string) {
  const form = new FormData()
  files.forEach(file => form.append('files', file))
  form.append('kind', kind)
  return (await api.post<{ documents: UploadedDocument[] }>('/uploads', form)).data.documents
}

export async function appendDocuments(id: string, files: File[], kind: string) {
  const form = new FormData()
  files.forEach(file => form.append('files', file))
  form.append('kind', kind)
  return (await api.post<Reservation>(`/reservations/${id}/documents`, form)).data
}
