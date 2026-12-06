import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router-dom'

import { Skeleton } from '@/components/ui/skeleton'
import { useAuth } from '@/context/auth-context'
import type { Role } from '@/lib/types'

type RequireAuthProps = {
  role?: Role
  children: ReactNode
}

export function RequireAuth({ role, children }: RequireAuthProps) {
  const { user, isReady } = useAuth()
  const location = useLocation()

  if (!isReady) {
    return <Skeleton className="h-64 w-full" />
  }

  if (!user) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />
  }

  if (role && user.role !== role) {
    return <Navigate to="/" replace />
  }

  return children
}
