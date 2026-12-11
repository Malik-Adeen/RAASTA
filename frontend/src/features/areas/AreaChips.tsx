import { Badge } from '@/components/ui/badge'
import styles from './areas.module.css'

interface Props {
  areas?: string[] | null
  home?: string
  /** Show at most this many chips, then "+n". */
  max?: number
}

/** Area chips with the home area first and marked. */
export default function AreaChips({ areas: given, home, max }: Props) {
  const areas = given ?? []
  const rest = areas.filter((a) => a !== home).sort((a, b) => a.localeCompare(b, undefined, { numeric: true }))
  const ordered = home && areas.includes(home) ? [home, ...rest] : rest
  if (ordered.length === 0) return <span className={styles.none}>-</span>
  const shown = max ? ordered.slice(0, max) : ordered
  const more = ordered.length - shown.length
  return (
    <ul className={styles.chipList} aria-label="Areas">
      {shown.map((a) => (
        <li key={a}>
          <Badge variant={a === home ? 'accent' : 'default'}>
            {a}
            {a === home && <span className={styles.homeTag}>home</span>}
          </Badge>
        </li>
      ))}
      {more > 0 && (
        <li>
          <Badge>+{more}</Badge>
        </li>
      )}
    </ul>
  )
}
