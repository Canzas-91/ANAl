import styles from "./Footer.module.css";
import Icon from './Icon';
export default function Footer() {
  return <footer className={styles["footer"]}>
            <span>
              <Icon name="shield" size={15} />
              CSV обрабатывается без сохранения на сервере
            </span>
            <span>Меньше рутины. Больше открытий.</span>
          </footer>;
}
