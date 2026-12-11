import { useEffect, useRef, useState } from 'react'
import { toast } from 'sonner'
import type { ParcelPhoto, PhotoStage } from '../../api/types'
import { Button } from '../../ui'
import { isQueued, useUploadPhoto } from './api'
import { fadeInImg } from './fadeIn'
import styles from './photos.module.css'
import { apiUrl } from '../../api/client'

interface Props {
  orderId: string
  trackingId: string
  stage: PhotoStage
  /** Existing photo from the task, if any. */
  existing?: ParcelPhoto
}

export function PhotoCapture({ orderId, trackingId, stage, existing }: Props) {
  const inputRef = useRef<HTMLInputElement>(null)
  const upload = useUploadPhoto()
  const [preview, setPreview] = useState<string | null>(null)

  useEffect(() => () => { if (preview) URL.revokeObjectURL(preview) }, [preview])

  const onFile = (file: File | undefined) => {
    if (!file) return
    setPreview(URL.createObjectURL(file))
    upload.mutate(
      { orderId, stage, file, trackingId },
      {
        onSuccess: (r) =>
          toast.success(isQueued(r) ? 'Saved on phone, will upload when online' : `${stage === 'pickup' ? 'Pickup' : 'Delivery'} photo saved`),
        onError: (e) => toast.error(e instanceof Error ? e.message : 'Could not upload the photo. Try again.'),
      },
    )
  }

  const src = preview ?? (existing ? apiUrl(existing.url) : null)
  const has = !!existing || upload.isSuccess
  const word = stage === 'pickup' ? 'pickup' : 'delivery'

  return (
    <div className={styles.capture}>
      <input
        ref={inputRef}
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
      {src && (
        <div className={styles.thumbWell}>
          <img className={styles.img} src={src} alt={`Parcel at ${word}, ${trackingId}`} {...fadeInImg} />
        </div>
      )}
      <Button
        size="lg"
        block
        variant={has ? 'secondary' : 'primary'}
        loading={upload.isPending}
        onClick={() => inputRef.current?.click()}
      >
        {has ? 'Retake' : `Take ${word} photo`}
      </Button>
      {upload.isError && (
        <p className={styles.error} role="alert">
          {upload.error instanceof Error ? upload.error.message : 'Could not upload the photo. Try again.'}
        </p>
      )}
    </div>
  )
}
