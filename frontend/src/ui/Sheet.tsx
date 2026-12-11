import type { ReactNode } from 'react'
import { Sheet as UiSheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from '@/components/ui/sheet'

interface Props {
  open: boolean
  onClose: () => void
  title: string
  description?: string
  children: ReactNode
}

/** Bottom sheet (centred dialog on wide screens): Radix focus trap, Esc, outside click, focus returns to the trigger. */
export default function Sheet({ open, onClose, title, description, children }: Props) {
  return (
    <UiSheet open={open} onOpenChange={(o) => !o && onClose()}>
      <SheetContent side="bottom">
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
          {description ? <SheetDescription>{description}</SheetDescription> : <SheetDescription className="sr-only">{title}</SheetDescription>}
        </SheetHeader>
        {children}
      </SheetContent>
    </UiSheet>
  )
}
