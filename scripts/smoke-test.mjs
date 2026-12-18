// API smoke test. Usage: node scripts/smoke-test.mjs [--rate-limit]
// Env: BASE_URL (default http://localhost:8095), ADMIN_EMAIL/ADMIN_PASSWORD (default seeded admin)
// Needs the demo seed (SEED_DEMO_DATA=true on an empty DB). Creates its own tickets/users with unique names.
const BASE = process.env.BASE_URL || 'http://localhost:8095'
const ADMIN = { email: process.env.ADMIN_EMAIL || 'admin@company.local', password: process.env.ADMIN_PASSWORD || 'Admin@12345' }
const EMP = { email: 'employee@company.local', password: 'Employee@123' }
const EMP2 = { email: 'anita@company.local', password: 'Employee@123' }
const SUP = { email: 'support@company.local', password: 'Support@123' }

let pass = 0, fail = 0
const check = (name, cond, extra) => {
  if (cond) { pass++; console.log('  ok   ' + name) }
  else { fail++; console.log('  FAIL ' + name + (extra !== undefined ? '  -> ' + JSON.stringify(extra) : '')) }
}
const section = (s) => console.log('\n# ' + s)

async function call(method, path, { token, body, form } = {}) {
  const headers = {}
  if (token) headers.Authorization = 'Bearer ' + token
  let payload
  if (form) payload = form
  else if (body !== undefined) { headers['Content-Type'] = 'application/json'; payload = JSON.stringify(body) }
  const res = await fetch(BASE + path, { method, headers, body: payload })
  const ct = res.headers.get('content-type') || ''
  const json = ct.includes('json') ? await res.json() : null
  return { status: res.status, body: json, res }
}
const login = async (u) => (await call('POST', '/api/auth/login', { body: u }))

