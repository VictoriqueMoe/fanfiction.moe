import { useState } from "react";
import { useNavigate } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Modal } from "../../components/Modal/Modal";
import { profileHref } from "../../domain/profile";
import { useDeleteUniverse } from "../../hooks/mutations/universes";
import type { Category } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";

export type UniverseRemovalProps = {
    universe: Category;
    ownerUsername: string;
};

export function UniverseRemoval({ universe, ownerUsername }: UniverseRemovalProps) {
    const remove = useDeleteUniverse();
    const navigate = useNavigate();
    const [confirming, setConfirming] = useState(false);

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
                Delete universe
            </Button>
            <Modal
                isOpen={confirming}
                onClose={close}
                title="Delete universe?"
                footer={
                    <>
                        <Button onClick={close}>Keep it</Button>
                        <Button
                            variant="danger"
                            disabled={remove.isPending}
                            onClick={() => {
                                remove.mutate(universe.id, {
                                    onSuccess: () => {
                                        navigate(profileHref(ownerUsername, "universes"), { replace: true });
                                    },
                                });
                            }}
                        >
                            Delete universe
                        </Button>
                    </>
                }
            >
                <p>
                    “{universe.name}” is deleted for good: your stories in it, its lore pages, the comments on it and
                    your characters. Characters other writers used in their stories stay as names only, and their
                    stories stay filed under it.
                </p>
                {remove.error !== null && (
                    <Banner tone="danger" takeFocus>
                        {errorMessage(remove.error, "The universe could not be deleted.")}
                    </Banner>
                )}
            </Modal>
        </>
    );
}
