import { ClipboardListIcon } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'

import { OrderCard } from '@/components/order-card'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { api } from '@/lib/api'
import type { Transaction } from '@/lib/types'

export function OrdersPage() {
  const [transactions, setTransactions] = useState<Transaction[]>([])
  const [isLoading, setIsLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    let cancelled = false

    api
      .listTransactions()
      .then((response) => {
        if (!cancelled) setTransactions(response.transactions)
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
  }, [])

  return (
    <div className="flex flex-col gap-6">
      <div>
        <h1 className="text-2xl font-semibold">Pesanan Saya</h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Riwayat semua pesanan yang pernah kamu buat.
        </p>
      </div>

      {isLoading ? (
        <div className="flex flex-col gap-3">
          {Array.from({ length: 2 }).map((_, index) => (
            <Skeleton key={index} className="h-56 w-full rounded-xl" />
          ))}
        </div>
      ) : error ? (
        <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive">
          {error}
        </p>
      ) : transactions.length === 0 ? (
        <div className="flex flex-col items-center gap-4 rounded-xl border border-dashed py-20 text-center">
          <ClipboardListIcon className="size-10 text-muted-foreground" />
          <div>
            <p className="font-medium">Belum ada pesanan</p>
            <p className="mt-1 text-sm text-muted-foreground">
              Semua pesanan yang kamu buat akan muncul di sini.
            </p>
          </div>
          <Button asChild>
            <Link to="/">Mulai belanja</Link>
          </Button>
        </div>
      ) : (
        <div className="flex flex-col gap-4">
          {transactions.map((transaction) => (
            <OrderCard
              key={transaction.id}
              transaction={transaction}
            />
          ))}
        </div>
      )}
    </div>
  )
}
