import { useId, type ComponentProps } from 'react'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { cn } from '@/lib/utils'

interface Props extends ComponentProps<'input'> {
  label: string
  error?: string | null
  hint?: string
  /** Wrapper class (the input itself keeps the design-system look). */
  className?: string
  inputClassName?: string
}

/** Label + input + hint/error, wired with aria-describedby and aria-invalid. */
export default function Field({ label, error, hint, id, className, inputClassName, required, ...rest }: Props) {
  const auto = useId()
  const inputId = id ?? auto
  const msgId = `${inputId}-msg`
  const message = error || hint
  return (
    <div className={cn('flex flex-col gap-1.5', className)}>
      <Label htmlFor={inputId}>
        {label}
        {required && (
          <span aria-hidden="true" className="ml-0.5 text-destructive">
            *
          </span>
        )}
      </Label>
      <Input
        {...rest}
        id={inputId}
        required={required}
        className={inputClassName}
        aria-invalid={error ? true : undefined}
        aria-describedby={message ? msgId : rest['aria-describedby']}
      />
      {message && (
        <p id={msgId} className={cn('text-[13px]', error ? 'animate-fade-in text-destructive' : 'text-muted-foreground')} role={error ? 'alert' : undefined}>
          {message}
        </p>
      )}
    </div>
  )
}
