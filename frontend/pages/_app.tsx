import type { AppProps } from 'next/app'
import { useEffect, useState } from 'react'
import { useRouter } from 'next/router'
import '../styles/globals.css'
import { isAuthenticated } from '../lib/auth'

const publicRoutes = ['/login']

function MyApp({ Component, pageProps }: AppProps) {
  const router = useRouter()
  const [ready, setReady] = useState(false)

  useEffect(() => {
    if (typeof window === 'undefined') {
      return
    }

    const authenticated = isAuthenticated()
    const isPublicRoute = publicRoutes.includes(router.pathname)

    if (!authenticated && !isPublicRoute) {
      router.replace('/login')
    } else if (authenticated && router.pathname === '/login') {
      router.replace('/')
    }

    setReady(true)
  }, [router.pathname, router])

  if (!ready && router.pathname !== '/login') {
    return null
  }

  return <Component {...pageProps} />
}

export default MyApp
