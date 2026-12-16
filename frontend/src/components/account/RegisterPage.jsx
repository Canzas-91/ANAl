import { useState } from 'react';
import AuthLayout from './AuthLayout';
import FormField from './FormField';
import styles from './AuthForm.module.css';

export default function RegisterPage({ onRegister }) {
  const [error, setError] = useState('');
  const [pending, setPending] = useState(false);

  async function submit(event) {
    event.preventDefault();
    if (pending) return;
    const form = new FormData(event.currentTarget);
    const name = form.get('name').trim();
    const password = form.get('password');
    if ([...name].length < 2) { setError('Введите имя из двух или более символов.'); return; }
    if ([...password].length < 15 || [...password].length > 128) {
      setError('Пароль должен содержать от 15 до 128 символов.');
      return;
    }
    if (password !== form.get('confirmation')) { setError('Пароли не совпадают.'); return; }
    setPending(true);
    setError('');
    try {
      await onRegister({ name, email: form.get('email').trim(), password });
    } catch (failure) {
      setError(failure.message);
    } finally {
      setPending(false);
    }
  }

  return <AuthLayout>
    <span className={styles.eyebrow}>НАЧАЛО ВАШИХ ОТКРЫТИЙ</span>
    <h1 className={styles.title}>Создайте аккаунт</h1>
    <p className={styles.subtitle}>Ваше пространство для исследования данных.</p>
    <form className={styles.form} onSubmit={submit} onChange={() => setError('')}>
      <FormField label="Ваше имя" name="name" placeholder="Как к вам обращаться?" autoComplete="name" required minLength={2} maxLength={80} />
      <FormField label="Электронная почта" name="email" type="email" placeholder="you@example.com" autoComplete="username" required maxLength={254} />
      <FormField label="Пароль" name="password" type="password" placeholder="Придумайте пароль" autoComplete="new-password" required minLength={15} hint="От 15 до 128 символов" />
      <FormField label="Повторите пароль" name="confirmation" type="password" placeholder="Ещё раз для проверки" autoComplete="new-password" required />
      {error && <p className={styles.error} role="alert">{error}</p>}
      <button className={styles.primary} type="submit" disabled={pending}>{pending ? 'Создаём аккаунт…' : 'Создать аккаунт'}</button>
    </form>
    <p className={styles.switch}>Уже есть аккаунт? <a href="#login">Войти</a></p>
  </AuthLayout>;
}
