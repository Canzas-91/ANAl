import { useEffect, useState } from 'react';
import App from './App';
import LoginPage from './components/account/LoginPage';
import RegisterPage from './components/account/RegisterPage';
import ProfilePage from './components/account/ProfilePage';
import useScreen, { navigate } from './hooks/useScreen';
import { api } from './api';

const titles = { login: 'Вход', register: 'Регистрация', profile: 'Мой профиль', dashboard: 'Анализ датасетов' };

export default function Application() {
  const screen = useScreen();
  const [session, setSession] = useState(null);
  const [checking, setChecking] = useState(true);
  const [sessionError, setSessionError] = useState('');
  const [attempt, setAttempt] = useState(0);
  const user = session?.user;

  useEffect(() => {
    document.title = `AutoEDA — ${titles[screen]}`;
    window.scrollTo(0, 0);
  }, [screen]);

  useEffect(() => {
    const controller = new AbortController();
    async function restore() {
      try {
        const current = await api.session(controller.signal);
        if (!controller.signal.aborted) setSession(current);
      } catch (error) {
        if (!controller.signal.aborted) {
          if (error.status === 401) setSession(null);
          else setSessionError(error.message);
        }
      } finally {
        if (!controller.signal.aborted) setChecking(false);
      }
    }
    restore();
    function expire() {
      setSession(null);
      navigate('login');
    }
    window.addEventListener('autoeda:session-expired', expire);
    return () => {
      controller.abort();
      window.removeEventListener('autoeda:session-expired', expire);
    };
  }, [attempt]);

  useEffect(() => {
    if (screen === 'profile' && !checking && !user && !sessionError) navigate('login');
    if ((screen === 'login' || screen === 'register') && user) navigate('profile');
  }, [screen, checking, user, sessionError]);

  const sessionCSRF = session?.csrf;
  useEffect(() => {
    if (!sessionCSRF) return;
    let activeCheck;
    async function checkSession() {
      if (activeCheck || document.visibilityState === 'hidden') return;
      const controller = new AbortController();
      activeCheck = controller;
      try {
        const current = await api.session(controller.signal);
        if (!controller.signal.aborted && current.csrf !== sessionCSRF) {
          setSession(previous => previous?.csrf === sessionCSRF ? current : previous);
        }
      } catch (error) {
        if (!controller.signal.aborted && error.status === 401) {
          setSession(previous => previous?.csrf === sessionCSRF ? null : previous);
        }
      } finally {
        if (activeCheck === controller) activeCheck = undefined;
      }
    }
    const interval = window.setInterval(checkSession, 60_000);
    document.addEventListener('visibilitychange', checkSession);
    return () => {
      activeCheck?.abort();
      window.clearInterval(interval);
      document.removeEventListener('visibilitychange', checkSession);
    };
  }, [sessionCSRF]);

  async function enter(action, fields) {
    const current = await action(fields);
    setSession(current);
    setSessionError('');
    navigate('profile');
  }

  async function save(fields) {
    const profile = await api.profile(fields, session.csrf);
    setSession(current => current?.user.id === profile.id ? { ...current, user: profile } : current);
    return profile;
  }

  async function logout(all) {
    await api.logout(session.csrf, all);
    setSession(null);
    navigate('login');
  }

  return <>
    <div hidden={screen !== 'dashboard'}>
      <App key={user?.id ?? 'guest'} user={user} csrf={session?.csrf}
        onAccount={() => navigate(user ? 'profile' : 'login')} />
    </div>
    {screen !== 'dashboard' && checking && <main role="status">Проверяем сеанс…</main>}
    {!checking && screen === 'login' && !user && <LoginPage onLogin={fields => enter(api.login, fields)} />}
    {!checking && screen === 'register' && !user && <RegisterPage onRegister={fields => enter(api.register, fields)} />}
    {screen === 'profile' && user && <ProfilePage user={user} onSave={save} onLogout={logout} />}
    {screen === 'profile' && !user && sessionError && <main role="alert">
      <p>{sessionError}</p>
      <button onClick={() => { setSessionError(''); setChecking(true); setAttempt(value => value + 1); }}>Повторить</button>
    </main>}
  </>;
}
