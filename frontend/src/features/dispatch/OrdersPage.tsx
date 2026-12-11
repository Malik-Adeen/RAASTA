import { useSearchParams } from 'react-router-dom'
import AppShell from '../../app/AppShell'
import { useLiveEvents } from '../../realtime/useLiveEvents'
import { LinkButton } from '../../ui'
import OrderDetailPanel from './OrderDetailPanel'
import OrdersTable from './OrdersTable'
import styles from './OrdersPage.module.css'

export default function OrdersPage() {
  useLiveEvents()
  const [sp, setSp] = useSearchParams()
  const selected = sp.get('order')

  const select = (id: string | null) =>
    setSp(
      (prev) => {
        const next = new URLSearchParams(prev)
        if (id) next.set('order', id)
        else next.delete('order')
        return next
      },
      { replace: true },
    )

  return (
    <AppShell title="Orders" actions={<LinkButton to="/book">New order</LinkButton>}>
      <div className={`${styles.layout} ${selected ? styles.withDetail : ''}`}>
        <div className={styles.table}>
          <OrdersTable selectedId={selected} onSelect={select} />
        </div>
        {selected && (
          <aside className={styles.detail}>
            <OrderDetailPanel key={selected} orderId={selected} onClose={() => select(null)} />
          </aside>
        )}
      </div>
    </AppShell>
  )
}
