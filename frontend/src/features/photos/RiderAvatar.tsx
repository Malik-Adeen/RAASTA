import { useEffect, useState } from 'react'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { cn } from '@/lib/utils'
import { API_PREFIX } from '../../api/client'
import Lightbox from './Lightbox'
import { useRiderPhotoBlob } from './riderPhotoApi'

function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean)
  if (parts.length === 0) return '?'
  const first = parts[0][0] ?? ''
  const last = parts.length > 1 ? (parts[parts.length - 1][0] ?? '') : ''
  return (first + last).toUpperCase()
}

interface Props {
  name: string
  size: number
  className?: string
  /** Round (default) or rounded square. */
  shape?: 'round' | 'soft'
  /** Clicking the photo opens it large in an in-page viewer. */
  zoomable?: boolean
}

function Frame({ name, size, className, shape = 'round', src, zoomable }: Props & { src: string | null }) {
  const [zoom, setZoom] = useState(false)
  const avatar = (
    <Avatar className={cn(shape === 'soft' && 'rounded-[var(--radius-well)]', className)} style={{ width: size, height: size, fontSize: Math.round(size * 0.38) }}>
      {src && <AvatarImage src={src} alt={`Photo of ${name}`} />}
      <AvatarFallback aria-hidden="true" className={shape === 'soft' ? 'rounded-none' : undefined}>
        {initials(name)}
      </AvatarFallback>
    </Avatar>
  )
  if (!zoomable || !src) return avatar
  return (
    <>
      <button type="button" className="shrink-0 cursor-zoom-in rounded-full" onClick={() => setZoom(true)} aria-label={`View photo of ${name} larger`}>
        {avatar}
      </button>
      <Lightbox
        open={zoom}
        onOpenChange={setZoom}
        items={[{ id: 'rider', tab: 'Photo', src, alt: `Photo of ${name}`, caption: name }]}
        activeId="rider"
        onActive={() => {}}
        title={`Photo of ${name}`}
      />
    </>
  )
}

/** Staff-side avatar: loads GET /riders/{id}/photo with the bearer token. */
export function RiderAvatar({
  riderId,
  hasPhoto,
  hideIfMissing = false,
  ...rest
}: Props & { riderId: string; hasPhoto: boolean; hideIfMissing?: boolean }) {
  const q = useRiderPhotoBlob(riderId, hasPhoto)
  const [src, setSrc] = useState<string | null>(null)
  useEffect(() => {
    if (!q.data) {
      setSrc(null)
      return
    }
    const url = URL.createObjectURL(q.data)
    setSrc(url)
    return () => URL.revokeObjectURL(url)
  }, [q.data])
  if (hideIfMissing && !src) return null
  return <Frame {...rest} src={src} />
}

/** Public avatar for the tracking page: a plain <img> on the public route. */
export function TrackRiderAvatar({ trackingId, ...rest }: Props & { trackingId: string }) {
  return <Frame {...rest} src={`${API_PREFIX}/track/${encodeURIComponent(trackingId)}/rider-photo`} />
}
