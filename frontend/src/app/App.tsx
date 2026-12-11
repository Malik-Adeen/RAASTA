import { QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { lazy, Suspense, useEffect } from 'react'
import { BrowserRouter, Navigate, Route, Routes, useLocation, useNavigationType } from 'react-router-dom'
import { Toaster } from '@/components/ui/sonner'
import { TooltipProvider } from '@/components/ui/tooltip'
import { queryClient } from '../api/queries'
import type { Role } from '../api/types'
import RequireRole from '../auth/RequireRole'
import { AuthProvider, useAuth } from '../auth/AuthContext'
import Spinner from '../ui/Spinner'
import ErrorBoundary from './ErrorBoundary'
import { HOME } from './home'
import { pages } from './pages'

/** Rider screens keep their main action at the bottom, so their toasts go to the top. */
function RouteToaster() {
  const { pathname } = useLocation()
  return <Toaster position={pathname.startsWith('/rider') ? 'top-center' : 'bottom-right'} />
}

// Every page is its own chunk; /login and /track never download dashboard code.
const LoginPage = lazy(pages.login)
const RegisterPage = lazy(pages.register)
const TrackPage = lazy(pages.track)
const DispatchPage = lazy(pages.dispatch)
const OrdersPage = lazy(pages.orders)
const RidersPage = lazy(pages.riders)
const RiderDetailPage = lazy(pages.riderDetail)
const AreasPage = lazy(pages.areas)
const ReportsPage = lazy(pages.reports)
const BookPage = lazy(pages.book)
const MyParcelsPage = lazy(pages.myParcels)
const RiderShell = lazy(pages.riderShell)
const RiderTasksPage = lazy(pages.riderTasks)
const RiderTaskPage = lazy(pages.riderTask)
const RiderHistoryPage = lazy(pages.riderHistory)
const RiderProfilePage = lazy(pages.riderProfile)

/** Route fallback: a centred spinner on the page background, full height so nothing jumps when the page mounts. */
function PageFallback() {
  return (
    <div className="grid min-h-dvh place-items-center text-muted-foreground">
      <Spinner size={24} label="Loading page" />
    </div>
  )
}

function Home() {
  const { user } = useAuth()
  if (!user) return <Navigate to="/login" replace />
  return <Navigate to={HOME[user.role]} replace />
}

/** Pages that scroll the window (login, tracking, rider) start at the top on a new navigation; Back keeps the browser's own restore. */
function ScrollToTop() {
  const { pathname } = useLocation()
  const type = useNavigationType()
  useEffect(() => {
    if (type !== 'POP') window.scrollTo(0, 0)
  }, [pathname, type])
  return null
}

const guard = (role: Role | Role[], el: ReactNode) => <RequireRole role={role}>{el}</RequireRole>

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        <TooltipProvider>
        <BrowserRouter>
          <ScrollToTop />
          <ErrorBoundary>
          <Suspense fallback={<PageFallback />}>
          <Routes>
            {/* public */}
            <Route path="/login" element={<LoginPage />} />
            <Route path="/register" element={<RegisterPage />} />
            <Route path="/track" element={<TrackPage />} />
            <Route path="/track/:trackingId" element={<TrackPage />} />
            {/* staff */}
            <Route path="/dispatch" element={guard(['dispatcher', 'admin'], <DispatchPage />)} />
            <Route path="/dispatch/orders" element={guard(['dispatcher', 'admin'], <OrdersPage />)} />
            <Route path="/riders" element={guard(['dispatcher', 'admin'], <RidersPage />)} />
            <Route path="/riders/:id" element={guard(['dispatcher', 'admin'], <RiderDetailPage />)} />
            <Route path="/areas" element={guard(['dispatcher', 'admin'], <AreasPage />)} />
            <Route path="/reports" element={guard(['dispatcher', 'admin'], <ReportsPage />)} />
            <Route path="/admin" element={<Navigate to="/riders" replace />} />
            {/* booking: customers; dispatchers and admins (walk-ins) */}
            <Route path="/book" element={guard(['customer', 'dispatcher', 'admin'], <BookPage />)} />
            <Route path="/my" element={guard('customer', <MyParcelsPage />)} />
            {/* rider app: the shell (top bar, tab bar, live updates, location sharing) stays mounted between tabs */}
            <Route path="/rider" element={guard('rider', <RiderShell />)}>
              <Route index element={<RiderTasksPage />} />
              <Route path="task/:id" element={<RiderTaskPage />} />
              <Route path="history" element={<RiderHistoryPage />} />
              <Route path="profile" element={<RiderProfilePage />} />
              <Route path="*" element={<Navigate to="/rider" replace />} />
            </Route>
            <Route path="/" element={<Home />} />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
          </Suspense>
          </ErrorBoundary>
          <RouteToaster />
        </BrowserRouter>
        </TooltipProvider>
      </AuthProvider>
    </QueryClientProvider>
  )
}
