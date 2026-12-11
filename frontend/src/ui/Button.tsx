import type { ComponentProps } from 'react'
import { Button as UiButton } from '@/components/ui/button'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { cn } from '@/lib/utils'
import Spinner from './Spinner'

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger'
const MAP = { primary: 'default', secondary: 'secondary', ghost: 'ghost', danger: 'destructive' } as const

interface Props extends Omit<ComponentProps<'button'>, 'ref'> {
  variant?: Variant
  size?: 'sm' | 'md' | 'lg' | 'icon' | 'icon-sm'
  loading?: boolean
  block?: boolean
  /** Shown in a tooltip (and read by screen readers) while the button is disabled, so the user knows what to do next. */
  disabledReason?: string
}

/** Our Button API on top of the shadcn/ui Button. One primary per area; `danger` only inside confirmations. */
export default function Button({
  variant = 'primary',
  size = 'md',
  loading = false,
  block = false,
  className,
  disabled,
  disabledReason,
  children,
  ...rest
}: Props) {
  const btn = (
    <UiButton
      {...rest}
      variant={MAP[variant]}
      size={size}
      className={cn(block && 'w-full', className)}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
    >
      {loading && <Spinner size={16} label="" />}
      {children}
    </UiButton>
  )
  if (!disabled || loading || !disabledReason) return btn
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span tabIndex={0} className={cn('inline-flex rounded-full', block && 'w-full')}>
          {btn}
          <span className="sr-only">{disabledReason}</span>
        </span>
      </TooltipTrigger>
      <TooltipContent>{disabledReason}</TooltipContent>
    </Tooltip>
  )
}
