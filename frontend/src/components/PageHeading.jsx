import styles from "./PageHeading.module.css";
export default function PageHeading() {
  return <div className={styles["page-heading"]}>
            <div>
              <div className={styles["eyebrow"]}>EXPLORE. UNDERSTAND. DISCOVER.</div>
              <h1 className={styles["title"]}>
                Ваши данные. Ясная картина<span>.</span>
              </h1>
              <p>
                Автоматический анализ датасетов — от первого взгляда до скрытых
                закономерностей.
              </p>
            </div>
            <span className={styles["version"]}>
              AutoEDA <b>1.0</b>
            </span>
          </div>;
}
