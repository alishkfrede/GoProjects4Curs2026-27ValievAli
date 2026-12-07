import { useState } from 'react'
import './Auth.css'

function Auth() {
  const [isLogin, setIsLogin] = useState(true)
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [msg, setMsg] = useState('')

  const handleSubmit = async (e) => {
    e.preventDefault()
    setMsg('')
    
    // Определяем URL в зависимости от режима
    const url = isLogin 
      ? 'http://localhost:8080/login' 
      : 'http://localhost:8080/register'

    try {
      const res = await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, password })
      })

      const data = await res.json()

      if (!res.ok) throw new Error(data.message || 'Ошибка')

      if (isLogin) {
        // Сохраняем токен в браузер
        localStorage.setItem('token', data.token)
        setMsg('Успешный вход! Токен сохранен.')
        console.log('Твой токен:', data.token)
      } else {
        setMsg('Регистрация успешна! Теперь войди.')
        setIsLogin(true) // Переключаем на вход
      }
    } catch (err) {
      setMsg(err.message)
    }
  }

  return (
    <div className="auth-wrapper">
      <div className="auth-box">
        <h2>{isLogin ? 'Вход' : 'Регистрация'}</h2>
        
        <form onSubmit={handleSubmit}>
          <input 
            type="email" 
            placeholder="Email" 
            value={email}
            onChange={e => setEmail(e.target.value)}
            required 
          />
          <input 
            type="password" 
            placeholder="Пароль" 
            value={password}
            onChange={e => setPassword(e.target.value)}
            required 
          />
          <button type="submit">{isLogin ? 'Войти' : 'Создать аккаунт'}</button>
        </form>

        {msg && <p className={msg.includes('Ошибка') ? 'error' : 'success'}>{msg}</p>}

        <button 
          className="switch-btn" 
          onClick={() => { setIsLogin(!isLogin); setMsg('') }}
        >
          {isLogin ? 'Нет аккаунта? Зарегистрироваться' : 'Есть аккаунт? Войти'}
        </button>
      </div>
    </div>
  )
}

export default Auth