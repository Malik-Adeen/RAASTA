import { createContext, useContext } from 'react'
import type { Order } from '../../api/types'
import type { LiveStatus } from '../../realtime/useLiveEvents'

/** What the shell shares with every rider page, so tabs do not repeat queries or sockets. */
export interface RiderApp {
  /** Active tasks, sorted: Now first, then to pick up. */
  tasks: Order[]
  tasksPending: boolean
  tasksError: string | null
  refetchTasks: () => void
  live: LiveStatus
  share: boolean
  setShare: (on: boolean) => void
  /** Real GPS sharing state (no simulation). */
  loc: { lastSentAt: Date | null; error: string | null }
}

export const RiderContext = createContext<RiderApp | null>(null)

export function useRiderApp(): RiderApp {
  const v = useContext(RiderContext)
  if (!v) throw new Error('useRiderApp must be used inside <RiderShell>')
  return v
}
