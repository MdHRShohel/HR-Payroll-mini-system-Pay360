import type { NextPage } from 'next'
import Head from 'next/head'
import Link from 'next/link'
import { AppShell } from '../components/AppShell'
import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle } from '../components/ui'
import { isAuthenticated } from '../lib/auth'

const sections = [
  {
    href: '/employees',
    title: 'Employees',
    description: 'Manage people, roles, salaries, and employment status.',
    accent: 'from-blue-500 to-cyan-500',
  },
  {
    href: '/attendance',
    title: 'Attendance',
    description: 'Capture monthly working days and attendance state.',
    accent: 'from-emerald-500 to-teal-500',
  },
  {
    href: '/leaves',
    title: 'Leaves',
    description: 'Track paid and unpaid leave with a clean monthly flow.',
    accent: 'from-amber-500 to-orange-500',
  },
  {
    href: '/payroll',
    title: 'Payroll',
    description: 'Generate payroll and review salary breakdowns instantly.',
    accent: 'from-violet-500 to-fuchsia-500',
  },
]

const Home: NextPage = () => {
  return (
    <>
      <Head>
        <title>Pay360 - HR Payroll System</title>
        <meta name="description" content="HR Payroll Management System" />
        </Head>

        <AppShell className="pb-12">
          <section className="relative overflow-hidden rounded-[2.5rem] border border-white/70 bg-slate-950 px-6 py-14 text-white shadow-2xl shadow-slate-950/20 sm:px-10">
            <div className="absolute inset-0 bg-[radial-gradient(circle_at_top_right,rgba(59,130,246,0.28),transparent_32%),radial-gradient(circle_at_bottom_left,rgba(168,85,247,0.22),transparent_30%)]" />
            <div className="relative grid gap-10 lg:grid-cols-[1.3fr_0.7fr] lg:items-center">
              <div>
                <Badge className="mb-4 bg-white/10 text-white ring-1 ring-white/15">Premium HR Payroll Platform</Badge>
                <h1 className="max-w-3xl text-4xl font-semibold tracking-tight sm:text-5xl">
                Payroll, attendance, and employees in one elegant workspace.
              </h1>
              <p className="mt-4 max-w-2xl text-base leading-7 text-slate-300">
                A polished, scalable dashboard with reusable UI primitives, JWT auth, and a
                premium experience for HR operations.
              </p>

                <div className="mt-8 flex flex-wrap gap-3">
                  <Button asChild>
                    <Link href={isAuthenticated() ? '/employees' : '/login'}>
                      {isAuthenticated() ? 'Open Dashboard' : 'Login to Continue'}
                    </Link>
                  </Button>
                  <Button variant="outline" asChild>
                    <Link href="/payroll">View Payroll</Link>
                  </Button>
                </div>

                <div className="mt-8 grid gap-3 sm:grid-cols-3">
                  {[
                    ['Secure', 'JWT auth and route protection'],
                    ['Reusable', 'Shared modular UI building blocks'],
                    ['Localized', 'English BDT salary formatting'],
                  ].map(([title, text]) => (
                    <div key={title} className="rounded-2xl border border-white/10 bg-white/5 p-4 backdrop-blur">
                      <div className="text-sm font-semibold text-white">{title}</div>
                      <div className="mt-1 text-sm leading-6 text-slate-300">{text}</div>
                    </div>
                  ))}
                </div>
              </div>

              <Card className="border-white/10 bg-black! text-white shadow-none backdrop-blur">
                <CardHeader>
                  <CardTitle className="text-white">System Snapshot</CardTitle>
                  <CardDescription className="text-slate-500">Built for speed and clarity.</CardDescription>
                </CardHeader>
                <CardContent className="grid gap-3">
                {[
                  ['Protected routes', 'JWT login and redirects'],
                  ['Reusable UI', 'Shared shadcn-style primitives'],
                  ['Payroll flow', 'Generate, review, download'],
                ].map(([label, value]) => (
                  <div key={label} className="rounded-2xl border border-white/10 bg-white/5 p-4">
                    <div className="text-xs uppercase tracking-[0.2em] text-slate-300">{label}</div>
                    <div className="mt-1 text-sm text-white">{value}</div>
                  </div>
                ))}
              </CardContent>
            </Card>
          </div>
        </section>

        <section className="mt-8 grid gap-4 md:grid-cols-2 xl:grid-cols-4">
          {sections.map((item) => (
            <Link key={item.href} href={item.href}>
              <Card className="group h-full overflow-hidden transition hover:-translate-y-1 hover:shadow-xl">
                <div className={`h-1 bg-gradient-to-r ${item.accent}`} />
                <CardContent className="p-5">
                  <div className="text-lg font-semibold text-slate-950">{item.title}</div>
                  <p className="mt-2 text-sm leading-6 text-slate-600">{item.description}</p>
                </CardContent>
              </Card>
            </Link>
          ))}
        </section>
      </AppShell>
    </>
  )
}

export default Home
