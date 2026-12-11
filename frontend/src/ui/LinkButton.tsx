import type { ComponentProps } from 'react'
import { Link } from 'react-router-dom'
import type { VariantProps } from 'class-variance-authority'
import { buttonVariants } from '@/components/ui/button'
import { cn } from '@/lib/utils'

type V = 'primary' | 'secondary' | 'ghost'
const MAP = { primary: 'default', secondary: 'secondary', ghost: 'ghost' } as const

/** A navigation that looks like a button: a real <Link> (links navigate, buttons act). */
export default function LinkButton({
  variant = 'primary',
  size = 'md',
  className,
  ...rest
}: ComponentProps<typeof Link> & { variant?: V; size?: VariantProps<typeof buttonVariants>['size'] }) {
  return <Link {...rest} className={cn(buttonVariants({ variant: MAP[variant], size }), 'no-underline', className)} />
}
