import styles from "./ErrorNotice.module.css";
import Icon from './Icon';
export default function ErrorNotice({
  error,
  setError
}) {
  return <div role="alert" className={styles["error"]}>
              {error}
              <button aria-label="Закрыть ошибку" onClick={() => setError("")}>
                <Icon name="close" />
              </button>
            </div>;
}
