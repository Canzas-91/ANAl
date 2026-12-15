import styles from "./CorrelationMatrix.module.css";
import { fmt } from '../utils/format';
import { correlation } from '../analysis';
export default function CorrelationMatrix({
  numeric,
  data,
  correlations
}) {
  return <section className={styles["panel"]}>
              <div className={styles["panel-heading"]}>
                <div>
                  <h2>Матрица корреляций</h2>
                  <p>
                    Коэффициент Пирсона · попарно заполненные значения · от −1
                    до +1
                  </p>
                </div>
              </div>
              <div className={styles["table-scroll"]}>
                <table className={styles["correlations"]}>
                  <thead>
                    <tr>
                      <th>Столбец</th>
                      {numeric.map(c => <th key={c.name}>{c.name}</th>)}
                    </tr>
                  </thead>
                  <tbody>
                    {numeric.map((a, row) => <tr key={a.name}>
                        <th>{a.name}</th>
                        {numeric.map((b, col) => {
              const r = correlations ? correlations[row].values[col].value : correlation(data.rows, a.index, b.index);
              return <td key={b.name} style={{
                background: r === null ? "#f5f5f8" : r >= 0 ? `rgba(119,87,224,${0.07 + Math.abs(r) * 0.65})` : `rgba(48,154,172,${0.07 + Math.abs(r) * 0.65})`
              }}>
                              {fmt(r)}
                            </td>;
            })}
                      </tr>)}
                  </tbody>
                </table>
                {numeric.length === 0 && <p className={styles["empty"]}>
                    Нет числовых столбцов для расчёта корреляций.
                  </p>}
              </div>
              <p className={styles["matrix-note"]}>
                Чем насыщеннее цвет, тем сильнее связь. «—» означает, что
                коэффициент нельзя вычислить.
              </p>
            </section>;
}
