import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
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

export function RegisterPage() {
  const { register } = useAuth()
  const navigate = useNavigate()

  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [confirmation, setConfirmation] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [error, setError] = useState('')

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()

    if (password !== confirmation) {
      setError('Konfirmasi kata sandi tidak cocok.')
      return
    }

    setIsSubmitting(true)
    setError('')

    try {
      const created = await register(username, password)

      toast.success(`Akun ${created.username} berhasil dibuat!`)
      navigate('/', { replace: true })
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
          <CardTitle className="mt-3 text-xl">Daftar akun pembeli</CardTitle>
          <CardDescription>
            Sudah punya akun?{' '}
            <Link
              to="/login"
              className="font-medium text-primary hover:underline"
            >
              Masuk di sini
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
                minLength={3}
                maxLength={50}
                required
              />
              <p className="text-xs text-muted-foreground">
                Minimal 3 karakter, tanpa spasi.
              </p>
            </div>

            <div className="flex flex-col gap-2">
              <Label htmlFor="password">Kata sandi</Label>
              <Input
                id="password"
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="new-password"
                minLength={8}
                required
              />
              <p className="text-xs text-muted-foreground">
                Minimal 8 karakter.
              </p>
            </div>

            <div className="flex flex-col gap-2">
              <Label htmlFor="confirmation">Ulangi kata sandi</Label>
              <Input
                id="confirmation"
                type="password"
                value={confirmation}
                onChange={(event) => setConfirmation(event.target.value)}
                autoComplete="new-password"
                required
              />
            </div>

            {error && (
              <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">
                {error}
              </p>
            )}

            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? 'Memproses...' : 'Daftar'}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}
