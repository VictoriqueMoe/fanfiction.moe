import { Link } from "react-router";
import { categoryHref } from "../../domain/works";
import type { CategoryRef } from "../../types/api";
import styles from "./CategoryLinks.module.css";

export type CategoryLinksProps = {
    categories: readonly CategoryRef[];
};

export function CategoryLinks({ categories }: CategoryLinksProps) {
    if (categories.length === 0) {
        return (
            <p className={styles.categories}>
                <Link to="/browse/no-fandom">No fandom</Link>
            </p>
        );
    }

    return (
        <p className={styles.categories}>
            {categories.map((category, index) => (
                <span key={category.id} className={styles.category}>
                    {index > 0 && <span className={styles.cross}> × </span>}
                    <Link to={categoryHref(category)} dir="auto">
                        {category.name}
                    </Link>
                    {category.kind === "universe" && <span className={styles.kind}>Universe</span>}
                </span>
            ))}
            {categories.length > 1 && <span className={styles.kind}>Crossover</span>}
        </p>
    );
}
