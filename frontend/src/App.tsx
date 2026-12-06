import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { Home } from './pages/Home'
import { Login } from './pages/Login'
import { Dashboard } from './pages/Dashboard'
import { CardEditor } from './pages/CardEditor'
import { PublicCard } from './pages/PublicCard'
import { QrTool } from './pages/QrTool'
import { SignatureTool } from './pages/SignatureTool'
import { Admin } from './pages/Admin'
import { Contact } from './pages/Contact'

const uuidParam = ':publicId'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/qr" element={<QrTool />} />
        <Route path="/signatures" element={<SignatureTool />} />
        <Route path="/contact" element={<Contact />} />
        <Route path="/app/login" element={<Login />} />
        <Route path="/app" element={<Dashboard />} />
        <Route path="/app/cards/:cardId" element={<CardEditor />} />
        <Route path="/app/admin" element={<Admin />} />
        <Route path="/auth/verify" element={<Navigate to="/app" replace />} />
        <Route path={`/${uuidParam}`} element={<PublicCard />} />
        <Route path={`/${uuidParam}/*`} element={<PublicCard />} />
      </Routes>
    </BrowserRouter>
  )
}