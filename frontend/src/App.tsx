import { useState, type SubmitEvent } from 'react'

export default function App() {
  const [message, setMessage] = useState('')
  const [busy, setBusy] = useState(false)

  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const data = new FormData(event.currentTarget).get('data')
    setBusy(true)
    setMessage('menyimpan')
    try {
      const response = await fetch('/api/persons', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ data }),
      })
      const result = await response.json()
      setMessage(response.ok ? `Tersimpan #${result.id} - ${result.name} - ${result.age} tahun - ${result.city}` : result.error ?? 'Gagal menyimpan data.')
    } catch {
      setMessage('Koneksi bermaslah.')
    } finally {
      setBusy(false)
    }
  }

  return <main>
    <h1>Tambah data</h1>
    <form onSubmit={submit}>
      <label htmlFor="data">Nama, umur, dan kota</label>
      <input id="data" name="data" required aria-describedby="hint" placeholder="CUT MINI 28 BANDA ACEH" />
      <small id="hint">Contoh: CUT MINI 28 BANDA ACEH</small>
      <button disabled={busy}>Simpan</button>
    </form>
    <p role="status">{message}</p>
  </main>
}
