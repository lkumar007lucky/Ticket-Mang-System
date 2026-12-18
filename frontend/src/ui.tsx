import { useEffect, useState, type ReactNode } from 'react'
import { ApiError, type Meta } from './api'

const BADGE: Record<string, string> = {
  OPEN: 'bg-blue-100 text-blue-800', ASSIGNED: 'bg-indigo-100 text-indigo-800', IN_PROGRESS: 'bg-amber-100 text-amber-800',
  RESOLVED: 'bg-green-100 text-green-800', CLOSED: 'bg-slate-200 text-slate-700', CANCELLED: 'bg-slate-100 text-slate-500',
  LOW: 'bg-slate-100 text-slate-700', MEDIUM: 'bg-sky-100 text-sky-800', HIGH: 'bg-orange-100 text-orange-800', CRITICAL: 'bg-red-100 text-red-800',
  NEW: 'bg-blue-100 text-blue-800', REVIEWED: 'bg-amber-100 text-amber-800', ACTIONED: 'bg-green-100 text-green-800', ARCHIVED: 'bg-slate-200 text-slate-600',
}
export const Badge = ({ value }: { value: string }) => (
  <span className={`inline-block whitespace-nowrap rounded-full px-2 py-0.5 text-xs font-medium ${BADGE[value] ?? 'bg-slate-100 text-slate-700'}`}>{value.replace('_', ' ')}</span>
)

export const fmt = (s: string | null) => (s ? new Date(s).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' }) : '—')

export const Alert = ({ kind = 'error', children }: { kind?: 'error' | 'success'; children: ReactNode }) => (
  <div role={kind === 'error' ? 'alert' : 'status'} className={`rounded-md border px-3 py-2 text-sm ${kind === 'error' ? 'border-red-200 bg-red-50 text-red-700' : 'border-green-200 bg-green-50 text-green-700'}`}>{children}</div>
)

export const errMsg = (e: unknown) => {
  if (e instanceof ApiError) {
    const d = e.details ? ' ' + Object.values(e.details).join('; ') : ''
    return e.message + (e.details ? ':' + d : '')
  }
  return e instanceof Error ? e.message : 'Something went wrong'
}

export const Spinner = () => <div className="py-8 text-center text-sm text-slate-500">Loading…</div>

export const Field = ({ label, error, children }: { label: string; error?: string; children: ReactNode }) => (
  <div>
    <label className="label">{label}</label>
    {children}
    {error && <p className="mt-1 text-xs text-red-600">{error}</p>}
  </div>
)

export function Pager({ meta, onPage }: { meta: Meta; onPage: (p: number) => void }) {
  if (meta.total === 0) return null
  const from = (meta.page - 1) * meta.limit + 1
  const to = Math.min(meta.page * meta.limit, meta.total)
  return (
    <div className="flex items-center justify-between pt-3 text-sm text-slate-600">
      <span>{from}–{to} of {meta.total}</span>
      <div className="flex items-center gap-2">
        <button className="btn-secondary" disabled={meta.page <= 1} onClick={() => onPage(meta.page - 1)}>Previous</button>
        <span>Page {meta.page} / {meta.total_pages}</span>
        <button className="btn-secondary" disabled={meta.page >= meta.total_pages} onClick={() => onPage(meta.page + 1)}>Next</button>
      </div>
    </div>
  )
}

export function useDebounced<T>(v: T, ms = 350) {
  const [d, setD] = useState(v)
  useEffect(() => { const t = setTimeout(() => setD(v), ms); return () => clearTimeout(t) }, [v, ms])
  return d
}

/** Run an async loader whenever deps change; exposes data/error/loading/reload. */
export function useLoad<T>(fn: () => Promise<T>, deps: unknown[]) {
  const [data, setData] = useState<T | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [tick, setTick] = useState(0)
  useEffect(() => {
    let live = true
    setLoading(true)
    fn().then(d => { if (live) { setData(d); setError('') } }).catch(e => { if (live) setError(errMsg(e)) }).finally(() => { if (live) setLoading(false) })
    return () => { live = false }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, tick])
  return { data, error, loading, reload: () => setTick(t => t + 1) }
}

export const Bar = ({ label, value, max, color = 'bg-indigo-500' }: { label: string; value: number; max: number; color?: string }) => (
  <div className="flex items-center gap-2 text-sm">
    <span className="w-24 shrink-0 text-slate-600">{label.replace('_', ' ')}</span>
    <div className="h-3 flex-1 rounded bg-slate-100"><div className={`h-3 rounded ${color}`} style={{ width: `${max ? (value / max) * 100 : 0}%` }} /></div>
    <span className="w-8 text-right tabular-nums">{value}</span>
  </div>
)

export const Stat = ({ label, value, tone = '' }: { label: string; value: ReactNode; tone?: string }) => (
  <div className="card"><div className="text-xs uppercase tracking-wide text-slate-500">{label}</div><div className={`mt-1 text-3xl font-semibold ${tone}`}>{value}</div></div>
)
