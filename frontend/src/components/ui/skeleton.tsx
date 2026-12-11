import { cn } from '@/lib/utils'

/** Placeholder block. Size it to the content it replaces so nothing shifts when data arrives. */
function Skeleton({ className, ...props }: React.ComponentProps<'div'>) {
  return (
    <div
      data-slot="skeleton"
      aria-hidden="true"
      className={cn('shimmer rounded-md bg-muted', className)}
      {...props}
    />
  )
}

export { Skeleton }
