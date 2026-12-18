import { useState } from 'react'
import { Link } from 'react-router-dom'
import { api, STATUSES } from '../api'
import { Alert, Badge, Pager, Spinner, fmt, useDebounced, useLoad } from '../ui'

export default function MyTickets() {
  const [status, setStatus] = useState('')
  const [search, setSearch] = useState('')
  const [page, setPage] = useState(1)
  const q = useDebounced(search)
  const { data, error, loading } = useLoad(() => api.myTickets({ status, search: q, page, limit: 10 }), [status, q, page])
  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">My tickets</h1>
        <Link to="/tickets/new" className="btn">New ticket</Link>
      </div>
      <div className="card flex flex-wrap gap-3">
        <input className="input max-w-xs" placeholder="Search subject or number…" value={search} onChange={e => { setSearch(e.target.value); setPage(1) }} />
        <select className="input max-w-[11rem]" aria-label="Status filter" value={status} onChange={e => { setStatus(e.target.value); setPage(1) }}>
          <option value="">All statuses</option>{STATUSES.map(s => <option key={s}>{s}</option>)}
        </select>
      </div>
      {error && <Alert>{error}</Alert>}
      <div className="card overflow-x-auto p-0">
        {loading && !data ? <Spinner /> : (
          <table className="w-full">
            <thead className="bg-slate-50"><tr><th className="th">#</th><th className="th">Subject</th><th className="th">Category</th><th className="th">Priority</th><th className="th">Status</th><th className="th">Assigned</th><th className="th">Created</th></tr></thead>
            <tbody className="divide-y">
              {data?.data.map(t => (
                <tr key={t.id} className="hover:bg-slate-50">
                  <td className="td whitespace-nowrap">{t.ticket_number}</td>
                  <td className="td"><Link className="text-indigo-700 hover:underline" to={`/tickets/${t.id}`}>{t.subject}</Link></td>
                  <td className="td">{t.category}</td><td className="td"><Badge value={t.priority} /></td><td className="td"><Badge value={t.status} /></td>
                  <td className="td">{t.assigned_to_name ?? '—'}</td><td className="td whitespace-nowrap">{fmt(t.created_at)}</td>
                </tr>
              ))}
              {data?.data.length === 0 && <tr><td colSpan={7} className="td text-center text-slate-500">No tickets found.</td></tr>}
            </tbody>
          </table>
        )}
      </div>
      {data && <Pager meta={data.meta} onPage={setPage} />}
    </div>
  )
}
