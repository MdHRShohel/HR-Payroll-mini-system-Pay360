import { ReactNode } from 'react'
import { cn } from '../lib/utils'
import { Card, CardContent } from './ui'

export function SectionCard({
  title,
  description,
  actions,
  children,
  className,
  headerClassName,
  bodyClassName,
}: {
  title?: string
  description?: string
  actions?: ReactNode
  children: ReactNode
  className?: string
  headerClassName?: string
  bodyClassName?: string
}) {
  const hasHeader = title || description || actions

  return (
    <Card className={cn('overflow-hidden', className)}>
      {hasHeader ? (
        <div className={cn('border-b border-slate-200/70 bg-white/60 px-6 py-4', headerClassName)}>
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div>
              {title ? <div className="text-xs font-semibold uppercase tracking-[0.2em] text-slate-500">{title}</div> : null}
              {description ? <div className="mt-1 text-sm font-medium text-slate-950">{description}</div> : null}
            </div>
            {actions ? <div className="flex flex-wrap items-center gap-2">{actions}</div> : null}
          </div>
        </div>
      ) : null}
      <CardContent className={cn('p-0', bodyClassName)}>{children}</CardContent>
    </Card>
  )
}
