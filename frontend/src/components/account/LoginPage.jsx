import AuthLayout from './AuthLayout';
import FormField from './FormField';
import styles from './AuthForm.module.css';

export default function LoginPage({ onLogin }) {
  function submit(event) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    onLogin({ name: 'Исследователь', email: form.get('email').trim(), company: '', role: 'Аналитик данных', bio: '' });
  }
  return <AuthLayout>
    <span className={styles.eyebrow}>СНОВА В ВАШЕМ ПРОСТРАНСТВЕ</span>
    <h1 className={styles.title}>С возвращением</h1>
    <p className={styles.subtitle}>Войдите, чтобы продолжить свои открытия.</p>
    <form className={styles.form} onSubmit={submit}>
      <FormField label="Электронная почта" name="email" type="email" placeholder="you@example.com" autoComplete="username" required maxLength={254} />
      <FormField label="Пароль" name="password" type="password" placeholder="Введите пароль" autoComplete="current-password" required minLength={8} maxLength={128} />
      <button className={styles.primary} type="submit">Войти в демопрофиль</button>
    </form>
    <p className={styles.switch}>Ещё нет аккаунта? <a href="#register">Зарегистрироваться</a></p>
    <p className={styles.notice}>Демонстрация интерфейса: сервер авторизации ещё не подключён. Любая корректная почта и пароль от 8 символов открывают демопрофиль. Пароль не проверяется и не сохраняется.</p>
  </AuthLayout>;
}
