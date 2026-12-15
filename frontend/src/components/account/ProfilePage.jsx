import { useState } from 'react';
import FormField from './FormField';
import Icon from '../Icon';
import styles from './ProfilePage.module.css';

export default function ProfilePage({ user, onSave, onLogout }) {
  const [draft, setDraft] = useState(user);
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');
  const initials = user.name.split(/\s+/).slice(0, 2).map(part => part[0]).join('').toUpperCase();
  function change(event) {
    setDraft({ ...draft, [event.target.name]: event.target.value });
    setMessage(''); setError('');
  }
  function save(event) {
    event.preventDefault();
    if (draft.name.trim().length < 2) { setError('Имя должно содержать минимум 2 символа.'); return; }
    const updated = { ...draft, name: draft.name.trim(), email: draft.email.trim(), company: draft.company.trim(), bio: draft.bio.trim() };
    onSave(updated); setDraft(updated); setMessage('Изменения сохранены в текущем сеансе.');
  }
  return <main className={styles.page}>
    <div className={styles.top}><a href="#" className={styles.brand}><Icon name="chart" />AutoEDA</a><a href="#">Вернуться к анализу</a></div>
    <div className={styles.heading}><span>ЛИЧНОЕ ПРОСТРАНСТВО</span><h1>Мой профиль</h1><p>Немного о вас — и всё готово к новым открытиям.</p></div>
    <div className={styles.grid}>
      <section className={styles.identity}>
        <div className={styles.avatar}>{initials}</div><h2>{user.name}</h2><p>{user.email}</p><span className={styles.badge}>Демонстрационный профиль</span>
        <div className={styles.divider} /><div className={styles.detail}><Icon name="file" size={18} /><span>{user.role}</span></div>
        <div className={styles.detail}><Icon name="shield" size={18} /><span>Обработка CSV в браузере</span></div>
        <button className={styles.logout} onClick={onLogout}>Выйти из профиля</button>
      </section>
      <section className={styles.card}>
        <div className={styles.cardHeading}><h2>Личные данные</h2><p>Так вы будете представлены в своём пространстве.</p></div>
        <form onSubmit={save} className={styles.form}>
          <div className={styles.fields}>
            <FormField label="Имя" name="name" value={draft.name} onChange={change} autoComplete="name" required minLength={2} maxLength={80} />
            <FormField label="Электронная почта" name="email" type="email" value={draft.email} onChange={change} autoComplete="email" required maxLength={254} />
            <FormField label="Компания / организация" name="company" value={draft.company} onChange={change} placeholder="Необязательно" autoComplete="organization" maxLength={100} />
            <label className={styles.field}>Чем вы занимаетесь?<select name="role" value={draft.role} onChange={change}>{['Аналитик данных', 'Data Scientist', 'Разработчик', 'Студент', 'Исследователь', 'Другое'].map(role => <option key={role}>{role}</option>)}</select></label>
          </div>
          <label className={styles.field}>О себе<textarea name="bio" value={draft.bio} onChange={change} maxLength={500} rows={4} placeholder="Какие данные и задачи вам интересны?" /><small>{draft.bio.length} / 500</small></label>
          {error && <p className={styles.error} role="alert">{error}</p>}
          {message && <p className={styles.success} role="status"><Icon name="check" size={17} />{message}</p>}
          <div className={styles.actions}><button type="button" className={styles.secondary} onClick={() => { setDraft(user); setMessage(''); setError(''); }}>Отменить изменения</button><button type="submit" className={styles.primary}>Сохранить изменения</button></div>
        </form>
      </section>
      <div className={styles.notice}><Icon name="shield" size={20} /><div><h3>Сейчас вы в деморежиме</h3><p>Профиль хранится только в памяти текущей страницы. Обновление страницы или выход сбросит его. Подключение сервера потребуется для настоящей регистрации и входа.</p></div></div>
    </div>
  </main>;
}
