import {
  createContext,
  use,
  useCallback,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react'

import {
  UNAUTHORIZED_EVENT,
  api,
  readAccessToken,
  writeAccessToken,
} from '@/lib/api'
import type { AuthenticatedUser } from '@/lib/types'

const USER_KEY = 'wcommerces.user'

type AuthContextValue = {
  user: AuthenticatedUser | null
  isReady: boolean
  login: (username: string, password: string) => Promise<AuthenticatedUser>
  register: (username: string, password: string) => Promise<AuthenticatedUser>
  logout: () => void
}

const AuthContext = createContext<AuthContextValue | null>(null)

function readStoredUser(): AuthenticatedUser | null {
  const raw = localStorage.getItem(USER_KEY)

  if (!raw || !readAccessToken()) {
    return null
  }

  try {
    return JSON.parse(raw) as AuthenticatedUser
  } catch {
    return null
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<AuthenticatedUser | null>(null)
  const [isReady, setIsReady] = useState(false)

  useEffect(() => {
    setUser(readStoredUser())
    setIsReady(true)
  }, [])

  const logout = useCallback(() => {
    writeAccessToken(null)
    localStorage.removeItem(USER_KEY)
    setUser(null)
  }, [])

  useEffect(() => {
    window.addEventListener(UNAUTHORIZED_EVENT, logout)

    return () => window.removeEventListener(UNAUTHORIZED_EVENT, logout)
  }, [logout])

  const applySession = useCallback(
    (response: { accessToken: string; user: AuthenticatedUser }) => {
      writeAccessToken(response.accessToken)
      localStorage.setItem(USER_KEY, JSON.stringify(response.user))
      setUser(response.user)

      return response.user
    },
    [],
  )

  const value = useMemo<AuthContextValue>(
    () => ({
      user,
      isReady,
      login: async (username, password) =>
        applySession(await api.login(username, password)),
      register: async (username, password) =>
        applySession(await api.register(username, password)),
      logout,
    }),
    [user, isReady, applySession, logout],
  )

  return <AuthContext value={value}>{children}</AuthContext>
}

export function useAuth(): AuthContextValue {
  const context = use(AuthContext)

  if (!context) {
    throw new Error('useAuth must be used inside an AuthProvider')
  }

  return context
}
