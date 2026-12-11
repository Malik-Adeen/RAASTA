import { useState, type FormEvent } from 'react'
import { ApiError } from '../../api/client'
import { useCreateRider } from '../../api/queries'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Button, Field, PasswordField, Segmented, SelectBox } from '../../ui'
import AreaPicker from '../areas/AreaPicker'
import styles from './admin.module.css'

// Backend geo gazetteer areas (backend/internal/geo/gazetteer.go).
const ZONES = [
  'F-6', 'F-7', 'F-8', 'F-10', 'G-9', 'G-10', 'G-11', 'Blue Area',
  'I-8', 'I-10', 'E-11', 'Saddar', 'Bahria Town', 'DHA II', 'Satellite Town', 'PWD',
] as const

type Vehicle = 'bike' | 'van'
interface Errors {
  name?: string
  email?: string
  phone?: string
  password?: string
  zone?: string
}

interface Props {
  open: boolean
  onClose: () => void
  onCreated: () => void
}

export default function AddRiderDialog({ open, onClose, onCreated }: Props) {
  const create = useCreateRider()
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [phone, setPhone] = useState('')
  const [password, setPassword] = useState('')
  const [vehicle, setVehicle] = useState<Vehicle>('bike')
  const [zone, setZone] = useState('')
  const [areas, setAreas] = useState<string[]>([])
  const [errors, setErrors] = useState<Errors>({})
  const [formError, setFormError] = useState<string | null>(null)

  const reset = () => {
    setName('')
    setEmail('')
    setPhone('')
    setPassword('')
    setVehicle('bike')
    setZone('')
    setAreas([])
    setErrors({})
    setFormError(null)
    create.reset()
  }
  const close = () => {
    reset()
    onClose()
  }

  const validate = (): Errors => {
    const e: Errors = {}
    if (!name.trim()) e.name = 'Name is required'
    if (!email.trim()) e.email = 'Email is required'
    else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) e.email = 'Enter a valid email'
    if (!phone.trim()) e.phone = 'Phone is required'
    if (password.length < 8) e.password = 'Use at least 8 characters'
    if (!zone) e.zone = 'Choose a home area'
    return e
  }

  const submit = (ev: FormEvent) => {
    ev.preventDefault()
    setFormError(null)
    const e = validate()
    setErrors(e)
    if (Object.keys(e).length > 0) return
    create.mutate(
      { name: name.trim(), email: email.trim(), phone: phone.trim(), password, vehicle, zone, areas: [...new Set([zone, ...areas])] },
      {
        onSuccess: () => {
          reset()
          onCreated()
        },
        onError: (err) => {
          if (err instanceof ApiError && err.status === 409) {
            setErrors({ email: 'That email is already registered' })
          } else {
            setFormError(err.message)
          }
        },
      },
    )
  }

  return (
    <Dialog open={open} onOpenChange={(o) => !o && close()}>
      <DialogContent className="max-w-xl">
        <DialogHeader>
          <DialogTitle>Add rider</DialogTitle>
          <DialogDescription>Creates a rider login and sets where they deliver. All fields are required.</DialogDescription>
        </DialogHeader>
        <form className={styles.form} onSubmit={submit} noValidate>
          <ScrollArea className="max-h-[56dvh]">
            <div className="flex flex-col gap-4 px-0.5 pb-1">
              <Field label="Name" value={name} onChange={(e) => setName(e.target.value)} error={errors.name} autoComplete="off" autoFocus />
              <Field label="Email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} error={errors.email} autoComplete="off" />
              <Field label="Phone" type="tel" value={phone} onChange={(e) => setPhone(e.target.value)} error={errors.phone} autoComplete="off" />
              <PasswordField
                label="Password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                error={errors.password}
                hint="At least 8 characters"
                autoComplete="new-password"
              />
              <div className="flex flex-col gap-1.5">
                <Label id="vehicle-label">Vehicle</Label>
                <Segmented
                  aria-label="Vehicle"
                  value={vehicle}
                  onChange={setVehicle}
                  options={[
                    { value: 'bike', label: 'Bike' },
                    { value: 'van', label: 'Van' },
                  ]}
                  className="self-start"
                />
              </div>
              <SelectBox
                label="Home area"
                value={zone}
                onChange={setZone}
                placeholder="Choose a home area"
                options={ZONES.map((z) => ({ value: z, label: z }))}
                error={errors.zone}
              />
              <AreaPicker value={areas} onChange={setAreas} home={zone || undefined} legend="Also covers" />
            </div>
          </ScrollArea>
          {formError && (
            <p className={styles.inlineError} role="alert">
              {formError}
            </p>
          )}
          <DialogFooter>
            <Button variant="secondary" onClick={close}>
              Cancel
            </Button>
            <Button type="submit" loading={create.isPending}>
              Add rider
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
