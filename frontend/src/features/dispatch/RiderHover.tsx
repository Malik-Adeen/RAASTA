import { Link } from 'react-router-dom'
import { HoverCard, HoverCardContent, HoverCardTrigger } from '@/components/ui/hover-card'
import type { Rider } from '../../api/types'
import { prefetchRiderDetail } from '../../app/pages'
import { RiderAvatar } from '../photos'

/** Rider name as a link to the rider page; hovering shows a small preview (photo, phone, vehicle, load). */
export default function RiderHover({ rider }: { rider: Rider }) {
  return (
    <HoverCard>
      <HoverCardTrigger asChild>
        <Link to={`/riders/${encodeURIComponent(rider.id)}`} className="font-medium underline-offset-2 hover:underline" onPointerEnter={prefetchRiderDetail} onFocus={prefetchRiderDetail} onClick={(e) => e.stopPropagation()}>
          {rider.name}
        </Link>
      </HoverCardTrigger>
      <HoverCardContent className="flex items-center gap-3">
        <RiderAvatar riderId={rider.id} hasPhoto={rider.hasPhoto} name={rider.name} size={48} />
        <div className="min-w-0 text-sm">
          <p className="font-semibold">{rider.name}</p>
          <p className="text-muted-foreground">
            {rider.vehicle === 'van' ? 'Van' : 'Bike'}
            {rider.zone ? `, home ${rider.zone}` : ''}
          </p>
          <p className="text-muted-foreground">
            {rider.load} active {rider.load === 1 ? 'parcel' : 'parcels'}
            {rider.phone ? `, ${rider.phone}` : ''}
          </p>
        </div>
      </HoverCardContent>
    </HoverCard>
  )
}
