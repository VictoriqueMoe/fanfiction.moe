import { useState } from "react";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import { useSaveSettings } from "./mutations/profile";
import { useAuth } from "./useAuth";

export type TableViewMode = "cards" | "list";

export type TableView = {
    mode: TableViewMode;
    choose: (mode: TableViewMode) => void;
};

export function useTableView(): TableView {
    const { user } = useAuth();
    const { mutate: saveSettings } = useSaveSettings();
    const [device] = useState<TableViewMode>(() =>
        LocalStorage.getString(STORAGE_KEYS.TABLE_VIEW) === "list" ? "list" : "cards",
    );
    const [picked, setPicked] = useState<TableViewMode | null>(null);
    const account = user?.private.settings.list_view;
    const saved = account === "list" || account === "cards" ? account : device;

    return {
        mode: picked ?? saved,
        choose: next => {
            setPicked(next);
            LocalStorage.setString(STORAGE_KEYS.TABLE_VIEW, next);

            if (user !== null) {
                saveSettings({ list_view: next });
            }
        },
    };
}
