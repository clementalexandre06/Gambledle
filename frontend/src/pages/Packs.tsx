import { useEffect, useState } from 'react'
import { api, type Card, type PackInfo } from '../api'
import { useAuth } from '../auth/context'

export default function Packs() {
  const { user, setPoints } = useAuth()
  const [packs, setPacks] = useState<PackInfo[]>([])
  const [card, setCard] = useState<Card | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    api.packs().then(setPacks).catch((e) => setError(e.message))
  }, [])

  const open = async (id: string) => {
    setBusy(true); setError(''); setCard(null)
    try {
      const res = await api.openPack(id)
      setCard(res.card)
      setPoints(res.new_balance)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Erreur')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <h1>Packs</h1>
      <div className="grid">
        {packs.map((p) => (
          <div key={p.id} className="tile">
            <h2>{p.name}</h2>
            <button onClick={() => open(p.id)} disabled={busy || (user?.points ?? 0) < p.price}>
              Ouvrir ({p.price} pts)
            </button>
          </div>
        ))}
      </div>
      {error && <p className="error">{error}</p>}
      {card && (
        <div className={`game-card ${card.rarity}`}>
          <img src={card.image_url} alt={card.name} />
          <h2>{card.name}</h2>
          <span className="rarity">{card.rarity}</span>
        </div>
      )}
    </>
  )
}