import {
  ClipboardListIcon,
  LayoutDashboardIcon,
  LogOutIcon,
  SearchIcon,
  ShoppingCartIcon,
  UserIcon,
} from 'lucide-react'
import { useEffect, useState, type FormEvent } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'

import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { useAuth } from '@/context/auth-context'
import { useCart } from '@/context/cart-context'
import { initialsOf } from '@/lib/format'

export function SiteHeader() {
  const { user, logout } = useAuth()
  const { totalQuantity } = useCart()
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()

  const [search, setSearch] = useState(searchParams.get('q') ?? '')

  useEffect(() => {
    setSearch(searchParams.get('q') ?? '')
  }, [searchParams])

  function handleSearch(event: FormEvent) {
    event.preventDefault()

    const trimmed = search.trim()

    navigate(trimmed ? `/?q=${encodeURIComponent(trimmed)}` : '/')
  }

  return (
    <header className="sticky top-0 z-40 border-b bg-card/95 backdrop-blur supports-[backdrop-filter]:bg-card/80">
      <div className="mx-auto flex h-16 w-full max-w-6xl items-center gap-3 px-4 sm:gap-4">
        <Link
          to="/"
          className="flex shrink-0 items-center gap-2 font-semibold tracking-tight"
        >
          <span className="grid size-8 place-items-center rounded-lg bg-primary text-sm font-bold text-primary-foreground">
            W
          </span>
          <span className="hidden sm:inline">WcommerceS</span>
        </Link>

        <form onSubmit={handleSearch} className="relative min-w-0 flex-1">
          <SearchIcon className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder="Cari produk di WcommerceS"
            aria-label="Cari produk"
            className="bg-muted/60 pl-9"
          />
        </form>

        {user?.role !== 'admin' && (
          <Button asChild variant="ghost" size="icon" className="relative">
            <Link to="/cart" aria-label="Keranjang">
              <ShoppingCartIcon className="size-5" />
              {totalQuantity > 0 && (
                <span className="absolute -top-0.5 -right-0.5 grid min-w-4.5 place-items-center rounded-full bg-primary px-1 text-[10px] leading-4.5 font-semibold text-primary-foreground">
                  {totalQuantity}
                </span>
              )}
            </Link>
          </Button>
        )}

        {user ? (
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button
                variant="ghost"
                className="gap-2 px-2"
                aria-label="Menu akun"
              >
                <span className="grid size-7 shrink-0 place-items-center rounded-full bg-secondary text-xs font-semibold text-secondary-foreground">
                  {initialsOf(user.username)}
                </span>
                <span className="hidden max-w-24 truncate text-sm md:inline">
                  {user.username}
                </span>
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="min-w-48">
              <DropdownMenuLabel className="flex flex-col gap-0.5">
                <span className="truncate">{user.username}</span>
                <span className="text-xs font-normal text-muted-foreground">
                  {user.role === 'admin' ? 'Penjual' : 'Pembeli'}
                </span>
              </DropdownMenuLabel>
              <DropdownMenuSeparator />
              {user.role === 'admin' ? (
                <DropdownMenuItem asChild>
                  <Link to="/admin">
                    <LayoutDashboardIcon />
                    Dashboard Penjual
                  </Link>
                </DropdownMenuItem>
              ) : (
                <DropdownMenuItem asChild>
                  <Link to="/orders">
                    <ClipboardListIcon />
                    Pesanan Saya
                  </Link>
                </DropdownMenuItem>
              )}
              <DropdownMenuSeparator />
              <DropdownMenuItem variant="destructive" onSelect={logout}>
                <LogOutIcon />
                Keluar
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        ) : (
          <div className="flex shrink-0 items-center gap-2">
            <Button asChild variant="ghost" size="sm" className="hidden sm:flex">
              <Link to="/login">Masuk</Link>
            </Button>
            <Button asChild size="sm" className="hidden sm:flex">
              <Link to="/register">Daftar</Link>
            </Button>
            <Button asChild variant="ghost" size="icon" className="sm:hidden">
              <Link to="/login" aria-label="Masuk">
                <UserIcon className="size-5" />
              </Link>
            </Button>
          </div>
        )}
      </div>
    </header>
  )
}
