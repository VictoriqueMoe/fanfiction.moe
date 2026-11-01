import { type ComponentType, lazy } from "react";

function named<K extends string>(loader: () => Promise<Record<K, ComponentType>>, name: K) {
    return lazy(() => loader().then(module => ({ default: module[name] })));
}

export const HomePage = named(() => import("./home/HomePage"), "HomePage");
export const NotFoundPage = named(() => import("./notfound/NotFoundPage"), "NotFoundPage");
