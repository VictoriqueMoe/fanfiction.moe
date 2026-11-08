import { type ReactNode, useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { ReadLimitNotice } from "../../components/ReadLimitNotice/ReadLimitNotice";
import { StatusPage } from "../../components/StatusPage/StatusPage";
import { RATING_LABELS } from "../../domain/works";
import { useWork } from "../../hooks/queries/works";
import { useAuth } from "../../hooks/useAuth";
import { SessionStorage, STORAGE_KEYS } from "../../platform/localStore";
import type { WorkDetail } from "../../types/api";
import { errorMessage, errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./StoryGate.module.css";

export type StoryGateProps = {
    workId: string;
    children: (work: WorkDetail) => ReactNode;
};

function needsAdultGate(work: WorkDetail, signedIn: boolean): boolean {
    return !signedIn && (work.rating === "mature" || work.rating === "explicit");
}

export function StoryGate({ workId, children }: StoryGateProps) {
    const { user } = useAuth();
    const { work, loading, error } = useWork(workId);
    const [adultConfirmed, setAdultConfirmed] = useState(
        () => SessionStorage.getString(STORAGE_KEYS.ADULT_CONSENT) === "yes",
    );

    if (errorStatus(error) === 404 || errorStatus(error) === 400) {
        return <NotFoundPage />;
    }

    if (work === null) {
        return (
            <div className={styles.waiting}>
                {error !== null && (
                    <ReadLimitNotice error={error}>
                        <Banner tone="danger">{errorMessage(error, "The story could not be loaded.")}</Banner>
                    </ReadLimitNotice>
                )}
                {loading && <p role="status">Loading story…</p>}
            </div>
        );
    }

    if (needsAdultGate(work, user !== null) && !adultConfirmed) {
        return (
            <StatusPage
                title={`This story is rated ${RATING_LABELS[work.rating]}`}
                actions={
                    <>
                        <Button
                            variant="primary"
                            onClick={() => {
                                SessionStorage.setString(STORAGE_KEYS.ADULT_CONSENT, "yes");
                                setAdultConfirmed(true);
                            }}
                        >
                            I am an adult, show the story
                        </Button>
                        <ButtonLink to="/browse">Go back to browsing</ButtonLink>
                    </>
                }
            >
                <p>It may contain adult content. Only continue if you are old enough to read it where you live.</p>
            </StatusPage>
        );
    }

    return children(work);
}
