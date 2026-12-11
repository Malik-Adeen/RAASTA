import styles from './AreaMap.module.css'

/** Small key on the map. */
export default function Legend({ mode }: { mode: 'areas' | 'riders' }) {
  const items =
    mode === 'riders'
      ? [
          ['free', 'Free'],
          ['busy', 'On delivery'],
          ['offline', 'Offline'],
        ]
      : [
          ['covered', 'Covered'],
          ['uncovered', 'Uncovered'],
          ['urgent', 'Uncovered, orders waiting'],
        ]
  return (
    <ul className={styles.legend} aria-label="Legend">
      {items.map(([k, label]) => (
        <li key={k}>
          <span className={`${styles.legendDot} ${styles[`lg_${k}`]}`} aria-hidden="true" />
          {label}
        </li>
      ))}
    </ul>
  )
}
