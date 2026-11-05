import { useState } from "react";
import { OTHER_REASON, REPORT_REASONS, reportReason } from "../../domain/reports";
import { useCreateReport } from "../../hooks/mutations/reports";
import type { ReportTarget } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { Choice, ChoiceGroup } from "../Choice/Choice";
import { TextAreaField } from "../FormField/controls";
import { Modal } from "../Modal/Modal";
import styles from "./ReportButton.module.css";

export type ReportButtonProps = {
    target: ReportTarget;
    what: string;
};

type ReportDialogProps = ReportButtonProps & {
    onClose: () => void;
};

function ReportDialog({ target, what, onClose }: ReportDialogProps) {
    const send = useCreateReport();
    const [preset, setPreset] = useState("");
    const [details, setDetails] = useState("");
    const needsDetails = preset === OTHER_REASON && details.trim() === "";
    const formId = `report-${target.type}-${target.id}`;

    if (send.data !== undefined) {
        return (
            <Modal isOpen onClose={onClose} title="Thank you" footer={<Button onClick={onClose}>Close</Button>}>
                <p>
                    {send.data.reported
                        ? "A moderator will look at it. You will get a note when it has been dealt with."
                        : "You have already reported this, and a moderator will look at it."}
                </p>
            </Modal>
        );
    }

    return (
        <Modal
            isOpen
            onClose={onClose}
            title={`Report this ${what}`}
            footer={
                <>
                    <Button onClick={onClose}>Cancel</Button>
                    <Button
                        type="submit"
                        form={formId}
                        variant="primary"
                        disabled={send.isPending || preset === "" || needsDetails}
                    >
                        Send the report
                    </Button>
                </>
            }
        >
            <form
                id={formId}
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    send.mutate({
                        target_type: target.type,
                        target_id: target.id,
                        context_id: target.contextId,
                        reason: reportReason(preset, details),
                    });
                }}
            >
                <p className={styles.note}>
                    Only moderators see reports. The person you report is not told who sent it.
                </p>
                <ChoiceGroup legend="What is wrong?">
                    {REPORT_REASONS.map(reason => (
                        <Choice
                            key={reason}
                            type="radio"
                            name={`${formId}-reason`}
                            label={reason}
                            checked={preset === reason}
                            onChange={() => {
                                setPreset(reason);
                            }}
                        />
                    ))}
                </ChoiceGroup>
                <TextAreaField
                    label={preset === OTHER_REASON ? "Tell the moderators what is wrong" : "Anything else (optional)"}
                    rows={4}
                    maxLength={1800}
                    value={details}
                    onChange={event => {
                        setDetails(event.target.value);
                    }}
                />
                {send.error !== null && (
                    <Banner tone="danger" takeFocus>
                        {errorMessage(send.error, "The report could not be sent.")}
                    </Banner>
                )}
            </form>
        </Modal>
    );
}

export function ReportButton({ target, what }: ReportButtonProps) {
    const [open, setOpen] = useState(false);

    return (
        <>
            <Button
                size="small"
                variant="ghost"
                onClick={() => {
                    setOpen(true);
                }}
            >
                Report
            </Button>
            {open && (
                <ReportDialog
                    target={target}
                    what={what}
                    onClose={() => {
                        setOpen(false);
                    }}
                />
            )}
        </>
    );
}
