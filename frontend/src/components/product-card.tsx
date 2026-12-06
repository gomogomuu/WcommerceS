import { Link } from 'react-router-dom'

import { ProductImage } from '@/components/product-image'
import { Badge } from '@/components/ui/badge'
import { formatCategory, formatRupiah } from '@/lib/format'
import type { Product } from '@/lib/types'

export function ProductCard({ product }: { product: Product }) {
  return (
    <Link
      to={`/products/${product.id}`}
      className="group flex flex-col overflow-hidden rounded-xl border bg-card shadow-sm transition-shadow hover:shadow-md focus-visible:ring-[3px] focus-visible:ring-ring/40 outline-none"
    >
      <ProductImage
        imageUrl={product.imageUrl}
        alt={product.name}
        className="aspect-square w-full transition-transform duration-300 group-hover:scale-[1.03]"
      />

      <div className="flex flex-1 flex-col gap-2 p-3">
        <h3 className="line-clamp-2 text-sm leading-snug font-medium">
          {product.name}
        </h3>

        <p className="text-base font-semibold text-primary">
          {formatRupiah(product.price)}
        </p>

        <div className="mt-auto flex items-center justify-between gap-2 pt-1">
          <Badge variant="muted" className="min-w-0 truncate">
            {formatCategory(product.productCategory)}
          </Badge>
          <span className="shrink-0 text-xs whitespace-nowrap text-muted-foreground">
            {product.stock > 0 ? `Stok ${product.stock}` : 'Habis'}
          </span>
        </div>
      </div>
    </Link>
  )
}
