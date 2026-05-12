import { Card, CardContent } from './ui'

export function StatCard({
  label,
  value,
  accent = 'from-slate-950 to-slate-700',
  hint,
  tone = 'text-slate-950',
}: {
  label: string
  value: string
  accent?: string
  hint?: string
  tone?: string
}) {
  return (
    <Card className="overflow-hidden">
      <div className={`h-1.5 bg-linear-to-r ${accent}`} />
      <CardContent className="p-5 mt-4">
        <div className="text-sm font-medium text-slate-500">{label}</div>
        <div className={`mt-2 text-2xl font-semibold tracking-tight ${tone}`}>{value}</div>
        {hint ? <div className="mt-1 text-xs text-slate-500">{hint}</div> : null}
      </CardContent>
    </Card>
  )
}
