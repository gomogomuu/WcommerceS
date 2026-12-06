import { PackageSearchIcon } from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'

import { ProductCard } from '@/components/product-card'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Skeleton } from '@/components/ui/skeleton'
import { api } from '@/lib/api'
import { formatCategory } from '@/lib/format'
import type { Product } from '@/lib/types'
import { cn } from '@/lib/utils'

const SORT_OPTIONS = [
  { value: 'newest', label: 'Terbaru' },
  { value: 'price-asc', label: 'Harga terendah' },
  { value: 'price-desc', label: 'Harga tertinggi' },
  { value: 'name', label: 'Nama A-Z' },
]

export function CatalogPage() {
  const [searchParams, setSearchParams] = useSearchParams()

  const search = searchParams.get('q') ?? ''
  const category = searchParams.get('category') ?? ''
  const sort = searchParams.get('sort') ?? 'newest'

  const [products, setProducts] = useState<Product[]>([])
  const [categories, setCategories] = useState<string[]>([])
  const [isLoading, setIsLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    let cancelled = false

    setIsLoading(true)
    setError('')

    api
      .listProducts({ q: search, category, sort })
      .then((response) => {
        if (cancelled) return

        setProducts(response.products)
        setCategories(response.categories)
      })
      .catch((caught: Error) => {
        if (cancelled) return

        setError(caught.message)
        setProducts([])
      })
      .finally(() => {
        if (!cancelled) setIsLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [search, category, sort])

  const updateParam = useCallback(
    (key: string, value: string) => {
      const next = new URLSearchParams(searchParams)

      if (value) {
        next.set(key, value)
      } else {
        next.delete(key)
      }

      setSearchParams(next)
    },
    [searchParams, setSearchParams],
  )

  return (
    <div className="flex flex-col gap-6">
      <section className="overflow-hidden rounded-2xl bg-primary px-6 py-10 text-primary-foreground sm:px-10 sm:py-14">
        <p className="text-sm font-medium opacity-80">
          Belanja hemat, kirim cepat
        </p>
        <h1 className="mt-2 max-w-xl text-3xl leading-tight font-semibold sm:text-4xl">
          Semua kebutuhan harian, cukup satu keranjang.
        </h1>
        <p className="mt-3 max-w-lg text-sm opacity-90">
          Temukan produk yang tersedia dan tambahkan ke keranjang.
        </p>
      </section>

      <section className="flex flex-col gap-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap gap-2">
            <CategoryChip
              label="Semua"
              isActive={category === ''}
              onClick={() => updateParam('category', '')}
            />
            {categories.map((item) => (
              <CategoryChip
                key={item}
                label={formatCategory(item)}
                isActive={category === item}
                onClick={() => updateParam('category', item)}
              />
            ))}
          </div>

          <Select
            value={sort}
            onValueChange={(value) => updateParam('sort', value)}
          >
            <SelectTrigger className="w-44" aria-label="Urutkan">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {SORT_OPTIONS.map((option) => (
                <SelectItem key={option.value} value={option.value}>
                  {option.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        {search && (
          <p className="text-sm text-muted-foreground">
            Hasil pencarian untuk{' '}
            <span className="font-medium text-foreground">"{search}"</span>
          </p>
        )}
      </section>

      {isLoading ? (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
          {Array.from({ length: 8 }).map((_, index) => (
            <div key={index} className="flex flex-col gap-2">
              <Skeleton className="aspect-square w-full rounded-xl" />
              <Skeleton className="h-4 w-3/4" />
              <Skeleton className="h-4 w-1/2" />
            </div>
          ))}
        </div>
      ) : error ? (
        <EmptyState
          title="Gagal memuat produk"
          description={error}
          action={
            <Button onClick={() => updateParam('sort', sort)}>Coba lagi</Button>
          }
        />
      ) : products.length === 0 ? (
        <EmptyState
          title="Produk tidak ditemukan"
          description="Coba kata kunci lain atau pilih kategori yang berbeda."
        />
      ) : (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
          {products.map((product) => (
            <ProductCard key={product.id} product={product} />
          ))}
        </div>
      )}
    </div>
  )
}

function CategoryChip({
  label,
  isActive,
  onClick,
}: {
  label: string
  isActive: boolean
  onClick: () => void
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        'cursor-pointer rounded-full border px-3.5 py-1.5 text-sm transition-colors',
        isActive
          ? 'border-primary bg-primary text-primary-foreground'
          : 'bg-card hover:bg-accent hover:text-accent-foreground',
      )}
    >
      {label}
    </button>
  )
}

function EmptyState({
  title,
  description,
  action,
}: {
  title: string
  description: string
  action?: React.ReactNode
}) {
  return (
    <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed py-16 text-center">
      <PackageSearchIcon className="size-10 text-muted-foreground" />
      <div>
        <p className="font-medium">{title}</p>
        <p className="mt-1 text-sm text-muted-foreground">{description}</p>
      </div>
      {action}
    </div>
  )
}
