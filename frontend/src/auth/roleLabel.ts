import type { Role } from '../api/types'

/** Sentence case: "Dispatcher". */
export const roleLabel = (r: Role): string => r.charAt(0).toUpperCase() + r.slice(1)
