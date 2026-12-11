/** Shared money and date formats: one look everywhere. */

export const formatPkr = (n: number): string => `PKR ${n.toLocaleString('en-PK')}`

const toDate = (v: string | Date): Date | null => {
  const d = v instanceof Date ? v : new Date(v)
  return Number.isNaN(d.getTime()) ? null : d
}

const lower = (s: string) => s.replace(/\b(AM|PM)\b/g, (m) => m.toLowerCase())

/** "7:20 pm" */
export function formatTime(v: string | Date): string {
  const d = toDate(v)
  if (!d) return '-'
  return lower(d.toLocaleTimeString('en-GB', { hour: 'numeric', minute: '2-digit', hour12: true }))
}

/** "2 Dec" */
export function formatDate(v: string | Date): string {
  const d = toDate(v)
  if (!d) return '-'
  return d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })
}

/** "2 Dec, 7:20 pm" */
export function formatDateTime(v: string | Date): string {
  const d = toDate(v)
  if (!d) return '-'
  return `${formatDate(d)}, ${formatTime(d)}`
}
