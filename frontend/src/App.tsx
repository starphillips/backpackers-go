import { useState } from 'react'
import './App.css'
import Header from './components/header.tsx'
import destImg from './assets/hero.png'
import DestinationList from './components/destinationList.tsx'

export type Destination = {
    id: number 
    name: string
    days: number
}

function App() {
  const [count, setCount] = useState(0);
  const [destination, setDestination] = useState<Destination[]>([]);

  function handleReplaceDestination() {
    setDestination(prevDestination => {
      const newDestination: Destination = {
        id: Math.random(),
        name: "Cartenga", 
        days: 2
      };
      return [...prevDestination, newDestination]
    })
  }

  return (
    <>
      <section id="center">
        <div className="hero">
          <Header image={{src:destImg, alt: 'react test pic'}}>
            <h1>Backpacker's Guide</h1>
          </Header>
          <button onClick={handleReplaceDestination}>Add replacement</button>
          <DestinationList destination={destination}></DestinationList>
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
