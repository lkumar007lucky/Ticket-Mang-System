import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { ApiError, CATEGORIES, PRIORITIES, api } from '../api'
import { Alert, Field, errMsg } from '../ui'

export default function NewTicket() {
  const nav = useNavigate()
  const [f, setF] = useState({ category: 'IT', subject: '', description: '', priority: 'MEDIUM' })
  const [file, setFile] = useState<File | null>(null)
  const [error, setError] = useState('')
  const [fields, setFields] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)
  const set = (k: string, v: string) => setF(p => ({ ...p, [k]: v }))
  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setBusy(true); setError(''); setFields({})
    try {
      const t = await api.createTicket(f)
      if (file) await api.upload(t.id, file).catch(() => {})
      nav(`/tickets/${t.id}`)
    } catch (err) {
      if (err instanceof ApiError && err.details) setFields(err.details)
      setError(errMsg(err))
    } finally { setBusy(false) }
  }
  return (
    <form onSubmit={submit} className="card mx-auto max-w-2xl space-y-4">
      <h1 className="text-xl font-semibold">Raise a new ticket</h1>
      {error && <Alert>{error}</Alert>}
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Category" error={fields.category}>
          <select className="input" value={f.category} onChange={e => set('category', e.target.value)}>{CATEGORIES.map(c => <option key={c}>{c}</option>)}</select>
        </Field>
        <Field label="Priority" error={fields.priority}>
          <select className="input" value={f.priority} onChange={e => set('priority', e.target.value)}>{PRIORITIES.map(c => <option key={c}>{c}</option>)}</select>
        </Field>
      </div>
      <Field label="Subject" error={fields.subject}><input className="input" maxLength={200} value={f.subject} onChange={e => set('subject', e.target.value)} placeholder="Short summary of the problem" /></Field>
      <Field label="Description" error={fields.description}><textarea className="input min-h-32" maxLength={5000} value={f.description} onChange={e => set('description', e.target.value)} placeholder="What happened? Since when? What have you tried?" /></Field>
      <Field label="Attachment (optional, max 5 MB)"><input type="file" className="text-sm" onChange={e => setFile(e.target.files?.[0] ?? null)} /></Field>
      <div className="flex justify-end gap-2">
        <button type="button" className="btn-secondary" onClick={() => nav(-1)}>Cancel</button>
        <button className="btn" disabled={busy}>{busy ? 'Submitting…' : 'Submit ticket'}</button>
      </div>
    </form>
  )
}
