import {
  BoxesIcon,
  PackageIcon,
  PencilIcon,
  PlusIcon,
  ReceiptTextIcon,
  Trash2Icon,
  WalletIcon,
} from 'lucide-react'
import { useCallback, useEffect, useState } from 'react'
import { toast } from 'sonner'

import { ProductFormDialog } from '@/components/admin/product-form-dialog'
import { OrderCard } from '@/components/order-card'
import { NEXT_STATUSES, statusLabel } from '@/components/order-status'
import { ProductImage } from '@/components/product-image'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { api } from '@/lib/api'
import { formatCategory, formatRupiah } from '@/lib/format'
import type { Product, Transaction, TransactionStatus } from '@/lib/types'
import { cn } from '@/lib/utils'

type Tab = 'products' | 'orders'

export function AdminPage() {
  const [tab, setTab] = useState<Tab>('products')

  const [products, setProducts] = useState<Product[]>([])
  const [categories, setCategories] = useState<string[]>([])
  const [transactions, setTransactions] = useState<Transaction[]>([])
  const [isLoading, setIsLoading] = useState(true)
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    setIsLoading(true)
    setError('')

    try {
      const [productList, transactionList] = await Promise.all([
        api.listProducts({ mine: true }),
        api.listTransactions(),
      ])

      setProducts(productList.products)
      setCategories(productList.categories)
      setTransactions(transactionList.transactions)
    } catch (caught) {
      setError((caught as Error).message)
    } finally {
      setIsLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  function handleSaved(saved: Product) {
    setProducts((current) => {
      const exists = current.some(
        (item) => item.id === saved.id,
      )

      return exists
        ? current.map((item) =>
            item.id === saved.id ? saved : item,
          )
        : [saved, ...current]
    })
  }

  async function handleDelete(product: Product) {
    if (
      !window.confirm(`Hapus "${product.name}"? Tindakan ini tidak bisa dibatalkan.`)
    ) {
      return
    }

    try {
      await api.deleteProduct(product.id)

      setProducts((current) =>
        current.filter((item) => item.id !== product.id),
      )
      toast.success('Produk dihapus.')
    } catch (caught) {
      toast.error((caught as Error).message)
    }
  }

  async function handleStatusChange(
    transaction: Transaction,
    status: TransactionStatus,
  ) {
    try {
      const updated = await api.updateTransactionStatus(
        transaction.id,
        status,
      )

      setTransactions((current) =>
        current.map((item) =>
          item.id === updated.id
            ? { ...updated, items: item.items }
            : item,
        ),
      )
      toast.success(`Pesanan ditandai ${statusLabel(status).toLowerCase()}.`)

      if (status === 'cancelled') {
        void load()
      }
    } catch (caught) {
      toast.error((caught as Error).message)
    }
  }

  const activeOrders = transactions.filter(
    (transaction) =>
      transaction.status !== 'completed' && transaction.status !== 'cancelled',
  ).length

  const revenue = transactions
    .filter((transaction) => transaction.status === 'completed')
    .reduce((sum, transaction) => sum + transaction.totalAmount, 0)

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold">Dashboard Penjual</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Kelola produk dan pesanan yang masuk ke tokomu.
          </p>
        </div>

        <ProductFormDialog
          categories={categories}
          onSaved={handleSaved}
          trigger={
            <Button>
              <PlusIcon />
              Tambah produk
            </Button>
          }
        />
      </div>

      <div className="grid gap-3 sm:grid-cols-3">
        <StatCard
          icon={<PackageIcon className="size-4" />}
          label="Produk aktif"
          value={String(products.length)}
        />
        <StatCard
          icon={<ReceiptTextIcon className="size-4" />}
          label="Pesanan berjalan"
          value={String(activeOrders)}
        />
        <StatCard
          icon={<WalletIcon className="size-4" />}
          label="Pendapatan selesai"
          value={formatRupiah(revenue)}
        />
      </div>

      <div className="flex gap-1 rounded-lg bg-muted p-1">
        <TabButton
          isActive={tab === 'products'}
          onClick={() => setTab('products')}
        >
          Produk ({products.length})
        </TabButton>
        <TabButton isActive={tab === 'orders'} onClick={() => setTab('orders')}>
          Pesanan masuk ({transactions.length})
        </TabButton>
      </div>

      {error && (
        <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">
          {error}
        </p>
      )}

      {isLoading ? (
        <div className="flex flex-col gap-3">
          {Array.from({ length: 3 }).map((_, index) => (
            <Skeleton key={index} className="h-20 w-full rounded-xl" />
          ))}
        </div>
      ) : tab === 'products' ? (
        products.length === 0 ? (
          <EmptyState
            icon={<BoxesIcon className="size-10 text-muted-foreground" />}
            title="Belum ada produk"
            description="Tambahkan produk pertamamu supaya pembeli bisa menemukannya."
          />
        ) : (
          <div className="overflow-hidden rounded-xl border">
            <div className="divide-y">
              {products.map((product) => (
                <div
                  key={product.id}
                  className="flex items-center gap-3 bg-card p-3"
                >
                  <ProductImage
                    imageUrl={product.imageUrl}
                    alt={product.name}
                    className="size-14 shrink-0 rounded-lg"
                  />

                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-medium">
                      {product.name}
                    </p>
                    <div className="mt-1 flex flex-wrap items-center gap-2">
                      <Badge variant="muted">
                        {formatCategory(product.productCategory)}
                      </Badge>
                      <span className="text-xs text-muted-foreground">
                        Stok {product.stock}
                      </span>
                    </div>
                  </div>

                  <span className="hidden shrink-0 text-sm font-semibold text-primary tabular-nums sm:block">
                    {formatRupiah(product.price)}
                  </span>

                  <div className="flex shrink-0 gap-1">
                    <ProductFormDialog
                      categories={categories}
                      product={product}
                      onSaved={handleSaved}
                      trigger={
                        <Button
                          variant="ghost"
                          size="icon"
                          aria-label={`Ubah ${product.name}`}
                        >
                          <PencilIcon className="size-4" />
                        </Button>
                      }
                    />
                    <Button
                      variant="ghost"
                      size="icon"
                      className="text-muted-foreground hover:text-destructive"
                      onClick={() => void handleDelete(product)}
                      aria-label={`Hapus ${product.name}`}
                    >
                      <Trash2Icon className="size-4" />
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )
      ) : transactions.length === 0 ? (
        <EmptyState
          icon={<ReceiptTextIcon className="size-10 text-muted-foreground" />}
          title="Belum ada pesanan masuk"
          description="Pesanan yang berisi produkmu akan muncul di sini."
        />
      ) : (
        <div className="flex flex-col gap-4">
          {transactions.map((transaction) => (
            <OrderCard
              key={transaction.id}
              transaction={transaction}
              showBuyer
              actions={
                <div className="flex flex-wrap gap-2">
                  {NEXT_STATUSES[transaction.status].map((status) => (
                    <Button
                      key={status}
                      size="sm"
                      variant={status === 'cancelled' ? 'outline' : 'default'}
                      className={
                        status === 'cancelled'
                          ? 'text-destructive hover:bg-destructive/10'
                          : undefined
                      }
                      onClick={() =>
                        void handleStatusChange(transaction, status)
                      }
                    >
                      {status === 'cancelled'
                        ? 'Batalkan'
                        : `Tandai ${statusLabel(status).toLowerCase()}`}
                    </Button>
                  ))}
                </div>
              }
            />
          ))}
        </div>
      )}
    </div>
  )
}

function StatCard({
  icon,
  label,
  value,
}: {
  icon: React.ReactNode
  label: string
  value: string
}) {
  return (
    <div className="flex items-center gap-3 rounded-xl border bg-card p-4">
      <span className="grid size-9 shrink-0 place-items-center rounded-lg bg-secondary text-secondary-foreground">
        {icon}
      </span>
      <div className="min-w-0">
        <p className="text-xs text-muted-foreground">{label}</p>
        <p className="truncate text-lg font-semibold tabular-nums">{value}</p>
      </div>
    </div>
  )
}

function TabButton({
  isActive,
  onClick,
  children,
}: {
  isActive: boolean
  onClick: () => void
  children: React.ReactNode
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        'flex-1 cursor-pointer rounded-md px-3 py-1.5 text-sm font-medium transition-colors',
        isActive
          ? 'bg-card text-foreground shadow-xs'
          : 'text-muted-foreground hover:text-foreground',
      )}
    >
      {children}
    </button>
  )
}

function EmptyState({
  icon,
  title,
  description,
}: {
  icon: React.ReactNode
  title: string
  description: string
}) {
  return (
    <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed py-16 text-center">
      {icon}
      <div>
        <p className="font-medium">{title}</p>
        <p className="mt-1 text-sm text-muted-foreground">{description}</p>
      </div>
    </div>
  )
}
