import { useRef, useState, type FormEvent } from 'react'
import { useParams } from 'react-router-dom'
import { PRIORITIES, api, type Ticket, type User } from '../api'
import { isStaff, useAuth } from '../auth'
import { Alert, Badge, Spinner, errMsg, fmt, useLoad } from '../ui'

// Mirrors the server workflow (the server is the authority). ASSIGNED is reached via the assign control.
const NEXT: Record<string, string[]> = {
  OPEN: ['CANCELLED'], ASSIGNED: ['IN_PROGRESS', 'CANCELLED'], IN_PROGRESS: ['RESOLVED'], RESOLVED: ['CLOSED', 'IN_PROGRESS'], CLOSED: [], CANCELLED: [],
}

function StaffControls({ t, me, onDone }: { t: Ticket; me: User; onDone: () => void }) {
  const { data: assignees } = useLoad(() => api.assignees(), [])
  const [error, setError] = useState('')
  const [note, setNote] = useState('')
  const run = async (fn: () => Promise<unknown>) => { setError(''); try { await fn(); setNote(''); onDone() } catch (e) { setError(errMsg(e)) } }
  const canStatus = me.role === 'ADMIN' || t.assigned_to === me.id
  const canAssign = ['OPEN', 'ASSIGNED', 'IN_PROGRESS'].includes(t.status)
  const closed = t.status === 'CLOSED' || t.status === 'CANCELLED'
  return (
    <div className="card space-y-3">
      <h2 className="font-medium">Staff actions</h2>
      {error && <Alert>{error}</Alert>}
      <input className="input" placeholder="Optional note recorded in history" value={note} onChange={e => setNote(e.target.value)} />
      <div className="grid gap-3 sm:grid-cols-3">
        <div>
          <label className="label">Assign to</label>
          <select className="input" aria-label="Assign to" disabled={!canAssign} value={t.assigned_to ?? ''}
            onChange={e => e.target.value && run(() => api.assign(t.id, Number(e.target.value), note))}>
            <option value="">— unassigned —</option>
            {assignees?.map(a => <option key={a.id} value={a.id}>{a.name} ({a.role})</option>)}
          </select>
        </div>
        <div>
          <label className="label">Change status</label>
          <select className="input" aria-label="Change status" disabled={!canStatus || NEXT[t.status].length === 0} value=""
            onChange={e => e.target.value && run(() => api.setStatus(t.id, e.target.value, note))}>
            <option value="">{canStatus ? 'Move to…' : 'Only admin/assignee'}</option>
            {NEXT[t.status].map(s => <option key={s} value={s}>{s.replace('_', ' ')}</option>)}
          </select>
        </div>
        <div>
          <label className="label">Priority</label>
          <select className="input" aria-label="Priority" disabled={closed} value={t.priority} onChange={e => run(() => api.setPriority(t.id, e.target.value, note))}>
            {PRIORITIES.map(p => <option key={p}>{p}</option>)}
          </select>
        </div>
      </div>
    </div>
  )
}

