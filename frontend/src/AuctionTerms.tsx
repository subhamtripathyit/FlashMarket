import { useEffect, useState, type FormEvent } from 'react'

type Terms = {
  currency: string
  start_price_minor: number
  starts_at: string
  ends_at: string
}

// datetime-local inputs expect local wall-clock text, while the API returns
// absolute timestamps. Build local fields explicitly to avoid shifting hours.
function localInput(instant: string) {
  const date = new Date(instant)
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`
}

// The parent keys this component by draft ID. Changing drafts therefore clears
// the previous form and starts a new fetch for that draft's saved terms.
export function AuctionTerms({ apiBase, auctionId }: { apiBase: string; auctionId: string }) {
  const [price, setPrice] = useState('')
  const [start, setStart] = useState('')
  const [end, setEnd] = useState('')
  const [saved, setSaved] = useState<Terms | null>(null)
  const [message, setMessage] = useState('')
  const [busy, setBusy] = useState(true)
  const [loaded, setLoaded] = useState(false)
  const endpoint = `${apiBase}/auctions/${encodeURIComponent(auctionId)}/terms`

  // Fill editable fields from the server response and keep a separate saved
  // copy. Typing in the form should not make unsaved changes look persisted.
  function showTerms(terms: Terms | null) {
    setSaved(terms)
    setPrice(terms ? (terms.start_price_minor / 100).toFixed(2) : '')
    setStart(terms ? localInput(terms.starts_at) : '')
    setEnd(terms ? localInput(terms.ends_at) : '')
  }

  useEffect(() => {
    const controller = new AbortController()
    // Cancel the fetch when changing drafts or signing out, preventing an old
    // response from updating a view that is no longer mounted.
    async function load() {
      try {
        const response = await fetch(endpoint, { credentials: 'include', signal: controller.signal })
        const body = await response.json()
        if (!response.ok) throw new Error(body.error || 'Could not load terms')
        showTerms(body.terms)
        setLoaded(true)
      } catch (error) {
        if (!controller.signal.aborted) setMessage(error instanceof Error ? error.message : 'Could not load terms')
      } finally {
        if (!controller.signal.aborted) setBusy(false)
      }
    }
    void load()
    return () => controller.abort()
  }, [endpoint])

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setMessage('')
    // Convert dollar text to cents using digit groups. Multiplying a decimal
    // float by 100 can introduce rounding errors. Reject unsafe JSON integers.
    const match = /^(\d+)(?:\.(\d{1,2}))?$/.exec(price.trim())
    const cents = match ? Number(match[1]) * 100 + Number((match[2] || '').padEnd(2, '0')) : NaN
    if (!Number.isSafeInteger(cents) || cents <= 0) {
      setMessage('Enter a positive USD price with at most two decimal places.')
      return
    }
    // Browser date inputs use this computer's timezone. ISO conversion sends
    // an explicit UTC instant, which Go can validate without timezone guessing.
    const startsAt = new Date(start)
    const endsAt = new Date(end)
    if (!Number.isFinite(startsAt.getTime()) || !Number.isFinite(endsAt.getTime()) ||
      startsAt.getTime() <= Date.now() || endsAt.getTime() - startsAt.getTime() < 3600000) {
      setMessage('Choose a future start and an end at least one hour later.')
      return
    }
    setBusy(true)
    try {
      const response = await fetch(endpoint, {
        method: 'PUT', credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ currency: 'USD', start_price_minor: cents, starts_at: startsAt.toISOString(), ends_at: endsAt.toISOString() }),
      })
      const body = await response.json()
      if (!response.ok) throw new Error(body.error || 'Could not save terms')
      showTerms(body.terms)
      setMessage('Terms saved. Your auction is still a draft.')
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Could not save terms')
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="mt-5 border-t pt-4">
      <h3 className="font-semibold">Draft auction terms</h3>
      <p className="mt-2 text-sm text-slate-600">Currency: USD. Times use your local timezone ({Intl.DateTimeFormat().resolvedOptions().timeZone}). Minimum duration: one hour.</p>
      <form onSubmit={save} className="mt-3 grid gap-3">
        <fieldset disabled={busy || !loaded} className="grid gap-3">
          <label>Starting price (USD)
            <input required inputMode="decimal" className="block w-full rounded border p-2" value={price} onChange={e => setPrice(e.target.value)} placeholder="12.50" />
          </label>
          <label>Start time
            <input required type="datetime-local" className="block w-full rounded border p-2" value={start} onChange={e => setStart(e.target.value)} />
          </label>
          <label>End time
            <input required type="datetime-local" className="block w-full rounded border p-2" value={end} onChange={e => setEnd(e.target.value)} />
          </label>
          <button className="rounded bg-slate-900 p-2 text-white disabled:opacity-50" disabled={busy || !loaded}>Save draft terms</button>
        </fieldset>
      </form>
      {busy && <p role="status" className="mt-2">Loading or saving terms…</p>}
      {message && <p role="status" className="mt-2">{message}</p>}
      {!busy && !loaded && <p className="mt-2 text-sm">Reload the draft to try again.</p>}
      {loaded && !saved && <p className="mt-2 text-sm">No terms saved yet.</p>}
      {saved && (
        <div className="mt-4 rounded bg-slate-100 p-3" aria-live="polite">
          <p className="font-semibold">Saved terms</p>
          <p>{(saved.start_price_minor / 100).toFixed(2)} {saved.currency}</p>
          <p>Starts: {new Date(saved.starts_at).toLocaleString()}</p>
          <p>Ends: {new Date(saved.ends_at).toLocaleString()}</p>
        </div>
      )}
    </section>
  )
}
