import type { Role } from '../api/types'

/** Home page per role. */
export const HOME: Record<Role, string> = {
  rider: '/rider',
  admin: '/dispatch',
  dispatcher: '/dispatch',
  customer: '/my',
}
