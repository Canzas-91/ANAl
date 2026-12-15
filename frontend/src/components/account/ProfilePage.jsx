import { useState } from 'react';
import FormField from './FormField';
import Icon from '../Icon';
import styles from './ProfilePage.module.css';

export default function ProfilePage({ user, onSave, onLogout }) {
  const [draft, setDraft] = useState(user);
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');
  const [pending, setPending] = useState(false);
  const initials = user.name.split(/\s+/).slice(0, 2).map(part => part[0]).join('').toUpperCase();
  function change(event) {
    setDraft({ ...draft, [event.target.name]: event.target.value });
    setMessage(''); setError('');
  }
  async function save(event) {
    event.preventDefault();
    if (pending) return;
    setError('');
    setMessage('');
    setPending(true);
    const { name, company, role, bio } = draft;
    try {
      const updated = await onSave({ name, company, role, bio });
      setDraft(updated);
      setMessage('Изменения сохранены.');
    } catch (failure) {
      setError(failure.message);
    } finally {
      setPending(false);
    }
  }
  async function logout(all) {
    if (pending) return;
    setError('');
    setPending(true);
    try {
      await onLogout(all);
    } catch (failure) {
      setError(failure.message);
    } finally {
      setPending(false);
    }
  }
  return <main className={styles.page}>
    <div className={styles.top}><a href="#" className={styles.brand}><Icon name="chart" />AutoEDA</a><a href="#">Вернуться к анализу</a></div>
    <div className={styles.heading}><span>ЛИЧНОЕ ПРОСТРАНСТВО</span><h1>Мой профиль</h1><p>Немного о вас — и всё готово к новым открытиям.</p></div>
    <div className={styles.grid}>
      <section className={styles.identity}>
        <div className={styles.avatar}>{initials}</div><h2>{user.name}</h2><p>{user.email}</p><span className={styles.badge}>Аккаунт AutoEDA</span>
        <div className={styles.divider} /><div className={styles.detail}><Icon name="file" size={18} /><span>{user.role}</span></div>
        <div className={styles.detail}><Icon name="shield" size={18} /><span>Автоматическое завершение сеанса</span></div>
        <button className={styles.logout} onClick={() => logout(false)} disabled={pending}>Выйти из профиля</button>
        <button className={styles.logout} onClick={() => logout(true)} disabled={pending}>Выйти на всех устройствах</button>
      </section>
      <section className={styles.card}>
        <div className={styles.cardHeading}><h2>Личные данные</h2><p>Так вы будете представлены в своём пространстве.</p></div>
        <form onSubmit={save} className={styles.form}>
          <div className={styles.fields}>
            <FormField label="Имя" name="name" value={draft.name} onChange={change} autoComplete="name" required minLength={2} maxLength={80} />
            <FormField label="Электронная почта" name="email" type="email" value={user.email} readOnly autoComplete="email" />
            <FormField label="Компания / организация" name="company" value={draft.company} onChange={change} placeholder="Необязательно" autoComplete="organization" maxLength={100} />
            <label className={styles.field}>Чем вы занимаетесь?<select name="role" value={draft.role} onChange={change}>{['Аналитик данных', 'Data Scientist', 'Разработчик', 'Студент', 'Исследователь', 'Другое'].map(role => <option key={role}>{role}</option>)}</select></label>
          </div>
          <label className={styles.field}>О себе<textarea name="bio" value={draft.bio} onChange={change} maxLength={500} rows={4} placeholder="Какие данные и задачи вам интересны?" /><small>{draft.bio.length} / 500</small></label>
          {error && <p className={styles.error} role="alert">{error}</p>}
          {message && <p className={styles.success} role="status"><Icon name="check" size={17} />{message}</p>}
          <div className={styles.actions}><button type="button" className={styles.secondary} onClick={() => { setDraft(user); setMessage(''); setError(''); }}>Отменить изменения</button><button type="submit" className={styles.primary} disabled={pending}>Сохранить изменения</button></div>
        </form>
      </section>
      <div className={styles.notice}><Icon name="shield" size={20} /><div><h3>Безопасность сеанса</h3><p>Сеанс завершится через 30 минут бездействия или через 12 часов после входа. На общем компьютере выходите из аккаунта после работы.</p></div></div>
    </div>
  </main>;
}
