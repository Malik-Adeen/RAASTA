import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { formatDateTime } from './format'

/** A readable relative time ("5 min ago") with the exact time in a tooltip. */
export default function RelativeTime({ iso, text, className }: { iso: string | null | undefined; text: string; className?: string }) {
  const exact = iso ? formatDateTime(iso) : ''
  if (!iso || exact === '-') return <span className={className}>{text}</span>
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <time dateTime={iso} className={className} tabIndex={0}>
          {text}
        </time>
      </TooltipTrigger>
      <TooltipContent>{exact}</TooltipContent>
    </Tooltip>
  )
}
