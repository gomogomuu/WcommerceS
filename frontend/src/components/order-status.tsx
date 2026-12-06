import { Badge } from '@/components/ui/badge'
import type { TransactionStatus } from '@/lib/types'
import { cn } from '@/lib/utils'

const STATUS_LABELS: Record<TransactionStatus, string> = {
  pending: 'Menunggu pembayaran',
  paid: 'Dibayar',
  shipped: 'Dikirim',
  completed: 'Selesai',
  cancelled: 'Dibatalkan',
}

const STATUS_CLASSES: Record<TransactionStatus, string> = {
  pending: 'bg-amber-100 text-amber-800',
  paid: 'bg-sky-100 text-sky-800',
  shipped: 'bg-indigo-100 text-indigo-800',
  completed: 'bg-primary/15 text-primary',
  cancelled: 'bg-destructive/10 text-destructive',
}

export const NEXT_STATUSES: Record<TransactionStatus, TransactionStatus[]> = {
  pending: ['paid', 'cancelled'],
  paid: ['shipped', 'cancelled'],
  shipped: ['completed'],
  completed: [],
  cancelled: [],
}

export function statusLabel(status: TransactionStatus): string {
  return STATUS_LABELS[status] ?? status
}

export function OrderStatusBadge({ status }: { status: TransactionStatus }) {
  return (
    <Badge variant="muted" className={cn('border-transparent', STATUS_CLASSES[status])}>
      {statusLabel(status)}
    </Badge>
  )
}
