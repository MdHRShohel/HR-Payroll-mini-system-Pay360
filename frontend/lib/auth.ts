export const TOKEN_KEY = 'token'

export const getToken = (): string | null => {
  if (typeof window === 'undefined') {
    return null
  }
  return localStorage.getItem(TOKEN_KEY)
}

export const setToken = (token: string) => {
  if (typeof window === 'undefined') {
    return
  }
  localStorage.setItem(TOKEN_KEY, token)
}

export const clearToken = () => {
  if (typeof window === 'undefined') {
    return
  }
  localStorage.removeItem(TOKEN_KEY)
}

export const isAuthenticated = () => Boolean(getToken())

export const redirectToLogin = () => {
  if (typeof window === 'undefined') {
    return
  }
  clearToken()
  window.location.href = '/login'
}
