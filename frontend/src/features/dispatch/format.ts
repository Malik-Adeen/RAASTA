import { formatDate, formatDateTime } from '../../ui/format'

/** Short created-at: "5 min ago" / "3 h ago" for today, else "3 Dec". */
export function shortDate(iso: string | null | undefined, now: number = Date.now()): string {
  if (!iso) return '-'
  const t = Date.parse(iso)
  if (Number.isNaN(t)) return '-'
  const sec = Math.max(0, Math.round((now - t) / 1000))
  if (sec < 45) return 'just now'
  const min = Math.round(sec / 60)
  if (min < 60) return `${min} min ago`
  const h = Math.round(min / 60)
  if (h < 24) return `${h} h ago`
  return formatDate(new Date(t))
}

/** Relative text that works for past and future: "in 2 h", "15 min ago". */
export function relativeFromNow(iso: string | null | undefined, now: number = Date.now()): string {
  if (!iso) return '-'
  const t = Date.parse(iso)
  if (Number.isNaN(t)) return '-'
  const diff = Math.round((t - now) / 60000)
  const abs = Math.abs(diff)
  const text = abs < 1 ? 'now' : abs < 60 ? `${abs} min` : abs < 1440 ? `${Math.round(abs / 60)} h` : `${Math.round(abs / 1440)} d`
  if (text === 'now') return 'now'
  return diff > 0 ? `in ${text}` : `${text} ago`
}

export function clockTime(iso: string | null | undefined): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '-'
  return formatDateTime(d)
}

const DETAIL = /^(house|h\.?\s?no|flat|plot|street|st\.?|lane|apartment|apt|office|shop|floor)\b/i
const CITY = /^(islamabad|rawalpindi|pakistan)$/i

/**
 * The area of an address, for dense table cells:
 * "House 9, Street 14, G-10, Islamabad" -> "G-10". Falls back to the first part.
 */
export function shortAddress(address: string): string {
  const parts = address.split(',').map((p) => p.trim()).filter(Boolean)
  const area = parts.find((p) => !DETAIL.test(p) && !CITY.test(p))
  return area ?? parts[0] ?? address
}
