import Link from 'next/link'
import { useRouter } from 'next/router'
import { ReactNode } from 'react'
import { clearToken, isAuthenticated } from '../lib/auth'
import { Badge, Button } from './ui'
import { cn } from '../lib/utils'

const navItems = [
  { href: '/employees', label: 'Employees' },
  { href: '/attendance', label: 'Attendance' },
  { href: '/leaves', label: 'Leaves' },
  { href: '/payroll', label: 'Payroll' },
  { href: '/payslips', label: 'Payslips' },
]

export function AppShell({
  children,
  className,
}: {
  children: ReactNode
  className?: string
}) {
  const router = useRouter()

  const handleLogout = () => {
    clearToken()
    router.push('/login')
  }

  return (
    <div className="min-h-screen bg-[radial-gradient(circle_at_top_left,_rgba(59,130,246,0.16),_transparent_28%),linear-gradient(180deg,_#f8fafc_0%,_#eef2ff_100%)] text-slate-950">
      <header className="sticky top-0 z-40 border-b border-white/70 bg-white/70 backdrop-blur-xl">
        <div className="mx-auto flex h-20 max-w-7xl items-center justify-between px-4 sm:px-6 lg:px-8">
          <Link href="/" className="flex items-center gap-3">
            <div className="flex h-10 w-10 items-center justify-center rounded-2xl bg-slate-950 text-sm font-semibold text-white shadow-lg shadow-slate-950/20">
              P
            </div>
            <div>
              <div className="text-sm font-semibold tracking-tight text-slate-950">Pay360</div>
              <div className="text-xs text-slate-500">Payroll Intelligence</div>
            </div>
          </Link>

          <nav className="hidden items-center gap-1 rounded-full border border-slate-200 bg-white/80 p-1 shadow-sm md:flex">
            {navItems.map((item) => {
              const active = router.pathname === item.href
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className={cn(
                    'rounded-full px-4 py-2 text-sm font-medium transition',
                    active ? 'bg-slate-950 text-white shadow-sm' : 'text-slate-600 hover:bg-slate-100',
                  )}
                >
                  {item.label}
                </Link>
              )
            })}
          </nav>

          <div className="flex items-center gap-2">
            {isAuthenticated() ? (
              <>
                <Badge variant="outline" className="hidden sm:inline-flex">
                  JWT Active
                </Badge>
                <Button variant="outline" size="sm" onClick={handleLogout}>
                  Logout
                </Button>
              </>
            ) : (
              <Button variant="default" size="sm" onClick={() => router.push('/login')}>
                Login
              </Button>
            )}
          </div>
        </div>
      </header>

      <main className={cn('mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8', className)}>{children}</main>
    </div>
  )
}
