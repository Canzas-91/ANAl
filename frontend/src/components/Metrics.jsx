import styles from "./Metrics.module.css";
import Icon from './Icon';
import { fmt } from '../utils/format';
export default function Metrics({
  data,
  columns,
  numeric,
  missing,
  quality,
  outliers
}) {
  return <div className={styles["metrics"]}>
            {[{
      label: "Всего строк",
      value: data.rows.length,
      sub: "наблюдений в датасете",
      icon: "file",
      color: "purple"
    }, {
      label: "Столбцы",
      value: columns.length,
      sub: `${numeric.length} числовых · ${columns.length - numeric.length} текстовых`,
      icon: "grid",
      color: "blue"
    }, {
      label: "Пропущенные значения",
      value: missing,
      sub: `${fmt(100 - quality)}% от всех значений`,
      icon: "search",
      color: "orange"
    }, {
      label: "Выбросы",
      value: outliers,
      sub: "по методу IQR · 1,5 × IQR",
      icon: "chart",
      color: "pink"
    }].map(m => <article className={styles["metric"]} key={m.label}>
                <div>
                  {m.label}
                  <span className={[styles["metric-icon"], styles[m.color]].join(" ")}>
                    <Icon name={m.icon} size={19} />
                  </span>
                </div>
                <strong>{fmt(m.value)}</strong>
                <small>{m.sub}</small>
              </article>)}
          </div>;
}
