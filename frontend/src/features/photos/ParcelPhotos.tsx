import { useState } from 'react'
import { Maximize2 } from 'lucide-react'
import type { ParcelPhoto, PhotoStage } from '../../api/types'
import { Segmented } from '../../ui'
import { formatDateTime } from '../../ui/format'
import { fadeInImg } from './fadeIn'
import Lightbox from './Lightbox'
import styles from './photos.module.css'
import { apiUrl } from '../../api/client'

const LABEL: Record<PhotoStage, string> = { pickup: 'At pickup', delivery: 'At delivery' }
const ORDER: PhotoStage[] = ['pickup', 'delivery']

function formatTaken(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return `Taken ${formatDateTime(d)}`
}

interface Props {
  photos: ParcelPhoto[]
  height?: number
  className?: string
  /** Used in alt text and the lightbox caption, e.g. the tracking id. */
  trackingId?: string
  /** The photo is the main content of the view (selected order on dispatch): load it eagerly, high priority. */
  priority?: boolean
}

export function ParcelPhotos({ photos, height = 240, className, trackingId, priority = false }: Props) {
  const available = ORDER.filter((s) => photos.some((p) => p.stage === s))
  const [picked, setPicked] = useState<PhotoStage | null>(null)
  const [zoom, setZoom] = useState(false)

  if (available.length === 0) {
    return (
      <div className={[styles.empty, className ?? ''].join(' ')} style={{ height }}>
        Photos appear when the rider collects the parcel
      </div>
    )
  }

  const latest = available[available.length - 1]
  const stage = picked && available.includes(picked) ? picked : latest
  const photo = photos.find((p) => p.stage === stage) as ParcelPhoto
  const alt = `Parcel ${stage === 'pickup' ? 'at pickup' : 'at delivery'}${trackingId ? `, ${trackingId}` : ''}`
  const items = available.map((s) => {
    const p = photos.find((x) => x.stage === s) as ParcelPhoto
    const when = formatDateTime(p.takenAt)
    return {
      id: s,
      tab: LABEL[s],
      src: apiUrl(p.url),
      alt: `Parcel ${s === 'pickup' ? 'at pickup' : 'at delivery'}${trackingId ? `, ${trackingId}` : ''}`,
      caption: [LABEL[s], when !== '-' ? when : null, trackingId].filter(Boolean).join(' · '),
    }
  })

  return (
    <div className={[styles.wrap, className ?? ''].join(' ')}>
      {available.length > 1 && (
        <Segmented
          aria-label="Photo stage"
          value={stage}
          onChange={(s) => setPicked(s)}
          options={available.map((s) => ({ value: s, label: LABEL[s] }))}
          className="justify-self-start"
        />
      )}
      {/* A button, not a link: it opens the in-page viewer instead of a new tab. */}
      <button type="button" className={styles.well} style={{ height }} onClick={() => setZoom(true)} aria-label={`${alt}. View larger`}>
        <img key={photo.url} className={styles.img} src={apiUrl(photo.url)} alt="" loading={priority ? 'eager' : 'lazy'} fetchPriority={priority ? 'high' : 'auto'} {...fadeInImg} />
        <span className={styles.expand} aria-hidden="true">
          <Maximize2 size={16} />
        </span>
      </button>
      <p className={styles.caption}>
        {available.length === 1 && `${LABEL[stage]}. `}
        {formatTaken(photo.takenAt)}
      </p>
      <Lightbox
        open={zoom}
        onOpenChange={setZoom}
        items={items}
        activeId={stage}
        onActive={(id) => setPicked(id as PhotoStage)}
        title={trackingId ? `Parcel photos, ${trackingId}` : 'Parcel photos'}
      />
    </div>
  )
}
