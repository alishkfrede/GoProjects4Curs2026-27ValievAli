import { useState } from 'react'
import './App.css' // Можно использовать стандартные стили Vite или создать свои

function App() {
  const [step, setStep] = useState(1)
  const [email, setEmail] = useState('')
  const [code, setCode] = useState('')
  const [msg, setMsg] = useState('')
  const [debugCode, setDebugCode] = useState('')

  const handleSendCode = async (e) => {
    e.preventDefault()
    setMsg('Отправка кода...')
    setDebugCode('')
    
    try {
      // ВАЖНО: Путь именно /request-code
      const res = await fetch('http://localhost:8080/request-code', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email })
      })
      
      const data = await res.json()
      
      if (data.debug_code) {
        setDebugCode(data.debug_code)
        setMsg('⚠️ SMTP не настроен. Возьми код из этого серого поля или из консоли Go:')
      } else {
        setMsg('✅ Код отправлен на почту! Проверь ящик.')
      }
      setStep(2)
    } catch (err) {
      console.error(err)
      setMsg('❌ Ошибка сети. Убедись, что Go-сервер запущен на порту 8080.')
    }
  }

  const handleVerify = async (e) => {
    e.preventDefault()
    setMsg('Проверка...')
    
    try {
      // ВАЖНО: Путь именно /verify-code
      const res = await fetch('http://localhost:8080/verify-code', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, code })
      })
      
      if (res.ok) {
        const data = await res.json()
        setMsg(`🎉 Успешный вход! Добро пожаловать, ${data.email}`)
        localStorage.setItem('user_email', data.email)
      } else {
        setMsg('❌ Неверный код или он истек.')
      }
    } catch (err) {
      setMsg('❌ Ошибка проверки кода.')
    }
  }

  return (
    <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center', height: '100vh', fontFamily: 'Arial' }}>
      <div style={{ background: 'white', padding: '2rem', borderRadius: '10px', boxShadow: '0 4px 10px rgba(0,0,0,0.1)', width: '350px', textAlign: 'center' }}>
        <h2 style={{ color: '#ff0055' }}>🍬 Haribo Store</h2>
        
        {step === 1 ? (
          <form onSubmit={handleSendCode}>
            <input 
              type="email" 
              placeholder="Ваш Email" 
              value={email} 
              onChange={e => setEmail(e.target.value)} 
              required 
              style={{ width: '100%', padding: '10px', marginBottom: '10px', borderRadius: '5px', border: '1px solid #ccc' }}
            />
            <button type="submit" style={{ width: '100%', padding: '10px', background: '#ff0055', color: 'white', border: 'none', borderRadius: '5px', cursor: 'pointer' }}>
              Получить код
            </button>
          </form>
        ) : (
          <form onSubmit={handleVerify}>
            <p style={{ fontSize: '0.9rem', color: '#666' }}>Код отправлен на <b>{email}</b></p>
            
            {debugCode && (
              <div style={{ background: '#f0f0f0', padding: '10px', marginBottom: '10px', borderRadius: '5px', fontSize: '0.9rem' }}>
                Debug Code: <b>{debugCode}</b>
              </div>
            )}
            
            <input 
              type="text" 
              placeholder="Введите 6-значный код" 
              value={code} 
              onChange={e => setCode(e.target.value)} 
              required 
              maxLength="6"
              style={{ width: '100%', padding: '10px', marginBottom: '10px', borderRadius: '5px', border: '1px solid #ccc', textAlign: 'center', fontSize: '1.2rem', letterSpacing: '5px' }}
            />
            <button type="submit" style={{ width: '100%', padding: '10px', background: '#ff0055', color: 'white', border: 'none', borderRadius: '5px', cursor: 'pointer' }}>
              Войти
            </button>
            <button 
              type="button" 
              onClick={() => { setStep(1); setMsg(''); }} 
              style={{ width: '100%', padding: '10px', background: 'transparent', color: '#666', border: 'none', cursor: 'pointer', marginTop: '10px' }}
            >
              ← Назад к вводу почты
            </button>
          </form>
        )}

        {msg && <p style={{ marginTop: '15px', fontSize: '0.9rem', color: msg.includes('❌') ? 'red' : 'green' }}>{msg}</p>}
      </div>
    </div>
  )
}

export default App