import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { TextField } from "../../components/FormField/controls";
import { TextLink } from "../../components/TextLink/TextLink";
import styles from "./AuthPage.module.css";

export function RegisterPage() {
    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Create an account</h1>
                <p className={styles.lede}>
                    An account lets you post stories, leave kudos, keep bookmarks and read members-only stories.
                </p>
            </header>
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                }}
            >
                <TextField
                    label="Username"
                    hint="Letters, numbers and underscores. This is how other readers will see you."
                    autoComplete="username"
                    required
                />
                <TextField
                    label="Email"
                    type="email"
                    hint="Only used to sign you in and send the notifications you ask for."
                    autoComplete="email"
                    required
                />
                <TextField
                    label="Password"
                    type="password"
                    hint="At least 12 characters."
                    autoComplete="new-password"
                    required
                />
                <TextField label="Confirm password" type="password" autoComplete="new-password" required />
                <Choice
                    type="checkbox"
                    required
                    label="I have read the Terms and the Content policy and agree to them."
                />
                <Button type="submit" variant="primary" size="large" className={styles.submit}>
                    Create account
                </Button>
            </form>
            <div className={styles.links}>
                <TextLink to="/login">I already have an account</TextLink>
            </div>
        </div>
    );
}
