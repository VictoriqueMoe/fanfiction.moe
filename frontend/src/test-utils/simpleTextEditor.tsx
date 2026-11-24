import type { SimpleTextEditorProps } from "../components/SimpleTextEditor/SimpleTextEditor";

export function SimpleTextEditorStandIn({ label, value, onChange }: SimpleTextEditorProps) {
    return (
        <textarea
            aria-label={label}
            value={value}
            onChange={event => {
                onChange(event.target.value);
            }}
        />
    );
}
