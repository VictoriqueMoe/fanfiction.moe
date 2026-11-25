import { useState } from "react";
import { useNavigate } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Modal } from "../../components/Modal/Modal";
import { profileHref } from "../../domain/profile";
import { useDeleteWork } from "../../hooks/mutations/works";
import type { WorkDetail } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";

export type StoryRemovalProps = {
    work: WorkDetail;
    asStaff: boolean;
};

export function StoryRemoval({ work, asStaff }: StoryRemovalProps) {
    const remove = useDeleteWork();
    const navigate = useNavigate();
    const [confirming, setConfirming] = useState(false);
    const label = asStaff ? "Remove story" : "Delete story";

    function close() {
        setConfirming(false);
        remove.reset();
    }

    return (
        <>
            <Button
                size="small"
                variant="ghost"
                onClick={() => {
                    setConfirming(true);
                }}
            >
                {label}
            </Button>
            <Modal
                isOpen={confirming}
                onClose={close}
                title={`${label}?`}
                footer={
                    <>
                        <Button onClick={close}>Keep it</Button>
                        <Button
                            variant="danger"
                            disabled={remove.isPending}
                            onClick={() => {
                                remove.mutate(work.id, {
                                    onSuccess: () => {
                                        navigate(
                                            asStaff || work.author === undefined
                                                ? "/"
                                                : profileHref(work.author.username, "stories"),
                                            {
                                                replace: true,
                                            },
                                        );
                                    },
                                });
                            }}
                        >
                            {label}
                        </Button>
                    </>
                }
            >
                <p>
                    {asStaff
                        ? `“${work.title}” and every chapter, comment, kudos and bookmark on it are removed for good. The removal goes in the audit log.`
                        : `“${work.title}” and every chapter, comment, kudos and bookmark on it are removed for good. Download your backup from your account first if you may want it again.`}
                </p>
                {remove.error !== null && (
                    <Banner tone="danger" takeFocus>
                        {errorMessage(remove.error, "The story could not be removed.")}
                    </Banner>
                )}
            </Modal>
        </>
    );
}
