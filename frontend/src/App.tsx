import { BrowserRouter, Routes, Route } from 'react-router-dom'
import Layout from './components/Layout'
import Businesses from './pages/Businesses'
import Audits from './pages/Audits'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout><Businesses /></Layout>} />
        <Route path="/audits" element={<Layout><Audits /></Layout>} />
      </Routes>
    </BrowserRouter>
  )
}
