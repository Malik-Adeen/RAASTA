import * as React from 'react'
import { cva, type VariantProps } from 'class-variance-authority'
import { Slot } from 'radix-ui'
import { cn } from '@/lib/utils'

const badgeVariants = cva(
  'inline-flex w-fit shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full border border-transparent px-2.5 py-0.5 text-[13px] font-medium leading-5 transition-colors duration-(--dur-base) ease-(--ease-out)',
  {
    variants: {
      variant: {
        default: 'bg-muted text-foreground border-border',
        outline: 'border-border bg-background text-foreground',
        accent: 'border-primary bg-muted text-foreground',
        success: 'bg-[var(--status-delivered-bg)] text-[var(--status-delivered-fg)]',
        warning: 'bg-[var(--status-pending-bg)] text-[var(--status-pending-fg)]',
        danger: 'bg-[var(--status-failed-bg)] text-[var(--status-failed-fg)]',
        info: 'bg-[var(--status-in-transit-bg)] text-[var(--status-in-transit-fg)]',
        busy: 'bg-[var(--status-out-for-delivery-bg)] text-[var(--status-out-for-delivery-fg)]',
        neutral: 'bg-[var(--status-cancelled-bg)] text-[var(--status-cancelled-fg)]',
      },
    },
    defaultVariants: { variant: 'default' },
  },
)

function Badge({
  className,
  variant,
  asChild = false,
  ...props
}: React.ComponentProps<'span'> & VariantProps<typeof badgeVariants> & { asChild?: boolean }) {
  const Comp = asChild ? Slot.Root : 'span'
  return <Comp data-slot="badge" className={cn(badgeVariants({ variant }), className)} {...props} />
}

// eslint-disable-next-line react-refresh/only-export-components
export { Badge, badgeVariants }
