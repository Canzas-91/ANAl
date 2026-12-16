import styles from "./DataTable.module.css";
import Icon from './Icon';
import { fmt } from '../utils/format';
export default function DataTable({
  query,
  setQuery,
  setPage,
  data,
  shown,
  page,
  filtered,
  preview,
  previewMessage
}) {
  return <section className={styles["panel"]}>
              <div className={styles["panel-heading"]}>
                <div>
                  <h2>Исходные данные</h2>
                  <p>Просмотр и поиск по всем столбцам</p>
                </div>
                <label className={styles["search"]}>
                  <Icon name="search" size={17} />
                  <input aria-label="Поиск по данным" placeholder="Поиск по данным…" value={query} onChange={e => {
          setQuery(e.target.value);
          setPage(0);
        }} />
                </label>
              </div>
              {preview && <p role="status" className={styles["empty"]}>{previewMessage}</p>}
              <div className={styles["table-scroll"]}>
                <table>
                  <thead>
                    <tr>
                      <th>№</th>
                      {data.headers.map(h => <th key={h}>{h}</th>)}
                    </tr>
                  </thead>
                  <tbody>
                    {shown.map((r, i) => <tr key={i}>
                        <td>{page * 10 + i + 1}</td>
                        {r.map((v, j) => <td key={j}>
                            {v || <span className={styles["missing-cell"]}>Пропуск</span>}
                          </td>)}
                      </tr>)}
                  </tbody>
                </table>
                {!shown.length && <p className={styles["empty"]}>Ничего не найдено</p>}
              </div>
              <div className={styles["pagination"]}>
                <span>{preview ? "Строк в предпросмотре" : "Найдено строк"} · {fmt(filtered.length)}</span>
                <div>
                  <button className={styles["outline"]} disabled={!page} onClick={() => setPage(page - 1)}>
                    Назад
                  </button>
                  <span>
                    {page + 1} / {Math.max(1, Math.ceil(filtered.length / 10))}
                  </span>
                  <button className={styles["outline"]} disabled={(page + 1) * 10 >= filtered.length} onClick={() => setPage(page + 1)}>
                    Далее
                  </button>
                </div>
              </div>
            </section>;
}
