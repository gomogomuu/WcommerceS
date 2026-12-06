import { ImageIcon } from 'lucide-react'
import { useEffect, useState } from 'react'

import { resolveImageUrl } from '@/lib/api'
import { cn } from '@/lib/utils'

type ProductImageProps = {
  imageUrl: string
  alt: string
  className?: string
}

export function ProductImage({ imageUrl, alt, className }: ProductImageProps) {
  const source = resolveImageUrl(imageUrl)
  const [hasFailed, setHasFailed] = useState(false)

  useEffect(() => {
    setHasFailed(false)
  }, [source])

  if (!source || hasFailed) {
    return (
      <div
        className={cn(
          'grid place-items-center bg-secondary text-secondary-foreground/40',
          className,
        )}
        role="img"
        aria-label={alt}
      >
        <ImageIcon className="size-1/3 max-h-8 min-h-4" />
      </div>
    )
  }

  return (
    <img
      src={source}
      alt={alt}
      loading="lazy"
      onError={() => setHasFailed(true)}
      className={cn('bg-secondary object-cover', className)}
    />
  )
}
