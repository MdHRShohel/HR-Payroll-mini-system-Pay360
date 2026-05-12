import { ReactNode } from 'react'
import { AppShell } from './AppShell'
import { Button as UiButton, Dialog, Table as UiTable, TableBody, TableCell, TableHead, TableHeader, TableRow } from './ui'

export function Layout({ children }: { children: ReactNode }) {
  return <AppShell>{children}</AppShell>
}

export const Button = UiButton

export function Modal({
  isOpen,
  title,
  onClose,
  children,
}: {
  isOpen: boolean
  title: string
  onClose: () => void
  children: ReactNode
}) {
  return <Dialog open={isOpen} title={title} onClose={onClose}>{children}</Dialog>
}

export function Table({
  columns,
  data,
  actions,
}: {
  columns: { key: string; label: string }[]
  data: any[]
  actions?: (row: any) => ReactNode
}) {
  const rows = Array.isArray(data) ? data : []

  return (
    <UiTable>
      <TableHeader>
        <TableRow>
          {columns.map((col) => (
            <TableHead key={col.key}>{col.label}</TableHead>
          ))}
          {actions ? <TableHead className="text-right">Actions</TableHead> : null}
        </TableRow>
      </TableHeader>
      <TableBody>
        {rows.map((row, idx) => (
          <TableRow key={idx}>
            {columns.map((col) => (
              <TableCell key={col.key}>{row[col.key]}</TableCell>
            ))}
            {actions ? <TableCell className="text-right">{actions(row)}</TableCell> : null}
          </TableRow>
        ))}
      </TableBody>
    </UiTable>
  )
}
