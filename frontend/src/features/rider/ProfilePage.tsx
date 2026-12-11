import { Download, Phone, Share } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import { useMyProfile } from '../../api/queries'
import { ThemeSegmented } from '../../app/ThemeToggle'
import { useAuth } from '../../auth/AuthContext'
import { Button, usePageTitle } from '../../ui'
import { formatPkr } from '../../ui/format'
import AreaChips from '../areas/AreaChips'
import { RiderAvatar } from '../photos'
import { useInstall } from './installPrompt'
import styles from './rider.module.css'

export default function ProfilePage() {
  usePageTitle('Profile')
  const { user, logout } = useAuth()
  const q = useMyProfile()
  const p = q.data
  const install = useInstall()

  return (
    <div className={styles.page}>
      <h1 className={styles.h1}>Profile</h1>

      <section className={styles.panel} aria-label="About you">
        <div className={styles.profileHead}>
          {user && <RiderAvatar riderId={user.id} hasPhoto={p?.hasPhoto ?? false} name={user.name} size={72} zoomable />}
          <div className={styles.profileName}>
            <p className={styles.bigName}>{p?.name ?? user?.name}</p>
            <p className={styles.note}>{p ? (p.vehicle === 'van' ? 'Van rider' : 'Bike rider') : <Skeleton className="h-4 w-24" />}</p>
          </div>
        </div>
        <dl className={styles.facts}>
          <div>
            <dt>Phone</dt>
            <dd>
              {q.isPending ? (
                <Skeleton className="h-5 w-32" />
              ) : p?.phone ? (
                <a href={`tel:${p.phone}`} className={styles.inlineLink}>
                  <Phone size={14} aria-hidden="true" /> {p.phone}
                </a>
              ) : (
                '-'
              )}
            </dd>
          </div>
          <div>
            <dt>Home area</dt>
            <dd>{q.isPending ? <Skeleton className="h-5 w-20" /> : p?.zone || '-'}</dd>
          </div>
          <div>
            <dt>Areas you cover</dt>
            <dd>{q.isPending ? <Skeleton className="h-6 w-40" /> : <AreaChips areas={p?.areas} home={p?.zone} />}</dd>
          </div>
        </dl>
      </section>

      <section aria-labelledby="today-h">
        <h2 id="today-h" className={styles.h2}>
          Today
        </h2>
        <dl className={styles.stats}>
          <div className={styles.stat}>
            <dd className={styles.statValue}>{p ? p.today.deliveredCount : <Skeleton className="h-6 w-10" />}</dd>
            <dt className={styles.statLabel}>Delivered</dt>
          </div>
          <div className={styles.stat}>
            <dd className={styles.statValue}>{p ? p.today.failedCount : <Skeleton className="h-6 w-10" />}</dd>
            <dt className={styles.statLabel}>Failed</dt>
          </div>
          <div className={styles.stat}>
            <dd className={styles.statValue}>{p ? formatPkr(p.today.codCollectedPkr) : <Skeleton className="h-6 w-20" />}</dd>
            <dt className={styles.statLabel}>COD collected</dt>
          </div>
        </dl>
      </section>

      <section className={styles.panel} aria-labelledby="theme-h">
        <h2 id="theme-h" className={styles.h2}>
          Theme
        </h2>
        <ThemeSegmented />
      </section>

      {install.state !== 'hidden' && (
        <section className={styles.panel} aria-labelledby="install-h">
          <h2 id="install-h" className={styles.h2}>
            Install app
          </h2>
          {install.state === 'prompt' ? (
            <>
              <p className={styles.note}>Add Raasta to your home screen. It opens full screen and keeps photos you take offline.</p>
              <Button variant="secondary" size="lg" block onClick={() => void install.install()}>
                <Download aria-hidden="true" /> Install app
              </Button>
            </>
          ) : (
            <p className={styles.note}>
              To install: tap <Share size={14} aria-hidden="true" style={{ verticalAlign: '-2px' }} /> Share, then “Add to Home Screen”.
            </p>
          )}
        </section>
      )}

      <Button variant="secondary" size="lg" block onClick={logout}>
        Sign out
      </Button>
    </div>
  )
}
