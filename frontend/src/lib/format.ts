const rupiah = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
})

const dateTime = new Intl.DateTimeFormat('id-ID', {
  dateStyle: 'medium',
  timeStyle: 'short',
})

export function formatRupiah(amount: number): string {
  return rupiah.format(amount)
}

export function formatDateTime(value: string): string {
  const parsed = new Date(value)

  return Number.isNaN(parsed.getTime()) ? '-' : dateTime.format(parsed)
}

export function formatCategory(category: string): string {
  return category
    .split('-')
    .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ')
}

export function initialsOf(value: string): string {
  return value.slice(0, 2).toUpperCase()
}
