import { useState } from 'react';
import AuthLayout from './AuthLayout';
import FormField from './FormField';
import styles from './AuthForm.module.css';

export default function LoginPage({ onLogin }) {
  const [error, setError] = useState('');
  const [pending, setPending] = useState(false);

  async function submit(event) {
    event.preventDefault();
    if (pending) return;
    const form = new FormData(event.currentTarget);
    setPending(true);
    setError('');
    try {
      await onLogin({ email: form.get('email').trim(), password: form.get('password') });
    } catch (failure) {
      setError(failure.message);
    } finally {
      setPending(false);
    }
  }

  return <AuthLayout>
    <span className={styles.eyebrow}>СНОВА В ВАШЕМ ПРОСТРАНСТВЕ</span>
    <h1 className={styles.title}>С возвращением</h1>
    <p className={styles.subtitle}>Войдите, чтобы продолжить свои открытия.</p>
    <form className={styles.form} onSubmit={submit} onChange={() => setError('')}>
      <FormField label="Электронная почта" name="email" type="email" placeholder="you@example.com" autoComplete="username" required maxLength={254} />
      <FormField label="Пароль" name="password" type="password" placeholder="Введите пароль" autoComplete="current-password" required />
      {error && <p className={styles.error} role="alert">{error}</p>}
      <button className={styles.primary} type="submit" disabled={pending}>{pending ? 'Входим…' : 'Войти'}</button>
    </form>
    <p className={styles.switch}>Ещё нет аккаунта? <a href="#register">Зарегистрироваться</a></p>
  </AuthLayout>;
}
