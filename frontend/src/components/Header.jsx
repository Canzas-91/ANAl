import styles from "./Header.module.css";
import Icon from './Icon';
export default function Header({
  setHelp
}) {
  return <header className={styles["header"]}>
          <div>
            Рабочее пространство <span>/</span>
            <strong>Анализ датасета</strong>
          </div>
          <button className={styles["help"]} onClick={() => setHelp(true)}>
            <Icon name="help" size={18} /> Помощь
          </button>
          <div className={styles["avatar"]}>AN</div>
        </header>;
}
