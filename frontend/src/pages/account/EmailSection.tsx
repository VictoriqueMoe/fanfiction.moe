import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextField } from "../../components/FormField/controls";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { useSetEmail } from "../../hooks/mutations/auth";
import { useSiteInfo } from "../../hooks/useSiteInfo";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AccountPage.module.css";

export type EmailSectionProps = {
    address: string;
};

export function EmailSection({ address }: EmailSectionProps) {
    const { email_enabled } = useSiteInfo();
    const change = useSetEmail();
    const [next, setNext] = useState("");
    const [password, setPassword] = useState("");
    const [sentTo, setSentTo] = useState("");

    return (
        <PaperSheet labelledBy="email-title">
            <h2 id="email-title" className={styles.sheetTitle}>
                Email address
            </h2>
            <p>
                {address === "" ? (
                    "No address on file."
                ) : (
                    <>
                        Letters from the library go to <strong>{address}</strong>.
                    </>
                )}
            </p>
            {!email_enabled ? (
                <p className={styles.quiet}>
                    This library cannot send email yet, so the address cannot be changed here.
                </p>
            ) : (
                <form
                    className={styles.dialog}
                    onSubmit={event => {
                        event.preventDefault();
                        const wanted = next.trim();
                        change.mutate(
                            { email: wanted, password },
                            {
                                onSuccess: () => {
                                    setSentTo(wanted);
                                    setNext("");
                                    setPassword("");
                                },
                            },
                        );
                    }}
                >
                    <TextField
                        label="New address"
                        type="email"
                        autoComplete="email"
                        required
                        value={next}
                        onChange={event => {
                            setNext(event.target.value);
                            change.reset();
                        }}
                    />
                    <TextField
                        label="Your password"
                        type="password"
                        autoComplete="current-password"
                        required
                        value={password}
                        onChange={event => {
                            setPassword(event.target.value);
                            change.reset();
                        }}
                    />
                    {change.error !== null && (
                        <Banner tone="danger" takeFocus>
                            {errorMessage(change.error, "The address could not be changed.")}
                        </Banner>
                    )}
                    {change.isSuccess && (
                        <Banner tone="success">
                            We sent a link to {sentTo}. The new address takes over once you open it; until then the old
                            one stays.
                        </Banner>
                    )}
                    <div className={styles.actions}>
                        <Button
                            type="submit"
                            variant="primary"
                            disabled={change.isPending || next.trim() === "" || password === ""}
                        >
                            Change address
                        </Button>
                    </div>
                </form>
            )}
        </PaperSheet>
    );
}
