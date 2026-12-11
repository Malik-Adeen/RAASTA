import { useEffect, useRef, useState, type ReactNode } from 'react'
import { Link, NavLink, useLocation, useNavigationType } from 'react-router-dom'
import { ArrowLeft, BarChart3, LayoutDashboard, LogOut, Map as MapIcon, Menu, PackagePlus, PackageSearch, Truck, Users, Boxes } from 'lucide-react'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Sheet, SheetContent, SheetDescription, SheetTitle } from '@/components/ui/sheet'
import { useAuth } from '../auth/AuthContext'
import { Button, LinkButton, Tip, Truncate, usePageTitle } from '../ui'
import { roleLabel } from '../auth/roleLabel'
import { useLiveEvents } from '../realtime/useLiveEvents'
import NotificationBell from './NotificationBell'
import { prefetchPath } from './pages'
import { ThemeSegmented } from './ThemeToggle'
import styles from './AppShell.module.css'

import type { Role } from '../api/types'

const NAV: { to: string; label: string; roles: Role[]; icon: typeof Boxes }[] = [
  { to: '/dispatch', label: 'Dashboard', roles: ['dispatcher', 'admin'], icon: LayoutDashboard },
  { to: '/dispatch/orders', label: 'Orders', roles: ['dispatcher', 'admin'], icon: Boxes },
  { to: '/book', label: 'New order', roles: ['dispatcher', 'admin', 'customer'], icon: PackagePlus },
  { to: '/riders', label: 'Riders', roles: ['dispatcher', 'admin'], icon: Users },
  { to: '/areas', label: 'Areas', roles: ['dispatcher', 'admin'], icon: MapIcon },
  { to: '/reports', label: 'Daily report', roles: ['dispatcher', 'admin'], icon: BarChart3 },
  { to: '/my', label: 'My parcels', roles: ['customer'], icon: Truck },
  { to: '/track', label: 'Track a parcel', roles: ['customer', 'dispatcher', 'admin'], icon: PackageSearch },
]

interface Props {
  title?: string
  /** Page-level actions, right of the title (keep one primary). */
  actions?: ReactNode
  /** Consistent back navigation for detail pages. */
  back?: { to: string; label: string }
  /** Set when the page opens its own authenticated useLiveEvents socket (it then also delivers notifications). */
  hasLiveSocket?: boolean
  children: ReactNode
}

// Scroll position per history entry, so Back returns to where the user was.
const scrollMemory = new Map<string, number>()

function NavLinks({ onNavigate }: { onNavigate?: () => void }) {
  const { user } = useAuth()
  return (
    <nav className={styles.links} aria-label="Primary">
      {NAV.filter((n) => user && n.roles.includes(user.role)).map((n) => (
        <NavLink
          key={n.to}
          to={n.to}
          end
          onClick={onNavigate}
          onPointerEnter={() => prefetchPath(n.to)}
          onFocus={() => prefetchPath(n.to)}
          className={({ isActive }) => `${styles.link} ${isActive ? styles.active : ''}`}
        >
          <n.icon size={18} aria-hidden="true" />
          {n.label}
        </NavLink>
      ))}
    </nav>
  )
}

function UserCard() {
  const { user, logout } = useAuth()
  return (
    <div className={styles.user}>
      <div className={styles.who}>
        <Avatar className="size-9 text-sm">
          <AvatarFallback aria-hidden="true">{(user?.name ?? '?').trim().slice(0, 1).toUpperCase()}</AvatarFallback>
        </Avatar>
        <div className={styles.whoText}>
          <Truncate text={user?.name ?? ''} className={styles.userName}>
            {user?.name}
          </Truncate>
          <span className={styles.userRole}>{user ? roleLabel(user.role) : ''}</span>
        </div>
      </div>
      <ThemeSegmented />
      <Button variant="secondary" size="sm" block onClick={logout}>
        <LogOut size={16} aria-hidden="true" />
        Sign out
      </Button>
    </div>
  )
}

/**
 * App layout: a fixed, full-height nav column (user card, theme and Sign out pinned at the bottom,
 * always visible) beside a main column that scrolls on its own. On phones the nav lives in a sheet.
 */
export default function AppShell({ title = 'Dashboard', actions, back, hasLiveSocket = false, children }: Props) {
  usePageTitle(title)
  const { user } = useAuth()
  const isCustomer = user?.role === 'customer'
  // One authenticated socket per customer page: this one unless the page already has its own.
  useLiveEvents({ enabled: isCustomer && !hasLiveSocket })
  const loc = useLocation()
  const navType = useNavigationType()
  const [menu, setMenu] = useState(false)
  const viewport = useRef<HTMLDivElement>(null)

  // Remember and restore the main column's scroll position (Back returns to where you were).
  const key = loc.key
  useEffect(() => {
    const vp = viewport.current
    if (!vp) return
    const target = navType === 'POP' ? (scrollMemory.get(key) ?? 0) : 0
    const timers: number[] = []
    if (target > 0) [0, 120, 400, 900].forEach((ms) => timers.push(window.setTimeout(() => { if (vp.scrollTop < target) vp.scrollTop = target }, ms)))
    const onScroll = () => scrollMemory.set(key, vp.scrollTop)
    vp.addEventListener('scroll', onScroll, { passive: true })
    return () => {
      timers.forEach(clearTimeout)
      vp.removeEventListener('scroll', onScroll)
    }
  }, [key, navType])

  return (
    <div className={styles.canvas}>
      <a href="#main" className={styles.skip}>
        Skip to content
      </a>
      <div className={styles.shell}>
        <aside className={styles.nav}>
          <Link to="/" className={styles.brand}>
            raasta
          </Link>
          <NavLinks />
          <UserCard />
        </aside>

        <div className={styles.topbar}>
          <Link to="/" className={styles.brand}>
            raasta
          </Link>
          <div className={styles.topActions}>
            {isCustomer && <NotificationBell />}
            <Tip label="Menu">
              <Button variant="secondary" size="icon" aria-label="Open menu" aria-expanded={menu} onClick={() => setMenu(true)}>
                <Menu aria-hidden="true" />
              </Button>
            </Tip>
          </div>
        </div>
        <Sheet open={menu} onOpenChange={setMenu}>
          <SheetContent side="left" showClose className="gap-4">
            <SheetTitle className={styles.brand}>raasta</SheetTitle>
            <SheetDescription className="sr-only">Navigation and account</SheetDescription>
            <NavLinks onNavigate={() => setMenu(false)} />
            <UserCard />
          </SheetContent>
        </Sheet>

        <ScrollArea className={styles.mainWrap} viewportRef={viewport}>
          <main key={loc.pathname} id="main" tabIndex={-1} className={styles.main}>
            {back && (
              <LinkButton to={back.to} variant="ghost" size="sm" className={styles.back}>
                <ArrowLeft size={16} aria-hidden="true" />
                {back.label}
              </LinkButton>
            )}
            <header className={styles.header}>
              <div className={styles.titleRow}>
                <h1 className={styles.title}>{title}</h1>
              </div>
              <div className={styles.headerActions}>
                {isCustomer && (
                  <span className={styles.bellDesktop}>
                    <NotificationBell />
                  </span>
                )}
                {actions}
              </div>
            </header>
            {children}
          </main>
        </ScrollArea>
      </div>
    </div>
  )
}
