import { useState } from 'react'
import { FEEDBACK_STATUSES, FEEDBACK_TYPES, api } from '../api'
import { Alert, Badge, Pager, Spinner, errMsg, fmt, useDebounced, useLoad } from '../ui'

export default function AdminFeedback() {
  const [type, setType] = useState(''); const [status, setStatus] = useState(''); const [search, setSearch] = useState(''); const [page, setPage] = useState(1)
  const [err, setErr] = useState('')
  const q = useDebounced(search)
  const list = useLoad(() => api.adminFeedback({ type, status, search: q, page, limit: 10 }), [type, status, q, page])
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-semibold">Feedback & suggestions</h1>
      <div className="card flex flex-wrap gap-3">
        <input className="input max-w-xs" placeholder="Search…" value={search} onChange={e => { setSearch(e.target.value); setPage(1) }} />
        <select className="input max-w-[11rem]" aria-label="Type filter" value={type} onChange={e => { setType(e.target.value); setPage(1) }}><option value="">All types</option>{FEEDBACK_TYPES.map(t => <option key={t}>{t}</option>)}</select>
        <select className="input max-w-[11rem]" aria-label="Status filter" value={status} onChange={e => { setStatus(e.target.value); setPage(1) }}><option value="">All statuses</option>{FEEDBACK_STATUSES.map(t => <option key={t}>{t}</option>)}</select>
      </div>
      {(err || list.error) && <Alert>{err || list.error}</Alert>}
      {list.loading && !list.data ? <Spinner /> : (
        <ul className="space-y-3">
          {list.data?.data.map(f => (
            <li key={f.id} className="card">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div><span className="font-medium">{f.subject}</span> <span className="text-xs text-slate-500">· {f.type} · {f.created_by_name} · {fmt(f.created_at)}</span></div>
                <div className="flex items-center gap-2"><Badge value={f.status} />
                  <select className="input w-auto py-1" aria-label={`Status of ${f.subject}`} value={f.status} onChange={e => api.setFeedbackStatus(f.id, e.target.value).then(list.reload).catch(x => setErr(errMsg(x)))}>
                    {FEEDBACK_STATUSES.map(s => <option key={s}>{s}</option>)}</select></div>
              </div>
              <p className="mt-2 whitespace-pre-wrap text-sm text-slate-700">{f.message}</p>
            </li>
          ))}
          {list.data?.data.length === 0 && <li className="card text-center text-sm text-slate-500">No feedback found.</li>}
        </ul>
      )}
      {list.data && <Pager meta={list.data.meta} onPage={setPage} />}
    </div>
  )
}
