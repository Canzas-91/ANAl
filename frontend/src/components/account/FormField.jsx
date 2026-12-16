import { useId, useState } from 'react';
import styles from './FormField.module.css';

export default function FormField({ label, type = 'text', hint, ...props }) {
  const id = useId();
  const [visible, setVisible] = useState(false);
  const password = type === 'password';
  return (
    <div className={styles.field}>
      <label htmlFor={id}>{label}</label>
      <div className={styles.control}>
        <input {...props} id={id} type={password && visible ? 'text' : type}
          className={password ? styles.password : undefined}
          aria-describedby={hint ? `${id}-hint` : undefined} />
        {password && <button type="button" className={styles.toggle}
          aria-label={visible ? 'Скрыть пароль' : 'Показать пароль'} aria-pressed={visible}
          onClick={() => setVisible(!visible)}>{visible ? 'Скрыть' : 'Показать'}</button>}
      </div>
      {hint && <small id={`${id}-hint`}>{hint}</small>}
    </div>
  );
}
