import { useState } from 'react'
import { Plus } from 'lucide-react'
import { toast } from 'sonner'
import { useAuth } from '../../auth/AuthContext'
import { useRiders } from '../../api/queries'
import AppShell from '../../app/AppShell'
import { useLiveEvents } from '../../realtime/useLiveEvents'
import { Button } from '../../ui'
import AddRiderDialog from './AddRiderDialog'
import RidersTable from './RidersTable'
import styles from './admin.module.css'

export default function AdminPage() {
  useLiveEvents()
  const isAdmin = useAuth().user?.role === 'admin'
  const riders = useRiders()
  const [adding, setAdding] = useState(false)

  return (
    <AppShell
      title="Riders"
      actions={
        isAdmin ? (
          <Button onClick={() => setAdding(true)}>
            <Plus aria-hidden="true" />
            Add rider
          </Button>
        ) : undefined
      }
    >
      <p className={styles.count} aria-live="polite">
        {riders.data ? `${riders.data.length} ${riders.data.length === 1 ? 'rider' : 'riders'}` : ' '}
      </p>
      <div className={styles.layout}>
        <RidersTable canManage={isAdmin} onAdd={() => setAdding(true)} />
      </div>
      <AddRiderDialog
        open={adding}
        onClose={() => setAdding(false)}
        onCreated={() => {
          setAdding(false)
          toast.success('Rider added')
        }}
      />
    </AppShell>
  )
}
