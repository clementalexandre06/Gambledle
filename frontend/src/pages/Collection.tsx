import { useEffect, useState } from 'react'
import { api, type Category, type CollectionCard } from '../api'

const SECTIONS: { key: Category; label: string }[] = [
  { key: 'star', label: 'Stars' },
  { key: 'planet', label: 'Planets' },
  { key: 'moon', label: 'Moons' },
  { key: 'constellation', label: 'Constellations' },
]

export default function Collection() {
  const [cards, setCards] = useState<CollectionCard[] | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api.cards().then(setCards).catch((e) => setError(e.message))
  }, [])

  if (!cards) return <p>{error || 'Loading...'}</p>
  const owned = cards.filter((c) => c.quantity > 0).length

  return (
    <>
      <h1>Collection</h1>
      <p>{owned} / {cards.length} cartes ({Math.round((owned / cards.length) * 100)} %)</p>
      {SECTIONS.map(({ key, label }) => {
        const list = cards.filter((c) => c.category === key)
        const got = list.filter((c) => c.quantity > 0).length
        return (
          <section key={key}>
            <h2>{label} ({got}/{list.length})</h2>
            <div className="collection-grid">
              {list.map((c) => (
                <div key={c.id} className={`mini-card ${c.rarity} ${c.quantity === 0 ? 'locked' : ''}`}>
                  <img src={c.image_url} alt="" />
                  <span>{c.quantity > 0 ? c.name : '???'}</span>
                  {c.quantity > 1 && <b className="qty">x{c.quantity}</b>}
                </div>
              ))}
            </div>
          </section>
        )
      })}
    </>
  )
}