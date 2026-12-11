import { useMutation, useQueryClient } from '@tanstack/react-query'
import { API_PREFIX, ApiError } from '../../api/client'
import { keys } from '../../api/queries'
import type { ParcelPhoto, PhotoStage } from '../../api/types'
import { getSession, setSession } from '../../auth/session'
import { downscaleToJpeg } from './downscale'
import { enqueuePhoto } from './offlineQueue'

function friendly(status: number): string {
  switch (status) {
    case 0:
      return 'Cannot reach the server. Check your connection.'
    case 409:
      return 'A photo can’t be added at this step of the delivery.'
    case 413:
      return 'That photo is too large. Try again.'
    case 415:
      return 'That file isn’t a supported image.'
    case 404:
      return 'This order is not assigned to you.'
    default:
      return 'Could not upload the photo. Try again.'
  }
}

/** Raw-body upload: apiFetch is JSON only, so this talks to fetch directly. */
export async function uploadPhoto(orderId: string, stage: PhotoStage, blob: Blob): Promise<ParcelPhoto> {
  const headers: Record<string, string> = { Accept: 'application/json', 'Content-Type': 'image/jpeg' }
  const session = getSession()
  if (session) headers.Authorization = `Bearer ${session.token}`
  let res: Response
  try {
    res = await fetch(`${API_PREFIX}/orders/${encodeURIComponent(orderId)}/photos/${stage}`, {
      method: 'POST',
      headers,
      body: blob,
    })
  } catch {
    throw new ApiError(0, friendly(0))
  }
  if (!res.ok) {
    if (res.status === 401) setSession(null)
    throw new ApiError(res.status, friendly(res.status))
  }
  return (await res.json()) as ParcelPhoto
}

export interface UploadInput {
  orderId: string
  stage: PhotoStage
  file: Blob
  trackingId?: string
}

/** Result of an upload that could not reach the server: the photo is stored on the phone instead. */
export interface QueuedPhoto {
  queued: true
}
export const isQueued = (r: ParcelPhoto | QueuedPhoto): r is QueuedPhoto => 'queued' in r

/**
 * Downscale first, then upload. With no connection (navigator.onLine false, or the request failed with a
 * network error, ApiError status 0) the JPEG goes to the IndexedDB queue and the call resolves as queued.
 * Server answers (4xx / 5xx) are real errors and are not queued.
 */
export function useUploadPhoto() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: async ({ orderId, stage, file, trackingId }: UploadInput): Promise<ParcelPhoto | QueuedPhoto> => {
      const blob = await downscaleToJpeg(file).catch(() => {
        throw new ApiError(415, friendly(415))
      })
      const park = async (): Promise<QueuedPhoto> => {
        await enqueuePhoto({ orderId, trackingId: trackingId ?? orderId, stage, blob }).catch(() => {
          throw new ApiError(0, 'No connection, and the photo could not be saved on this phone.')
        })
        return { queued: true }
      }
      if (!navigator.onLine) return park()
      try {
        return await uploadPhoto(orderId, stage, blob)
      } catch (e) {
        if (e instanceof ApiError && e.status === 0) return park()
        throw e
      }
    },
    onSuccess: (r, v) => {
      if (isQueued(r)) return
      void qc.invalidateQueries({ queryKey: keys.myTasks })
      void qc.invalidateQueries({ queryKey: keys.order(v.orderId) })
      if (v.trackingId) void qc.invalidateQueries({ queryKey: keys.track(v.trackingId) })
    },
  })
}
