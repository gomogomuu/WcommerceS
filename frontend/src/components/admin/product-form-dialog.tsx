import { useEffect, useState, type FormEvent, type ReactNode } from 'react'
import { toast } from 'sonner'

import { ProductImage } from '@/components/product-image'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { api } from '@/lib/api'
import { formatCategory } from '@/lib/format'
import type { Product } from '@/lib/types'

type ProductFormDialogProps = {
  trigger: ReactNode
  categories: string[]
  product?: Product
  onSaved: (saved: Product) => void
}

type FormState = {
  name: string
  description: string
  category: string
  price: string
  stock: string
}

const EMPTY_FORM: FormState = {
  name: '',
  description: '',
  category: '',
  price: '',
  stock: '',
}

export function ProductFormDialog({
  trigger,
  categories,
  product,
  onSaved,
}: ProductFormDialogProps) {
  const [isOpen, setIsOpen] = useState(false)
  const [form, setForm] = useState<FormState>(EMPTY_FORM)
  const [imageFile, setImageFile] = useState<File | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    if (!isOpen) return

    setForm(
      product
        ? {
            name: product.name,
            description: product.description,
            category: product.productCategory,
            price: String(product.price),
            stock: String(product.stock),
          }
        : { ...EMPTY_FORM, category: categories[0] ?? '' },
    )
    setImageFile(null)
    setError('')
  }, [isOpen, product, categories])

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()

    setIsSubmitting(true)
    setError('')

    const payload = new FormData()
    payload.set('name', form.name)
    payload.set('description', form.description)
    payload.set('category', form.category)
    payload.set('price', form.price)
    payload.set('stock', form.stock)

    if (imageFile) {
      payload.set('image', imageFile)
    }

    try {
      const saved = product
        ? await api.updateProduct(product.id, payload)
        : await api.createProduct(payload)

      toast.success(
        product ? 'Produk berhasil diperbarui.' : 'Produk berhasil ditambahkan.',
      )
      onSaved(saved)
      setIsOpen(false)
    } catch (caught) {
      setError((caught as Error).message)
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <Dialog open={isOpen} onOpenChange={setIsOpen}>
      <DialogTrigger asChild>{trigger}</DialogTrigger>

      <DialogContent>
        <DialogHeader>
          <DialogTitle>{product ? 'Ubah produk' : 'Tambah produk'}</DialogTitle>
          <DialogDescription>Unggah gambar produk.</DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="flex flex-col gap-4">
          <div className="flex flex-col gap-2">
            <Label htmlFor="product-name">Nama produk</Label>
            <Input
              id="product-name"
              value={form.name}
              onChange={(event) =>
                setForm((current) => ({ ...current, name: event.target.value }))
              }
              minLength={3}
              maxLength={120}
              required
            />
          </div>

          <div className="flex flex-col gap-2">
            <Label htmlFor="product-description">Deskripsi</Label>
            <Textarea
              id="product-description"
              value={form.description}
              onChange={(event) =>
                setForm((current) => ({
                  ...current,
                  description: event.target.value,
                }))
              }
              maxLength={2000}
              className="min-h-20"
            />
          </div>

          <div className="grid gap-4 sm:grid-cols-3">
            <div className="flex flex-col gap-2">
              <Label htmlFor="product-category">Kategori</Label>
              <Select
                value={form.category}
                onValueChange={(value) =>
                  setForm((current) => ({ ...current, category: value }))
                }
              >
                <SelectTrigger id="product-category" className="w-full">
                  <SelectValue placeholder="Pilih" />
                </SelectTrigger>
                <SelectContent>
                  {categories.map((category) => (
                    <SelectItem key={category} value={category}>
                      {formatCategory(category)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            <div className="flex flex-col gap-2">
              <Label htmlFor="product-price">Harga (Rp)</Label>
              <Input
                id="product-price"
                type="number"
                value={form.price}
                onChange={(event) =>
                  setForm((current) => ({
                    ...current,
                    price: event.target.value,
                  }))
                }
                min={100}
                step={100}
                required
              />
            </div>

            <div className="flex flex-col gap-2">
              <Label htmlFor="product-stock">Stok</Label>
              <Input
                id="product-stock"
                type="number"
                value={form.stock}
                onChange={(event) =>
                  setForm((current) => ({
                    ...current,
                    stock: event.target.value,
                  }))
                }
                min={0}
                required
              />
            </div>
          </div>

          <div className="flex flex-col gap-2">
            <Label htmlFor="product-image">Gambar produk</Label>
            <div className="flex items-center gap-3">
              {product && !imageFile && (
                <ProductImage
                  imageUrl={product.imageUrl}
                  alt={product.name}
                  className="size-14 shrink-0 rounded-lg border"
                />
              )}
              <Input
                id="product-image"
                type="file"
                accept="image/png,image/jpeg,image/webp,image/gif"
                onChange={(event) =>
                  setImageFile(event.target.files?.[0] ?? null)
                }
                className="cursor-pointer"
              />
            </div>
            <p className="text-xs text-muted-foreground">
              JPEG, PNG, WEBP atau GIF, maksimal 5 MB.
              {product && ' Kosongkan untuk memakai gambar yang sekarang.'}
            </p>
          </div>

          {error && (
            <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">
              {error}
            </p>
          )}

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => setIsOpen(false)}
            >
              Batal
            </Button>
            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? 'Menyimpan...' : 'Simpan'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
