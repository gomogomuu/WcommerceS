import { useState, type FormEvent } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { useAuth } from '@/context/auth-context'
import type { Role } from '@/lib/types'

const BUYER_ONLY_ROUTES = ['/cart', '/orders']

function landingPageFor(role: Role, requestedPath: string | undefined): string {
  const home = role === 'admin' ? '/admin' : '/'

  if (!requestedPath) {
    return home
  }

  const isAdminRoute = requestedPath.startsWith('/admin')
  const isBuyerRoute = BUYER_ONLY_ROUTES.some((route) =>
    requestedPath.startsWith(route),
  )

  if (role === 'admin' && isBuyerRoute) return home
  if (role === 'buyer' && isAdminRoute) return home

  return requestedPath
}

export function LoginPage() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()

  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [error, setError] = useState('')

  const redirectTo =
    (location.state as { from?: string } | null)?.from ?? undefined

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()

    setIsSubmitting(true)
    setError('')

    try {
      const signedIn = await login(username, password)

      toast.success(`Selamat datang kembali, ${signedIn.username}!`)

      navigate(landingPageFor(signedIn.role, redirectTo), { replace: true })
    } catch (caught) {
      setError((caught as Error).message)
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <div className="mx-auto w-full max-w-md py-6">
      <Card>
        <CardHeader className="items-center text-center">
          <span className="mx-auto grid size-11 place-items-center rounded-xl bg-primary text-lg font-bold text-primary-foreground">
            W
          </span>
          <CardTitle className="mt-3 text-xl">Masuk ke WcommerceS</CardTitle>
          <CardDescription>
            Belum punya akun?{' '}
            <Link
              to="/register"
              className="font-medium text-primary hover:underline"
            >
              Daftar sekarang
            </Link>
          </CardDescription>
        </CardHeader>

        <CardContent>
          <form onSubmit={handleSubmit} className="flex flex-col gap-4">
            <div className="flex flex-col gap-2">
              <Label htmlFor="username">Username</Label>
              <Input
                id="username"
                value={username}
                onChange={(event) => setUsername(event.target.value)}
                autoComplete="username"
                required
              />
            </div>

            <div className="flex flex-col gap-2">
              <Label htmlFor="password">Kata sandi</Label>
              <Input
                id="password"
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="current-password"
                required
              />
            </div>

            {error && (
              <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">
                {error}
              </p>
            )}

            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? 'Memproses...' : 'Masuk'}
            </Button>
          </form>

          <p className="mt-4 rounded-md bg-muted px-3 py-2 text-xs text-muted-foreground">
            Akun penjual untuk demo:{' '}
            <span className="font-medium text-foreground">admin</span> /{' '}
            <span className="font-medium text-foreground">admin12345</span>
          </p>
        </CardContent>
      </Card>
    </div>
  )
}
