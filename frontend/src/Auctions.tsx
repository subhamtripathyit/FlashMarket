import { useState, type FormEvent } from 'react'
import { AuctionTerms } from './AuctionTerms'

type AuctionDraft = {
  id: string
  product_id: string
  seller_id: string
  status: 'draft'
}

type ApiError = { error?: string }

// This screen handles unpublished auction drafts only. The API checks the
// session and product ownership; showing this screen after sign-in is not
// itself an authorization check.
export function Auctions({ apiBase }: { apiBase: string }) {
  const [productId, setProductId] = useState('')
  const [auctionId, setAuctionId] = useState('')
  const [draft, setDraft] = useState<AuctionDraft | null>(null)
  const [message, setMessage] = useState('')
  const [busy, setBusy] = useState(false)

  // POST sends only the product ID. The Go API obtains the seller from the
  // session cookie and leaves price, currency, and dates for a later feature.
  async function createDraft(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setMessage('')
    setDraft(null)
    try {
      const response = await fetch(`${apiBase}/auctions`, {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ product_id: productId.trim() }),
      })
      const result = await response.json() as AuctionDraft | ApiError
      if (!response.ok) throw new Error((result as ApiError).error || 'Could not create draft')
      const saved = result as AuctionDraft
      setDraft(saved)
      setAuctionId(saved.id)
      setMessage('Auction draft saved.')
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Could not create draft')
    } finally {
      setBusy(false)
    }
  }

  // GET makes a separate request so the details shown here are the saved
  // database state, even after the page has been refreshed.
  async function loadDraft(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    setMessage('')
    setDraft(null)
    try {
      const response = await fetch(`${apiBase}/auctions/${encodeURIComponent(auctionId.trim())}`, {
        credentials: 'include',
      })
      const result = await response.json() as AuctionDraft | ApiError
      if (!response.ok) throw new Error((result as ApiError).error || 'Could not load draft')
      setDraft(result as AuctionDraft)
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Could not load draft')
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="mt-6 border-t pt-5">
      <h2 className="text-xl font-semibold">Auction drafts</h2>
      <p className="mt-2 text-sm text-slate-600">
        Create a product above, then paste its Product ID here. A draft is not visible to buyers or open for bids.
      </p>
      <form onSubmit={createDraft} className="mt-4 grid gap-3">
        <label>Product ID
          <input className="block w-full rounded border p-2" required value={productId}
            onChange={event => setProductId(event.target.value)} />
        </label>
        <button type="submit" disabled={busy} className="rounded bg-slate-900 p-2 text-white disabled:opacity-50">
          Create draft auction
        </button>
      </form>
      <form onSubmit={loadDraft} className="mt-6 grid gap-3">
        <label>Open your draft by Auction ID
          <input className="block w-full rounded border p-2" required value={auctionId}
            onChange={event => setAuctionId(event.target.value)} />
        </label>
        <button type="submit" disabled={busy} className="rounded border p-2 disabled:opacity-50">
          Load draft details
        </button>
      </form>
      {message && <p role="status" className="mt-3">{message}</p>}
      {draft && (
        <article aria-live="polite" className="mt-5 rounded bg-slate-50 p-4">
          <h3 className="font-semibold">Saved draft</h3>
          <p className="mt-2">Status: {draft.status}</p>
          <p className="mt-2 break-all text-sm">Auction ID: {draft.id}</p>
          <p className="mt-2 break-all text-sm">Product ID: {draft.product_id}</p>
          {/* Remount for each draft so inputs cannot carry over between auctions. */}
          <AuctionTerms key={draft.id} apiBase={apiBase} auctionId={draft.id} />
        </article>
      )}
    </section>
  )
}
