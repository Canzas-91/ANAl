import styles from "./HelpModal.module.css";
import Icon from './Icon';
export default function HelpModal({
  setHelp
}) {
  return <div className={styles["modal-backdrop"]} onClick={() => setHelp(false)}>
          <section className={styles["modal"]} role="dialog" aria-modal="true" aria-label="Как работает AutoEDA">
            <button autoFocus className={styles["modal-close"]} onClick={() => setHelp(false)} aria-label="Закрыть">
              <Icon name="close" />
            </button>
            <span className={styles["soft-icon"]}>
              <Icon name="spark" />
            </span>
            <h2>Знакомьтесь, AutoEDA</h2>
            <p>
              Загрузите CSV до 10 МБ с названиями столбцов в первой строке.
              Поддерживаются запятые, точки с запятой и табуляция.
            </p>
            <p>
              Переключайте разделы, чтобы исследовать статистику, пропуски,
              выбросы и корреляции. Пустые ячейки считаются пропусками, выбросы
              определяются методом IQR.
            </p>
            <p>
              Войдите, чтобы отправить CSV на анализ. Сервер обработает файл
              в памяти. Отчёт можно скачать в JSON до закрытия страницы.
            </p>
            <button className={styles["primary"]} onClick={() => setHelp(false)}>
              Начать исследование
            </button>
          </section>
        </div>;
}
