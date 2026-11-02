import type { TurnstileControl } from "../../hooks/useTurnstile";
import { Banner } from "../Banner/Banner";
import styles from "./TurnstileWidget.module.css";

type TurnstileWidgetProps = {
    control: TurnstileControl;
};

export function TurnstileWidget({ control }: TurnstileWidgetProps) {
    const { enabled, error, attach } = control;

    if (!enabled) {
        return null;
    }

    return (
        <div className={styles.widget}>
            <div ref={attach} />
            {error !== null && <Banner tone="danger">{error}</Banner>}
        </div>
    );
}
