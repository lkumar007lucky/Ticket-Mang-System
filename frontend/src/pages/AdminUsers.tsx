import { useState, type FormEvent } from 'react'
import { type User, api } from '../api'
import { useAuth } from '../auth'
import { Alert, Field, Pager, Spinner, errMsg, useDebounced, useLoad } from '../ui'

export default function AdminUsers() {
  const { user: me } = useAuth()
  const [search, setSearch] = useState(''); const [role, setRole] = useState(''); const [page, setPage] = useState(1)
  const q = useDebounced(search)
  const list = useLoad(() => api.adminUsers({ search: q, role, page, limit: 15 }), [q, role, page])
  const depts = useLoad(() => api.departments(), [])
  const [err, setErr] = useState(''); const [ok, setOk] = useState('')
  const [form, setForm] = useState({ employee_id: '', name: '', email: '', password: '', role: 'EMPLOYEE', department_id: '' })
  const [show, setShow] = useState(false)
  const act = async (fn: () => Promise<unknown>, msg: string) => { setErr(''); setOk(''); try { await fn(); setOk(msg); list.reload() } catch (e) { setErr(errMsg(e)) } }
  const create = async (e: FormEvent) => {
    e.preventDefault()
    await act(async () => {
      await api.createUser({ ...form, department_id: form.department_id ? Number(form.department_id) : undefined })
      setForm({ employee_id: '', name: '', email: '', password: '', role: 'EMPLOYEE', department_id: '' }); setShow(false)
    }, 'User created')
  }
  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between"><h1 className="text-2xl font-semibold">Users</h1><button className="btn" onClick={() => setShow(s => !s)}>{show ? 'Close' : 'Add user'}</button></div>
      {err && <Alert>{err}</Alert>}{ok && <Alert kind="success">{ok}</Alert>}
      {show && (
        <form onSubmit={create} className="card grid gap-3 sm:grid-cols-3">
          <Field label="Employee ID"><input className="input" value={form.employee_id} onChange={e => setForm({ ...form, employee_id: e.target.value })} /></Field>
          <Field label="Name"><input className="input" value={form.name} onChange={e => setForm({ ...form, name: e.target.value })} /></Field>
          <Field label="Email"><input className="input" type="email" value={form.email} onChange={e => setForm({ ...form, email: e.target.value })} /></Field>
          <Field label="Temporary password"><input className="input" type="text" autoComplete="off" value={form.password} onChange={e => setForm({ ...form, password: e.target.value })} /></Field>
          <Field label="Role"><select className="input" value={form.role} onChange={e => setForm({ ...form, role: e.target.value })}><option>EMPLOYEE</option><option>SUPPORT</option><option>ADMIN</option></select></Field>
          <Field label="Department"><select className="input" value={form.department_id} onChange={e => setForm({ ...form, department_id: e.target.value })}><option value="">—</option>{depts.data?.map(d => <option key={d.id} value={d.id}>{d.name}</option>)}</select></Field>
          <div className="sm:col-span-3"><button className="btn">Create user</button></div>
        </form>
      )}
      <div className="card flex flex-wrap gap-3">
        <input className="input max-w-xs" placeholder="Search name, email, ID…" value={search} onChange={e => { setSearch(e.target.value); setPage(1) }} />
        <select className="input max-w-[10rem]" aria-label="Role filter" value={role} onChange={e => { setRole(e.target.value); setPage(1) }}><option value="">All roles</option><option>EMPLOYEE</option><option>SUPPORT</option><option>ADMIN</option></select>
      </div>
      <div className="card overflow-x-auto p-0">
        {list.loading && !list.data ? <Spinner /> : (
          <table className="w-full">
            <thead className="bg-slate-50"><tr><th className="th">ID</th><th className="th">Name</th><th className="th">Email</th><th className="th">Department</th><th className="th">Role</th><th className="th">Active</th></tr></thead>
            <tbody className="divide-y">
              {list.data?.data.map((u: User) => (
                <tr key={u.id} className={u.is_active ? '' : 'bg-slate-50 text-slate-400'}>
                  <td className="td">{u.employee_id}</td><td className="td">{u.name}</td><td className="td">{u.email}</td><td className="td">{u.department_name ?? '—'}</td>
                  <td className="td">
                    <select className="input py-1" aria-label={`Role of ${u.name}`} disabled={u.id === me?.id} value={u.role} onChange={e => act(() => api.updateUser(u.id, { role: e.target.value }), 'Role updated')}>
                      <option>EMPLOYEE</option><option>SUPPORT</option><option>ADMIN</option>
                    </select>
                  </td>
                  <td className="td"><input type="checkbox" aria-label={`Active ${u.name}`} disabled={u.id === me?.id} checked={u.is_active} onChange={e => act(() => api.updateUser(u.id, { is_active: e.target.checked }), e.target.checked ? 'User activated' : 'User deactivated')} /></td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
      {list.data && <Pager meta={list.data.meta} onPage={setPage} />}
    </div>
  )
}
