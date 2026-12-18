import { useState, type FormEvent } from 'react'
import { api } from '../api'
import { useAuth } from '../auth'
import { Alert, Field, errMsg } from '../ui'

export default function Profile() {
  const { user, refresh } = useAuth()
  const [p, setP] = useState({ name: user?.name ?? '', phone: user?.phone ?? '', designation: user?.designation ?? '' })
  const [pw, setPw] = useState({ current: '', next: '' })
  const [msg, setMsg] = useState(''); const [err, setErr] = useState('')
  const [pmsg, setPmsg] = useState(''); const [perr, setPerr] = useState('')
  const save = async (e: FormEvent) => {
    e.preventDefault(); setMsg(''); setErr('')
    try { await api.updateProfile(p); await refresh(); setMsg('Profile updated') } catch (x) { setErr(errMsg(x)) }
  }
  const change = async (e: FormEvent) => {
    e.preventDefault(); setPmsg(''); setPerr('')
    try { await api.changePassword(pw.current, pw.next); setPw({ current: '', next: '' }); setPmsg('Password changed') } catch (x) { setPerr(errMsg(x)) }
  }
  return (
    <div className="grid gap-6 lg:grid-cols-2">
      <form onSubmit={save} className="card space-y-4">
        <h1 className="text-xl font-semibold">My profile</h1>
        {msg && <Alert kind="success">{msg}</Alert>}{err && <Alert>{err}</Alert>}
        <dl className="grid grid-cols-2 gap-2 text-sm text-slate-600">
          <div><dt className="text-xs uppercase text-slate-400">Employee ID</dt><dd>{user?.employee_id}</dd></div>
          <div><dt className="text-xs uppercase text-slate-400">Email</dt><dd>{user?.email}</dd></div>
          <div><dt className="text-xs uppercase text-slate-400">Department</dt><dd>{user?.department_name ?? '—'}</dd></div>
          <div><dt className="text-xs uppercase text-slate-400">Role</dt><dd>{user?.role}</dd></div>
        </dl>
        <Field label="Name"><input className="input" value={p.name} onChange={e => setP({ ...p, name: e.target.value })} /></Field>
        <Field label="Phone"><input className="input" value={p.phone} onChange={e => setP({ ...p, phone: e.target.value })} /></Field>
        <Field label="Designation"><input className="input" value={p.designation} onChange={e => setP({ ...p, designation: e.target.value })} /></Field>
        <button className="btn">Save profile</button>
      </form>
      <form onSubmit={change} className="card h-fit space-y-4">
        <h2 className="text-xl font-semibold">Change password</h2>
        {pmsg && <Alert kind="success">{pmsg}</Alert>}{perr && <Alert>{perr}</Alert>}
        <Field label="Current password"><input type="password" className="input" autoComplete="current-password" value={pw.current} onChange={e => setPw({ ...pw, current: e.target.value })} /></Field>
        <Field label="New password (8+ chars, upper, lower, digit)"><input type="password" className="input" autoComplete="new-password" value={pw.next} onChange={e => setPw({ ...pw, next: e.target.value })} /></Field>
        <button className="btn" disabled={!pw.current || !pw.next}>Change password</button>
      </form>
    </div>
  )
}
