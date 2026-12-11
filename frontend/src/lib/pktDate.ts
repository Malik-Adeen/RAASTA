/** Calendar dates in Asia/Karachi (UTC+5, no DST), as `YYYY-MM-DD` strings: the day the daily report is cut on. */
const OFFSET_MS = 5 * 3600_000

export const PKT_DATE = /^\d{4}-\d{2}-\d{2}$/

/** Today in Karachi, whatever the browser's own zone is. */
export const todayPkt = (now: number = Date.now()): string => new Date(now + OFFSET_MS).toISOString().slice(0, 10)

/** Shift a `YYYY-MM-DD` string by whole days (pure calendar arithmetic, so DST never matters). */
export function addDays(date: string, days: number): string {
  const d = new Date(`${date}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + days)
  return d.toISOString().slice(0, 10)
}

/** "Wednesday 2 December 2026" */
export function longDate(date: string): string {
  return new Intl.DateTimeFormat('en-GB', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' }).format(
    new Date(`${date}T00:00:00Z`),
  )
}
