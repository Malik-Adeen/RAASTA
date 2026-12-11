import type { HTMLAttributes, ReactNode } from 'react'
import styles from './Panel.module.css'

interface Props extends Omit<HTMLAttributes<HTMLElement>, 'title'> {
  title?: ReactNode
  actions?: ReactNode
  /** Remove the inner padding (tables, maps). */
  flush?: boolean
}

export default function Panel({ title, actions, flush, className, children, ...rest }: Props) {
  return (
    <section {...rest} className={`${styles.panel} ${className ?? ''}`}>
      {(title || actions) && (
        <header className={styles.head}>
          {title && <h2 className={styles.title}>{title}</h2>}
          {actions}
        </header>
      )}
      <div className={flush ? undefined : styles.body}>{children}</div>
    </section>
  )
}
