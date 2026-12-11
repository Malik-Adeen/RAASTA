import { Suspense, useEffect, useMemo, useRef, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { toast } from 'sonner'
import { Skeleton } from '@/components/ui/skeleton'
import { ApiError } from '../../api/client'
import type { Point, ServiceType, PaymentType } from '../../api/types'
import { useAuth } from '../../auth/AuthContext'
import AppShell from '../../app/AppShell'
import { Button, Field, LinkButton, Panel, SelectBox, Spinner } from '../../ui'
import { RouteMap, type MapFocus } from '../map'
import { MapsProvider } from '../map/places'
import AddressCombobox, { type PickedPlace } from './AddressCombobox'
import { formatPkr } from '../../ui/format'
import { AREAS, DEFAULT_CENTER, areaCenter, areaInText, distanceKm, fullAddress, nearestArea, streetPart } from './areas'
import { fetchQuote, useBookOrder, type BookInput, type BookResult, type QuoteInput } from './customerApi'
import styles from './customer.module.css'

interface Place {
  address: string
  area: string
  pin: Point | null
}
const EMPTY_PLACE: Place = { address: '', area: '', pin: null }

const PRESETS = [
  { label: 'Document', l: 30, w: 22, h: 1 },
  { label: 'Small box', l: 30, w: 20, h: 10 },
  { label: 'Medium box', l: 45, w: 35, h: 25 },
]

const SERVICES: { id: ServiceType; name: string; desc: string }[] = [
  { id: 'standard', name: 'Standard', desc: 'Delivered within 1 to 2 days at the lowest price.' },
  { id: 'same_day', name: 'Same-day', desc: 'Picked up and delivered today, priority dispatch.' },
  { id: 'fragile', name: 'Fragile', desc: 'Extra care handling for glass and electronics.' },
]

const num = (s: string) => (s.trim() === '' ? NaN : Number(s))
const pkr = formatPkr

function useDebounced<T>(value: T, ms: number): T {
  const [v, setV] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setV(value), ms)
    return () => clearTimeout(t)
  }, [value, ms])
  return v
}

const AREA_RADIUS_KM = 2.5

function PlaceFields({
  title,
  place,
  onChange,
  errors,
}: {
  title: string
  place: Place
  onChange: (p: Place) => void
  errors: { address: string | null; area: string | null }
}) {
  const [mapOpen, setMapOpen] = useState(false)
  const [focus, setFocus] = useState<MapFocus | null>(null)
  const jumps = useRef(0)
  const jump = (center: Point, zoom: number) => setFocus({ center, zoom, key: String(++jumps.current) })
  const view: MapFocus = focus ?? {
    center: place.pin ?? (place.area ? areaCenter(place.area) : DEFAULT_CENTER),
    zoom: place.pin ? 17 : place.area ? 15 : 12,
    key: 'initial',
  }

  const onArea = (area: string) => {
    if (!area) return onChange({ ...place, area })
    const c = areaCenter(area)
    const keep = place.pin && distanceKm(place.pin, c) <= AREA_RADIUS_KM
    onChange({ ...place, area, pin: keep ? place.pin : null })
    jump(c, 15)
  }

  const onPlace = ({ text, point }: PickedPlace) => {
    const area = areaInText(text) || nearestArea(point, 5) || place.area
    onChange({ address: streetPart(text), area, pin: point })
    setMapOpen(true)
    jump(point, 17)
  }

  return (
    <fieldset className={styles.group}>
      <legend className={styles.legend}>{title}</legend>
      <AddressCombobox
        value={place.address}
        area={place.area}
        error={errors.address}
        onText={(address) => onChange({ ...place, address })}
        onPlace={onPlace}
      />
      <SelectBox
        label="Area"
        value={place.area}
        onChange={onArea}
        placeholder="Choose an area"
        options={AREAS.map((a) => ({ value: a.name, label: a.name }))}
        error={errors.area}
      />
      <div className={styles.pinRow}>
        <Button variant="secondary" size="sm" onClick={() => setMapOpen((o) => !o)} aria-expanded={mapOpen}>
          {mapOpen ? 'Hide map' : 'Pin on map (optional)'}
        </Button>
        {place.pin && (
          <>
            <span className={styles.muted}>Pin set</span>
            <Button variant="ghost" size="sm" onClick={() => onChange({ ...place, pin: null })}>
              Clear pin
            </Button>
          </>
        )}
      </div>
      {mapOpen && (
        <div className={styles.mapWell}>
          <Suspense fallback={<Spinner label="Loading map" />}>
            <RouteMap
              route={[]}
              pickup={view.center}
              drop={view.center}
              height={220}
              pin={place.pin}
              focus={view}
              onPick={(p) => onChange({ ...place, pin: p })}
            />
          </Suspense>
          <p className={styles.muted}>Search a street above, or click the map to drop a pin.</p>
        </div>
      )}
    </fieldset>
  )
}

