import React, { useState } from 'react';

function App() {
  const [formData, setFormData] = useState({
    full_name: '',
    email: '',
    phone_number: '',
    password: '',
    social_network_link: '',
    birth_date: '2000-01-01T00:00:00Z' 
  });

  const handleSubmit = async (e) => {
    e.preventDefault();
    try {
      const response = await fetch('/api/users', { 
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(formData),
      });
      if (response.ok) alert('Пользователь создан!');
    } catch (error) {
      console.error('Ошибка:', error);
    }
  };

  return (
    <div style={{ padding: '20px' }}>
      <h2>Регистрация пользователя</h2>
      <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '10px', width: '300px' }}>
        <input placeholder="ФИО" onChange={e => setFormData({...formData, full_name: e.target.value})} />
        <input placeholder="Email" onChange={e => setFormData({...formData, email: e.target.value})} />
        <input placeholder="Телефон" onChange={e => setFormData({...formData, phone_number: e.target.value})} />
        <input type="password" placeholder="Пароль" onChange={e => setFormData({...formData, password: e.target.value})} />
        <button type="submit">Отправить в БД</button>
      </form>
    </div>
  );
}

export default App;