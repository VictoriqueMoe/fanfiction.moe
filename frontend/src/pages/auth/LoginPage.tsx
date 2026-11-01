import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { TextField } from "../../components/FormField/controls";
import { TextLink } from "../../components/TextLink/TextLink";
import styles from "./AuthPage.module.css";

export function LoginPage() {
    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Log in</h1>
                <p className={styles.lede}>Pick up where you left off, with your bookmarks and reading history.</p>
            </header>
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                }}
            >
                <TextField label="Username or email" autoComplete="username" required />
                <TextField label="Password" type="password" autoComplete="current-password" required />
                <Choice
                    type="checkbox"
                    label="Remember me"
                    hint="Stay logged in on this device. Leave it off on a shared computer."
                />
                <Button type="submit" variant="primary" size="large" className={styles.submit}>
                    Log in
                </Button>
            </form>
            <div className={styles.links}>
                <TextLink to="/forgot-password">Forgot your password?</TextLink>
                <TextLink to="/register">Create an account</TextLink>
            </div>
        </div>
    );
}
