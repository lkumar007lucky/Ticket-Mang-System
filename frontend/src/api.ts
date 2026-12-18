// Thin typed client for the Go API. Token lives in localStorage.
const BASE = (import.meta.env.VITE_API_URL as string | undefined) ?? ''

export type Role = 'EMPLOYEE' | 'SUPPORT' | 'ADMIN'
export const CATEGORIES = ['IT', 'HR', 'FACILITY', 'OTHER'] as const
export const PRIORITIES = ['LOW', 'MEDIUM', 'HIGH', 'CRITICAL'] as const
export const STATUSES = ['OPEN', 'ASSIGNED', 'IN_PROGRESS', 'RESOLVED', 'CLOSED', 'CANCELLED'] as const
export const FEEDBACK_TYPES = ['FEEDBACK', 'SUGGESTION', 'COMPLAINT', 'APPRECIATION'] as const
export const FEEDBACK_STATUSES = ['NEW', 'REVIEWED', 'ACTIONED', 'ARCHIVED'] as const

export interface User {
  id: number; employee_id: string; name: string; email: string; role: Role; is_active: boolean
  department_id: number | null; department_name: string | null; phone: string | null; designation: string | null
  created_at: string
}
export interface Ticket {
  id: number; ticket_number: string; created_by: number; created_by_name: string; category: string; subject: string
  description: string; priority: string; status: string; assigned_to: number | null; assigned_to_name: string | null
  created_at: string; updated_at: string; resolved_at: string | null
}
export interface Comment { id: number; user_id: number; user_name: string; user_role: Role; comment: string; is_internal: boolean; created_at: string }
export interface History {
  id: number; changed_by_name: string; action: string; old_status: string | null; new_status: string | null
  old_value: string | null; new_value: string | null; note: string | null; created_at: string
}
export interface Feedback { id: number; created_by_name: string; type: string; subject: string; message: string; status: string; created_at: string }
export interface Attachment { id: number; file_name: string; size_bytes: number; uploaded_by_name: string; created_at: string }
export interface Notification { id: number; ticket_id: number | null; type: string; message: string; is_read: boolean; created_at: string }
export interface Department { id: number; name: string }
export interface Meta { page: number; limit: number; total: number; total_pages: number; unread_count?: number }
export interface Page<T> { data: T[]; meta: Meta }

export class ApiError extends Error {
  status: number
  details?: Record<string, string>
  constructor(status: number, message: string, details?: Record<string, string>) {
    super(message)
    this.status = status
    this.details = details
  }
}

let onUnauthorized: () => void = () => {}
export const setUnauthorizedHandler = (fn: () => void) => { onUnauthorized = fn }
export const getToken = () => localStorage.getItem('token')
export const setToken = (t: string | null) => (t ? localStorage.setItem('token', t) : localStorage.removeItem('token'))

async function raw(method: string, path: string, body?: unknown, form?: FormData): Promise<Response> {
  const headers: Record<string, string> = {}
  const t = getToken()
  if (t) headers.Authorization = 'Bearer ' + t
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  const res = await fetch(BASE + path, { method, headers, body: form ?? (body !== undefined ? JSON.stringify(body) : undefined) })
  if (!res.ok) {
    let msg = res.statusText, details: Record<string, string> | undefined
    try {
      const j = await res.json()
      msg = j.error?.message ?? msg
      details = j.error?.details
    } catch { /* non-JSON error */ }
    if (res.status === 401 && t && !path.startsWith('/api/auth/login')) onUnauthorized()
    throw new ApiError(res.status, msg, details)
  }
  return res
}

async function call<T>(method: string, path: string, body?: unknown, form?: FormData): Promise<T> {
  const res = await raw(method, path, body, form)
  return (await res.json()) as T
}

export const qs = (params: Record<string, string | number | undefined | null>) => {
  const u = new URLSearchParams()
  Object.entries(params).forEach(([k, v]) => { if (v !== undefined && v !== null && v !== '') u.set(k, String(v)) })
  const s = u.toString()
  return s ? '?' + s : ''
}

