// Lets signed-in users create products and open saved products by ID.

import { useState, type FormEvent } from 'react'

type Product = { id: string; title: string; description: string }

// This view is mounted only after sign-in. Ownership is still checked by the API:
// hiding a form in React is not a substitute for server-side authorization.
export function Products({ apiBase }: { apiBase: string }) {
  // Form inputs are separate from the saved product returned by PostgreSQL.
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [id, setId] = useState('')
  const [product, setProduct] = useState<Product | null>(null)
  const [message, setMessage] = useState('')
  const [busy, setBusy] = useState(false)

  // Create sends only editable fields; load reads an existing product by ID.
  // Both requests include the session cookie so the API can identify the owner.
  async function request(create: boolean) {
    setBusy(true)
    setMessage('')
    setProduct(null)
    try {
      const path = create ? '/products' : '/products/' + encodeURIComponent(id.trim())
      const response = await fetch(apiBase + path, {
        method: create ? 'POST' : 'GET',
        credentials: 'include',
        ...(create ? {
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ title, description }),
        } : {}),
      })
      const data = await response.json()
      if (!response.ok) throw new Error(data.error || 'Request failed')
      // Display the saved server response, including any trimmed whitespace.
      // Keep its ID in the lookup form so it can be retrieved again.
      setProduct(data)
      setId(data.id)
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Request failed')
    } finally {
      // Re-enable both forms on success, validation failure, or network failure.
      setBusy(false)
    }
  }

  // Prevent the browser from navigating away when either form is submitted.
  function createProduct(event: FormEvent) {
    event.preventDefault()
    void request(true)
  }

  function loadProduct(event: FormEvent) {
    event.preventDefault()
    void request(false)
  }

  return (
    <section className="mt-6 border-t pt-5">
      <h2 className="text-xl font-semibold">Create a product</h2>
      {/* Browser limits provide feedback; the API validates these fields again. */}
      <form onSubmit={createProduct} className="mt-4 grid gap-3">
        <label>Title
          <input className="block w-full rounded border p-2" required maxLength={120}
            value={title} onChange={event => setTitle(event.target.value)} />
        </label>
        <label>Description (optional)
          <textarea className="block w-full rounded border p-2" rows={4} maxLength={5000}
            value={description} onChange={event => setDescription(event.target.value)} />
        </label>
        <button disabled={busy} className="rounded bg-slate-900 p-2 text-white disabled:opacity-50">
          Save product
        </button>
      </form>
      {/* For this first feature, saved products are retrieved using their ID. */}
      <form className="mt-6 grid gap-2" onSubmit={loadProduct}>
        <label>Open your product by ID
          <input className="block w-full rounded border p-2" required
            value={id} onChange={event => setId(event.target.value)} />
        </label>
        <button disabled={busy} className="rounded border p-2 disabled:opacity-50">Load details</button>
      </form>
      {message && <p role="status" className="mt-3">{message}</p>}
      {product && (
        <article aria-live="polite" className="mt-5 rounded bg-slate-50 p-4">
          <h3 className="font-semibold">{product.title}</h3>
          <p className="whitespace-pre-wrap">{product.description}</p>
          <p className="mt-3 break-all text-sm">Product ID {product.id}</p>
        </article>
      )}
    </section>
  )
}