try {
  section('Health & security headers')
  let r = await call('GET', '/api/health')
  check('health 200', r.status === 200)
  check('security headers present', r.res.headers.get('x-content-type-options') === 'nosniff' && !!r.res.headers.get('x-frame-options'))

  section('Auth')
  r = await login({ email: ADMIN.email, password: 'wrong' })
  check('wrong password -> 401', r.status === 401 && r.body.error.code === 'UNAUTHORIZED', r.body)
  r = await login({ email: '', password: '' })
  check('empty login -> 422 with details', r.status === 422 && r.body.error.details.email && r.body.error.details.password)
  r = await call('GET', '/api/auth/me')
  check('me without token -> 401', r.status === 401)
  r = await call('GET', '/api/auth/me', { token: 'not.a.jwt' })
  check('me with bad token -> 401', r.status === 401)
  r = await login(ADMIN); const adminTok = r.body?.data?.token
  check('admin login', r.status === 200 && adminTok && r.body.data.user.role === 'ADMIN')
  check('password hash never returned', !JSON.stringify(r.body).includes('password'))
  r = await login(EMP); const empTok = r.body?.data?.token
  check('employee login', r.status === 200 && !!empTok)
  r = await login(EMP2); const emp2Tok = r.body?.data?.token
  check('second employee login', r.status === 200 && !!emp2Tok)
  r = await login(SUP); const supTok = r.body?.data?.token; const supId = r.body?.data?.user?.id
  check('support login', r.status === 200 && !!supTok)
  r = await login({ email: 'EMP1001', password: EMP.password })
  check('login by employee ID works', r.status === 200)
  r = await call('GET', '/api/auth/me', { token: empTok })
  check('me returns employee', r.status === 200 && r.body.data.email === EMP.email)

  section('Profile')
  r = await call('GET', '/api/users/profile', { token: empTok })
  check('get profile', r.status === 200 && r.body.data.department_name === 'Finance', r.body)
  r = await call('PUT', '/api/users/profile', { token: empTok, body: { phone: '9876543210', designation: 'Accountant' } })
  check('update profile', r.status === 200 && r.body.data.phone === '9876543210' && r.body.data.designation === 'Accountant')
  r = await call('PUT', '/api/users/profile', { token: empTok, body: {} })
  check('empty profile update -> 422', r.status === 422)
  r = await call('PUT', '/api/users/profile', { token: empTok, body: { role: 'ADMIN', name: 'Ravi Employee' } })
  const me2 = await call('GET', '/api/auth/me', { token: empTok })
  check('role cannot be changed via profile', me2.body.data.role === 'EMPLOYEE')

  section('Tickets (employee)')
  const stamp = Date.now()
  r = await call('POST', '/api/tickets', { token: empTok, body: { category: 'IT', subject: 'x', description: 'y', priority: 'URGENT' } })
  check('invalid ticket -> 422 with field errors', r.status === 422 && r.body.error.details.subject && r.body.error.details.priority, r.body)
  r = await call('POST', '/api/tickets', { token: empTok, body: { category: 'IT', subject: `Smoke WiFi ${stamp}`, description: 'WiFi disconnects frequently', priority: 'MEDIUM' } })
  const t1 = r.body?.data
  check('create ticket', r.status === 201 && t1.status === 'OPEN' && /^TKT-\d{6}$/.test(t1.ticket_number) && t1.assigned_to === null, r.body)
  r = await call('POST', '/api/tickets', { token: empTok, body: { category: 'FACILITY', subject: `Smoke chair ${stamp}`, description: 'Broken chair near desk 14', priority: 'LOW' } })
  const t2 = r.body?.data
  r = await call('POST', '/api/tickets', { token: empTok, body: { category: 'HR', subject: `Smoke leave ${stamp}`, description: 'Leave balance seems wrong', priority: 'HIGH' } })
  const t3 = r.body?.data
  check('created two more tickets', !!t2?.id && !!t3?.id)
  r = await call('GET', '/api/tickets/my?limit=2&page=1', { token: empTok })
  check('my tickets paginated', r.status === 200 && r.body.data.length === 2 && r.body.meta.total >= 3 && r.body.meta.limit === 2 && r.body.meta.total_pages >= 2, r.body.meta)
  r = await call('GET', `/api/tickets/my?search=${encodeURIComponent('Smoke chair ' + stamp)}`, { token: empTok })
  check('my tickets search', r.body.data.length === 1 && r.body.data[0].id === t2.id)
  r = await call('GET', `/api/tickets/${t1.id}`, { token: empTok })
  check('get own ticket', r.status === 200 && r.body.data.id === t1.id)
  r = await call('GET', `/api/tickets/${t1.id}`, { token: emp2Tok })
  check('other employee cannot read my ticket (404)', r.status === 404)
  r = await call('GET', `/api/tickets/${t1.id}/comments`, { token: emp2Tok })
  check('other employee cannot read comments (404)', r.status === 404)
  r = await call('GET', `/api/tickets/${t1.id}/history`, { token: emp2Tok })
  check('other employee cannot read history (404)', r.status === 404)
  r = await call('GET', '/api/tickets/abc', { token: empTok })
  check('bad id -> 400', r.status === 400)
  r = await call('GET', '/api/tickets/99999999', { token: empTok })
  check('missing ticket -> 404', r.status === 404)
  r = await call('PUT', `/api/tickets/${t1.id}`, { token: empTok, body: { subject: `Smoke WiFi edited ${stamp}`, status: 'CLOSED', assigned_to: 1 } })
  check('edit allowed fields while OPEN; status/assignee ignored', r.status === 200 && r.body.data.subject.includes('edited') && r.body.data.status === 'OPEN' && r.body.data.assigned_to === null, r.body)
  r = await call('PUT', `/api/tickets/${t1.id}`, { token: emp2Tok, body: { subject: 'Hijacked subject' } })
  check("cannot edit someone else's ticket", r.status === 404)

  section('Admin ticket listing & filters (single endpoint)')
  r = await call('GET', '/api/admin/tickets', { token: empTok })
  check('employee blocked from admin list (403)', r.status === 403)
  r = await call('GET', '/api/admin/tickets?limit=100', { token: adminTok })
  check('admin list all', r.status === 200 && r.body.meta.total >= 3 && r.body.data.some(t => t.id === t1.id))
  r = await call('GET', '/api/admin/tickets?status=OPEN&priority=HIGH&category=HR&limit=100', { token: adminTok })
  check('filter status+priority+category', r.body.data.length >= 1 && r.body.data.every(t => t.status === 'OPEN' && t.priority === 'HIGH' && t.category === 'HR') && r.body.data.some(t => t.id === t3.id), r.body)
  r = await call('GET', '/api/admin/tickets?priority=LOW,CRITICAL&limit=100', { token: adminTok })
  check('multi-value filter', r.body.data.every(t => ['LOW', 'CRITICAL'].includes(t.priority)) && r.body.data.some(t => t.id === t2.id))
  r = await call('GET', `/api/admin/tickets?search=${encodeURIComponent('Smoke leave ' + stamp)}`, { token: adminTok })
  check('search by subject', r.body.data.length === 1 && r.body.data[0].id === t3.id)
  r = await call('GET', `/api/admin/tickets?search=${t1.ticket_number}`, { token: adminTok })
  check('search by ticket number', r.body.data.length === 1 && r.body.data[0].id === t1.id)
  r = await call('GET', '/api/admin/tickets?search=%25', { token: adminTok })
  check('LIKE wildcard in search is escaped', r.status === 200 && r.body.data.length === 0, r.body.meta)
  r = await call('GET', '/api/admin/tickets?assigned_to=unassigned&limit=100', { token: adminTok })
  check('filter unassigned', r.body.data.length >= 3 && r.body.data.every(t => t.assigned_to === null))
  r = await call('GET', '/api/admin/tickets?sort=priority&limit=100', { token: adminTok })
  const order = { LOW: 1, MEDIUM: 2, HIGH: 3, CRITICAL: 4 }
  check('sort priority ascending', r.body.data.every((t, i, a) => i === 0 || order[a[i - 1].priority] <= order[t.priority]))
  r = await call('GET', '/api/admin/tickets?sort=-created_at&limit=100', { token: adminTok })
  check('sort -created_at', r.body.data.every((t, i, a) => i === 0 || new Date(a[i - 1].created_at) >= new Date(t.created_at)))
  r = await call('GET', '/api/admin/tickets?status=NOPE', { token: adminTok })
  check('bad status filter -> 422', r.status === 422)
  r = await call('GET', '/api/admin/tickets?sort=password', { token: adminTok })
  check('bad sort -> 422', r.status === 422)
  r = await call('GET', '/api/admin/tickets?limit=1&page=2', { token: adminTok })
  check('pagination meta', r.body.data.length === 1 && r.body.meta.page === 2 && r.body.meta.total_pages >= 3)

  section('Assign / status / priority + history')
  r = await call('PUT', `/api/admin/tickets/${t1.id}/assign`, { token: empTok, body: { assigned_to: supId } })
  check('employee cannot assign (403)', r.status === 403)
  r = await call('PUT', `/api/admin/tickets/${t1.id}/assign`, { token: adminTok, body: { assigned_to: 999999 } })
  check('assign to unknown user -> 422', r.status === 422)
  const empId = (await call('GET', '/api/auth/me', { token: empTok })).body.data.id
  r = await call('PUT', `/api/admin/tickets/${t1.id}/assign`, { token: adminTok, body: { assigned_to: empId } })
  check('cannot assign to a non-staff user -> 422', r.status === 422)
  r = await call('PUT', `/api/admin/tickets/${t1.id}/assign`, { token: adminTok, body: { assigned_to: supId, note: 'Please look at this' } })
  check('assign -> status ASSIGNED', r.status === 200 && r.body.data.status === 'ASSIGNED' && r.body.data.assigned_to === supId, r.body)
  r = await call('PUT', `/api/admin/tickets/${t1.id}/assign`, { token: adminTok, body: { assigned_to: supId } })
  check('re-assign to same user -> 409', r.status === 409)
  r = await call('PUT', `/api/tickets/${t1.id}`, { token: empTok, body: { subject: 'Too late to edit' } })
  check('edit after assignment -> 409', r.status === 409)
  r = await call('PUT', `/api/admin/tickets/${t1.id}/status`, { token: adminTok, body: { status: 'RESOLVED' } })
  check('invalid transition ASSIGNED->RESOLVED -> 409', r.status === 409 && /Cannot move/.test(r.body.error.message), r.body)
  r = await call('PUT', `/api/admin/tickets/${t1.id}/status`, { token: adminTok, body: { status: 'BOGUS' } })
  check('unknown status -> 422', r.status === 422)
  r = await call('PUT', `/api/admin/tickets/${t2.id}/status`, { token: supTok, body: { status: 'CANCELLED' } })
  check('support cannot change status of a ticket not assigned to them (403)', r.status === 403)
  r = await call('PUT', `/api/admin/tickets/${t1.id}/status`, { token: supTok, body: { status: 'IN_PROGRESS', note: 'Working on it' } })
  check('assignee support: ASSIGNED->IN_PROGRESS', r.status === 200 && r.body.data.status === 'IN_PROGRESS', r.body)
  r = await call('PUT', `/api/admin/tickets/${t1.id}/priority`, { token: adminTok, body: { priority: 'CRITICAL', note: 'Blocks work' } })
  check('priority change', r.status === 200 && r.body.data.priority === 'CRITICAL')
  r = await call('PUT', `/api/admin/tickets/${t1.id}/priority`, { token: adminTok, body: { priority: 'CRITICAL' } })
  check('same priority -> 409', r.status === 409)
  r = await call('PUT', `/api/tickets/${t1.id}/cancel`, { token: empTok })
  check('cannot cancel once IN_PROGRESS -> 409', r.status === 409)
  r = await call('PUT', `/api/admin/tickets/${t1.id}/status`, { token: supTok, body: { status: 'RESOLVED', note: 'Replaced router' } })
  check('IN_PROGRESS->RESOLVED sets resolved_at', r.status === 200 && r.body.data.resolved_at !== null)
  r = await call('PUT', `/api/admin/tickets/${t1.id}/status`, { token: adminTok, body: { status: 'CLOSED' } })
  check('RESOLVED->CLOSED', r.status === 200 && r.body.data.status === 'CLOSED')
  r = await call('PUT', `/api/admin/tickets/${t1.id}/status`, { token: adminTok, body: { status: 'OPEN' } })
  check('CLOSED is terminal -> 409', r.status === 409)
  r = await call('GET', `/api/tickets/${t1.id}/history`, { token: empTok })
  const acts = r.body.data.map(h => h.action + (h.new_status ? ':' + h.new_status : ''))
  check('history records create, edit, assign, statuses, priority',
    r.status === 200 && ['CREATED:OPEN', 'UPDATED', 'ASSIGNED', 'STATUS_CHANGE:ASSIGNED', 'STATUS_CHANGE:IN_PROGRESS', 'PRIORITY_CHANGE', 'STATUS_CHANGE:RESOLVED', 'STATUS_CHANGE:CLOSED'].every(a => acts.includes(a)), acts)
  const prio = r.body.data.find(h => h.action === 'PRIORITY_CHANGE')
  check('history keeps old/new priority', prio.old_value === 'MEDIUM' && prio.new_value === 'CRITICAL')

  section('Cancel')
  r = await call('PUT', `/api/tickets/${t2.id}/cancel`, { token: emp2Tok })
  check("cannot cancel others' ticket (404)", r.status === 404)
  r = await call('PUT', `/api/tickets/${t2.id}/cancel`, { token: empTok, body: { reason: 'Fixed already' } })
  check('cancel own OPEN ticket', r.status === 200 && r.body.data.status === 'CANCELLED')
  r = await call('PUT', `/api/tickets/${t2.id}/cancel`, { token: empTok })
  check('cancel twice -> 409', r.status === 409)

  section('Comments')
  r = await call('POST', `/api/tickets/${t3.id}/comments`, { token: empTok, body: { comment: '' } })
  check('empty comment -> 422', r.status === 422)
  r = await call('POST', `/api/tickets/${t3.id}/comments`, { token: empTok, body: { comment: 'Any update on this?', is_internal: true } })
  check('employee cannot post internal note (403)', r.status === 403)
  r = await call('POST', `/api/tickets/${t3.id}/comments`, { token: empTok, body: { comment: 'Any update on this?' } })
  check('employee comment', r.status === 201 && r.body.data.user_name)
  r = await call('POST', `/api/tickets/${t3.id}/comments`, { token: adminTok, body: { comment: 'Checking payroll system.' } })
  check('admin public comment', r.status === 201)
  r = await call('POST', `/api/tickets/${t3.id}/comments`, { token: adminTok, body: { comment: 'INTERNAL: payroll vendor is down', is_internal: true } })
  check('admin internal note', r.status === 201 && r.body.data.is_internal === true)
  r = await call('GET', `/api/tickets/${t3.id}/comments`, { token: empTok })
  check('employee does not see internal notes', r.body.data.length === 2 && !r.body.data.some(c => c.is_internal), r.body)
  r = await call('GET', `/api/tickets/${t3.id}/comments`, { token: adminTok })
  check('admin sees internal notes', r.body.data.length === 3 && r.body.data.some(c => c.is_internal))
  r = await call('POST', `/api/tickets/${t1.id}/comments`, { token: empTok, body: { comment: 'Thanks!' } })
  check('no comments on CLOSED ticket -> 409', r.status === 409)

  section('Attachments (phase 2)')
  const mk = (name, type, content) => { const f = new FormData(); f.append('file', new Blob([content], { type }), name); return f }
  r = await call('POST', `/api/tickets/${t3.id}/attachments`, { token: empTok, form: mk('screenshot.png', 'image/png', 'fakepngbytes') })
  const att = r.body?.data
  check('upload attachment', r.status === 201 && att.file_name === 'screenshot.png' && att.size_bytes === 12, r.body)
  r = await call('POST', `/api/tickets/${t3.id}/attachments`, { token: empTok, form: mk('malware.exe', 'application/octet-stream', 'MZ') })
  check('disallowed type rejected (422)', r.status === 422)
  r = await call('POST', `/api/tickets/${t3.id}/attachments`, { token: empTok, form: mk('../../evil.txt', 'text/plain', 'hello') })
  check('path traversal in filename sanitised', r.status === 201 && r.body.data.file_name === 'evil.txt')
  r = await call('POST', `/api/tickets/${t3.id}/attachments`, { token: empTok, form: mk('big.pdf', 'application/pdf', new Uint8Array(6 * 1024 * 1024)) })
  check('oversized file rejected (413)', r.status === 413, r.status)
  r = await call('GET', `/api/tickets/${t3.id}/attachments`, { token: adminTok })
  check('admin lists attachments', r.status === 200 && r.body.data.length === 2)
  r = await call('GET', `/api/tickets/${t3.id}/attachments`, { token: emp2Tok })
  check('other employee cannot list attachments (404)', r.status === 404)
  r = await call('GET', `/api/tickets/${t3.id}/attachments/${att.id}/download`, { token: empTok })
  const txt = r.status === 200 ? await r.res.text() : ''
  check('download returns file with attachment disposition', r.status === 200 && txt === 'fakepngbytes' && /attachment/.test(r.res.headers.get('content-disposition')))
  r = await call('GET', `/api/tickets/${t3.id}/attachments/${att.id}/download`, { token: emp2Tok })
  check('other employee cannot download (404)', r.status === 404)

  section('Notifications (phase 2)')
  r = await call('GET', '/api/notifications', { token: empTok })
  check('employee has notifications (assign/status/comment)', r.status === 200 && r.body.data.length >= 3 && r.body.meta.unread_count >= 3, r.body.meta)
  const n0 = r.body.data[0]
  r = await call('PUT', `/api/notifications/${n0.id}/read`, { token: empTok })
  check('mark one read', r.status === 200)
  r = await call('PUT', `/api/notifications/${n0.id}/read`, { token: emp2Tok })
  check("cannot mark someone else's notification (404)", r.status === 404)
  r = await call('GET', '/api/notifications?unread=true', { token: supTok })
  check('support got an assignment notification', r.body.data.some(n => n.type === 'TICKET_ASSIGNED'))
  r = await call('PUT', '/api/notifications/read-all', { token: empTok })
  r = await call('GET', '/api/notifications?unread=true', { token: empTok })
  check('read-all clears unread', r.body.meta.unread_count === 0)

  section('Feedback')
  r = await call('POST', '/api/feedback', { token: empTok, body: { type: 'RANT', subject: 'a', message: 'b' } })
  check('invalid feedback -> 422', r.status === 422)
  r = await call('POST', '/api/feedback', { token: empTok, body: { type: 'SUGGESTION', subject: `Smoke coffee ${stamp}`, message: 'Please add a coffee machine on floor 2.' } })
  const fb = r.body?.data
  check('create feedback', r.status === 201 && fb.status === 'NEW')
  r = await call('GET', '/api/feedback/my', { token: empTok })
  check('my feedback', r.body.data.some(f => f.id === fb.id))
  r = await call('GET', '/api/feedback/my', { token: emp2Tok })
  check("other employee doesn't see it", !r.body.data.some(f => f.id === fb.id))
  r = await call('GET', '/api/admin/feedback', { token: empTok })
  check('employee blocked from admin feedback (403)', r.status === 403)
  r = await call('GET', '/api/admin/feedback?type=SUGGESTION&status=NEW', { token: adminTok })
  check('admin lists feedback with filters', r.status === 200 && r.body.data.some(f => f.id === fb.id) && r.body.meta.total >= 1)
  r = await call('GET', `/api/admin/feedback/${fb.id}`, { token: adminTok })
  check('admin get feedback', r.status === 200 && r.body.data.created_by_name)
  r = await call('PUT', `/api/admin/feedback/${fb.id}/status`, { token: adminTok, body: { status: 'REVIEWED' } })
  check('admin sets feedback status', r.status === 200 && r.body.data.status === 'REVIEWED')

  section('Dashboards')
  r = await call('GET', '/api/dashboard', { token: empTok })
  check('employee dashboard', r.status === 200 && r.body.data.total_tickets >= 3 && Array.isArray(r.body.data.by_status) && r.body.data.recent_tickets.length > 0 && r.body.data.feedback_submitted >= 1, r.body)
  r = await call('GET', '/api/admin/dashboard', { token: empTok })
  check('employee blocked from admin dashboard (403)', r.status === 403)
  r = await call('GET', '/api/admin/dashboard', { token: adminTok })
  check('admin dashboard', r.status === 200 && r.body.data.total_tickets >= 3 && Array.isArray(r.body.data.by_priority) && 'unassigned_active' in r.body.data, r.body)
  r = await call('GET', '/api/admin/dashboard/ticket-stats?days=14', { token: adminTok })
  check('ticket stats', r.status === 200 && r.body.data.daily.length === 14 && r.body.data.workload.length >= 2 && Array.isArray(r.body.data.by_category), r.body)
  check('stats show today created tickets', r.body.data.daily.at(-1).created >= 3)

  section('Users (admin only)')
  r = await call('GET', '/api/admin/users', { token: empTok })
  check('employee blocked (403)', r.status === 403)
  r = await call('GET', '/api/admin/users', { token: supTok })
  check('support blocked from user management (403)', r.status === 403)
  r = await call('GET', '/api/admin/users?limit=2', { token: adminTok })
  check('admin list users w/ pagination', r.status === 200 && r.body.meta.limit === 2 && r.body.data.length === 2)
  const uname = `smoke${stamp}`
  r = await call('POST', '/api/admin/users', { token: adminTok, body: { employee_id: 'S' + stamp, name: 'Smoke User', email: `${uname}@company.local`, password: 'weak' } })
  check('weak password rejected on create', r.status === 422 && r.body.error.details.password)
  r = await call('POST', '/api/admin/users', { token: adminTok, body: { employee_id: 'S' + stamp, name: 'Smoke User', email: `${uname}@company.local`, password: 'Smoke@12345', department_id: 1 } })
  const nu = r.body?.data
  check('admin creates user', r.status === 201 && nu.role === 'EMPLOYEE' && nu.department_id === 1, r.body)
  r = await call('POST', '/api/admin/users', { token: adminTok, body: { employee_id: 'S' + stamp, name: 'Dup User', email: `${uname}@company.local`, password: 'Smoke@12345' } })
  check('duplicate user -> 409', r.status === 409)
  r = await call('GET', `/api/admin/users/${nu.id}`, { token: adminTok })
  check('admin get user', r.status === 200 && r.body.data.email === `${uname}@company.local`)
  r = await call('PUT', `/api/admin/users/${nu.id}`, { token: adminTok, body: { role: 'SUPPORT', department_id: 2 } })
  check('admin updates role/department', r.status === 200 && r.body.data.role === 'SUPPORT' && r.body.data.department_id === 2)
  r = await call('PUT', `/api/admin/users/${nu.id}`, { token: adminTok, body: { role: 'WIZARD' } })
  check('bad role -> 422', r.status === 422)
  const adminId = (await call('GET', '/api/auth/me', { token: adminTok })).body.data.id
  r = await call('PUT', `/api/admin/users/${adminId}`, { token: adminTok, body: { is_active: false } })
  check('admin cannot deactivate self (409)', r.status === 409)
  r = await call('GET', '/api/admin/assignees', { token: supTok })
  check('assignees list available to staff', r.status === 200 && r.body.data.length >= 2)

  section('Change password & deactivation')
  const nuLogin = await login({ email: `${uname}@company.local`, password: 'Smoke@12345' })
  const nuTok = nuLogin.body?.data?.token
  check('new user can log in', nuLogin.status === 200)
  r = await call('PUT', '/api/auth/change-password', { token: nuTok, body: { current_password: 'Wrong@12345', new_password: 'Another@12345' } })
  check('wrong current password -> 422', r.status === 422)
  r = await call('PUT', '/api/auth/change-password', { token: nuTok, body: { current_password: 'Smoke@12345', new_password: 'weak' } })
  check('weak new password -> 422', r.status === 422)
  r = await call('PUT', '/api/auth/change-password', { token: nuTok, body: { current_password: 'Smoke@12345', new_password: 'Another@12345' } })
  check('password changed', r.status === 200)
  check('old password no longer works', (await login({ email: `${uname}@company.local`, password: 'Smoke@12345' })).status === 401)
  check('new password works', (await login({ email: `${uname}@company.local`, password: 'Another@12345' })).status === 200)
  r = await call('PUT', `/api/admin/users/${nu.id}`, { token: adminTok, body: { is_active: false } })
  check('admin deactivates user', r.status === 200 && r.body.data.is_active === false)
  r = await call('GET', '/api/auth/me', { token: nuTok })
  check('deactivated user token stops working immediately (401)', r.status === 401)
  r = await login({ email: `${uname}@company.local`, password: 'Another@12345' })
  check('deactivated user cannot log in (403)', r.status === 403)

  section('Misc')
  r = await call('GET', '/api/nope', { token: adminTok })
  check('unknown route -> consistent 404 JSON', r.status === 404 && r.body.error.code === 'NOT_FOUND')
  r = await fetch(BASE + '/api/auth/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{bad json' })
  check('malformed JSON -> 400', r.status === 400)
  r = await fetch(BASE + '/api/health', { method: 'OPTIONS', headers: { Origin: 'http://localhost:5173', 'Access-Control-Request-Method': 'GET' } })
  check('CORS allows frontend origin', r.headers.get('access-control-allow-origin') === 'http://localhost:5173', r.status)
  r = await fetch(BASE + '/api/health', { method: 'OPTIONS', headers: { Origin: 'http://evil.example', 'Access-Control-Request-Method': 'GET' } })
  check('CORS does not allow other origins', r.headers.get('access-control-allow-origin') === null)

  if (process.argv.includes('--rate-limit')) {
    section('Login rate limiting (locks this IP for ~1 minute)')
    let limited = false
    for (let i = 0; i < 80 && !limited; i++) limited = (await login({ email: 'nobody@company.local', password: 'x' })).status === 429
    check('login is rate limited (429)', limited)
  }
} catch (e) {
  fail++
  console.log('\nUNEXPECTED ERROR:', e)
}
console.log(`\n${pass} passed, ${fail} failed`)
process.exit(fail ? 1 : 0)
