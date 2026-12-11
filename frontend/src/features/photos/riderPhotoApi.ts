import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { API_PREFIX, ApiError } from '../../api/client'
import { keys } from '../../api/queries'
import { getSession, setSession } from '../../auth/session'
import { downscaleToJpeg } from './downscale'

const RIDER_PHOTO_SIDE = 800

function friendly(status: number): string {
  switch (status) {
    case 0:
      return 'Cannot reach the server. Check your connection.'
    case 413:
      return 'That photo is too large. Try a smaller one.'
    case 415:
      return 'That file isn’t a supported image.'
    case 403:
      return 'Only an admin can change a rider’s photo.'
    case 404:
      return 'This rider no longer exists.'
    default:
      return 'Could not save the photo. Try again.'
  }
}

function authHeaders(): Record<string, string> {
  const session = getSession()
  return session ? { Authorization: `Bearer ${session.token}` } : {}
}

/** Raw-body upload (apiFetch is JSON only), same approach as the parcel photo upload. */
async function putRiderPhoto(riderId: string, blob: Blob): Promise<void> {
  let res: Response
  try {
    res = await fetch(`${API_PREFIX}/riders/${encodeURIComponent(riderId)}/photo`, {
      method: 'PUT',
      headers: { ...authHeaders(), 'Content-Type': 'image/jpeg' },
      body: blob,
    })
  } catch {
    throw new ApiError(0, friendly(0))
  }
  if (!res.ok) {
    if (res.status === 401) setSession(null)
    throw new ApiError(res.status, friendly(res.status))
  }
}

/** Authenticated image: an <img> cannot send the bearer token, so fetch the bytes as a Blob. */
async function fetchRiderPhoto(riderId: string, signal?: AbortSignal): Promise<Blob> {
  const res = await fetch(`${API_PREFIX}/riders/${encodeURIComponent(riderId)}/photo`, {
    headers: authHeaders(),
    signal,
  })
  if (!res.ok) throw new ApiError(res.status, `Photo unavailable (${res.status})`)
  return res.blob()
}

export const useRiderPhotoBlob = (riderId: string, enabled: boolean) =>
  useQuery({
    queryKey: keys.riderPhoto(riderId),
    queryFn: ({ signal }) => fetchRiderPhoto(riderId, signal),
    enabled,
    staleTime: 5 * 60_000,
    retry: false,
  })

export function useUploadRiderPhoto() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: async ({ riderId, file }: { riderId: string; file: Blob }) => {
      const blob = await downscaleToJpeg(file, RIDER_PHOTO_SIDE).catch(() => {
        throw new ApiError(415, friendly(415))
      })
      await putRiderPhoto(riderId, blob)
      return blob
    },
    onSuccess: (blob, v) => {
      // Show what we just uploaded instead of a response the HTTP cache may still hold.
      qc.setQueryData(keys.riderPhoto(v.riderId), blob)
      void qc.invalidateQueries({ queryKey: keys.riders })
    },
  })
}
