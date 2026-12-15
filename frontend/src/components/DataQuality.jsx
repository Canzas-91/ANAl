import styles from "./DataQuality.module.css";
import Icon from './Icon';
import { fmt } from '../utils/format';
export default function DataQuality({
  quality,
  data,
  columns,
  missing
}) {
  return <section className={styles.panel}>
                <div className={styles["panel-heading"]}>
                  <div>
                    <h2>Качество данных</h2>
                    <p>Полнота вашего датасета</p>
                  </div>
                  <span className={styles["soft-icon"]}>
                    <Icon name="shield" size={18} />
                  </span>
                </div>
                <div className={styles["quality-body"]}>
                  <div className={styles["donut"]} style={{
        "--quality": `${quality}%`
      }}>
                    <div>
                      <strong>
                        {fmt(quality)}
                        <small>%</small>
                      </strong>
                      <span>заполнено</span>
                    </div>
                  </div>
                  <div className={styles["quality-legend"]}>
                    <p>
                      <i className={styles["purple-dot"]} />
                      Заполнено{" "}
                      <b>{fmt(data.rows.length * columns.length - missing)}</b>
                    </p>
                    <p>
                      <i className={styles["gray-dot"]} />
                      Пропущено <b>{fmt(missing)}</b>
                    </p>
                  </div>
                </div>
                <div className={styles["quality-note"]}>
                  <Icon name="check" size={17} />
                  {quality >= 95 ? "Отличная основа для анализа" : "Обратите внимание на пропуски"}
                </div>
              </section>;
}
