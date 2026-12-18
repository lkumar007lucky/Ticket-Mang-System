import { useState } from 'react'
import { Link } from 'react-router-dom'
import { CATEGORIES, PRIORITIES, STATUSES, api } from '../api'
import { Alert, Badge, Pager, Spinner, errMsg, fmt, useDebounced, useLoad } from '../ui'

export default function AdminTickets() {
  const [f, setF] = useState({ status: '', priority: '', category: '', assigned_to: '', search: '', sort: '-created_at' })
  const [page, setPage] = useState(1)
  const [err, setErr] = useState('')
  const q = useDebounced(f.search)
  const list = useLoad(() => api.adminTickets({ ...f, search: q, page, limit: 15 }), [f.status, f.priority, f.category, f.assigned_to, q, f.sort, page])
  const staff = useLoad(() => api.assignees(), [])
  const set = (k: string, v: string) => { setF(p => ({ ...p, [k]: v })); setPage(1) }
  const sortBy = (field: string) => set('sort', f.sort === field ? '-' + field : field)
  const arrow = (field: string) => (f.sort === field ? ' ▲' : f.sort === '-' + field ? ' ▼' : '')
  const quick = async (fn: () => Promise<unknown>) => { setErr(''); try { await fn(); list.reload() } catch (e) { setErr(errMsg(e)) } }
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-semibold">All tickets</h1>
      <div className="card grid gap-3 sm:grid-cols-3 lg:grid-cols-6">
        <input className="input lg:col-span-2" placeholder="Search subject, number, requester…" aria-label="Search" value={f.search} onChange={e => set('search', e.target.value)} />
        <select className="input" aria-label="Status filter" value={f.status} onChange={e => set('status', e.target.value)}><option value="">All statuses</option>{STATUSES.map(s => <option key={s}>{s}</option>)}</select>
        <select className="input" aria-label="Priority filter" value={f.priority} onChange={e => set('priority', e.target.value)}><option value="">All priorities</option>{PRIORITIES.map(s => <option key={s}>{s}</option>)}</select>
        <select className="input" aria-label="Category filter" value={f.category} onChange={e => set('category', e.target.value)}><option value="">All categories</option>{CATEGORIES.map(s => <option key={s}>{s}</option>)}</select>
        <select className="input" aria-label="Assignee filter" value={f.assigned_to} onChange={e => set('assigned_to', e.target.value)}>
          <option value="">Anyone</option><option value="unassigned">Unassigned</option><option value="me">Assigned to me</option>
          {staff.data?.map(a => <option key={a.id} value={a.id}>{a.name}</option>)}
        </select>
      </div>
      {(err || list.error) && <Alert>{err || list.error}</Alert>}
      <div className="card overflow-x-auto p-0">
        {list.loading && !list.data ? <Spinner /> : (
          <table className="w-full">
            <thead className="bg-slate-50"><tr>
              <th className="th cursor-pointer" onClick={() => sortBy('ticket_number')}>#{arrow('ticket_number')}</th><th className="th">Subject</th><th className="th">Requester</th><th className="th">Category</th>
              <th className="th cursor-pointer" onClick={() => sortBy('priority')}>Priority{arrow('priority')}</th>
              <th className="th cursor-pointer" onClick={() => sortBy('status')}>Status{arrow('status')}</th><th className="th">Assigned to</th>
              <th className="th cursor-pointer" onClick={() => sortBy('created_at')}>Created{arrow('created_at')}</th></tr></thead>
            <tbody className="divide-y">
              {list.data?.data.map(t => (
                <tr key={t.id} className="hover:bg-slate-50">
                  <td className="td whitespace-nowrap">{t.ticket_number}</td>
                  <td className="td"><Link className="text-indigo-700 hover:underline" to={`/tickets/${t.id}`}>{t.subject}</Link></td>
                  <td className="td">{t.created_by_name}</td><td className="td">{t.category}</td>
                  <td className="td"><Badge value={t.priority} /></td><td className="td"><Badge value={t.status} /></td>
                  <td className="td">
                    {['OPEN', 'ASSIGNED', 'IN_PROGRESS'].includes(t.status) ? (
                      <select className="input py-1" aria-label={`Assign ${t.ticket_number}`} value={t.assigned_to ?? ''} onChange={e => e.target.value && quick(() => api.assign(t.id, Number(e.target.value)))}>
                        <option value="">Unassigned</option>{staff.data?.map(a => <option key={a.id} value={a.id}>{a.name}</option>)}
                      </select>
                    ) : (t.assigned_to_name ?? '—')}
                  </td>
                  <td className="td whitespace-nowrap">{fmt(t.created_at)}</td>
                </tr>
              ))}
              {list.data?.data.length === 0 && <tr><td colSpan={8} className="td text-center text-slate-500">No tickets match these filters.</td></tr>}
            </tbody>
          </table>
        )}
      </div>
      {list.data && <Pager meta={list.data.meta} onPage={setPage} />}
    </div>
  )
}
