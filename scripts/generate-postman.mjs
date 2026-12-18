// Generates postman/*.json. Run: node scripts/generate-postman.mjs
import { writeFileSync, mkdirSync } from 'node:fs'

const url = (path, query = []) => ({
  raw: '{{baseUrl}}' + path + (query.length ? '?' + query.map(q => `${q.key}=${q.value}`).join('&') : ''),
  host: ['{{baseUrl}}'],
  path: path.split('/').filter(Boolean),
  ...(query.length ? { query: query.map(q => ({ key: q.key, value: q.value, disabled: !!q.disabled })) } : {}),
})

const test = (lines) => [{ listen: 'test', script: { type: 'text/javascript', exec: lines } }]
const status = (code) => `pm.test('Status is ${code}', () => pm.response.to.have.status(${code}));`

function req(name, method, path, { body, query, tests, noAuth, description, form } = {}) {
  const r = {
    method,
    header: body ? [{ key: 'Content-Type', value: 'application/json' }] : [],
    url: url(path, query),
  }
  if (body) r.body = { mode: 'raw', raw: JSON.stringify(body, null, 2), options: { raw: { language: 'json' } } }
  if (form) r.body = { mode: 'formdata', formdata: form }
  if (noAuth) r.auth = { type: 'noauth' }
  if (description) r.description = description
  const item = { name, request: r }
  if (tests) item.event = test(tests)
  return item
}

const saveToken = (varName) => [
  status(200),
  `const j = pm.response.json();`,
  `pm.test('Token returned', () => pm.expect(j.data.token).to.be.a('string'));`,
  `pm.collectionVariables.set('token', j.data.token);`,
  `pm.environment.set('${varName}', j.data.token);`,
]

const folder = (name, item) => ({ name, item })

