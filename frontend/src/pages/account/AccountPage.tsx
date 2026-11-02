import { useAuth } from "../../hooks/useAuth";
import { TwoFactorSection } from "./TwoFactorSection";
import styles from "./AccountPage.module.css";

export function AccountPage() {
    const { user } = useAuth();

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Your account</h1>
                {user !== null && <p className={styles.lede}>Logged in as {user.username}.</p>}
            </header>
            <TwoFactorSection />
        </div>
    );
}