export default function TicketDetail() {
  const { id = '' } = useParams()
  const { user } = useAuth()
  const staff = isStaff(user)
  const tk = useLoad(() => api.ticket(id), [id])
  const cm = useLoad(() => api.comments(id), [id])
  const hi = useLoad(() => api.history(id), [id])
  const at = useLoad(() => api.attachments(id), [id])
  const [text, setText] = useState('')
  const [internal, setInternal] = useState(false)
  const [error, setError] = useState('')
  const [editing, setEditing] = useState(false)
  const [draft, setDraft] = useState({ subject: '', description: '' })
  const fileRef = useRef<HTMLInputElement>(null)

  if (tk.loading && !tk.data) return <Spinner />
  if (tk.error || !tk.data || !user) return <Alert>{tk.error || 'Ticket not found'}</Alert>
  const t = tk.data
  const mine = t.created_by === user.id
  const refresh = () => { tk.reload(); hi.reload(); cm.reload() }
  const wrap = async (fn: () => Promise<unknown>) => { setError(''); try { await fn(); refresh() } catch (e) { setError(errMsg(e)) } }
  const commentsOpen = t.status !== 'CLOSED' && t.status !== 'CANCELLED'

  const post = (e: FormEvent) => { e.preventDefault(); wrap(async () => { await api.addComment(t.id, text, internal); setText(''); setInternal(false) }) }

  return (
    <div className="space-y-4">
      {error && <Alert>{error}</Alert>}
      <div className="card space-y-3">
        <div className="flex flex-wrap items-start justify-between gap-2">
          <div>
            <div className="text-sm text-slate-500">{t.ticket_number} · {t.category}</div>
            {editing ? (
              <input className="input mt-1 text-lg" value={draft.subject} onChange={e => setDraft({ ...draft, subject: e.target.value })} aria-label="Subject" />
            ) : <h1 className="text-xl font-semibold">{t.subject}</h1>}
          </div>
          <div className="flex gap-2"><Badge value={t.priority} /><Badge value={t.status} /></div>
        </div>
        {editing ? (
          <textarea className="input min-h-28" aria-label="Description" value={draft.description} onChange={e => setDraft({ ...draft, description: e.target.value })} />
        ) : <p className="whitespace-pre-wrap text-sm">{t.description}</p>}
        <dl className="grid gap-2 text-sm text-slate-600 sm:grid-cols-4">
          <div><dt className="text-xs uppercase text-slate-400">Requester</dt><dd>{t.created_by_name}</dd></div>
          <div><dt className="text-xs uppercase text-slate-400">Assigned to</dt><dd>{t.assigned_to_name ?? 'Unassigned'}</dd></div>
          <div><dt className="text-xs uppercase text-slate-400">Created</dt><dd>{fmt(t.created_at)}</dd></div>
          <div><dt className="text-xs uppercase text-slate-400">Resolved</dt><dd>{fmt(t.resolved_at)}</dd></div>
        </dl>
        {mine && (
          <div className="flex gap-2 border-t pt-3">
            {t.status === 'OPEN' && !editing && <button className="btn-secondary" onClick={() => { setDraft({ subject: t.subject, description: t.description }); setEditing(true) }}>Edit</button>}
            {editing && <>
              <button className="btn" onClick={() => wrap(async () => { await api.updateTicket(t.id, draft); setEditing(false) })}>Save</button>
              <button className="btn-secondary" onClick={() => setEditing(false)}>Discard</button>
            </>}
            {(t.status === 'OPEN' || t.status === 'ASSIGNED') && !editing && (
              <button className="btn-danger" onClick={() => { if (confirm('Cancel this ticket?')) wrap(() => api.cancelTicket(t.id)) }}>Cancel ticket</button>
            )}
          </div>
        )}
      </div>

      {staff && <StaffControls t={t} me={user} onDone={refresh} />}

      <div className="grid gap-4 lg:grid-cols-3">
        <div className="space-y-4 lg:col-span-2">
          <div className="card space-y-3">
            <h2 className="font-medium">Comments</h2>
            {cm.data?.length === 0 && <p className="text-sm text-slate-500">No comments yet.</p>}
            <ul className="space-y-3">
              {cm.data?.map(c => (
                <li key={c.id} className={`rounded-md border p-3 text-sm ${c.is_internal ? 'border-amber-300 bg-amber-50' : 'border-slate-200'}`}>
                  <div className="mb-1 flex items-center justify-between text-xs text-slate-500">
                    <span className="font-medium text-slate-700">{c.user_name} <span className="font-normal">({c.user_role})</span>{c.is_internal && <span className="ml-2 rounded bg-amber-200 px-1.5 py-0.5 text-amber-900">Internal note</span>}</span>
                    <span>{fmt(c.created_at)}</span>
                  </div>
                  <p className="whitespace-pre-wrap">{c.comment}</p>
                </li>
              ))}
            </ul>
            {commentsOpen ? (
              <form onSubmit={post} className="space-y-2 border-t pt-3">
                <textarea className="input" aria-label="Add a comment" placeholder="Write a comment…" value={text} onChange={e => setText(e.target.value)} />
                <div className="flex items-center justify-between">
                  {staff ? <label className="flex items-center gap-2 text-sm"><input type="checkbox" checked={internal} onChange={e => setInternal(e.target.checked)} /> Internal note (hidden from employee)</label> : <span />}
                  <button className="btn" disabled={!text.trim()}>Post comment</button>
                </div>
              </form>
            ) : <p className="text-sm text-slate-500">Comments are closed on {t.status.toLowerCase()} tickets.</p>}
          </div>

          <div className="card space-y-2">
            <h2 className="font-medium">Attachments</h2>
            {at.data?.length === 0 && <p className="text-sm text-slate-500">No files attached.</p>}
            <ul className="divide-y text-sm">
              {at.data?.map(a => (
                <li key={a.id} className="flex items-center justify-between py-2">
                  <button className="text-indigo-700 hover:underline" onClick={() => api.download(t.id, a).catch(e => setError(errMsg(e)))}>{a.file_name}</button>
                  <span className="text-xs text-slate-500">{(a.size_bytes / 1024).toFixed(1)} KB · {a.uploaded_by_name} · {fmt(a.created_at)}</span>
                </li>
              ))}
            </ul>
            {commentsOpen && (
              <div className="flex items-center gap-2 border-t pt-3">
                <input ref={fileRef} type="file" className="text-sm" />
                <button className="btn-secondary" onClick={() => { const f = fileRef.current?.files?.[0]; if (f) wrap(async () => { await api.upload(t.id, f); at.reload(); if (fileRef.current) fileRef.current.value = '' }) }}>Upload</button>
              </div>
            )}
          </div>
        </div>

        <div className="card h-fit">
          <h2 className="mb-3 font-medium">History</h2>
          <ol className="space-y-3 border-l-2 border-slate-200 pl-4">
            {hi.data?.map(h => (
              <li key={h.id} className="relative text-sm">
                <span className="absolute -left-[1.4rem] top-1.5 h-2 w-2 rounded-full bg-indigo-500" />
                <div className="font-medium">
                  {h.action === 'CREATED' && 'Ticket created'}
                  {h.action === 'UPDATED' && 'Ticket edited'}
                  {h.action === 'ASSIGNED' && `Assigned to ${h.new_value}${h.old_value ? ` (was ${h.old_value})` : ''}`}
                  {h.action === 'PRIORITY_CHANGE' && `Priority ${h.old_value} → ${h.new_value}`}
                  {(h.action === 'STATUS_CHANGE' || h.action === 'CANCELLED') && `Status ${h.old_status ?? '—'} → ${h.new_status}`}
                </div>
                {h.note && <div className="text-slate-600">“{h.note}”</div>}
                <div className="text-xs text-slate-500">{h.changed_by_name} · {fmt(h.created_at)}</div>
              </li>
            ))}
          </ol>
        </div>
      </div>
    </div>
  )
}
