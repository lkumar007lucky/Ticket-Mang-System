import { useEffect, useState, type ReactNode } from 'react'
import { Link, NavLink, useNavigate } from 'react-router-dom'
import { api, type Notification } from './api'
import { isStaff, useAuth } from './auth'
import { fmt } from './ui'

function Bell() {
  const [open, setOpen] = useState(false)
  const [items, setItems] = useState<Notification[]>([])
  const [unread, setUnread] = useState(0)
  const nav = useNavigate()
  const load = () => api.notifications({ limit: 10 }).then(r => { setItems(r.data); setUnread(r.meta.unread_count ?? 0) }).catch(() => {})
  useEffect(() => { load(); const t = setInterval(load, 30000); return () => clearInterval(t) }, [])
  const click = async (n: Notification) => {
    if (!n.is_read) await api.markRead(n.id).catch(() => {})
    setOpen(false); load()
    if (n.ticket_id) nav(`/tickets/${n.ticket_id}`)
  }
  return (
    <div className="relative">
      <button aria-label="Notifications" className="relative rounded-md p-2 hover:bg-slate-100" onClick={() => { setOpen(o => !o); load() }}>
        <span aria-hidden>🔔</span>
        {unread > 0 && <span className="absolute -right-0.5 -top-0.5 rounded-full bg-red-600 px-1.5 text-[10px] font-bold text-white">{unread}</span>}
      </button>
      {open && (
        <div className="absolute right-0 z-20 mt-2 w-80 rounded-lg border border-slate-200 bg-white shadow-lg">
          <div className="flex items-center justify-between border-b px-3 py-2 text-sm font-medium">
            Notifications
            {unread > 0 && <button className="text-xs text-indigo-600 hover:underline" onClick={async () => { await api.markAllRead(); load() }}>Mark all read</button>}
          </div>
          <ul className="max-h-80 divide-y overflow-auto">
            {items.length === 0 && <li className="px-3 py-4 text-sm text-slate-500">Nothing yet.</li>}
            {items.map(n => (
              <li key={n.id}>
                <button onClick={() => click(n)} className={`block w-full px-3 py-2 text-left text-sm hover:bg-slate-50 ${n.is_read ? 'text-slate-500' : 'font-medium'}`}>
                  {n.message}<div className="text-xs font-normal text-slate-400">{fmt(n.created_at)}</div>
                </button>
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  )
}

export default function Layout({ children }: { children: ReactNode }) {
  const { user, logout } = useAuth()
  const staff = isStaff(user)
  const link = ({ isActive }: { isActive: boolean }) =>
    `block rounded-md px-3 py-2 text-sm ${isActive ? 'bg-indigo-50 font-medium text-indigo-700' : 'text-slate-600 hover:bg-slate-100'}`
  return (
    <div className="flex min-h-screen">
      <aside className="hidden w-56 shrink-0 border-r border-slate-200 bg-white p-4 md:block">
        <Link to="/" className="mb-6 block text-lg font-semibold text-indigo-700">Support Portal</Link>
        <nav className="space-y-1">
          {staff ? (
            <>
              <div className="px-3 pb-1 pt-2 text-xs uppercase text-slate-400">Staff</div>
              <NavLink end to="/admin" className={link}>Dashboard</NavLink>
              <NavLink to="/admin/tickets" className={link}>All tickets</NavLink>
              <NavLink to="/admin/feedback" className={link}>Feedback</NavLink>
              {user?.role === 'ADMIN' && <NavLink to="/admin/users" className={link}>Users</NavLink>}
              <div className="px-3 pb-1 pt-4 text-xs uppercase text-slate-400">Me</div>
            </>
          ) : (
            <NavLink end to="/" className={link}>Dashboard</NavLink>
          )}
          <NavLink end to="/tickets" className={link}>My tickets</NavLink>
          <NavLink to="/tickets/new" className={link}>New ticket</NavLink>
          <NavLink to="/feedback" className={link}>Feedback</NavLink>
          <NavLink to="/profile" className={link}>Profile</NavLink>
        </nav>
      </aside>
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="flex items-center justify-between border-b border-slate-200 bg-white px-4 py-2">
          <Link to="/" className="font-semibold text-indigo-700 md:hidden">Support Portal</Link>
          <span className="hidden md:block" />
          <div className="flex items-center gap-3">
            <Bell />
            <div className="text-right text-sm leading-tight">
              <div className="font-medium">{user?.name}</div>
              <div className="text-xs text-slate-500">{user?.role}</div>
            </div>
            <button className="btn-secondary" onClick={logout}>Sign out</button>
          </div>
        </header>
        <main className="mx-auto w-full max-w-6xl flex-1 p-4 md:p-6">{children}</main>
      </div>
    </div>
  )
}
