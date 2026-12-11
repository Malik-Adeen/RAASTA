import { Toaster as Sonner, type ToasterProps } from 'sonner'
import { useResolvedTheme } from '@/app/theme'

/** Toasts for action feedback. Colours come from our tokens, theme follows data-theme. */
function Toaster(props: ToasterProps) {
  const theme = useResolvedTheme()
  return (
    <Sonner
      theme={theme}
      position="bottom-right"
      closeButton
      offset={16}
      mobileOffset={12}
      style={
        {
          '--normal-bg': 'var(--surface)',
          '--normal-text': 'var(--ink)',
          '--normal-border': 'var(--line-strong)',
          '--success-bg': 'var(--status-delivered-bg)',
          '--success-text': 'var(--status-delivered-fg)',
          '--success-border': 'var(--status-delivered-fg)',
          '--error-bg': 'var(--status-failed-bg)',
          '--error-text': 'var(--status-failed-fg)',
          '--error-border': 'var(--status-failed-fg)',
          '--border-radius': '16px',
          fontFamily: 'var(--font-sans)',
        } as React.CSSProperties
      }
      toastOptions={{ classNames: { description: '!text-current opacity-80' } }}
      {...props}
    />
  )
}

export { Toaster }
