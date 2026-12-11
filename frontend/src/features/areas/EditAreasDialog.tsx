import { useState } from 'react'
import { toast } from 'sonner'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { ScrollArea } from '@/components/ui/scroll-area'
import { useSetRiderAreas } from '../../api/queries'
import type { Rider } from '../../api/types'
import { Button } from '../../ui'
import AreaPicker from './AreaPicker'
import styles from './areas.module.css'

interface Props {
  rider: Rider | null
  onClose: () => void
  onSaved: (r: Rider) => void
}

export default function EditAreasDialog({ rider, onClose, onSaved }: Props) {
  return (
    <Dialog open={!!rider} onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{rider ? `Areas for ${rider.name}` : 'Areas'}</DialogTitle>
          <DialogDescription>
            {rider?.zone ? `${rider.zone} is the home area and always stays.` : 'Pick at least one area.'}
          </DialogDescription>
        </DialogHeader>
        {rider && <Form key={rider.id} rider={rider} onClose={onClose} onSaved={onSaved} />}
      </DialogContent>
    </Dialog>
  )
}

function Form({ rider, onClose, onSaved }: { rider: Rider; onClose: () => void; onSaved: (r: Rider) => void }) {
  const save = useSetRiderAreas()
  const [areas, setAreas] = useState<string[]>(rider.areas)
  const all = new Set(rider.zone ? [...areas, rider.zone] : areas)
  const changed = all.size !== rider.areas.length || [...all].some((a) => !rider.areas.includes(a))
  return (
    <form
      className={styles.dialogForm}
      onSubmit={(e) => {
        e.preventDefault()
        save.mutate(
          { id: rider.id, areas: [...all] },
          {
            onSuccess: (r) => {
              toast.success(`Areas saved for ${rider.name}`)
              onSaved(r)
            },
            onError: (err) => toast.error(`Could not save areas: ${err.message}`),
          },
        )
      }}
    >
      <ScrollArea className="max-h-[52dvh]">
        <div className="px-0.5 pb-1">
          <AreaPicker value={areas} onChange={setAreas} home={rider.zone || undefined} />
        </div>
      </ScrollArea>
      {save.isError && (
        <p className={styles.error} role="alert">
          {save.error.message}
        </p>
      )}
      <DialogFooter>
        <Button variant="secondary" onClick={onClose}>
          Cancel
        </Button>
        <Button
          type="submit"
          loading={save.isPending}
          disabled={!changed || all.size === 0}
          disabledReason={all.size === 0 ? 'Choose at least one area' : 'Change the areas first'}
        >
          Save areas
        </Button>
      </DialogFooter>
    </form>
  )
}
