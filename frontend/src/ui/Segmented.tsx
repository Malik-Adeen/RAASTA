import type { ReactNode } from 'react'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { cn } from '@/lib/utils'

export interface SegmentOption<T extends string> {
  value: T
  label: ReactNode
  /** Plain-text name when `label` is an icon. */
  title?: string
}

interface Props<T extends string> {
  value: T
  onChange: (value: T) => void
  options: SegmentOption<T>[]
  'aria-label': string
  className?: string
  itemClassName?: string
}

/** Single-choice segmented control (radio semantics, arrow keys move). Cannot be left empty. */
export default function Segmented<T extends string>({ value, onChange, options, className, itemClassName, ...rest }: Props<T>) {
  return (
    <ToggleGroup type="single" value={value} onValueChange={(v) => v && onChange(v as T)} aria-label={rest['aria-label']} className={className}>
      {options.map((o) => (
        <ToggleGroupItem key={o.value} value={o.value} aria-label={o.title} className={cn(itemClassName)}>
          {o.label}
        </ToggleGroupItem>
      ))}
    </ToggleGroup>
  )
}
