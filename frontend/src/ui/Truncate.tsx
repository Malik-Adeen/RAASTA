import { useRef, useState, type ElementType, type ReactNode } from 'react'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { cn } from '@/lib/utils'

/** One line of text with an ellipsis; the full text shows in a tooltip only when it was actually cut. */
export default function Truncate({ children, text, className, as: Tag = 'span' }: { children: ReactNode; text: string; className?: string; as?: ElementType }) {
  const ref = useRef<HTMLElement>(null)
  const [cut, setCut] = useState(false)
  const check = () => {
    const el = ref.current
    if (el) setCut(el.scrollWidth > el.clientWidth + 1)
  }
  return (
    <Tooltip open={cut ? undefined : false}>
      <TooltipTrigger asChild>
        <Tag ref={ref} className={cn('block min-w-0 truncate', className)} onMouseEnter={check} onFocus={check}>
          {children}
        </Tag>
      </TooltipTrigger>
      <TooltipContent>{text}</TooltipContent>
    </Tooltip>
  )
}
