import { useRef, useState } from 'react'
import { Copy, Share2 } from 'lucide-react'
import { toast } from 'sonner'
import { Input } from '@/components/ui/input'
import { Button } from '../../ui'
import styles from './tracking.module.css'

export default function ShareBar({ trackingId }: { trackingId: string }) {
  const url = `${location.origin}/track/${encodeURIComponent(trackingId)}`
  const [copied, setCopied] = useState(false)
  const [manual, setManual] = useState(false)
  const inputRef = useRef<HTMLInputElement>(null)
  const canShare = typeof navigator !== 'undefined' && typeof navigator.share === 'function'

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(url)
      setCopied(true)
      setManual(false)
      toast.success('Tracking link copied')
      setTimeout(() => setCopied(false), 2000)
    } catch {
      setManual(true)
      toast.error('Could not copy automatically. Select the link below and copy it.')
      setTimeout(() => inputRef.current?.select(), 0)
    }
  }

  const share = async () => {
    try {
      await navigator.share({ title: `Parcel ${trackingId}`, url })
    } catch {
      /* dismissed */
    }
  }

  return (
    <div className={styles.share}>
      <div className={styles.shareBtns}>
        <Button variant="secondary" size="sm" onClick={() => void copy()}>
          <Copy aria-hidden="true" />
          {copied ? 'Link copied' : 'Copy link'}
        </Button>
        {canShare && (
          <Button variant="secondary" size="sm" onClick={() => void share()}>
            <Share2 aria-hidden="true" />
            Share
          </Button>
        )}
      </div>
      <span className="visually-hidden" role="status">
        {copied ? 'Link copied to clipboard' : ''}
      </span>
      {manual && (
        <Input
          ref={inputRef}
          className="h-10 bg-muted"

          readOnly
          value={url}
          aria-label="Tracking link"
          onFocus={(e) => e.currentTarget.select()}
        />
      )}
    </div>
  )
}