export default function BookPage() {
  const { user } = useAuth()
  const book = useBookOrder()
  const [step, setStep] = useState<1 | 2>(1)
  const [tried1, setTried1] = useState(false)
  const [tried2, setTried2] = useState(false)

  const [senderName, setSenderName] = useState(user?.name ?? '')
  const [senderPhone, setSenderPhone] = useState(user?.phone ?? '')
  const [recName, setRecName] = useState('')
  const [recPhone, setRecPhone] = useState('')
  const [pickup, setPickup] = useState<Place>(EMPTY_PLACE)
  const [drop, setDrop] = useState<Place>(EMPTY_PLACE)

  const [weight, setWeight] = useState('1')
  const [len, setLen] = useState('30')
  const [wid, setWid] = useState('20')
  const [hei, setHei] = useState('10')
  const [service, setService] = useState<ServiceType>('standard')
  const [payment, setPayment] = useState<PaymentType>('cod')

  const [result, setResult] = useState<BookResult | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [copied, setCopied] = useState(false)

  const e1 = {
    senderName: senderName.trim() ? null : 'Enter the sender name',
    senderPhone: senderPhone.trim() ? null : 'Enter the sender phone',
    recName: recName.trim() ? null : 'Enter the recipient name',
    recPhone: recPhone.trim() ? null : 'Enter the recipient phone',
    pAddr: pickup.address.trim() ? null : 'Enter the pickup address',
    pArea: pickup.area ? null : 'Choose the pickup area',
    dAddr: drop.address.trim() ? null : 'Enter the drop-off address',
    dArea: drop.area ? null : 'Choose the drop-off area',
  }
  const step1Ok = Object.values(e1).every((v) => !v)

  const w = num(weight)
  const L = num(len)
  const W = num(wid)
  const H = num(hei)
  const e2 = {
    weight: w > 0 && w <= 50 ? null : 'Weight must be above 0 and at most 50 kg',
    len: L > 0 && L <= 200 ? null : '1 to 200 cm',
    wid: W > 0 && W <= 200 ? null : '1 to 200 cm',
    hei: H > 0 && H <= 200 ? null : '1 to 200 cm',
  }
  const step2Ok = Object.values(e2).every((v) => !v)

  const quoteInput: QuoteInput | null = useMemo(() => {
    if (!step1Ok || !step2Ok) return null
    const loc = (p: Place) => ({
      address: fullAddress(p.address, p.area),
      lat: p.pin?.lat ?? 0,
      lng: p.pin?.lng ?? 0,
    })
    return {
      pickup: loc(pickup),
      drop: loc(drop),
      parcel: { weightKg: w, lengthCm: L, widthCm: W, heightCm: H },
      serviceType: service,
    }
  }, [step1Ok, step2Ok, pickup, drop, w, L, W, H, service])

  const debouncedKey = useDebounced(quoteInput ? JSON.stringify(quoteInput) : '', 400)
  const quote = useQuery({
    queryKey: ['quote', debouncedKey],
    queryFn: ({ signal }) => fetchQuote(JSON.parse(debouncedKey) as QuoteInput, signal),
    enabled: step === 2 && debouncedKey !== '',
    staleTime: 60_000,
    retry: false,
  })
  const quoteErr = quote.error instanceof ApiError ? quote.error.message : quote.error ? 'Could not get a price' : null

  const focusFirstError = () =>
    requestAnimationFrame(() => document.querySelector<HTMLElement>('main [aria-invalid="true"]')?.focus())

  const next = () => {
    setTried1(true)
    if (step1Ok) setStep(2)
    else {
      toast.error('Fix the highlighted fields to continue.')
      focusFirstError()
    }
  }

  const submit = async () => {
    setTried2(true)
    if (!quoteInput || !step2Ok) {
      focusFirstError()
      return
    }
    setError(null)
    const body: BookInput = {
      ...quoteInput,
      sender: { name: senderName.trim(), phone: senderPhone.trim() },
      recipient: { name: recName.trim(), phone: recPhone.trim() },
      paymentType: payment,
    }
    try {
      const res = await book.mutateAsync(body)
      setResult(res)
      toast.success(`Parcel booked: ${res.trackingId}`)
    } catch (e) {
      const msg = e instanceof ApiError ? e.message : 'Could not book the parcel. Try again.'
      setError(msg)
      toast.error(msg)
    }
  }

  const reset = () => {
    setResult(null)
    setStep(1)
    setTried1(false)
    setTried2(false)
    setRecName('')
    setRecPhone('')
    setPickup(EMPTY_PLACE)
    setDrop(EMPTY_PLACE)
    setCopied(false)
    book.reset()
  }

  const copy = async () => {
    if (!result) return
    try {
      await navigator.clipboard.writeText(result.trackingId)
      toast.success('Tracking ID copied')
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    } catch {
      /* clipboard unavailable */
    }
  }

  const show1 = (v: string | null) => (tried1 ? v : null)
  const show2 = (v: string | null) => (tried2 ? v : null)

  if (result) {
    return (
      <AppShell title="New order">
        <Panel className={styles.success}>
          <h2 className={styles.successTitle}>Parcel booked</h2>
          <div className={styles.idRow}>
            <span className={styles.trackingId}>{result.trackingId}</span>
            <Button variant="secondary" size="sm" onClick={() => void copy()}>
              {copied ? 'Copied' : 'Copy'}
            </Button>
          </div>
          <dl className={styles.facts}>
            <div>
              <dt>Price</dt>
              <dd>{pkr(result.pricePkr)}</dd>
            </div>
            {result.distanceKm != null && (
              <div>
                <dt>Distance</dt>
                <dd>{result.distanceKm.toFixed(1)} km</dd>
              </div>
            )}
          </dl>
          <div className={styles.otpBox}>
            <div className={styles.otpLabel}>Delivery code</div>
            <div className={styles.otp} aria-label={`Delivery code ${result.deliveryOtp.split('').join(' ')}`}>
              {result.deliveryOtp}
            </div>
            <p className={styles.muted}>Give this 4-digit code to the recipient; the rider asks for it on delivery.</p>
          </div>
          <div className={styles.actions}>
            <Button variant="secondary" onClick={reset}>
              Book another
            </Button>
            <LinkButton to={`/track/${encodeURIComponent(result.trackingId)}`} size="lg">
              Track this parcel
            </LinkButton>
          </div>
        </Panel>
      </AppShell>
    )
  }

  return (
    <AppShell title="New order">
      <div className={styles.book}>
        <ol className={styles.steps} aria-label="Progress">
          <li className={step === 1 ? styles.stepOn : styles.stepDone} aria-current={step === 1 ? 'step' : undefined}>
            1 Where
          </li>
          <li className={step === 2 ? styles.stepOn : ''} aria-current={step === 2 ? 'step' : undefined}>
            2 Parcel
          </li>
        </ol>

        {step === 1 && (
          <MapsProvider>
          <Panel>
            <div className={styles.form}>
              <div className={styles.two}>
                <PlaceFields
                  title="Pickup"
                  place={pickup}
                  onChange={setPickup}
                  errors={{ address: show1(e1.pAddr), area: show1(e1.pArea) }}
                />
                <PlaceFields
                  title="Drop-off"
                  place={drop}
                  onChange={setDrop}
                  errors={{ address: show1(e1.dAddr), area: show1(e1.dArea) }}
                />
              </div>
              <div className={styles.two}>
                <fieldset className={styles.group}>
                  <legend className={styles.legend}>Sender</legend>
                  <Field label="Name" value={senderName} onChange={(e) => setSenderName(e.target.value)} error={show1(e1.senderName)} />
                  <Field label="Phone" type="tel" value={senderPhone} onChange={(e) => setSenderPhone(e.target.value)} error={show1(e1.senderPhone)} />
                </fieldset>
                <fieldset className={styles.group}>
                  <legend className={styles.legend}>Recipient</legend>
                  <Field label="Name" value={recName} onChange={(e) => setRecName(e.target.value)} error={show1(e1.recName)} />
                  <Field label="Phone" type="tel" value={recPhone} onChange={(e) => setRecPhone(e.target.value)} error={show1(e1.recPhone)} />
                </fieldset>
              </div>
              <div className={styles.actions}>
                <Button size="lg" onClick={next}>
                  Continue
                </Button>
              </div>
            </div>
          </Panel>
          </MapsProvider>
        )}

        {step === 2 && (
          <div className={styles.two2}>
            <Panel>
              <div className={styles.form}>
                <fieldset className={styles.group}>
                  <legend className={styles.legend}>Size and weight</legend>
                  <div className={styles.presets}>
                    {PRESETS.map((p) => (
                      <Button
                        key={p.label}
                        size="sm"
                        variant="secondary"
                        onClick={() => {
                          setLen(String(p.l))
                          setWid(String(p.w))
                          setHei(String(p.h))
                        }}
                      >
                        {p.label} {p.l}×{p.w}×{p.h}
                      </Button>
                    ))}
                  </div>
                  <Field label="Weight (kg)" type="number" inputMode="decimal" min={0} max={50} step="0.1" value={weight} onChange={(e) => setWeight(e.target.value)} error={show2(e2.weight)} />
                  <div className={styles.dims}>
                    <Field label="Length (cm)" type="number" inputMode="decimal" min={0} max={200} value={len} onChange={(e) => setLen(e.target.value)} error={show2(e2.len)} />
                    <Field label="Width (cm)" type="number" inputMode="decimal" min={0} max={200} value={wid} onChange={(e) => setWid(e.target.value)} error={show2(e2.wid)} />
                    <Field label="Height (cm)" type="number" inputMode="decimal" min={0} max={200} value={hei} onChange={(e) => setHei(e.target.value)} error={show2(e2.hei)} />
                  </div>
                </fieldset>

                <fieldset className={styles.group}>
                  <legend className={styles.legend}>Service</legend>
                  <div className={styles.cards} role="radiogroup" aria-label="Service type">
                    {SERVICES.map((s) => (
                      <label key={s.id} className={`${styles.card} ${service === s.id ? styles.cardOn : ''}`}>
                        <input
                          type="radio"
                          name="service"
                          value={s.id}
                          className="visually-hidden"
                          checked={service === s.id}
                          onChange={() => setService(s.id)}
                        />
                        <span className={styles.cardName}>{s.name}</span>
                        <span className={styles.muted}>{s.desc}</span>
                      </label>
                    ))}
                  </div>
                </fieldset>

                <fieldset className={styles.group}>
                  <legend className={styles.legend}>Payment</legend>
                  <div className={styles.cards2} role="radiogroup" aria-label="Payment">
                    {(
                      [
                        ['cod', 'Cash on delivery', 'The recipient pays the rider.'],
                        ['prepaid', 'Prepaid', 'You pay now; nothing is collected.'],
                      ] as const
                    ).map(([id, name, desc]) => (
                      <label key={id} className={`${styles.card} ${payment === id ? styles.cardOn : ''}`}>
                        <input
                          type="radio"
                          name="payment"
                          value={id}
                          className="visually-hidden"
                          checked={payment === id}
                          onChange={() => setPayment(id)}
                        />
                        <span className={styles.cardName}>{name}</span>
                        <span className={styles.muted}>{desc}</span>
                      </label>
                    ))}
                  </div>
                </fieldset>
              </div>
            </Panel>

            <div className={styles.side}>
              <Panel title="Your quote">
                <div className={styles.quote} aria-live="polite">
                  {quote.isFetching || (quoteInput && debouncedKey !== JSON.stringify(quoteInput)) ? (
                    <div aria-busy="true" aria-label="Getting price" className="flex flex-col gap-2">
                      <Skeleton className="h-9 w-40" />
                      <Skeleton className="h-4 w-16" />
                    </div>
                  ) : quote.data ? (
                    <>
                      <div className={styles.price}>{pkr(quote.data.pricePkr)}</div>
                      <div className={styles.muted}>{quote.data.distanceKm.toFixed(1)} km</div>
                    </>
                  ) : quoteErr ? (
                    <p className={styles.errorText} role="alert">
                      {quoteErr}
                    </p>
                  ) : (
                    <p className={styles.muted}>Fill in the parcel details to see the price.</p>
                  )}
                </div>
                {step2Ok && (
                  <p className={styles.muted}>
                    {L} × {W} × {H} cm · {w} kg · volumetric {((L * W * H) / 5000).toFixed(1)} kg
                  </p>
                )}
                {error && (
                  <p className={styles.errorText} role="alert">
                    {error}
                  </p>
                )}
                <div className={styles.actions}>
                  <Button variant="secondary" onClick={() => setStep(1)} disabled={book.isPending}>
                    Back
                  </Button>
                  <Button
                    size="lg"
                    onClick={() => void submit()}
                    loading={book.isPending}
                    disabled={book.isPending || !quoteInput}
                    disabledReason="Complete the parcel details to get a price"
                  >
                    Book parcel
                  </Button>
                </div>
              </Panel>
            </div>
          </div>
        )}
      </div>
    </AppShell>
  )
}
