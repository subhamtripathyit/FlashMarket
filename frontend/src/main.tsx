// Mounts the React app and switches between account forms and the signed-in seller workspace.

import { useEffect, useState, type FormEvent } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import { Products } from './Products'
import { Auctions } from './Auctions'

type User = { id: string; email: string }
type ApiError = { error?: string }
const apiBase = import.meta.env.VITE_API_URL || 'http://localhost:8080'

// App shows either the account form or the currently signed-in user.
function App() {
  // The user controls which view is shown. The mode controls which action the form submits.
  const [user, setUser] = useState<User | null>(null)
  const [mode, setMode] = useState<'register' | 'login'>('register')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  // Keep request feedback and button state separate from the form inputs.
  const [message, setMessage] = useState('Checking account…')
  const [busy, setBusy] = useState(false)

  // On page load, ask the API whether the browser already has a valid session.
  useEffect(() => {
    // Cancel this request if the component unmounts before it finishes.
    const controller = new AbortController()
    // Include browser cookies because the local frontend and API use different ports.
    fetch(`${apiBase}/me`, { credentials: 'include', signal: controller.signal })
      .then(async (response) => {
        // A 401 here means the visitor needs to sign in. Other errors go to the catch block.
        if (response.status === 401) { setMessage('Create an account or sign in.'); return }
        if (!response.ok) throw new Error('Account check failed')
        setUser(await response.json() as User)
        setMessage('')
      })
      .catch((error: unknown) => {
        if (error instanceof Error && error.name !== 'AbortError') setMessage('API unavailable. Start the database and Go API, then reload.')
      })
    return () => controller.abort()
  }, [])

  // The same form sends registration or login based on the selected mode.
  async function submit(event: FormEvent<HTMLFormElement>) {
    // Handle the form with fetch so the browser does not reload the page.
    event.preventDefault()
    setBusy(true)
    setMessage('')
    try {
      // Send the inputs as JSON. The browser handles the session cookie from the API response.
      const response = await fetch(`${apiBase}/auth/${mode === 'register' ? 'register' : 'login'}`, {
        method: 'POST', credentials: 'include', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password }),
      })
      if (!response.ok) {
        const result = await response.json() as ApiError
        throw new Error(result.error || 'Request failed')
      }
      setUser(await response.json() as User)
      // Clear the typed password from the form once the account request succeeds.
      setPassword('')
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Request failed')
    } finally {
      setBusy(false)
    }
  }

  // Revoking the server-side session also clears the browser's signed-in view.
  async function signOut() {
    setBusy(true)
    setMessage('')
    try {
      // Wait for the API to revoke the session before switching back to the account form.
      const response = await fetch(`${apiBase}/auth/logout`, { method: 'POST', credentials: 'include' })
      if (!response.ok) throw new Error('Could not sign out')
      setUser(null)
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Could not sign out')
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className="mx-auto max-w-xl p-8 font-sans">
      <h1 className="text-3xl font-bold">FlashMarket</h1>
      <p className="mt-3 text-slate-600">Your account for buying and selling</p>
      {user ? (
        <section className="mt-8 rounded-lg border border-slate-200 p-6">
          <h2 className="text-xl font-semibold">Signed in</h2>
          <p className="mt-2">{user.email}</p>
          <Products key={user.id} apiBase={apiBase} />
          {/* Key by account so draft IDs from a previous sign-in are cleared. */}
          <Auctions key={user.id} apiBase={apiBase} />
          <button className="mt-5 rounded bg-slate-900 px-4 py-2 text-white disabled:opacity-50" disabled={busy} onClick={signOut}>Sign out</button>
        </section>
      ) : (
        <section className="mt-8 rounded-lg border border-slate-200 p-6">
          <h2 className="text-xl font-semibold">{mode === 'register' ? 'Create account' : 'Sign in'}</h2>
          <form className="mt-5 grid gap-4" onSubmit={submit}>
            <label className="grid gap-1">Email
              <input className="rounded border border-slate-300 p-2" type="email" autoComplete="email" required value={email} onChange={(event) => setEmail(event.target.value)} />
            </label>
            <label className="grid gap-1">Password
              <input className="rounded border border-slate-300 p-2" type="password" autoComplete={mode === 'register' ? 'new-password' : 'current-password'} minLength={mode === 'register' ? 12 : undefined} required value={password} onChange={(event) => setPassword(event.target.value)} />
            </label>
            {mode === 'register' && <p className="text-sm text-slate-600">Use at least 12 characters.</p>}
            <button className="rounded bg-slate-900 px-4 py-2 text-white disabled:opacity-50" disabled={busy} type="submit">{mode === 'register' ? 'Create account' : 'Sign in'}</button>
          </form>
          <button className="mt-4 text-sm text-blue-700 underline" onClick={() => { setMode(mode === 'register' ? 'login' : 'register'); setMessage('') }}>
            {mode === 'register' ? 'Already have an account? Sign in' : 'Need an account? Create one'}
          </button>
        </section>
      )}
      {message && <p className="mt-5" role="status">{message}</p>}
    </main>
  )
}

// Mount the React app in the root element defined in index.html.
createRoot(document.getElementById('root')!).render(<App />)
