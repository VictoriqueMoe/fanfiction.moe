import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextField } from "../../components/FormField/controls";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { useChangePassword } from "../../hooks/mutations/profile";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AccountPage.module.css";

export function PasswordSection() {
    const change = useChangePassword();
    const [current, setCurrent] = useState("");
    const [next, setNext] = useState("");
    const [again, setAgain] = useState("");
    const mismatch = again !== "" && again !== next;

    return (
        <PaperSheet labelledBy="password-title">
            <h2 id="password-title" className={styles.sheetTitle}>
                Password
            </h2>
            <form
                className={styles.dialog}
                onSubmit={event => {
                    event.preventDefault();
                    change.mutate(
                        { old_password: current, new_password: next },
                        {
                            onSuccess: () => {
                                setCurrent("");
                                setNext("");
                                setAgain("");
                            },
                        },
                    );
                }}
            >
                <TextField
                    label="Current password"
                    type="password"
                    autoComplete="current-password"
                    required
                    value={current}
                    onChange={event => {
                        setCurrent(event.target.value);
                        change.reset();
                    }}
                />
                <TextField
                    label="New password"
                    type="password"
                    autoComplete="new-password"
                    required
                    value={next}
                    onChange={event => {
                        setNext(event.target.value);
                        change.reset();
                    }}
                />
                <TextField
                    label="New password again"
                    type="password"
                    autoComplete="new-password"
                    required
                    value={again}
                    error={mismatch ? "The two new passwords are not the same." : null}
                    onChange={event => {
                        setAgain(event.target.value);
                        change.reset();
                    }}
                />
                {change.error !== null && (
                    <Banner tone="danger" takeFocus>
                        {errorMessage(change.error, "Your password could not be changed.")}
                    </Banner>
                )}
                {change.isSuccess && (
                    <Banner tone="success">
                        Password changed. Every other device you were logged in on has been logged out.
                    </Banner>
                )}
                <div className={styles.actions}>
                    <Button
                        type="submit"
                        variant="primary"
                        disabled={change.isPending || current === "" || next === "" || again !== next}
                    >
                        Change password
                    </Button>
                </div>
            </form>
        </PaperSheet>
    );
}
