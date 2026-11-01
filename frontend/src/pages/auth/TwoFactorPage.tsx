import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { TextField } from "../../components/FormField/controls";
import { TextLink } from "../../components/TextLink/TextLink";
import styles from "./AuthPage.module.css";

export function TwoFactorPage() {
    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Enter your security code</h1>
                <p className={styles.lede}>
                    Open your authenticator app and type the 6-digit code it shows for this site.
                </p>
            </header>
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                }}
            >
                <TextField
                    label="Security code"
                    inputMode="numeric"
                    autoComplete="one-time-code"
                    pattern="[0-9]{6}"
                    maxLength={6}
                    required
                    className={styles.code}
                />
                <Choice
                    type="checkbox"
                    label="Trust this device for 30 days"
                    hint="You will not be asked for a code here again until then."
                />
                <Button type="submit" variant="primary" size="large" className={styles.submit}>
                    Verify
                </Button>
            </form>
            <div className={styles.links}>
                <TextLink to="/login/recovery">Use a recovery code instead</TextLink>
                <TextLink to="/login" tone="muted">
                    Cancel and go back
                </TextLink>
            </div>
        </div>
    );
}
