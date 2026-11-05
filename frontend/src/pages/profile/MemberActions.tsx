import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { Modal } from "../../components/Modal/Modal";
import { ReportButton } from "../../components/ReportButton/ReportButton";
import { canWriteLetter } from "../../domain/profile";
import { isSiteStaff } from "../../domain/roles";
import { authorName } from "../../domain/works";
import { useBlockUser, useUnblockUser } from "../../hooks/mutations/profile";
import { useSubscribe, useUnsubscribe } from "../../hooks/mutations/shelf";
import { useBlockStatus } from "../../hooks/queries/profile";
import { useSubscriptionState } from "../../hooks/queries/shelf";
import { useAuth } from "../../hooks/useAuth";
import type { UserProfile } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./ProfilePage.module.css";

export type MemberActionsProps = {
    profile: UserProfile;
    isSelf: boolean;
};

export function MemberActions({ profile, isSelf }: MemberActionsProps) {
    const { user } = useAuth();
    const signedInOther = user !== null && !isSelf;
    const target = { kind: "user" as const, id: profile.id };
    const { subscribed } = useSubscriptionState(target, signedInOther);
    const { status } = useBlockStatus(profile.id, signedInOther);
    const subscribe = useSubscribe();
    const unsubscribe = useUnsubscribe();
    const block = useBlockUser();
    const unblock = useUnblockUser();
    const [confirming, setConfirming] = useState(false);
    const name = authorName(profile);
    const blocking = status?.blocking === true;
    const blockable = !isSiteStaff(profile.role);
    const failure = subscribe.error ?? unsubscribe.error ?? unblock.error;

    function closeDialog() {
        setConfirming(false);
        block.reset();
    }

    if (isSelf) {
        return (
            <div className={styles.actions}>
                <ButtonLink to="/account" variant="primary">
                    Edit your profile
                </ButtonLink>
                <ButtonLink to="/shelf" variant="ghost">
                    Your shelf
                </ButtonLink>
            </div>
        );
    }

    if (user === null) {
        return null;
    }

    return (
        <div className={styles.actionArea}>
            {blocking && (
                <p className={styles.quiet}>You blocked {name}. You do not see each other's stories or comments.</p>
            )}
            <div className={styles.actions}>
                {!blocking && (
                    <Button
                        variant="primary"
                        aria-pressed={subscribed}
                        disabled={subscribe.isPending || unsubscribe.isPending}
                        onClick={() => {
                            if (subscribed) {
                                unsubscribe.mutate(target);
                                return;
                            }

                            subscribe.mutate(target);
                        }}
                    >
                        {subscribed ? "Following" : "Follow"}
                    </Button>
                )}
                {!blocking && canWriteLetter(profile) && (
                    <ButtonLink to={`/messages/to/${profile.id}`}>Write a letter</ButtonLink>
                )}
                {blocking ? (
                    <Button
                        variant="ghost"
                        disabled={unblock.isPending}
                        onClick={() => {
                            unblock.mutate(profile.id);
                        }}
                    >
                        Unblock
                    </Button>
                ) : (
                    blockable && (
                        <Button
                            variant="ghost"
                            onClick={() => {
                                setConfirming(true);
                            }}
                        >
                            Block
                        </Button>
                    )
                )}
                <ReportButton target={{ type: "user", id: profile.id }} what="member" />
            </div>
            {failure !== null && (
                <Banner tone="danger">{errorMessage(failure, "That did not work. Try again.")}</Banner>
            )}
            <Modal
                isOpen={confirming}
                onClose={closeDialog}
                title={`Block ${name}?`}
                footer={
                    <>
                        <Button onClick={closeDialog}>Keep things as they are</Button>
                        <Button
                            variant="danger"
                            disabled={block.isPending}
                            onClick={() => {
                                block.mutate(profile.id, { onSuccess: closeDialog });
                            }}
                        >
                            Block {name}
                        </Button>
                    </>
                }
            >
                <ul className={styles.blockList}>
                    <li>You stop seeing each other's stories, comments and letters.</li>
                    <li>Neither of you can follow the other, and existing follows end.</li>
                    <li>{name} is not told. You can unblock them here at any time.</li>
                </ul>
                {block.error !== null && (
                    <Banner tone="danger" takeFocus>
                        {errorMessage(block.error, "They could not be blocked.")}
                    </Banner>
                )}
            </Modal>
        </div>
    );
}
