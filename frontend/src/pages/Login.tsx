import { useState, type FormEvent } from 'react'
import { Navigate, useNavigate } from 'react-router-dom'
import { useAuth } from '../auth'
import { Alert, errMsg } from '../ui'

export default function Login() {
  const { user, login } = useAuth()
  const nav = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  if (user) return <Navigate to="/" replace />
  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setBusy(true); setError('')
    try { await login(email, password); nav('/') } catch (err) { setError(errMsg(err)) } finally { setBusy(false) }
  }
  return (
    <div className="flex min-h-screen items-center justify-center p-4">
      <form onSubmit={submit} className="card w-full max-w-sm space-y-4">
        <div>
          <h1 className="text-xl font-semibold text-indigo-700">Employee Support Portal</h1>
          <p className="text-sm text-slate-500">Sign in with your work email or employee ID.</p>
        </div>
        {error && <Alert>{error}</Alert>}
        <div><label className="label" htmlFor="email">Email or employee ID</label>
          <input id="email" className="input" autoFocus value={email} onChange={e => setEmail(e.target.value)} autoComplete="username" /></div>
        <div><label className="label" htmlFor="password">Password</label>
          <input id="password" type="password" className="input" value={password} onChange={e => setPassword(e.target.value)} autoComplete="current-password" /></div>
        <button className="btn w-full" disabled={busy || !email || !password}>{busy ? 'Signing in…' : 'Sign in'}</button>
      </form>
    </div>
  )
}
