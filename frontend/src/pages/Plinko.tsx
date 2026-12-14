import { useEffect, useRef, useState } from 'react'
import { api, type PlinkoConfig, type PlinkoResult, type Risk } from '../api'
import { useAuth } from '../auth/context'

const S = 40 // espacement horizontal
const H = 36 // espacement vertical
const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms))

function ballPos(path: number[], step: number, rows: number) {
  const rights = path.slice(0, step).reduce((a, b) => a + b, 0)
  return { x: (rights - step / 2) * S, y: step < rows ? step * H : rows * H + 22 }
}

export default function Plinko() {
  const { user, setPoints } = useAuth()
  const [config, setConfig] = useState<PlinkoConfig | null>(null)
  const [bet, setBet] = useState(50)
  const [risk, setRisk] = useState<Risk>('medium')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [result, setResult] = useState<PlinkoResult | null>(null)
  const [step, setStep] = useState(-1)
  const [path, setPath] = useState<number[]>([])
  const mounted = useRef(true)

  useEffect(() => {
    mounted.current = true
    api.plinkoConfig().then(setConfig).catch((e) => setError(e.message))
    return () => { mounted.current = false }
  }, [])

  if (!config) return <p>{error || 'Chargement…'}</p>
  const { rows } = config
  const mults = config.multipliers[risk]

  const play = async () => {
    setBusy(true); setError(''); setResult(null); setStep(-1)
    try {
      const res = await api.plinko(bet, risk)
      setPath(res.path)
      for (let i = 0; i <= rows; i++) {
        if (!mounted.current) return
        setStep(i)
        await sleep(i === 0 ? 50 : 230)
      }
      await sleep(250)
      if (!mounted.current) return
      setResult(res)
      setPoints(res.new_balance) // le solde ne change qu'à la fin, pas de spoil
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Erreur')
    } finally {
      if (mounted.current) setBusy(false)
    }
  }

  const pos = step >= 0 ? ballPos(path, step, rows) : null
  const canPlay = !busy && bet >= config.min_bet && bet <= config.max_bet && bet <= (user?.points ?? 0)

  return (
    <>
      <h1>Plinko</h1>
      <div className="plinko-controls">
        <label>
          Mise
          <input type="number" min={config.min_bet} max={config.max_bet} step={10} value={bet}
            disabled={busy} onChange={(e) => setBet(Math.floor(Number(e.target.value)))} />
        </label>
        <label>
          Risque
          <select value={risk} disabled={busy} onChange={(e) => setRisk(e.target.value as Risk)}>
            <option value="low">Faible</option>
            <option value="medium">Moyen</option>
            <option value="high">Élevé</option>
          </select>
        </label>
        <button onClick={play} disabled={!canPlay}>{busy ? '…' : 'Lâcher la bille'}</button>
      </div>
      {error && <p className="error">{error}</p>}

      <svg className="plinko-board" viewBox={`-190 -20 380 ${rows * H + 70}`}>
        {Array.from({ length: rows }, (_, r) =>
          Array.from({ length: r + 1 }, (_, j) => (
            <circle key={`${r}-${j}`} cx={(j - r / 2) * S} cy={r * H} r={3} className="peg" />
          )),
        )}
        {mults.map((m, k) => (
          <g key={k} transform={`translate(${(k - rows / 2) * S}, ${rows * H + 8})`}>
            <rect x={-S / 2 + 2} width={S - 4} height={28} rx={4}
              className={`slot ${m >= 1 ? 'win' : 'lose'} ${result?.slot === k ? 'hit' : ''}`} />
            <text y={19} textAnchor="middle" className="slot-text">{m}x</text>
          </g>
        ))}
        {pos && (
          <g style={{ transform: `translate(${pos.x}px, ${pos.y}px)`, transition: 'transform 0.22s ease-in' }}>
            <circle r={7} className="ball" />
          </g>
        )}
      </svg>

      {result && (
        <p className="plinko-result">
          {result.multiplier}x → {result.payout} pts{' '}
          ({result.payout - bet >= 0 ? '+' : ''}{result.payout - bet})
        </p>
      )}
    </>
  )
}