import { MinusIcon, PlusIcon, ShoppingCartIcon, Trash2Icon } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { toast } from 'sonner'

import { ProductImage } from '@/components/product-image'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { Separator } from '@/components/ui/separator'
import { Textarea } from '@/components/ui/textarea'
import { useCart } from '@/context/cart-context'
import { api } from '@/lib/api'
import { formatRupiah } from '@/lib/format'

export function CartPage() {
  const { items, totalAmount, setQuantity, remove, clear } = useCart()
  const navigate = useNavigate()

  const [shippingAddress, setShippingAddress] = useState('')
  const [notes, setNotes] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [error, setError] = useState('')

  async function handleCheckout(event: FormEvent) {
    event.preventDefault()

    setIsSubmitting(true)
    setError('')

    try {
      const created = await api.checkout({
        shippingAddress,
        notes,
        items: items.map((item) => ({
          productId: item.productId,
          quantity: item.quantity,
        })),
      })

      clear()
      toast.success(
        `Pesanan dibuat, total ${formatRupiah(created.totalAmount)}.`,
      )
      navigate('/orders')
    } catch (caught) {
      setError((caught as Error).message)
    } finally {
      setIsSubmitting(false)
    }
  }

  if (items.length === 0) {
    return (
      <div className="flex flex-col items-center gap-4 rounded-xl border border-dashed py-20 text-center">
        <ShoppingCartIcon className="size-10 text-muted-foreground" />
        <div>
          <p className="font-medium">Keranjang kamu masih kosong</p>
          <p className="mt-1 text-sm text-muted-foreground">
            Yuk cari produk yang kamu suka di katalog.
          </p>
        </div>
        <Button asChild>
          <Link to="/">Mulai belanja</Link>
        </Button>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-6">
      <h1 className="text-2xl font-semibold">Keranjang</h1>

      <div className="grid gap-6 lg:grid-cols-[1fr_360px]">
        <div className="flex flex-col gap-3">
          {items.map((item) => (
            <div
              key={item.productId}
              className="flex gap-3 rounded-xl border bg-card p-3"
            >
              <Link to={`/products/${item.productId}`} className="shrink-0">
                <ProductImage
                  imageUrl={item.imageUrl}
                  alt={item.name}
                  className="size-20 rounded-lg sm:size-24"
                />
              </Link>

              <div className="flex min-w-0 flex-1 flex-col gap-2">
                <div className="flex items-start justify-between gap-2">
                  <Link
                    to={`/products/${item.productId}`}
                    className="line-clamp-2 text-sm font-medium hover:text-primary"
                  >
                    {item.name}
                  </Link>
                  <Button
                    variant="ghost"
                    size="icon"
                    className="size-8 shrink-0 text-muted-foreground hover:text-destructive"
                    onClick={() => remove(item.productId)}
                    aria-label={`Hapus ${item.name}`}
                  >
                    <Trash2Icon className="size-4" />
                  </Button>
                </div>

                <p className="font-semibold text-primary">
                  {formatRupiah(item.price)}
                </p>

                <div className="mt-auto flex items-center gap-3">
                  <div className="flex items-center rounded-md border">
                    <Button
                      variant="ghost"
                      size="icon"
                      className="size-8 rounded-r-none"
                      disabled={item.quantity <= 1}
                      onClick={() =>
                        setQuantity(item.productId, item.quantity - 1)
                      }
                      aria-label="Kurangi jumlah"
                    >
                      <MinusIcon className="size-3.5" />
                    </Button>
                    <span className="w-10 text-center text-sm font-medium tabular-nums">
                      {item.quantity}
                    </span>
                    <Button
                      variant="ghost"
                      size="icon"
                      className="size-8 rounded-l-none"
                      disabled={item.quantity >= item.stock}
                      onClick={() =>
                        setQuantity(item.productId, item.quantity + 1)
                      }
                      aria-label="Tambah jumlah"
                    >
                      <PlusIcon className="size-3.5" />
                    </Button>
                  </div>
                  <span className="text-xs text-muted-foreground">
                    Stok {item.stock}
                  </span>
                </div>
              </div>
            </div>
          ))}
        </div>

        <Card className="h-fit lg:sticky lg:top-20">
          <CardHeader>
            <CardTitle>Ringkasan belanja</CardTitle>
          </CardHeader>

          <CardContent>
            <form onSubmit={handleCheckout} className="flex flex-col gap-4">
              <div className="flex flex-col gap-2">
                <Label htmlFor="address">Alamat pengiriman</Label>
                <Textarea
                  id="address"
                  value={shippingAddress}
                  onChange={(event) => setShippingAddress(event.target.value)}
                  placeholder="Nama jalan, nomor rumah, kota, kode pos"
                  minLength={10}
                  maxLength={500}
                  required
                />
              </div>

              <div className="flex flex-col gap-2">
                <Label htmlFor="notes">Catatan (opsional)</Label>
                <Textarea
                  id="notes"
                  value={notes}
                  onChange={(event) => setNotes(event.target.value)}
                  placeholder="Contoh: titip di pos satpam"
                  maxLength={500}
                  className="min-h-16"
                />
              </div>

              <Separator />

              <div className="flex flex-col gap-1.5 text-sm">
                {items.map((item) => (
                  <div
                    key={item.productId}
                    className="flex justify-between gap-3 text-muted-foreground"
                  >
                    <span className="truncate">
                      {item.name} x {item.quantity}
                    </span>
                    <span className="shrink-0 tabular-nums">
                      {formatRupiah(item.price * item.quantity)}
                    </span>
                  </div>
                ))}
              </div>

              <Separator />

              <div className="flex items-center justify-between">
                <span className="font-medium">Total</span>
                <span className="text-lg font-bold text-primary tabular-nums">
                  {formatRupiah(totalAmount)}
                </span>
              </div>

              {error && (
                <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">
                  {error}
                </p>
              )}

              <Button type="submit" size="lg" disabled={isSubmitting}>
                {isSubmitting ? 'Memproses...' : 'Buat pesanan'}
              </Button>
            </form>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
