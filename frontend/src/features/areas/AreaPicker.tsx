import { useMemo, useState } from 'react'
import { Check, ChevronsUpDown, X } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Command, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@/components/ui/command'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Label } from '@/components/ui/label'
import { AREAS } from '../customer/areas'
import styles from './areas.module.css'

interface Props {
  value: string[]
  onChange: (next: string[]) => void
  /** Always covered: shown selected and locked. */
  home?: string
  legend?: string
}

/** Searchable multi-select of every gazetteer area (shadcn Popover + Command). Chosen areas show as removable chips. */
export default function AreaPicker({ value, onChange, home, legend = 'Areas covered' }: Props) {
  const [open, setOpen] = useState(false)
  const names = useMemo(() => AREAS.map((a) => a.name), [])
  const on = new Set(home ? [...value, home] : value)
  const toggle = (n: string) => {
    if (n === home) return
    onChange(on.has(n) ? [...on].filter((x) => x !== n) : [...on, n])
  }
  const chosen = [...on].sort((a, b) => (a === home ? -1 : b === home ? 1 : a.localeCompare(b, undefined, { numeric: true })))

  return (
    <div className={styles.picker}>
      <Label>
        {legend} <span className={styles.pickerCount}>{on.size} selected</span>
      </Label>
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button variant="secondary" className="w-full justify-between font-normal" aria-haspopup="listbox">
            <span>{on.size === 0 ? 'Choose areas' : 'Add or remove areas'}</span>
            <ChevronsUpDown aria-hidden="true" className="opacity-60" />
          </Button>
        </PopoverTrigger>
        <PopoverContent>
          <Command>
            <CommandInput placeholder="Search areas" aria-label="Search areas" />
            <CommandList>
              <CommandEmpty>No area matches that search.</CommandEmpty>
              <CommandGroup>
                {names.map((n) => (
                  <CommandItem key={n} value={n} disabled={n === home} onSelect={() => toggle(n)}>
                    <Check aria-hidden="true" className={on.has(n) ? 'opacity-100' : 'opacity-0'} />
                    <span className="flex-1">{n}</span>
                    {n === home && <span className={styles.homeTag}>home</span>}
                  </CommandItem>
                ))}
              </CommandGroup>
            </CommandList>
          </Command>
        </PopoverContent>
      </Popover>
      {chosen.length > 0 ? (
        <ul className={styles.chipList} aria-label="Selected areas">
          {chosen.map((n) => (
            <li key={n}>
              <Badge variant={n === home ? 'accent' : 'default'} className="gap-1 pr-1">
                {n}
                {n === home ? (
                  <span className={styles.homeTag}>home</span>
                ) : (
                  <button
                    type="button"
                    className="inline-grid size-5 cursor-pointer place-items-center rounded-full hover:bg-background pointer-coarse:size-8"
                    aria-label={`Remove ${n}`}
                    onClick={() => toggle(n)}
                  >
                    <X size={12} aria-hidden="true" />
                  </button>
                )}
              </Badge>
            </li>
          ))}
        </ul>
      ) : (
        <p className={styles.none}>No areas chosen yet.</p>
      )}
    </div>
  )
}
