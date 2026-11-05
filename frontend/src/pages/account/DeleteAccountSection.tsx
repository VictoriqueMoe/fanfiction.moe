import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { TextField } from "../../components/FormField/controls";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { Modal } from "../../components/Modal/Modal";
import { useDeleteAccount } from "../../hooks/mutations/auth";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AccountPage.module.css";

export function DeleteAccountSection() {
    const remove = useDeleteAccount(() => {
        window.location.replace("/");
    });
    const [confirming, setConfirming] = useState(false);
    const [password, setPassword] = useState("");

    function close() {
        setConfirming(false);
        setPassword("");
        remove.reset();
    }

    return (
        <PaperSheet labelledBy="delete-title">
            <h2 id="delete-title" className={styles.sheetTitle}>
                Delete your account
            </h2>
            <p>
                Your stories, series, universes, comments, bookmarks and the letters you sent are removed straight away,
                and it cannot be undone. Characters you added to a fandom stay for the stories that use them, without
                your name.
            </p>
            <div className={styles.actions}>
                <ButtonLink to="/account/data#backup-title" variant="ghost">
                    Download your backup first
                </ButtonLink>
                <Button
                    variant="danger"
                    onClick={() => {
                        setConfirming(true);
                    }}
                >
                    Delete my account
                </Button>
            </div>
            <Modal
                isOpen={confirming}
                onClose={close}
                title="Delete your account?"
                footer={
                    <>
                        <Button onClick={close}>Keep my account</Button>
                        <Button
                            type="submit"
                            form="delete-account-form"
                            variant="danger"
                            disabled={remove.isPending || password === ""}
                        >
                            Delete everything
                        </Button>
                    </>
                }
            >
                <form
                    id="delete-account-form"
                    className={styles.dialog}
                    onSubmit={event => {
                        event.preventDefault();
                        remove.mutate({ password });
                    }}
                >
                    <p>Type your password to confirm. Everything you made here goes, and nobody can bring it back.</p>
                    <TextField
                        label="Your password"
                        type="password"
                        autoComplete="current-password"
                        required
                        value={password}
                        onChange={event => {
                            setPassword(event.target.value);
                            remove.reset();
                        }}
                    />
                    {remove.error !== null && (
                        <Banner tone="danger" takeFocus>
                            {errorMessage(remove.error, "Your account could not be deleted.")}
                        </Banner>
                    )}
                </form>
            </Modal>
        </PaperSheet>
    );
}
