import type { NextPage } from 'next'
import Head from 'next/head'
import { useEffect, useState } from 'react'
import { useRouter } from 'next/router'
import apiClient from '../lib/api'
import { isAuthenticated, setToken } from '../lib/auth'
import { FormField } from '../components/FormField'
import { Badge, Button, Card, CardContent, CardDescription, CardHeader, CardTitle, Input } from '../components/ui'

const LoginPage: NextPage = () => {
  const router = useRouter()
  const [email, setEmail] = useState('admin@pay360.com')
  const [password, setPassword] = useState('admin123')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    if (isAuthenticated()) {
      router.replace('/')
    }
  }, [router])

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setError('')

    try {
      const res = await apiClient.post('/auth/login', { email, password })
      const { token } = res.data
      setToken(token)
      apiClient.defaults.headers.common.Authorization = `Bearer ${token}`
      router.push('/')
    } catch (err: any) {
      setError(err.response?.data?.error || 'Login failed')
    } finally {
      setLoading(false)
    }
  }

  return (
    <>
      <Head>
        <title>Login - Pay360</title>
      </Head>

      <div className="min-h-screen bg-[radial-gradient(circle_at_top,_rgba(59,130,246,0.25),_transparent_30%),linear-gradient(180deg,_#020617_0%,_#0f172a_100%)] px-4 py-10">
        <div className="mx-auto grid min-h-[calc(100vh-5rem)] max-w-6xl items-center gap-8 lg:grid-cols-[1.05fr_0.95fr]">
          <div className="text-white">
            <Badge className="mb-4 bg-white/10 text-white ring-1 ring-white/15">JWT Secure Access</Badge>
            <h1 className="max-w-xl text-4xl font-semibold tracking-tight sm:text-5xl">
              Sign in to the premium payroll workspace.
            </h1>
            <p className="mt-4 max-w-xl text-base leading-7 text-slate-300">
              Secure access to employees, attendance, leaves, payroll generation, and payslip
              management.
            </p>
          </div>

          <Card className="border-white/15 bg-white/95 shadow-2xl shadow-slate-950/30">
            <CardHeader>
              <CardTitle>Welcome back</CardTitle>
              <CardDescription>Use your admin credentials to continue.</CardDescription>
            </CardHeader>
            <CardContent>
              {error && (
                <div className="mb-4 rounded-xl border border-red-200 bg-red-50 px-4 py-3 text-sm text-red-700">
                  {error}
                </div>
              )}

              <form onSubmit={handleLogin} className="space-y-4">
                <FormField label="Email" htmlFor="email">
                  <Input
                    id="email"
                    type="email"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    required
                    placeholder="admin@pay360.com"
                  />
                </FormField>

                <FormField label="Password" htmlFor="password">
                  <Input
                    id="password"
                    type="password"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    required
                    placeholder="••••••••"
                  />
                </FormField>

                <Button type="submit" className="w-full" disabled={loading}>
                  {loading ? 'Signing in...' : 'Sign in'}
                </Button>
              </form>

              <div className="mt-6 rounded-2xl border border-slate-200 bg-slate-50 p-4 text-sm text-slate-600">
                Demo: <span className="font-medium text-slate-900">admin@pay360.com</span> /{' '}
                <span className="font-medium text-slate-900">admin123</span>
              </div>
            </CardContent>
          </Card>
        </div>
      </div>
    </>
  )
}

export default LoginPage
