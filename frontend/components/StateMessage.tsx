import { ReactNode } from 'react'
import { Badge } from './ui'

export function StateMessage({
  badge,
  title,
  description,
  action,
}: {
  badge?: string
  title: string
  description?: string
  action?: ReactNode
}) {
  return (
    <div className="flex flex-col items-center justify-center gap-3 p-10 text-center">
      {badge ? <Badge variant="secondary">{badge}</Badge> : null}
      <div className="space-y-1">
        <div className="text-sm font-semibold text-slate-950">{title}</div>
        {description ? <div className="text-sm text-slate-500">{description}</div> : null}
      </div>
      {action ? <div>{action}</div> : null}
    </div>
  )
}

export function LoadingState({ label = 'Loading...' }: { label?: string }) {
  return <div className="p-10 text-center text-slate-500">{label}</div>
}
