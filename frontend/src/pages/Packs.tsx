// src/pages/Packs.tsx
import { useState } from 'react'
import { api, type Card } from '../api'
import { useAuth } from '../auth/context'

const PACK_PRICE = 100

export default function Packs() {
  const { user, setPoints } = useAuth()
  const [card, setCard] = useState<Card | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const open = async () => {
    setBusy(true); setError(''); setCard(null)
    try {
      const res = await api.openPack()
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
      <h1>Ouvrir un pack</h1>
      <button onClick={open} disabled={busy || (user?.points ?? 0) < PACK_PRICE}>
        {busy ? '…' : `Ouvrir un pack (${PACK_PRICE} pts)`}
      </button>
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