const collection = {
  info: {
    name: 'Employee Support & Feedback Portal',
    description: 'Run "Auth > Login (Employee)" or "Login (Admin)" first - the token is stored automatically and used as Bearer auth. Then use the rest. Create Ticket stores {{ticketId}}.',
    schema: 'https://schema.getpostman.com/json/collection/v2.1.0/collection.json',
  },
  auth: { type: 'bearer', bearer: [{ key: 'token', value: '{{token}}', type: 'string' }] },
  variable: [{ key: 'token', value: '' }],
  item: [
    folder('Auth', [
      req('Login (Employee)', 'POST', '/api/auth/login', { noAuth: true, body: { email: '{{employeeEmail}}', password: '{{employeePassword}}' }, tests: saveToken('employeeToken'), description: 'email may also be an employee ID, e.g. EMP1001' }),
      req('Login (Support)', 'POST', '/api/auth/login', { noAuth: true, body: { email: '{{supportEmail}}', password: '{{supportPassword}}' }, tests: saveToken('supportToken') }),
      req('Login (Admin)', 'POST', '/api/auth/login', { noAuth: true, body: { email: '{{adminEmail}}', password: '{{adminPassword}}' }, tests: saveToken('adminToken') }),
      req('Me', 'GET', '/api/auth/me', { tests: [status(200)] }),
      req('Change password', 'PUT', '/api/auth/change-password', { body: { current_password: 'OldPassw0rd', new_password: 'NewPassw0rd' }, description: 'Policy: 8+ chars with upper, lower and a digit.' }),
    ]),
    folder('Profile', [
      req('Get profile', 'GET', '/api/users/profile', { tests: [status(200)] }),
      req('Update profile', 'PUT', '/api/users/profile', { body: { phone: '9876543210', designation: 'Accountant' }, tests: [status(200)] }),
      req('List departments', 'GET', '/api/departments', { tests: [status(200)] }),
    ]),
    folder('Tickets (employee)', [
      req('Create ticket', 'POST', '/api/tickets', {
        body: { category: 'IT', subject: 'Laptop WiFi not working', description: 'WiFi disconnects frequently', priority: 'MEDIUM' },
        tests: [status(201), `pm.collectionVariables.set('ticketId', pm.response.json().data.id);`, `pm.environment.set('ticketId', pm.response.json().data.id);`],
      }),
      req('My tickets', 'GET', '/api/tickets/my', { query: [{ key: 'status', value: 'OPEN', disabled: true }, { key: 'search', value: '', disabled: true }, { key: 'page', value: '1' }, { key: 'limit', value: '20' }, { key: 'sort', value: '-created_at' }], tests: [status(200)] }),
      req('Get ticket', 'GET', '/api/tickets/{{ticketId}}', { tests: [status(200)] }),
      req('Update ticket (only while OPEN)', 'PUT', '/api/tickets/{{ticketId}}', { body: { subject: 'Laptop WiFi keeps dropping', priority: 'HIGH' }, tests: [status(200)] }),
      req('Cancel ticket', 'PUT', '/api/tickets/{{ticketId}}/cancel', { body: { reason: 'Resolved by itself' } }),
      req('Ticket history', 'GET', '/api/tickets/{{ticketId}}/history', { tests: [status(200)] }),
    ]),
    folder('Comments', [
      req('Add comment', 'POST', '/api/tickets/{{ticketId}}/comments', { body: { comment: 'Any update on this?' }, tests: [status(201)] }),
      req('Add internal note (staff only)', 'POST', '/api/tickets/{{ticketId}}/comments', { body: { comment: 'Checked logs, router firmware is outdated', is_internal: true } }),
      req('List comments', 'GET', '/api/tickets/{{ticketId}}/comments', { tests: [status(200)] }),
    ]),
    folder('Attachments (phase 2)', [
      req('Upload attachment', 'POST', '/api/tickets/{{ticketId}}/attachments', { form: [{ key: 'file', type: 'file', src: '' }], description: 'Pick a png/jpg/gif/pdf/txt/log/csv/doc/docx/xls/xlsx up to 5 MB.' }),
      req('List attachments', 'GET', '/api/tickets/{{ticketId}}/attachments', { tests: [status(200)] }),
      req('Download attachment', 'GET', '/api/tickets/{{ticketId}}/attachments/1/download'),
    ]),
    folder('Feedback', [
      req('Submit feedback', 'POST', '/api/feedback', { body: { type: 'SUGGESTION', subject: 'Coffee machine', message: 'Please add a coffee machine on the 2nd floor.' }, tests: [status(201)] }),
      req('My feedback', 'GET', '/api/feedback/my', { tests: [status(200)] }),
    ]),
    folder('Dashboard & notifications', [
      req('Employee dashboard', 'GET', '/api/dashboard', { tests: [status(200)] }),
      req('Notifications', 'GET', '/api/notifications', { query: [{ key: 'unread', value: 'true', disabled: true }], tests: [status(200)] }),
      req('Mark notification read', 'PUT', '/api/notifications/1/read'),
      req('Mark all read', 'PUT', '/api/notifications/read-all'),
    ]),
    folder('Admin - tickets (SUPPORT/ADMIN)', [
      req('List tickets (all filters)', 'GET', '/api/admin/tickets', {
        query: [
          { key: 'status', value: 'OPEN,ASSIGNED', disabled: true }, { key: 'priority', value: 'HIGH', disabled: true },
          { key: 'category', value: 'IT', disabled: true }, { key: 'assigned_to', value: 'unassigned', disabled: true },
          { key: 'search', value: 'wifi', disabled: true }, { key: 'page', value: '1' }, { key: 'limit', value: '20' },
          { key: 'sort', value: '-created_at' },
        ],
        description: 'ONE listing endpoint. status/priority/category accept comma lists. assigned_to = user id | me | unassigned. sort = created_at|updated_at|priority|status|ticket_number, prefix - for descending.',
        tests: [status(200)],
      }),
      req('Assign ticket', 'PUT', '/api/admin/tickets/{{ticketId}}/assign', { body: { assigned_to: 2, note: 'Please take a look' }, tests: [status(200)] }),
      req('Change status', 'PUT', '/api/admin/tickets/{{ticketId}}/status', { body: { status: 'IN_PROGRESS', note: 'Started' }, description: 'OPEN->ASSIGNED (via assign), ASSIGNED->IN_PROGRESS->RESOLVED->CLOSED, RESOLVED->IN_PROGRESS (re-open), OPEN/ASSIGNED->CANCELLED.' }),
      req('Change priority', 'PUT', '/api/admin/tickets/{{ticketId}}/priority', { body: { priority: 'CRITICAL', note: 'Blocks work' } }),
      req('List assignees', 'GET', '/api/admin/assignees', { tests: [status(200)] }),
    ]),
    folder('Admin - users (ADMIN only)', [
      req('List users', 'GET', '/api/admin/users', { query: [{ key: 'search', value: '', disabled: true }, { key: 'role', value: 'EMPLOYEE', disabled: true }, { key: 'is_active', value: 'true', disabled: true }, { key: 'page', value: '1' }, { key: 'limit', value: '20' }], tests: [status(200)] }),
      req('Get user', 'GET', '/api/admin/users/1', { tests: [status(200)] }),
      req('Create user', 'POST', '/api/admin/users', { body: { employee_id: 'EMP2001', name: 'New Employee', email: 'new.employee@company.local', password: 'Welcome@123', role: 'EMPLOYEE', department_id: 1 } }),
      req('Update user', 'PUT', '/api/admin/users/3', { body: { role: 'SUPPORT', department_id: 1, is_active: true } }),
    ]),
    folder('Admin - feedback & dashboard', [
      req('List feedback', 'GET', '/api/admin/feedback', { query: [{ key: 'type', value: 'SUGGESTION', disabled: true }, { key: 'status', value: 'NEW', disabled: true }, { key: 'search', value: '', disabled: true }, { key: 'page', value: '1' }], tests: [status(200)] }),
      req('Get feedback', 'GET', '/api/admin/feedback/1', { tests: [status(200)] }),
      req('Set feedback status', 'PUT', '/api/admin/feedback/1/status', { body: { status: 'REVIEWED' } }),
      req('Admin dashboard', 'GET', '/api/admin/dashboard', { tests: [status(200)] }),
      req('Ticket stats', 'GET', '/api/admin/dashboard/ticket-stats', { query: [{ key: 'days', value: '30' }], tests: [status(200)] }),
    ]),
    folder('Health', [req('Health', 'GET', '/api/health', { noAuth: true, tests: [status(200)] })]),
  ],
}

const environment = {
  id: 'esp-local-env',
  name: 'Employee Support Portal - Local',
  values: [
    ['baseUrl', 'http://localhost:8095'],
    ['adminEmail', 'admin@company.local'], ['adminPassword', 'Admin@12345'],
    ['supportEmail', 'support@company.local'], ['supportPassword', 'Support@123'],
    ['employeeEmail', 'employee@company.local'], ['employeePassword', 'Employee@123'],
    ['token', ''], ['adminToken', ''], ['supportToken', ''], ['employeeToken', ''], ['ticketId', ''],
  ].map(([key, value]) => ({ key, value, enabled: true, type: key.toLowerCase().includes('password') || key.toLowerCase().includes('token') ? 'secret' : 'default' })),
  _postman_variable_scope: 'environment',
}

mkdirSync('postman', { recursive: true })
writeFileSync('postman/Employee-Support-Portal.postman_collection.json', JSON.stringify(collection, null, 2))
writeFileSync('postman/Local.postman_environment.json', JSON.stringify(environment, null, 2))
console.log('written postman/*.json')
