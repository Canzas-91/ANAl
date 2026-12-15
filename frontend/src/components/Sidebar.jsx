import styles from "./Sidebar.module.css";
import Icon from './Icon';
export default function Sidebar({ onOverview, onDemo, onHelp }) {
  return <aside className={styles["sidebar"]}>
        <a className={styles["brand"]} href="#" aria-label="AutoEDA">
          <span className={styles["brand-icon"]}>
            <Icon name="chart" size={23} />
          </span>
          Auto<span>EDA</span>
        </a>
        <div className={styles["workspace"]}>РАБОЧЕЕ ПРОСТРАНСТВО</div>
        <nav className={styles["navigation"]}>
          <button className={styles["active"]} onClick={onOverview}>
            <Icon name="grid" />
            Анализ датасета
          </button>
          <button onClick={onDemo}>
            <Icon name="file" />
            Демодатасет<span className={styles["nav-badge"]}>CSV</span>
          </button>
        </nav>
        <div className={styles["side-card"]}>
          <span className={styles["soft-icon"]}>
            <Icon name="spark" />
          </span>
          <h3>От данных к открытиям</h3>
          <p>Загрузите датасет — всё остальное AutoEDA сделает за вас.</p>
          <button onClick={onHelp}>
            Как это работает <Icon name="arrow" size={16} />
          </button>
        </div>
        <div className={styles["side-bottom"]}>
          <Icon name="shield" />
          <div>
            Данные под вашим контролем<small>Обработка в браузере</small>
          </div>
        </div>
      </aside>;
}
