import { CatalogueDrawer, type CatalogueDrawerProps } from "../CatalogueDrawer/CatalogueDrawer";
import styles from "./CatalogueCabinet.module.css";

export type CatalogueCabinetProps = {
    drawers: readonly CatalogueDrawerProps[];
};

export function CatalogueCabinet({ drawers }: CatalogueCabinetProps) {
    return (
        <ul className={styles.cabinet}>
            {drawers.map(drawer => (
                <li key={drawer.to}>
                    <CatalogueDrawer {...drawer} />
                </li>
            ))}
        </ul>
    );
}
