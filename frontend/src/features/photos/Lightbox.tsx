import { useRef, type KeyboardEvent } from 'react'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Segmented } from '../../ui'
import { fadeInImg } from './fadeIn'

export interface LightboxItem {
  id: string
  /** Short switch label ("At pickup"). */
  tab: string
  src: string
  alt: string
  /** Stage, time and tracking id, e.g. "At pickup · 2 Dec, 7:20 pm · PK-26-00123". */
  caption: string
}

interface Props {
  open: boolean
  onOpenChange: (open: boolean) => void
  items: LightboxItem[]
  activeId: string
  onActive: (id: string) => void
  title: string
}

/**
 * In-page photo viewer (shadcn Dialog). Large image, pickup/delivery switch (Left/Right arrow keys too),
 * caption. Esc or a click outside closes it and focus returns to the photo that opened it.
 */
export default function Lightbox({ open, onOpenChange, items, activeId, onActive, title }: Props) {
  const idx = Math.max(0, items.findIndex((i) => i.id === activeId))
  const item = items[idx]
  const imgRef = useRef<HTMLDivElement>(null)

  const onKeyDown = (e: KeyboardEvent) => {
    if (items.length < 2) return
    if (e.key === 'ArrowRight' || e.key === 'ArrowLeft') {
      e.preventDefault()
      const step = e.key === 'ArrowRight' ? 1 : -1
      onActive(items[(idx + step + items.length) % items.length].id)
    }
  }

  if (!item) return null
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-[min(96vw,980px)] gap-3 p-4" onKeyDown={onKeyDown}>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>{item.caption}</DialogDescription>
        </DialogHeader>
        {items.length > 1 && (
          <Segmented
            aria-label="Photo stage"
            value={item.id}
            onChange={onActive}
            options={items.map((i) => ({ value: i.id, label: i.tab }))}
            className="self-start"
          />
        )}
        <div ref={imgRef} className="grid min-h-[40dvh] place-items-center overflow-hidden rounded-lg bg-muted">
          <img key={item.src} src={item.src} alt={item.alt} className="max-h-[68dvh] w-full scale-[0.98] object-contain opacity-0 transition-[opacity,scale] duration-(--dur-base) ease-(--ease-out) data-[loaded]:scale-100 data-[loaded]:opacity-100" {...fadeInImg} />
        </div>
        {items.length > 1 && <p className="text-xs text-muted-foreground">Use the left and right arrow keys to switch photos.</p>}
      </DialogContent>
    </Dialog>
  )
}
