import { Link } from 'react-router-dom'
import { api, type Ticket } from '../api'
import { Alert, Badge, Bar, Spinner, Stat, fmt, useLoad } from '../ui'

type C = { key: string; count: number }
type Day = { day: string; created: number; resolved: number }
type Load = { user_id: number; name: string; active: number; resolved: number }

export default function AdminDashboard() {
  const d = useLoad(() => api.adminDashboard(), [])
  const s = useLoad(() => api.ticketStats(14), [])
  if (d.loading && !d.data) return <Spinner />
  if (d.error || !d.data) return <Alert>{d.error}</Alert>
  const x = d.data
  const byStatus = x.by_status as C[], byPri = x.by_priority as C[]
  const maxS = Math.max(1, ...byStatus.map(c => c.count)), maxP = Math.max(1, ...byPri.map(c => c.count))
  const daily = (s.data?.daily ?? []) as Day[]
  const maxD = Math.max(1, ...daily.flatMap(v => [v.created, v.resolved]))
  const load = (s.data?.workload ?? []) as Load[]
  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">Support dashboard</h1>
      <div className="grid grid-cols-2 gap-4 md:grid-cols-4">
        <Stat label="Total tickets" value={x.total_tickets} />
        <Stat label="Unassigned (active)" value={x.unassigned_active} tone="text-amber-600" />
        <Stat label="Critical (active)" value={x.critical_active} tone="text-red-600" />
        <Stat label="Assigned to me" value={x.assigned_to_me} />
        <Stat label="Created today" value={x.created_today} />
        <Stat label="Resolved (7 days)" value={x.resolved_last_7_days} tone="text-green-600" />
        <Stat label="Avg resolution (h)" value={x.avg_resolution_hours == null ? '—' : Number(x.avg_resolution_hours).toFixed(1)} />
        <Stat label="New feedback" value={x.new_feedback} />
      </div>
      <div className="grid gap-4 lg:grid-cols-2">
        <div className="card space-y-2"><h2 className="font-medium">By status</h2>{byStatus.map(c => <Bar key={c.key} label={c.key} value={c.count} max={maxS} />)}</div>
        <div className="card space-y-2"><h2 className="font-medium">By priority</h2>{byPri.map(c => <Bar key={c.key} label={c.key} value={c.count} max={maxP} color="bg-orange-500" />)}</div>
      </div>
      <div className="grid gap-4 lg:grid-cols-2">
        <div className="card">
          <h2 className="mb-1 font-medium">Last 14 days</h2>
          <div className="mb-2 flex gap-4 text-xs text-slate-500"><span><i className="mr-1 inline-block h-2 w-2 bg-indigo-500" />Created</span><span><i className="mr-1 inline-block h-2 w-2 bg-green-500" />Resolved</span></div>
          <div className="flex h-36 items-end gap-1" role="img" aria-label="Tickets created and resolved per day">
            {daily.map(v => (
              <div key={v.day} className="flex flex-1 flex-col items-center justify-end gap-0.5" title={`${v.day}: ${v.created} created, ${v.resolved} resolved`}>
                <div className="flex w-full items-end gap-px" style={{ height: '120px' }}>
                  <div className="flex-1 bg-indigo-500" style={{ height: `${(v.created / maxD) * 100}%` }} />
                  <div className="flex-1 bg-green-500" style={{ height: `${(v.resolved / maxD) * 100}%` }} />
                </div>
                <span className="text-[9px] text-slate-400">{v.day.slice(8)}</span>
              </div>
            ))}
          </div>
        </div>
        <div className="card">
          <h2 className="mb-2 font-medium">Staff workload</h2>
          <table className="w-full"><thead><tr><th className="th">Name</th><th className="th">Active</th><th className="th">Resolved</th></tr></thead>
            <tbody className="divide-y">{load.map(l => <tr key={l.user_id}><td className="td">{l.name}</td><td className="td">{l.active}</td><td className="td">{l.resolved}</td></tr>)}</tbody></table>
        </div>
      </div>
      <div className="card">
        <div className="mb-3 flex items-center justify-between"><h2 className="font-medium">Latest tickets</h2><Link to="/admin/tickets" className="text-sm text-indigo-700 hover:underline">View all</Link></div>
        <table className="w-full"><thead><tr><th className="th">#</th><th className="th">Subject</th><th className="th">Priority</th><th className="th">Status</th><th className="th">Created</th></tr></thead>
          <tbody className="divide-y">{(x.recent_tickets as Ticket[]).map(t => (
            <tr key={t.id}><td className="td">{t.ticket_number}</td><td className="td"><Link className="text-indigo-700 hover:underline" to={`/tickets/${t.id}`}>{t.subject}</Link></td>
              <td className="td"><Badge value={t.priority} /></td><td className="td"><Badge value={t.status} /></td><td className="td">{fmt(t.created_at)}</td></tr>))}</tbody></table>
      </div>
    </div>
  )
}
