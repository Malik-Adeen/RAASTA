import { useEffect } from 'react'

/**
 * Sets document.title per route ("Orders · Raasta") so tabs, history and screen readers name the page.
 * null/undefined leaves the title alone: wrappers like RequireRole run their effect after the page's,
 * and must not overwrite it.
 */
export function usePageTitle(title: string | null | undefined) {
  useEffect(() => {
    if (title) document.title = `${title} · Raasta`
  }, [title])
}
