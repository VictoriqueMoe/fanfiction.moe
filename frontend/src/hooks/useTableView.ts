import { useState } from "react";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";

export type TableViewMode = "cards" | "list";

export type TableView = {
    mode: TableViewMode;
    choose: (mode: TableViewMode) => void;
};

export function useTableView(list: string): TableView {
    const storageKey = STORAGE_KEYS.TABLE_VIEW(list);
    const [mode, setMode] = useState<TableViewMode>(() =>
        LocalStorage.getString(storageKey) === "list" ? "list" : "cards",
    );

    return {
        mode,
        choose: next => {
            LocalStorage.setString(storageKey, next);
            setMode(next);
        },
    };
}
