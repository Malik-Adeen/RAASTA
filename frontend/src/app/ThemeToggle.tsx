import { Monitor, Moon, Sun } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { Segmented, Tip } from '../ui'
import { nextMode, useThemeMode, type ThemeMode } from './theme'

const LABEL: Record<ThemeMode, string> = { system: 'System', light: 'Light', dark: 'Dark' }
const MODES: ThemeMode[] = ['system', 'light', 'dark']
const ICON = { light: Sun, dark: Moon, system: Monitor } as const

/** Desktop: System / Light / Dark segmented control (one choice, arrow keys move). */
export function ThemeSegmented() {
  const [mode, setMode] = useThemeMode()
  return (
    <Segmented
      aria-label="Theme"
      value={mode}
      onChange={setMode}
      options={MODES.map((m) => ({ value: m, label: LABEL[m] }))}
      className="w-full bg-background"
      itemClassName="flex-1 px-2 text-xs"
    />
  )
}

/** Compact icon button that cycles light, dark, system. `floating` pins it to the top-right corner. */
export function ThemeCycleButton({ floating = false }: { floating?: boolean }) {
  const [mode, setMode] = useThemeMode()
  const next = nextMode(mode)
  const Icon = ICON[mode]
  return (
    <Tip label={`Theme: ${LABEL[mode]}. Click for ${LABEL[next].toLowerCase()}.`}>
      <Button
        variant="secondary"
        size="icon"
        className={cn(floating && 'fixed right-4 top-4 z-10')}
        aria-label={`Theme: ${LABEL[mode].toLowerCase()}. Switch to ${LABEL[next].toLowerCase()}.`}
        onClick={() => setMode(next)}
      >
        <Icon aria-hidden="true" />
      </Button>
    </Tip>
  )
}
