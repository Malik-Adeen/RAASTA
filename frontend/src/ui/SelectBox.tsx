import { useId } from 'react'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Label } from '@/components/ui/label'
import { cn } from '@/lib/utils'

/** Radix Select cannot hold an empty-string value, so "no choice" travels as this sentinel. */
const NONE = '__none__'

export interface Option {
  value: string
  label: string
  disabled?: boolean
}

interface Props {
  value: string
  onChange: (value: string) => void
  options: Option[]
  /** Label of the empty choice ("All zones"). Without it the field has no empty option. */
  emptyLabel?: string
  placeholder?: string
  label?: string
  /** Name for screen readers when there is no visible label. */
  'aria-label'?: string
  error?: string | null
  disabled?: boolean
  className?: string
  triggerClassName?: string
}

/** shadcn Select with our label/error pattern. Replaces native <select>. */
export default function SelectBox({
  value,
  onChange,
  options,
  emptyLabel,
  placeholder,
  label,
  error,
  disabled,
  className,
  triggerClassName,
  ...rest
}: Props) {
  const id = useId()
  const errId = `${id}-err`
  return (
    <div className={cn('flex min-w-0 flex-col gap-1.5', className)}>
      {label && <Label htmlFor={id}>{label}</Label>}
      <Select value={value === '' && emptyLabel ? NONE : value} onValueChange={(v) => onChange(v === NONE ? '' : v)} disabled={disabled}>
        <SelectTrigger id={id} aria-label={rest['aria-label']} aria-invalid={error ? true : undefined} aria-describedby={error ? errId : undefined} className={triggerClassName}>
          <SelectValue placeholder={placeholder ?? emptyLabel} />
        </SelectTrigger>
        <SelectContent>
          {emptyLabel && <SelectItem value={NONE}>{emptyLabel}</SelectItem>}
          {options.map((o) => (
            <SelectItem key={o.value} value={o.value} disabled={o.disabled}>
              {o.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {error && (
        <p id={errId} role="alert" className="animate-fade-in text-[13px] text-destructive">
          {error}
        </p>
      )}
    </div>
  )
}
