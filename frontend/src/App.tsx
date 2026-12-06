import { lazy, Suspense, useEffect, type ReactNode } from 'react'
import { bindUiThemeSystemListener } from './lib/uiTheme'
import { createBrowserRouter, createRoutesFromElements, Navigate, Outlet, Route, RouterProvider } from 'react-router-dom'
import { ConfirmProvider, Loading, ToastProvider } from './components/ui'
import { AuthProvider, useAuth } from './lib/auth'
import { SiteLayout } from './site/SiteLayout'
import { Home } from './site/Home'
import { NotFound } from './site/NotFound'
import { RouteErrorPage } from './site/RouteErrorPage'
import { PublicCardPage } from './pages/PublicCardPage'

const Features = lazy(() => import('./site/Features'))
const Themes = lazy(() => import('./site/Themes'))
const Faq = lazy(() => import('./site/Faq'))
const Contact = lazy(() => import('./site/Contact'))
const RequestAccess = lazy(() => import('./site/RequestAccess'))
const Legal = lazy(() => import('./site/Legal'))
const Login = lazy(() => import('./site/Login'))
const AppLayout = lazy(() => import('./app/AppLayout'))
const Dashboard = lazy(() => import('./app/Dashboard'))
const CardsList = lazy(() => import('./app/CardsList'))
const DesignsPage = lazy(() => import('./app/designs/DesignsPage'))
const CardWorkspace = lazy(() => import('./app/CardWorkspace'))
const Leads = lazy(() => import('./app/Leads'))
const AnalyticsPage = lazy(() => import('./app/AnalyticsPage'))
const OrgPage = lazy(() => import('./app/OrgPage'))
const Directory = lazy(() => import('./app/Directory'))
const Account = lazy(() => import('./app/Account'))
const AdminHome = lazy(() => import('./admin/AdminHome'))
const AdminUsers = lazy(() => import('./admin/AdminUsers'))
const AdminOrgs = lazy(() => import('./admin/AdminOrgs'))
const AdminOrg = lazy(() => import('./admin/AdminOrg'))
const AdminCards = lazy(() => import('./admin/AdminCards'))
const AdminInvitations = lazy(() => import('./admin/AdminInvitations'))
const AdminRequests = lazy(() => import('./admin/AdminRequests'))
const AdminMessages = lazy(() => import('./admin/AdminMessages'))
const AdminAudit = lazy(() => import('./admin/AdminAudit'))
const AdminLegacy = lazy(() => import('./admin/AdminLegacy'))
const AdminSystem = lazy(() => import('./admin/AdminSystem'))
const AdminThemes = lazy(() => import('./admin/AdminThemes'))

function RequireAuth({ admin, children }: { admin?: boolean; children: ReactNode }) {
  const { me, loading } = useAuth()
  if (loading) return <Loading />
  if (!me) return <Navigate to={'/login?next=' + encodeURIComponent(window.location.pathname)} replace />
  if (admin && !me.user.is_super_admin) return <Navigate to="/app" replace />
  return <>{children}</>
}

function AuthShell() {
  return (
    <AuthProvider>
      <Outlet />
    </AuthProvider>
  )
}

function siteRoutes(prefix: string) {
  const p = (s: string) => (prefix + s).replace(/\/+$/, '') || '/'
  return (
    <Route element={<SiteLayout />} key={prefix || 'fr'}>
      <Route path={p('/')} element={<Home />} />
      <Route path={p('/features')} element={<Features />} />
      <Route path={p('/themes')} element={<Themes />} />
      <Route path={p('/faq')} element={<Faq />} />
      <Route path={p('/contact')} element={<Contact />} />
      <Route path={p('/request-access')} element={<RequestAccess />} />
      <Route path={p('/legal/:page')} element={<Legal />} />
      <Route path={p('/login')} element={<Login />} />
    </Route>
  )
}

function Root() {
  useEffect(() => bindUiThemeSystemListener(), [])
  return (
    <ToastProvider>
      <ConfirmProvider>
        <Suspense fallback={<Loading />}>
          <Outlet />
        </Suspense>
      </ConfirmProvider>
    </ToastProvider>
  )
}

const router = createBrowserRouter(
  createRoutesFromElements(
    <Route element={<Root />} errorElement={<RouteErrorPage />}>
      {siteRoutes('')}
      {siteRoutes('/en')}
      <Route element={<AuthShell />}>
      <Route
        path="/app"
        element={
          <RequireAuth>
            <AppLayout />
          </RequireAuth>
        }
      >
        <Route index element={<Dashboard />} />
        <Route path="cards" element={<CardsList />} />
        <Route path="cards/:cardId" element={<CardWorkspace />} />
        <Route path="cards/:cardId/:tab" element={<CardWorkspace />} />
        <Route path="designs" element={<DesignsPage />} />
        <Route path="leads" element={<Leads />} />
        <Route path="analytics" element={<AnalyticsPage />} />
        <Route path="directory" element={<Directory />} />
        <Route path="organization" element={<OrgPage />} />
        <Route path="organization/:tab" element={<OrgPage />} />
        <Route path="account" element={<Account />} />
        <Route path="*" element={<NotFound inApp />} />
      </Route>
      <Route
        path="/admin"
        element={
          <RequireAuth admin>
            <AppLayout admin />
          </RequireAuth>
        }
      >
        <Route index element={<AdminHome />} />
        <Route path="users" element={<AdminUsers />} />
        <Route path="users/:userId" element={<AdminUsers />} />
        <Route path="organizations" element={<AdminOrgs />} />
        <Route path="organizations/:orgId" element={<AdminOrg />} />
        <Route path="themes" element={<AdminThemes />} />
        <Route path="cards" element={<AdminCards />} />
        <Route path="cards/:cardId" element={<CardWorkspace admin />} />
        <Route path="cards/:cardId/:tab" element={<CardWorkspace admin />} />
        <Route path="invitations" element={<AdminInvitations />} />
        <Route path="requests" element={<AdminRequests />} />
        <Route path="messages" element={<AdminMessages />} />
        <Route path="audit" element={<AdminAudit />} />
        <Route path="legacy" element={<AdminLegacy />} />
        <Route path="system" element={<AdminSystem />} />
        <Route path="*" element={<NotFound inApp />} />
      </Route>
      </Route>
      <Route path="/card/:slug" element={<PublicCardPage />} />
      <Route path="/card/:slug/embed" element={<PublicCardPage embed />} />
      <Route path="/:publicId" element={<PublicCardPage />} />
      <Route path="/:publicId/index.html" element={<PublicCardPage />} />
      <Route path="/:publicId/embed" element={<PublicCardPage embed />} />
      <Route element={<SiteLayout />}>
        <Route path="*" element={<NotFound />} />
      </Route>
    </Route>,
  ),
)

export default function App() {
  return <RouterProvider router={router} />
}
