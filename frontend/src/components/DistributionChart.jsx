import styles from "./DistributionChart.module.css";
import Histogram from './Histogram';
export default function DistributionChart({
  numeric,
  setSelected,
  current
}) {
  const selector = <select aria-label="Столбец для распределения" value={current?.name || ""} onChange={e => setSelected(e.target.value)}>
      {numeric.map(c => <option key={c.name}>{c.name}</option>)}
    </select>;
  return <section className={styles.panel}>
                <div className={styles["panel-heading"]}>
                  <div>
                    <h2>Распределение значений</h2>
                    <p>Как устроены ваши числовые данные</p>
                  </div>
                  {selector}
                </div>
                <Histogram column={current} />
                <div className={styles["chart-footer"]}>
                  <span>
                    <i />
                    Количество наблюдений
                  </span>
                  <span>{current?.name}</span>
                </div>
              </section>;
}
