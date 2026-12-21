import type { PropsWithChildren } from "react";
import { errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { Modal } from "../Modal/Modal";

export type ConfirmDialogProps = {
    isOpen: boolean;
    title: string;
    confirm: string;
    keep: string;
    pending: boolean;
    error: unknown;
    fallback: string;
    onConfirm: () => void;
    onClose: () => void;
};

export function ConfirmDialog({
    isOpen,
    title,
    confirm,
    keep,
    pending,
    error,
    fallback,
    onConfirm,
    onClose,
    children,
}: PropsWithChildren<ConfirmDialogProps>) {
    const close = () => {
        if (!pending) {
            onClose();
        }
    };

    return (
        <Modal
            isOpen={isOpen}
            onClose={close}
            title={title}
            footer={
                <>
                    <Button disabled={pending} onClick={close}>
                        {keep}
                    </Button>
                    <Button variant="danger" disabled={pending} onClick={onConfirm}>
                        {confirm}
                    </Button>
                </>
            }
        >
            {children}
            {error !== null && error !== undefined && <Banner tone="danger">{errorMessage(error, fallback)}</Banner>}
        </Modal>
    );
}
