import { useEffect, useRef, useState } from 'react'

const reducedMotion = () =>
  typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches

const easeOut = (t: number) => 1 - (1 - t) ** 3

/**
 * Animates a number from its currently shown value to `target` (first run: from 0).
 * With prefers-reduced-motion the target is returned as is, with no animation.
 */
export function useCountUp(target: number, durationMs = 700): number {
  const [reduced] = useState(reducedMotion)
  const [shown, setShown] = useState(0)
  const current = useRef(0)

  useEffect(() => {
    if (reduced) return
    const from = current.current
    if (from === target) return
    const start = performance.now()
    let raf = 0
    const tick = (now: number) => {
      const t = Math.min(1, (now - start) / durationMs)
      const v = t >= 1 ? target : Math.round(from + (target - from) * easeOut(t))
      current.current = v
      setShown(v)
      if (t < 1) raf = requestAnimationFrame(tick)
    }
    raf = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(raf)
  }, [target, durationMs, reduced])

  return reduced ? target : shown
}

/** Counts how many times `value` changed after it first became defined (0 until then). */
export function useChangeCount(value: number | undefined): number {
  const [prev, setPrev] = useState(value)
  const [count, setCount] = useState(0)
  if (prev !== value) {
    setPrev(value)
    if (prev !== undefined) setCount(count + 1)
  }
  return count
}