export const api = {
  login: (email: string, password: string) =>
    call<{ data: { token: string; user: User } }>('POST', '/api/auth/login', { email, password }).then(r => r.data),
  me: () => call<{ data: User }>('GET', '/api/auth/me').then(r => r.data),
  changePassword: (current_password: string, new_password: string) => call('PUT', '/api/auth/change-password', { current_password, new_password }),
  updateProfile: (b: Partial<Pick<User, 'name' | 'phone' | 'designation'>>) => call<{ data: User }>('PUT', '/api/users/profile', b).then(r => r.data),
  departments: () => call<{ data: Department[] }>('GET', '/api/departments').then(r => r.data),

  createTicket: (b: { category: string; subject: string; description: string; priority: string }) =>
    call<{ data: Ticket }>('POST', '/api/tickets', b).then(r => r.data),
  myTickets: (p: Record<string, string | number | undefined>) => call<Page<Ticket>>('GET', '/api/tickets/my' + qs(p)),
  ticket: (id: number | string) => call<{ data: Ticket }>('GET', `/api/tickets/${id}`).then(r => r.data),
  updateTicket: (id: number, b: Record<string, string>) => call<{ data: Ticket }>('PUT', `/api/tickets/${id}`, b).then(r => r.data),
  cancelTicket: (id: number, reason?: string) => call<{ data: Ticket }>('PUT', `/api/tickets/${id}/cancel`, { reason }).then(r => r.data),
  comments: (id: number | string) => call<{ data: Comment[] }>('GET', `/api/tickets/${id}/comments`).then(r => r.data),
  addComment: (id: number, comment: string, is_internal: boolean) => call<{ data: Comment }>('POST', `/api/tickets/${id}/comments`, { comment, is_internal }),
  history: (id: number | string) => call<{ data: History[] }>('GET', `/api/tickets/${id}/history`).then(r => r.data),
  attachments: (id: number | string) => call<{ data: Attachment[] }>('GET', `/api/tickets/${id}/attachments`).then(r => r.data),
  upload: (id: number, file: File) => { const f = new FormData(); f.append('file', file); return call('POST', `/api/tickets/${id}/attachments`, undefined, f) },
  download: async (ticketId: number, a: Attachment) => {
    const res = await raw('GET', `/api/tickets/${ticketId}/attachments/${a.id}/download`)
    const url = URL.createObjectURL(await res.blob())
    const el = document.createElement('a')
    el.href = url; el.download = a.file_name; el.click()
    URL.revokeObjectURL(url)
  },

  createFeedback: (b: { type: string; subject: string; message: string }) => call('POST', '/api/feedback', b),
  myFeedback: (p: Record<string, string | number | undefined>) => call<Page<Feedback>>('GET', '/api/feedback/my' + qs(p)),
  dashboard: () => call<{ data: Record<string, any> }>('GET', '/api/dashboard').then(r => r.data), // eslint-disable-line @typescript-eslint/no-explicit-any
  notifications: (p: Record<string, string | number | undefined> = {}) => call<Page<Notification>>('GET', '/api/notifications' + qs(p)),
  markRead: (id: number) => call('PUT', `/api/notifications/${id}/read`),
  markAllRead: () => call('PUT', '/api/notifications/read-all'),

  adminTickets: (p: Record<string, string | number | undefined>) => call<Page<Ticket>>('GET', '/api/admin/tickets' + qs(p)),
  assign: (id: number, assigned_to: number, note?: string) => call('PUT', `/api/admin/tickets/${id}/assign`, { assigned_to, note }),
  setStatus: (id: number, status: string, note?: string) => call('PUT', `/api/admin/tickets/${id}/status`, { status, note }),
  setPriority: (id: number, priority: string, note?: string) => call('PUT', `/api/admin/tickets/${id}/priority`, { priority, note }),
  assignees: () => call<{ data: User[] }>('GET', '/api/admin/assignees').then(r => r.data),
  adminUsers: (p: Record<string, string | number | undefined>) => call<Page<User>>('GET', '/api/admin/users' + qs(p)),
  createUser: (b: Record<string, unknown>) => call('POST', '/api/admin/users', b),
  updateUser: (id: number, b: Record<string, unknown>) => call('PUT', `/api/admin/users/${id}`, b),
  adminFeedback: (p: Record<string, string | number | undefined>) => call<Page<Feedback>>('GET', '/api/admin/feedback' + qs(p)),
  setFeedbackStatus: (id: number, status: string) => call('PUT', `/api/admin/feedback/${id}/status`, { status }),
  adminDashboard: () => call<{ data: Record<string, any> }>('GET', '/api/admin/dashboard').then(r => r.data), // eslint-disable-line @typescript-eslint/no-explicit-any
  ticketStats: (days = 30) => call<{ data: Record<string, any> }>('GET', `/api/admin/dashboard/ticket-stats?days=${days}`).then(r => r.data), // eslint-disable-line @typescript-eslint/no-explicit-any
}
