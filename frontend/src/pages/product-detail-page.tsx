import {
  ArrowLeftIcon,
  MinusIcon,
  PlusIcon,
  ShieldCheckIcon,
  StoreIcon,
  TruckIcon,
} from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { toast } from 'sonner'

import { ProductImage } from '@/components/product-image'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Separator } from '@/components/ui/separator'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuth } from '@/context/auth-context'
import { useCart } from '@/context/cart-context'
import { api } from '@/lib/api'
import { formatCategory, formatRupiah } from '@/lib/format'
import type { Product } from '@/lib/types'

export function ProductDetailPage() {
  const { productId = '' } = useParams()
  const navigate = useNavigate()
  const { user } = useAuth()
  const { add } = useCart()

  const [product, setProduct] = useState<Product | null>(null)
  const [quantity, setQuantity] = useState(1)
  const [isLoading, setIsLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    let cancelled = false

    setIsLoading(true)
    setError('')

    api
      .getProduct(productId)
      .then((found) => {
        if (!cancelled) setProduct(found)
      })
      .catch((caught: Error) => {
        if (!cancelled) setError(caught.message)
      })
      .finally(() => {
        if (!cancelled) setIsLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [productId])

  if (isLoading) {
    return (
      <div className="grid gap-8 md:grid-cols-2">
        <Skeleton className="aspect-square w-full rounded-xl" />
        <div className="flex flex-col gap-4">
          <Skeleton className="h-8 w-3/4" />
          <Skeleton className="h-10 w-1/2" />
          <Skeleton className="h-24 w-full" />
        </div>
      </div>
    )
  }

  if (error || !product) {
    return (
      <div className="flex flex-col items-center gap-4 rounded-xl border border-dashed py-20 text-center">
        <p className="font-medium">Produk tidak ditemukan</p>
        <p className="text-sm text-muted-foreground">
          {error || 'Produk ini mungkin sudah dihapus penjual.'}
        </p>
        <Button asChild variant="outline">
          <Link to="/">Kembali ke katalog</Link>
        </Button>
      </div>
    )
  }

  const isSoldOut = product.stock < 1
  const isSeller = user?.role === 'admin'

  function handleAddToCart(goToCart: boolean) {
    if (!product) return

    if (!user) {
      toast.info('Masuk dulu untuk mulai belanja.')
      navigate('/login', { state: { from: `/products/${product.id}` } })
      return
    }

    if (isSeller) {
      toast.info('Akun penjual tidak bisa berbelanja.')
      return
    }

    add(product, quantity)
    toast.success(`${product.name} masuk keranjang.`)

    if (goToCart) {
      navigate('/cart')
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <Button
        asChild
        variant="ghost"
        size="sm"
        className="w-fit text-muted-foreground"
      >
        <Link to="/">
          <ArrowLeftIcon />
          Kembali ke katalog
        </Link>
      </Button>

      <div className="grid gap-8 md:grid-cols-2">
        <ProductImage
          imageUrl={product.imageUrl}
          alt={product.name}
          className="aspect-square w-full rounded-xl border"
        />

        <div className="flex flex-col gap-4">
          <div className="flex flex-col gap-2">
            <Badge variant="muted" className="w-fit">
              {formatCategory(product.productCategory)}
            </Badge>
            <h1 className="text-2xl font-semibold sm:text-3xl">
              {product.name}
            </h1>
            <p className="text-3xl font-bold text-primary">
              {formatRupiah(product.price)}
            </p>
          </div>

          <Separator />

          <div className="flex flex-col gap-2 text-sm">
            <div className="flex items-center gap-2 text-muted-foreground">
              <StoreIcon className="size-4" />
              Dijual oleh
              <span className="font-medium text-foreground">
                {product.sellerUsername}
              </span>
            </div>
            <div className="flex items-center gap-2 text-muted-foreground">
              <TruckIcon className="size-4" />
              Estimasi tiba 2-4 hari kerja
            </div>
            <div className="flex items-center gap-2 text-muted-foreground">
              <ShieldCheckIcon className="size-4" />
              Garansi uang kembali
            </div>
          </div>

          <Separator />

          <div className="flex flex-col gap-2">
            <h2 className="text-sm font-medium">Deskripsi</h2>
            <p className="text-sm leading-relaxed whitespace-pre-line text-muted-foreground">
              {product.description || 'Penjual belum menulis deskripsi.'}
            </p>
          </div>

          <Separator />

          <div className="flex flex-col gap-3">
            <div className="flex items-center gap-3">
              <span className="text-sm font-medium">Jumlah</span>
              <div className="flex items-center rounded-md border">
                <Button
                  variant="ghost"
                  size="icon"
                  className="size-9 rounded-r-none"
                  disabled={isSoldOut || quantity <= 1}
                  onClick={() => setQuantity((current) => current - 1)}
                  aria-label="Kurangi jumlah"
                >
                  <MinusIcon />
                </Button>
                <span className="w-12 text-center text-sm font-medium tabular-nums">
                  {isSoldOut ? 0 : quantity}
                </span>
                <Button
                  variant="ghost"
                  size="icon"
                  className="size-9 rounded-l-none"
                  disabled={isSoldOut || quantity >= product.stock}
                  onClick={() => setQuantity((current) => current + 1)}
                  aria-label="Tambah jumlah"
                >
                  <PlusIcon />
                </Button>
              </div>
              <span className="text-sm text-muted-foreground">
                {isSoldOut ? 'Stok habis' : `Sisa ${product.stock}`}
              </span>
            </div>

            <div className="flex flex-col gap-2 sm:flex-row">
              <Button
                variant="outline"
                className="flex-1"
                disabled={isSoldOut}
                onClick={() => handleAddToCart(false)}
              >
                Masukkan keranjang
              </Button>
              <Button
                className="flex-1"
                disabled={isSoldOut}
                onClick={() => handleAddToCart(true)}
              >
                Beli sekarang
              </Button>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
