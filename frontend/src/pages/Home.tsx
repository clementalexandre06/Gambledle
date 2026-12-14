import { Link } from 'react-router-dom'

export default function Home() {
  return (
    <>
      <h1>Mini-jeux</h1>
      <p>Joue pour gagner des points, puis ouvre des packs !</p>
      <div className="grid">
        <Link to="/plinko" className="tile">Plinko</Link>
        <Link to="/roulette" className="tile">Roulette</Link>
        <Link to="/pyl" className="tile">Asteroid Belt</Link>
      </div>
    </>
  )
}