import { Link } from 'react-router-dom'
import { api, type Ticket } from '../api'
import { useAuth } from '../auth'
import { Alert, Badge, Spinner, Stat, fmt, useLoad } from '../ui'

export default function Dashboard() {
  const { user } = useAuth()
  const { data, error, loading } = useLoad(() => api.dashboard(), [])
  if (loading) return <Spinner />
  if (error || !data) return <Alert>{error}</Alert>
  const recent = data.recent_tickets as Ticket[]
  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Hello, {user?.name.split(' ')[0]}</h1>
        <Link to="/tickets/new" className="btn">Raise a ticket</Link>
      </div>
      <div className="grid grid-cols-2 gap-4 md:grid-cols-4">
        <Stat label="Total tickets" value={data.total_tickets} />
        <Stat label="Active" value={data.active_tickets} tone="text-amber-600" />
        {(data.by_status as { key: string; count: number }[]).filter(s => ['RESOLVED', 'CLOSED'].includes(s.key)).slice(0, 1).map(s => <Stat key={s.key} label={s.key} value={s.count} tone="text-green-600" />)}
        <Stat label="Feedback sent" value={data.feedback_submitted} />
      </div>
      <div className="card">
        <h2 className="mb-3 font-medium">Recent tickets</h2>
        {recent.length === 0 ? <p className="text-sm text-slate-500">No tickets yet.</p> : (
          <table className="w-full"><thead><tr><th className="th">#</th><th className="th">Subject</th><th className="th">Status</th><th className="th">Created</th></tr></thead>
            <tbody className="divide-y">{recent.map(t => (
              <tr key={t.id}><td className="td">{t.ticket_number}</td><td className="td"><Link className="text-indigo-700 hover:underline" to={`/tickets/${t.id}`}>{t.subject}</Link></td>
                <td className="td"><Badge value={t.status} /></td><td className="td">{fmt(t.created_at)}</td></tr>))}</tbody></table>
        )}
      </div>
    </div>
  )
}
