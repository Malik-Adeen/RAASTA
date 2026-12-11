import * as React from 'react'
import { cva, type VariantProps } from 'class-variance-authority'
import { Slot } from 'radix-ui'
import { cn } from '@/lib/utils'

/** shadcn/ui Button, restyled to our pill buttons (orange primary = --accent-strong). */
const buttonVariants = cva(
  "inline-flex shrink-0 cursor-pointer items-center no-underline justify-center gap-2 whitespace-nowrap rounded-full border border-transparent font-semibold leading-none transition-[color,background-color,border-color,scale,opacity] duration-(--dur-fast) ease-(--ease-out) not-disabled:active:scale-[0.97] not-disabled:active:duration-(--dur-instant) disabled:cursor-not-allowed disabled:opacity-55 [&_svg]:pointer-events-none [&_svg]:shrink-0 [&_svg:not([class*='size-'])]:size-4",
  {
    variants: {
      variant: {
        default: 'bg-primary text-primary-foreground not-disabled:hover:bg-primary-hover',
        secondary: 'border-border bg-background text-foreground not-disabled:hover:bg-muted',
        ghost: 'bg-transparent text-foreground not-disabled:hover:bg-muted',
        destructive: 'bg-[var(--danger-strong)] text-[var(--on-danger)] not-disabled:hover:bg-[var(--danger-strong-hover)]',
        link: 'h-auto rounded-sm p-0 text-link underline underline-offset-2 hover:opacity-80',
      },
      size: {
        sm: 'h-8 px-3 text-[13px] pointer-coarse:min-h-11',
        md: 'h-10 px-4 text-[15px] pointer-coarse:min-h-11',
        lg: 'h-14 px-5 text-[17px]',
        icon: 'size-10 pointer-coarse:size-11',
        'icon-sm': 'size-8 pointer-coarse:size-11',
      },
    },
    defaultVariants: { variant: 'default', size: 'md' },
  },
)

function Button({
  className,
  variant,
  size,
  asChild = false,
  type,
  ...props
}: React.ComponentProps<'button'> & VariantProps<typeof buttonVariants> & { asChild?: boolean }) {
  const Comp = asChild ? Slot.Root : 'button'
  return (
    <Comp
      data-slot="button"
      type={asChild ? undefined : (type ?? 'button')}
      className={cn(buttonVariants({ variant, size }), className)}
      {...props}
    />
  )
}

// eslint-disable-next-line react-refresh/only-export-components
export { Button, buttonVariants }
