import type { ReactNode } from "react";
import { usePassReadChallenge } from "../../hooks/mutations/works";
import { useTurnstile } from "../../hooks/useTurnstile";
import { errorCode, errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { TurnstileWidget } from "../TurnstileWidget/TurnstileWidget";
import styles from "./ReadLimitNotice.module.css";

export type ReadLimitNoticeProps = {
    error: unknown;
    children: ReactNode;
};

export function ReadLimitNotice({ error, children }: ReadLimitNoticeProps) {
    const code = errorCode(error);

    if (code === "read_limit") {
        return (
            <Banner tone="warning">
                You have reached today’s reading limit, which stops anyone copying the whole archive. It resets within a
                day.
            </Banner>
        );
    }

    if (code === "read_challenge") {
        return <ReadChallenge />;
    }

    return children;
}

function ReadChallenge() {
    const turnstile = useTurnstile();
    const pass = usePassReadChallenge();

    return (
        <section className={styles.challenge} aria-labelledby="read-challenge-title">
            <h2 id="read-challenge-title" className={styles.title}>
                Still reading?
            </h2>
            <p>You have read a lot today. Confirm you are a person to keep going.</p>
            <TurnstileWidget control={turnstile} />
            {pass.error !== null && (
                <Banner tone="danger">{errorMessage(pass.error, "The check could not be confirmed.")}</Banner>
            )}
            <Button
                variant="primary"
                disabled={turnstile.token === "" || pass.isPending}
                onClick={() => {
                    pass.mutate(turnstile.token, {
                        onError: () => {
                            turnstile.reset();
                        },
                    });
                }}
            >
                Keep reading
            </Button>
        </section>
    );
}
