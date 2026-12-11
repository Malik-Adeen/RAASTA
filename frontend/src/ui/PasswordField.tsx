import { useId, useState, type ComponentProps } from 'react'
import { Eye, EyeOff } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { cn } from '@/lib/utils'
import Tip from './Tip'

interface Props extends Omit<ComponentProps<'input'>, 'type'> {
  label: string
  error?: string | null
  hint?: string
}

/** Password input with a show/hide toggle (recognition over recall: people can check what they typed). */
export default function PasswordField({ label, error, hint, id, className, ...rest }: Props) {
  const auto = useId()
  const inputId = id ?? auto
  const msgId = `${inputId}-msg`
  const [show, setShow] = useState(false)
  const message = error || hint
  return (
    <div className={cn('flex flex-col gap-1.5', className)}>
      <Label htmlFor={inputId}>{label}</Label>
      <div className="relative">
        <Input
          {...rest}
          id={inputId}
          type={show ? 'text' : 'password'}
          className="pr-12"
          aria-invalid={error ? true : undefined}
          aria-describedby={message ? msgId : undefined}
        />
        <Tip label={show ? 'Hide password' : 'Show password'}>
          <Button
            variant="ghost"
            size="icon-sm"
            className="absolute right-1.5 top-1/2 -translate-y-1/2"
            aria-label={show ? 'Hide password' : 'Show password'}
            aria-pressed={show}
            onClick={() => setShow((s) => !s)}
          >
            {show ? <EyeOff aria-hidden="true" /> : <Eye aria-hidden="true" />}
          </Button>
        </Tip>
      </div>
      {message && (
        <p id={msgId} className={cn('text-[13px]', error ? 'animate-fade-in text-destructive' : 'text-muted-foreground')} role={error ? 'alert' : undefined}>
          {message}
        </p>
      )}
    </div>
  )
}
