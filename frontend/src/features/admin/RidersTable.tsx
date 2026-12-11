import { Link } from 'react-router-dom'
import { useMemo, useRef, useState } from 'react'
import { ImagePlus, MapPinned, MoreHorizontal, Power, PowerOff, Search } from 'lucide-react'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Skeleton } from '@/components/ui/skeleton'
import { useRiders, useSetRiderActive } from '../../api/queries'
import type { Rider } from '../../api/types'
import { Button, ConfirmDialog, EmptyState, Panel, RelativeTime, Segmented, Tip, Truncate, useSlashFocus } from '../../ui'
import AreaChips from '../areas/AreaChips'
import { prefetchRiderDetail } from '../../app/pages'
import EditAreasDialog from '../areas/EditAreasDialog'
import { RiderAvatar, useUploadRiderPhoto } from '../photos'
import styles from './admin.module.css'
import { relativeTime } from './relativeTime'

type Filter = 'all' | 'active' | 'inactive'
const FILTERS: { id: Filter; label: string }[] = [
  { id: 'all', label: 'All' },
  { id: 'active', label: 'Active' },
  { id: 'inactive', label: 'Inactive' },
]

export default function RidersTable({ canManage = false, onAdd }: { canManage?: boolean; onAdd?: () => void }) {
  const riders = useRiders()
  const setActive = useSetRiderActive()
  const uploadPhoto = useUploadRiderPhoto()
  const fileRef = useRef<HTMLInputElement>(null)
  const searchRef = useRef<HTMLInputElement>(null)
  useSlashFocus(searchRef)
  const photoFor = useRef<Rider | null>(null)
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState<Filter>('all')
  const [confirm, setConfirm] = useState<Rider | null>(null)
  const [editing, setEditing] = useState<Rider | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)
  const [busyId, setBusyId] = useState<string | null>(null)

  const rows = useMemo(() => {
    const q = query.trim().toLowerCase()
    return (riders.data ?? []).filter((r) => {
      if (filter === 'active' && !r.active) return false
      if (filter === 'inactive' && r.active) return false
      return !q || r.name.toLowerCase().includes(q) || r.zone.toLowerCase().includes(q) || r.areas.some((a) => a.toLowerCase().includes(q))
    })
  }, [riders.data, query, filter])

  const apply = (r: Rider, active: boolean) => {
    setActionError(null)
    setBusyId(r.id)
    setActive.mutate(
      { id: r.id, active },
      {
        onSuccess: () => toast.success(`${r.name} ${active ? 'activated' : 'deactivated'}`),
        onError: (e) => {
          setActionError(`${r.name}: ${e.message}`)
          toast.error(`${r.name}: ${e.message}`)
        },
        onSettled: () => setBusyId(null),
      },
    )
  }

  const pickPhoto = (r: Rider) => {
    photoFor.current = r
    fileRef.current?.click()
  }

  const onPhotoFile = (file: File | undefined) => {
    const r = photoFor.current
    if (fileRef.current) fileRef.current.value = '' // allow picking the same file again
    if (!file || !r) return
    setActionError(null)
    setBusyId(r.id)
    uploadPhoto.mutate(
      { riderId: r.id, file },
      {
        onSuccess: () => toast.success(`Photo saved for ${r.name}`),
        onError: (e) => {
          setActionError(`${r.name}: ${e.message}`)
          toast.error(`${r.name}: ${e.message}`)
        },
        onSettled: () => setBusyId(null),
      },
    )
  }

  // Deactivating always asks first (it stops new orders); activating is harmless and runs at once.
  const onToggle = (r: Rider) => {
    if (r.active) setConfirm(r)
    else apply(r, true)
  }

  let body
  if (riders.isPending) {
    body = (
      <div className={styles.skelRows} aria-busy="true" aria-label="Loading riders">
        {Array.from({ length: 5 }, (_, i) => (
          <Skeleton key={i} className="h-14" />
        ))}
      </div>
    )
  } else if (riders.isError) {
    body = (
      <div className={styles.errorBox} role="alert">
        <p>{riders.error.message}</p>
        <Button variant="secondary" size="sm" onClick={() => void riders.refetch()}>
          Retry
        </Button>
      </div>
    )
  } else if (riders.data.length === 0) {
    body = (
      <EmptyState
        title="No riders yet"
        description={canManage ? 'Add a rider to start assigning orders.' : 'An admin needs to add riders before orders can be assigned.'}
        action={canManage && onAdd ? <Button onClick={onAdd}>Add rider</Button> : undefined}
      />
    )
  } else if (rows.length === 0) {
    body = (
      <EmptyState
        title="No riders match"
        description="Try a different search or filter."
        action={
          <Button
            variant="secondary"
            size="sm"
            onClick={() => {
              setQuery('')
              setFilter('all')
            }}
          >
            Clear search and filter
          </Button>
        }
      />
    )
  } else {
    body = (
      <ScrollArea orientation="horizontal">
        <table className={styles.table}>
          <thead>
            <tr>
              <th scope="col">Name</th>
              <th scope="col">Phone</th>
              <th scope="col">Vehicle</th>
              <th scope="col">Areas</th>
              <th scope="col">Status</th>
              <th scope="col" className={styles.num}>
                Load
              </th>
              <th scope="col">Last seen</th>
              {canManage && (
                <th scope="col">
                  <span className="visually-hidden">Actions</span>
                </th>
              )}
            </tr>
          </thead>
          <tbody className="stagger-fade">
            {rows.map((r) => (
              <tr key={r.id}>
                <th scope="row" className={styles.name}>
                  <Link to={`/riders/${encodeURIComponent(r.id)}`} className={styles.nameCell} onPointerEnter={prefetchRiderDetail} onFocus={prefetchRiderDetail}>
                    <RiderAvatar riderId={r.id} hasPhoto={r.hasPhoto} name={r.name} size={40} />
                    <Truncate text={r.name} className={styles.nameText}>
                      {r.name}
                    </Truncate>
                  </Link>
                </th>
                <td>{r.phone || '-'}</td>
                <td className={styles.cap}>{r.vehicle}</td>
                <td className={styles.areasCell}>
                  <AreaChips areas={r.areas} home={r.zone} />
                </td>
                <td>
                  <Badge variant={r.active ? 'success' : 'neutral'}>{r.active ? 'Active' : 'Inactive'}</Badge>
                </td>
                <td className={styles.num}>{r.load}</td>
                <td className={styles.muted}>
                  <RelativeTime iso={r.lastSeenAt} text={relativeTime(r.lastSeenAt)} />
                </td>
                {canManage && (
                  <td className={styles.actions}>
                    <DropdownMenu>
                      <Tip label={`Actions for ${r.name}`}>
                        <DropdownMenuTrigger asChild>
                          <Button variant="ghost" size="icon-sm" loading={busyId === r.id} aria-label={`Actions for ${r.name}`}>
                            <MoreHorizontal aria-hidden="true" />
                          </Button>
                        </DropdownMenuTrigger>
                      </Tip>
                      <DropdownMenuContent align="end">
                        <DropdownMenuLabel>{r.name}</DropdownMenuLabel>
                        <DropdownMenuItem onSelect={() => setEditing(r)}>
                          <MapPinned aria-hidden="true" />
                          Edit areas
                        </DropdownMenuItem>
                        <DropdownMenuItem onSelect={() => pickPhoto(r)}>
                          <ImagePlus aria-hidden="true" />
                          {r.hasPhoto ? 'Replace photo' : 'Add photo'}
                        </DropdownMenuItem>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem variant={r.active ? 'destructive' : 'default'} onSelect={() => onToggle(r)}>
                          {r.active ? <PowerOff aria-hidden="true" /> : <Power aria-hidden="true" />}
                          {r.active ? 'Deactivate' : 'Activate'}
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </table>
      </ScrollArea>
    )
  }

  return (
    <Panel flush>
      <div className={styles.toolbar}>
        <div className={styles.searchBox}>
          <Search size={16} aria-hidden="true" />
          <Input
            ref={searchRef}
            type="search"
            className={styles.searchInput}
            placeholder="Search by name or area"
            aria-label="Search riders by name or area"
            aria-keyshortcuts="/"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
          <kbd className={styles.kbd} aria-hidden="true">/</kbd>
        </div>
        <Segmented aria-label="Filter by status" value={filter} onChange={setFilter} options={FILTERS.map((f) => ({ value: f.id, label: f.label }))} />
      </div>
      <input
        ref={fileRef}
        className="visually-hidden"
        type="file"
        accept="image/jpeg,image/png,image/webp"
        tabIndex={-1}
        aria-hidden="true"
        onChange={(e) => onPhotoFile(e.target.files?.[0])}
      />
      {actionError && (
        <p className={styles.inlineError} role="alert">
          {actionError}
        </p>
      )}
      {body}

      <EditAreasDialog rider={editing} onClose={() => setEditing(null)} onSaved={() => setEditing(null)} />

      <ConfirmDialog
        open={!!confirm}
        onOpenChange={(o) => !o && setConfirm(null)}
        title={`Deactivate ${confirm?.name ?? 'rider'}?`}
        description={
          confirm && (
            <>
              {confirm.name} stops receiving new orders and no longer counts as area coverage.{' '}
              {confirm.load > 0
                ? `Their ${confirm.load} active ${confirm.load === 1 ? 'order stays' : 'orders stay'} assigned to them.`
                : 'They have no active orders.'}{' '}
              You can activate them again at any time.
            </>
          )
        }
        confirmLabel="Deactivate"
        cancelLabel="Keep active"
        onConfirm={() => {
          if (confirm) apply(confirm, false)
          setConfirm(null)
        }}
      />
    </Panel>
  )
}
