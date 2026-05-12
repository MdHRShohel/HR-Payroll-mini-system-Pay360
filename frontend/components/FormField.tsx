import { ReactNode } from 'react'
import { cn } from '../lib/utils'
import { Label } from './ui'

export function FormField({
  label,
  htmlFor,
  description,
  children,
  className,
}: {
  label: string
  htmlFor?: string
  description?: string
  children: ReactNode
  className?: string
}) {
  return (
    <div className={cn('grid gap-2', className)}>
      <Label htmlFor={htmlFor}>{label}</Label>
      {children}
      {description ? <p className="text-xs text-slate-500">{description}</p> : null}
    </div>
  )
}
