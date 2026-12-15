import { useEffect, useState } from 'react';
import App from './App';
import LoginPage from './components/account/LoginPage';
import RegisterPage from './components/account/RegisterPage';
import ProfilePage from './components/account/ProfilePage';
import useScreen, { navigate } from './hooks/useScreen';

export default function Application() {
  const screen = useScreen();
  const [user, setUser] = useState(null);
  useEffect(() => {
    const titles = { login: 'Вход', register: 'Регистрация', profile: 'Мой профиль', dashboard: 'Анализ датасетов' };
    document.title = `AutoEDA — ${titles[screen]}`;
    window.scrollTo(0, 0);
  }, [screen]);
  useEffect(() => {
    if (screen === 'profile' && !user) navigate('login');
  }, [screen, user]);
  function enter(profile) { setUser(profile); navigate('profile'); }
  function logout() { setUser(null); navigate('login'); }
  return <>
    {/* Keep the current dataset when visiting account screens. */}
    <div hidden={screen !== 'dashboard'}><App user={user} onAccount={() => navigate(user ? 'profile' : 'login')} /></div>
    {screen === 'login' && <LoginPage onLogin={enter} />}
    {screen === 'register' && <RegisterPage onRegister={enter} />}
    {screen === 'profile' && user && <ProfilePage user={user} onSave={setUser} onLogout={logout} />}
  </>;
}
