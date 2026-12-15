import styles from "./DatasetHeader.module.css";
import Icon from './Icon';
import { fmt } from '../utils/format';
export default function DatasetHeader({
  filename,
  isDemo,
  data,
  columns,
  download
}) {
  return <div className={styles["dataset-heading"]}>
            <div className={styles["dataset-name"]}>
              <span className={styles["file-icon"]}>
                <Icon name="file" />
              </span>
              <div>
                <h2>
                  {filename}
                  <span className={styles["tag"]}>
                    {isDemo ? "Демоданные" : "Ваш датасет"}
                  </span>
                </h2>
                <p>
                  <span className={styles["green-dot"]} />
                  Анализ завершён <span>·</span> {fmt(data.rows.length)} строк,{" "}
                  {columns.length} столбцов
                </p>
              </div>
            </div>
            <button className={styles["outline"]} onClick={download}>
              <Icon name="download" size={17} />
              Скачать отчёт
            </button>
          </div>;
}
