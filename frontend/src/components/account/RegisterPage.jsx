import { useState } from 'react';
import AuthLayout from './AuthLayout';
import FormField from './FormField';
import styles from './AuthForm.module.css';

export default function RegisterPage({ onRegister }) {
  const [error, setError] = useState('');
  function submit(event) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const name = form.get('name').trim();
    if (name.length < 2) { setError('Введите имя: минимум 2 символа.'); return; }
    if (form.get('password') !== form.get('confirmation')) { setError('Пароли не совпадают. Проверьте повторный ввод.'); return; }
    onRegister({ name, email: form.get('email').trim(), company: '', role: 'Аналитик данных', bio: '' });
  }
  return <AuthLayout>
    <span className={styles.eyebrow}>НАЧАЛО ВАШИХ ОТКРЫТИЙ</span>
    <h1 className={styles.title}>Создайте аккаунт</h1>
    <p className={styles.subtitle}>Ваше пространство для исследования данных.</p>
    <form className={styles.form} onSubmit={submit} onChange={() => setError('')}>
      <FormField label="Ваше имя" name="name" placeholder="Как к вам обращаться?" autoComplete="name" required minLength={2} maxLength={80} />
      <FormField label="Электронная почта" name="email" type="email" placeholder="you@example.com" autoComplete="username" required maxLength={254} />
      <FormField label="Пароль" name="password" type="password" placeholder="Придумайте пароль" autoComplete="new-password" required minLength={8} maxLength={128} hint="Не менее 8 символов" />
      <FormField label="Повторите пароль" name="confirmation" type="password" placeholder="Ещё раз для проверки" autoComplete="new-password" required minLength={8} maxLength={128} />
      {error && <p className={styles.error} role="alert">{error}</p>}
      <button className={styles.primary} type="submit">Создать демопрофиль</button>
    </form>
    <p className={styles.switch}>Уже есть аккаунт? <a href="#login">Войти</a></p>
    <p className={styles.notice}>Деморежим: настоящий аккаунт не создаётся. Профиль доступен до обновления страницы; пароль не сохраняется и не отправляется.</p>
  </AuthLayout>;
}
