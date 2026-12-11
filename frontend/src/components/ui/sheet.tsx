import * as React from 'react'
import { Dialog as SheetPrimitive } from 'radix-ui'
import { cva, type VariantProps } from 'class-variance-authority'
import { X } from 'lucide-react'
import { cn } from '@/lib/utils'

function Sheet(props: React.ComponentProps<typeof SheetPrimitive.Root>) {
  return <SheetPrimitive.Root {...props} />
}
function SheetTrigger(props: React.ComponentProps<typeof SheetPrimitive.Trigger>) {
  return <SheetPrimitive.Trigger {...props} />
}
function SheetClose(props: React.ComponentProps<typeof SheetPrimitive.Close>) {
  return <SheetPrimitive.Close {...props} />
}

const sheetVariants = cva('fixed z-50 flex flex-col gap-4 bg-background text-foreground', {
  variants: {
    side: {
      bottom: 'inset-x-0 bottom-0 mx-auto max-h-[90dvh] w-full max-w-[520px] overflow-y-auto overflow-x-hidden rounded-t-2xl p-6 pt-3 animate-sheet-in-bottom data-[state=closed]:animate-sheet-out-bottom sm:bottom-auto sm:top-1/2 sm:-translate-y-1/2 sm:rounded-2xl sm:animate-dialog-in sm:data-[state=closed]:animate-dialog-out',
      left: 'inset-y-0 left-0 w-[min(88vw,300px)] border-r border-border-soft p-4 animate-sheet-in-left data-[state=closed]:animate-sheet-out-left',
      right: 'inset-y-0 right-0 w-[min(92vw,420px)] border-l border-border-soft p-4 animate-sheet-in-right data-[state=closed]:animate-sheet-out-right',
    },
  },
  defaultVariants: { side: 'bottom' },
})

function SheetContent({
  className,
  children,
  side = 'bottom',
  showClose = false,
  ...props
}: React.ComponentProps<typeof SheetPrimitive.Content> & VariantProps<typeof sheetVariants> & { showClose?: boolean }) {
  return (
    <SheetPrimitive.Portal>
      <SheetPrimitive.Overlay data-slot="sheet-overlay" className="fixed inset-0 z-50 bg-scrim animate-overlay-in data-[state=closed]:animate-overlay-out" />
      <SheetPrimitive.Content data-slot="sheet-content" className={cn(sheetVariants({ side }), className)} {...props}>
        {side === 'bottom' && <div className="mx-auto h-1 w-10 shrink-0 rounded-full bg-border sm:hidden" aria-hidden="true" />}
        {children}
        {showClose && (
          <SheetPrimitive.Close
            aria-label="Close"
            className="absolute right-3 top-3 inline-grid size-9 cursor-pointer place-items-center rounded-full text-muted-foreground transition-colors duration-(--dur-fast) hover:bg-muted hover:text-foreground pointer-coarse:size-11"
          >
            <X className="size-4" aria-hidden="true" />
          </SheetPrimitive.Close>
        )}
      </SheetPrimitive.Content>
    </SheetPrimitive.Portal>
  )
}

function SheetHeader({ className, ...props }: React.ComponentProps<'div'>) {
  return <div data-slot="sheet-header" className={cn('flex flex-col gap-1.5', className)} {...props} />
}
function SheetTitle({ className, ...props }: React.ComponentProps<typeof SheetPrimitive.Title>) {
  return <SheetPrimitive.Title data-slot="sheet-title" className={cn('text-lg font-semibold leading-tight', className)} {...props} />
}
function SheetDescription({ className, ...props }: React.ComponentProps<typeof SheetPrimitive.Description>) {
  return <SheetPrimitive.Description data-slot="sheet-description" className={cn('text-sm text-muted-foreground', className)} {...props} />
}

export { Sheet, SheetTrigger, SheetClose, SheetContent, SheetHeader, SheetTitle, SheetDescription }
