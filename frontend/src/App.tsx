import { useState } from 'react'
import './App.css'
import Destination from './components/destination.tsx'
import Header from './components/header.tsx'
import destImg from './assets/hero.png'

function App() {
  const [count, setCount] = useState(0)

  function handleShareRoute() {

  }

  return (
    <>
      <section id="center">
        <div className="hero">
          <Header image={{src:destImg, alt: 'react test pic'}}>
            <h1>Backpacker's Guide</h1>
          </Header>
          <Destination title="Bogota">International Hub</Destination>
          <button onClick={handleShareRoute}>Share your route</button>

        </div>
        <button
          type="button"
          className="counter"
          onClick={() => setCount((count) => count + 1)}
        >
          Count is {count}
        </button>
      </section>      
    </>
  )
}

export default App
