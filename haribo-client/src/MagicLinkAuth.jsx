import { useState } from 'react'
import './Auth.css' // Используем те же стили

function MagicLinkAuth() {
  const [step, setStep] = useState(1) // 1 = ввод почты, 2 = ввод кода
  const [email, setEmail] = useState('')
  const [code, setCode] = useState('')
  const [msg, setMsg] = useState('')
  const [debugCode, setDebugCode] = useState('') // Для отображения кода, если SMTP не настроен

  const handleSendCode = async (e) => {
    e.preventDefault()
    setMsg('Отправка...')
    
    try {
      const res = await fetch('http://localhost:8080/request-code', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email })
      })
      const data = await res.json()
      
      if (data.debug_code) {
        setDebugCode(data.debug_code)
        setMsg('SMTP не настроен. Используйте код из консоли или поля ниже:')
      } else {
        setMsg('Код отправлен на почту!')
      }
      setStep(2)
    } catch (err) {
      setMsg('Ошибка сети')
    }
  }

  const handleVerify = async (e) => {
    e.preventDefault()
    try {
      const res = await fetch('http://localhost:8080/verify-code', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, code })
      })
      
      if (res.ok) {
        setMsg('Успешный вход! Добро пожаловать в Haribo.')
        localStorage.setItem('user_email', email)
      } else {
        setMsg('Неверный код')
      }
    } catch (err) {
      setMsg('Ошибка проверки')
    }
  }

  return (
    <div className="auth-wrapper">
      <div className="auth-box">
        <h2>Вход в Haribo</h2>
        
        {step === 1 ? (
          <form onSubmit={handleSendCode}>
            <input type="email" placeholder="Ваш Email" value={email} onChange={e => setEmail(e.target.value)} required />
            <button type="submit">Получить код</button>
          </form>
        ) : (
          <form onSubmit={handleVerify}>
            <p>Код отправлен на {email}</p>
            {debugCode && (
              <div style={{background: '#eee', padding: '5px', marginBottom: '10px'}}>
                Debug Code: <b>{debugCode}</b>
              </div>
            )}
            <input type="text" placeholder="Введите 6-значный код" value={code} onChange={e => setCode(e.target.value)} required />
            <button type="submit">Войти</button>
            <button type="button" className="switch-btn" onClick={() => setStep(1)}>Назад</button>
          </form>
        )}

        {msg && <p className="success">{msg}</p>}
      </div>
    </div>
  )
}

export default MagicLinkAuth