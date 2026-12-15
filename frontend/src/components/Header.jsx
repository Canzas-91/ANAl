import styles from "./Header.module.css";
import Icon from './Icon';
export default function Header({
  setHelp, user, onAccount
}) {
  return <header className={styles["header"]}>
          <div>
            Рабочее пространство <span>/</span>
            <strong>Анализ датасета</strong>
          </div>
          <button className={styles["help"]} onClick={() => setHelp(true)}>
            <Icon name="help" size={18} /> Помощь
          </button>
          {user ? <button className={styles.avatar} onClick={onAccount} aria-label="Открыть профиль" title={user.name}>{user.name.split(/\s+/).slice(0, 2).map(part => part[0]).join('').toUpperCase()}</button> : <button className={styles.login} onClick={onAccount}>Войти</button>}
        </header>;
}
