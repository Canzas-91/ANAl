import styles from "./Histogram.module.css";
import { fmt } from '../utils/format';
export default function Histogram({
  column
}) {
  if (!column) return <p className={styles["empty"]}>Загрузите числовые данные для построения графика.</p>;
  const { min, max, values, histogram } = column;
  const bins = histogram ?? Array(14).fill(0);
  if (!histogram) {
    values.forEach(value => bins[Math.min(13, Math.floor((value - min) / (max - min || 1) * 14))]++);
  }
  const top = Math.max(...bins);
  return <>
      <div className={styles["histogram"]}>
        <div className={styles["y-labels"]}>
          <span>{top}</span>
          <span>{Math.round(top / 2)}</span>
          <span>0</span>
        </div>
        <div className={styles["bars"]}>
          {bins.map((v, i) => <div key={i} style={{
          height: `${v / top * 100}%`
        }} title={`${fmt(min * (1 - i / 14) + max * (i / 14))}: ${v} строк`}>
              <span>{v}</span>
            </div>)}
        </div>
      </div>
      <div className={styles["x-labels"]}>
        <span>{fmt(min)}</span>
        <span>{fmt(min / 2 + max / 2)}</span>
        <span>{fmt(max)}</span>
      </div>
    </>;
}
