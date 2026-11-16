import { useState } from "react";
import { readerDefaults, type WorkFilters } from "../domain/filters";
import { useAuth } from "./useAuth";

export function useReaderFilters(): WorkFilters {
    const { user } = useAuth();
    const [now] = useState(() => new Date());

    return readerDefaults(user, now);
}
