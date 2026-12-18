import type { ReactNode } from 'react'
import { Navigate, Route, Routes } from 'react-router-dom'
import { isStaff, useAuth } from './auth'
import Layout from './Layout'
import { Spinner } from './ui'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import MyTickets from './pages/MyTickets'
import NewTicket from './pages/NewTicket'
import TicketDetail from './pages/TicketDetail'
import FeedbackPage from './pages/FeedbackPage'
import Profile from './pages/Profile'
import AdminDashboard from './pages/AdminDashboard'
import AdminTickets from './pages/AdminTickets'
import AdminUsers from './pages/AdminUsers'
import AdminFeedback from './pages/AdminFeedback'

function Protected({ children, staff, admin }: { children: ReactNode; staff?: boolean; admin?: boolean }) {
  const { user, loading } = useAuth()
  if (loading) return <Spinner />
  if (!user) return <Navigate to="/login" replace />
  if (staff && !isStaff(user)) return <Navigate to="/" replace />
  if (admin && user.role !== 'ADMIN') return <Navigate to="/admin" replace />
  return <Layout>{children}</Layout>
}

function Home() {
  const { user } = useAuth()
  return isStaff(user) ? <Navigate to="/admin" replace /> : <Dashboard />
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route path="/" element={<Protected><Home /></Protected>} />
      <Route path="/tickets" element={<Protected><MyTickets /></Protected>} />
      <Route path="/tickets/new" element={<Protected><NewTicket /></Protected>} />
      <Route path="/tickets/:id" element={<Protected><TicketDetail /></Protected>} />
      <Route path="/feedback" element={<Protected><FeedbackPage /></Protected>} />
      <Route path="/profile" element={<Protected><Profile /></Protected>} />
      <Route path="/admin" element={<Protected staff><AdminDashboard /></Protected>} />
      <Route path="/admin/tickets" element={<Protected staff><AdminTickets /></Protected>} />
      <Route path="/admin/users" element={<Protected admin><AdminUsers /></Protected>} />
      <Route path="/admin/feedback" element={<Protected staff><AdminFeedback /></Protected>} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
