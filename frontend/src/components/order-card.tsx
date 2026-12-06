import { MapPinIcon, StickyNoteIcon, UserIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'

import { OrderStatusBadge } from '@/components/order-status'
import { ProductImage } from '@/components/product-image'
import { Separator } from '@/components/ui/separator'
import { formatDateTime, formatRupiah } from '@/lib/format'
import type { Transaction } from '@/lib/types'

type OrderCardProps = {
  transaction: Transaction
  showBuyer?: boolean
  actions?: ReactNode
}

export function OrderCard({
  transaction,
  showBuyer = false,
  actions,
}: OrderCardProps) {
  const items = transaction.items ?? []

  return (
    <article className="flex flex-col gap-3 rounded-xl border bg-card p-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-col gap-0.5">
          <span className="font-mono text-xs text-muted-foreground">
            #{transaction.id.slice(0, 8).toUpperCase()}
          </span>
          <span className="text-xs text-muted-foreground">
            {formatDateTime(transaction.createdAt)}
          </span>
        </div>
        <OrderStatusBadge status={transaction.status} />
      </div>

      <Separator />

      <div className="flex flex-col gap-3">
        {items.map((item) => (
          <div key={item.id} className="flex items-center gap-3">
            <Link to={`/products/${item.productId}`} className="shrink-0">
              <ProductImage
                imageUrl={item.productImageUrl}
                alt={item.productName}
                className="size-14 rounded-lg"
              />
            </Link>
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-medium">{item.productName}</p>
              <p className="text-xs text-muted-foreground">
                {item.quantity} x {formatRupiah(item.priceAtPurchase)}
              </p>
            </div>
            <span className="shrink-0 text-sm font-medium tabular-nums">
              {formatRupiah(item.subtotal)}
            </span>
          </div>
        ))}
      </div>

      <Separator />

      <div className="flex flex-col gap-1.5 text-xs text-muted-foreground">
        {showBuyer && (
          <p className="flex items-start gap-1.5">
            <UserIcon className="mt-0.5 size-3.5 shrink-0" />
            <span className="text-foreground">{transaction.buyerUsername}</span>
          </p>
        )}
        <p className="flex items-start gap-1.5">
          <MapPinIcon className="mt-0.5 size-3.5 shrink-0" />
          {transaction.shippingAddress}
        </p>
        {transaction.notes && (
          <p className="flex items-start gap-1.5">
            <StickyNoteIcon className="mt-0.5 size-3.5 shrink-0" />
            {transaction.notes}
          </p>
        )}
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3 pt-1">
        <div className="flex items-baseline gap-2">
          <span className="text-sm text-muted-foreground">Total</span>
          <span className="text-lg font-bold text-primary tabular-nums">
            {formatRupiah(transaction.totalAmount)}
          </span>
        </div>
        {actions}
      </div>
    </article>
  )
}
