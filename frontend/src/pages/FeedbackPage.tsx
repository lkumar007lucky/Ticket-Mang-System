import { useState, type FormEvent } from 'react'
import { ApiError, FEEDBACK_TYPES, api } from '../api'
import { Alert, Badge, Field, Pager, errMsg, fmt, useLoad } from '../ui'

export default function FeedbackPage() {
  const [page, setPage] = useState(1)
  const list = useLoad(() => api.myFeedback({ page, limit: 5 }), [page])
  const [f, setF] = useState({ type: 'FEEDBACK', subject: '', message: '' })
  const [error, setError] = useState('')
  const [ok, setOk] = useState(false)
  const [fields, setFields] = useState<Record<string, string>>({})
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setError(''); setOk(false); setFields({})
    try { await api.createFeedback(f); setOk(true); setF({ type: 'FEEDBACK', subject: '', message: '' }); setPage(1); list.reload() }
    catch (err) { if (err instanceof ApiError && err.details) setFields(err.details); setError(errMsg(err)) }
  }
  return (
    <div className="grid gap-6 lg:grid-cols-2">
      <form onSubmit={submit} className="card space-y-4">
        <h1 className="text-xl font-semibold">Share feedback or a suggestion</h1>
        {error && <Alert>{error}</Alert>}
        {ok && <Alert kind="success">Thanks! Your feedback was submitted.</Alert>}
        <Field label="Type" error={fields.type}><select className="input" value={f.type} onChange={e => setF({ ...f, type: e.target.value })}>{FEEDBACK_TYPES.map(t => <option key={t}>{t}</option>)}</select></Field>
        <Field label="Subject" error={fields.subject}><input className="input" value={f.subject} onChange={e => setF({ ...f, subject: e.target.value })} /></Field>
        <Field label="Message" error={fields.message}><textarea className="input min-h-32" value={f.message} onChange={e => setF({ ...f, message: e.target.value })} /></Field>
        <button className="btn">Submit</button>
      </form>
      <div className="card">
        <h2 className="mb-3 font-medium">My submissions</h2>
        {list.data?.data.length === 0 && <p className="text-sm text-slate-500">Nothing submitted yet.</p>}
        <ul className="divide-y">{list.data?.data.map(x => (
          <li key={x.id} className="py-3 text-sm">
            <div className="flex items-center justify-between"><span className="font-medium">{x.subject}</span><Badge value={x.status} /></div>
            <div className="text-xs text-slate-500">{x.type} · {fmt(x.created_at)}</div>
            <p className="mt-1 text-slate-600">{x.message}</p>
          </li>))}</ul>
        {list.data && <Pager meta={list.data.meta} onPage={setPage} />}
      </div>
    </div>
  )
}
