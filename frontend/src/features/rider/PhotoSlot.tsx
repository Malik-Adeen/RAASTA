import { useEffect, useRef, useState } from 'react'
import { toast } from 'sonner'
import { Camera, Check, CloudOff, Image as ImageIcon, Maximize2 } from 'lucide-react'
import type { ParcelPhoto, PhotoStage } from '../../api/types'
import { Button, Spinner } from '../../ui'
import { formatDateTime } from '../../ui/format'
import { isQueued, usePendingPhoto, useUploadPhoto } from '../photos'
import { fadeInImg } from '../photos/fadeIn'
import Lightbox from '../photos/Lightbox'
import styles from './task.module.css'
import { apiUrl } from '../../api/client'

const WORD: Record<PhotoStage, string> = { pickup: 'Pickup', delivery: 'Delivery' }

interface Props {
  orderId: string
  trackingId: string
  stage: PhotoStage
  /** The photo the server holds for this stage, if any. */
  photo?: ParcelPhoto
  /** False: the step is not reached yet; `reason` says when it opens. */
  enabled: boolean
  reason?: string
  /** History view: show the photo, offer no capture. */
  readOnly?: boolean
}

interface Local {
  url: string
  /** `takenAt` of the server photo when this one was picked: once the server has a newer one, drop the blob. */
  base: string | undefined
}

/**
 * One photo slot (pickup or delivery), always on screen. Two inputs: the camera (capture) and the gallery
 * (no capture), so a rider can also pick a photo already on the phone. The picked file shows at once from a
 * local blob while it is compressed (1280 px JPEG) and uploaded; a failed upload keeps it with a retry.
 */
export default function PhotoSlot({ orderId, trackingId, stage, photo, enabled, reason, readOnly = false }: Props) {
  const cameraRef = useRef<HTMLInputElement>(null)
  const galleryRef = useRef<HTMLInputElement>(null)
  const lastFile = useRef<File | null>(null)
  const upload = useUploadPhoto()
  const queued = usePendingPhoto(orderId, stage)
  const [local, setLocal] = useState<Local | null>(null)
  const [zoom, setZoom] = useState(false)

  useEffect(() => {
    const url = local?.url
    return () => {
      if (url) URL.revokeObjectURL(url)
    }
  }, [local])

  const send = (file: File) => {
    lastFile.current = file
    upload.mutate(
      { orderId, stage, file, trackingId },
      {
        onSuccess: (r) =>
          isQueued(r) ? toast.info(`${WORD[stage]} photo saved on phone`) : toast.success(`${WORD[stage]} photo saved`),
      },
    )
  }
  const onFile = (file: File | undefined) => {
    if (!file) return
    setLocal({ url: URL.createObjectURL(file), base: photo?.takenAt })
    send(file)
  }

  // A photo waiting on the phone (survives a reload) wins over the server photo: it is the newer one.
  const isQueuedHere = !!queued.item && !upload.isPending && !upload.isError
  const showLocal = local && (upload.isPending || upload.isError || photo?.takenAt === local.base)
  const src = isQueuedHere && queued.url ? queued.url : showLocal ? local.url : (photo ? apiUrl(photo.url) : null)
  const has = !!src && !upload.isError
  const word = WORD[stage].toLowerCase()
  const alt = `Parcel at ${word}, ${trackingId}`
  const lock = !enabled || upload.isPending

  return (
    <section className={styles.slot} aria-label={`${WORD[stage]} photo`}>
      <div className={styles.slotHead}>
        <h3 className={styles.slotTitle}>{WORD[stage]} photo</h3>
        {has && !upload.isPending && isQueuedHere && (
          <span className={styles.saved}>
            <CloudOff size={14} aria-hidden="true" /> Saved on phone
          </span>
        )}
        {has && !upload.isPending && !isQueuedHere && (
          <span className={styles.saved}>
            <Check size={14} aria-hidden="true" /> Saved
          </span>
        )}
      </div>

      <div className={styles.well} data-disabled={!enabled || undefined}>
        {src ? (
          <button type="button" className={styles.thumbBtn} onClick={() => setZoom(true)} aria-label={`${alt}. View larger`} disabled={upload.isPending}>
            <img className={styles.thumb} src={src} alt="" loading="lazy" {...fadeInImg} />
            <span className={styles.expand} aria-hidden="true">
              <Maximize2 size={14} />
            </span>
          </button>
        ) : (
          <div className={styles.empty}>
            <Camera size={26} aria-hidden="true" />
            <p>{!enabled ? reason : readOnly ? `No ${word} photo` : `No ${word} photo yet`}</p>
          </div>
        )}
        {upload.isPending && (
          <div className={styles.uploading} role="status">
            <Spinner size={18} label="" /> Uploading
          </div>
        )}
      </div>
      {isQueuedHere && !upload.isPending && (
        <p className={styles.taken} role="status">
          Saved on phone — will upload when online
        </p>
      )}
      {photo && !isQueuedHere && !upload.isPending && !upload.isError && <p className={styles.taken}>Taken {formatDateTime(photo.takenAt)}</p>}

      {upload.isError && (
        <div className={styles.error} role="alert">
          <span>{upload.error instanceof Error ? upload.error.message : 'Could not upload the photo.'}</span>
          <Button size="sm" variant="secondary" onClick={() => lastFile.current && send(lastFile.current)}>
            Retry
          </Button>
        </div>
      )}

      {!readOnly && (
        <div className={styles.slotActions}>
          <input
            ref={cameraRef}
            className="visually-hidden"
            type="file"
            accept="image/*"
            capture="environment"
            tabIndex={-1}
            aria-hidden="true"
            onChange={(e) => {
              onFile(e.target.files?.[0])
              e.target.value = ''
            }}
          />
          <input
            ref={galleryRef}
            className="visually-hidden"
            type="file"
            accept="image/*"
            tabIndex={-1}
            aria-hidden="true"
            onChange={(e) => {
              onFile(e.target.files?.[0])
              e.target.value = ''
            }}
          />
          <Button
            size="lg"
            variant={has ? 'secondary' : 'primary'}
            disabled={lock}
            disabledReason={!enabled ? reason : undefined}
            onClick={() => cameraRef.current?.click()}
            aria-label={`${has ? 'Retake' : 'Take'} ${word} photo`}
          >
            <Camera aria-hidden="true" />
            {has ? 'Retake' : 'Take photo'}
          </Button>
          <Button
            size="lg"
            variant="secondary"
            disabled={lock}
            disabledReason={!enabled ? reason : undefined}
            onClick={() => galleryRef.current?.click()}
            aria-label={`Choose ${word} photo from gallery`}
          >
            <ImageIcon aria-hidden="true" />
            Choose from gallery
          </Button>
        </div>
      )}

      {src && (
        <Lightbox
          open={zoom}
          onOpenChange={setZoom}
          items={[{ id: stage, tab: WORD[stage], src, alt, caption: [WORD[stage], photo ? formatDateTime(photo.takenAt) : null, trackingId].filter(Boolean).join(' · ') }]}
          activeId={stage}
          onActive={() => {}}
          title={`${WORD[stage]} photo, ${trackingId}`}
        />
      )}
    </section>
  )
}
