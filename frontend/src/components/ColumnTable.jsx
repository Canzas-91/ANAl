import styles from "./ColumnTable.module.css";
import { fmt } from '../utils/format';
export default function ColumnTable({
  tab,
  columns,
  filename,
  data
}) {
  return <section className={styles.panel}>
              <div className={styles["panel-heading"]}>
                <div>
                  <h2>
                    {tab === "Пропуски" ? "Пропущенные значения" : tab === "Выбросы" ? "Анализ выбросов" : "Обзор столбцов"}{" "}
                    <span className={styles["count"]}>{columns.length}</span>
                  </h2>
                  <p>
                    {tab === "Выбросы" ? "Значения за пределами [Q1 − 1,5 × IQR; Q3 + 1,5 × IQR]" : "Типы данных, основные показатели и точки внимания"}
                  </p>
                </div>
                <span className={styles["secondary"]}>{filename}</span>
              </div>
              <div className={styles["table-scroll"]}>
                <table>
                  <thead>
                    <tr>
                      <th>Название столбца</th>
                      <th>Тип данных</th>
                      <th>Уникальные</th>
                      <th>Пропуски</th>
                      <th>Среднее</th>
                      <th>{tab === "Статистика" ? "Медиана" : "Выбросы"}</th>
                      <th>Полнота</th>
                    </tr>
                  </thead>
                  <tbody>
                    {columns.map(c => <tr key={c.name}>
                        <td>
                          <span className={styles["column-symbol"]}>
                            {c.numeric ? "#" : "Aa"}
                          </span>
                          <strong>{c.name}</strong>
                        </td>
                        <td>
                          <span className={[styles["type"], c.numeric ? styles["numeric"] : ""].join(" ")}>
                            {c.numeric ? "Числовой" : "Текстовый"}
                          </span>
                        </td>
                        <td>{fmt(c.unique)}</td>
                        <td>
                          <span className={c.missing ? styles["warning"] : styles["muted"]}>
                            {c.missing ? `${c.missing} (${fmt(c.missing / data.rows.length * 100)}%)` : "—"}
                          </span>
                        </td>
                        <td>{fmt(c.mean)}</td>
                        <td>
                          {tab === "Статистика" ? fmt(c.median) : c.outliers || "—"}
                        </td>
                        <td>
                          <div className={styles["completeness"]}>
                            <div>
                              <span style={{
                    width: `${100 - c.missing / data.rows.length * 100}%`
                  }} />
                            </div>
                            {fmt(100 - c.missing / data.rows.length * 100)}%
                          </div>
                        </td>
                      </tr>)}
                  </tbody>
                </table>
              </div>
            </section>;
}
