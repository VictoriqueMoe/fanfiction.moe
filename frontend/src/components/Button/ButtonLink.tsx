import type { ReactNode } from "react";
import { Link } from "react-router";
import { buttonClassName, type ButtonLookProps } from "./buttonClassName";

export type ButtonLinkProps = ButtonLookProps & {
    to: string;
    children: ReactNode;
    className?: string;
    reloadDocument?: boolean;
    "aria-label"?: string;
};

export function ButtonLink({
    to,
    variant = "secondary",
    size = "medium",
    className,
    children,
    ...rest
}: ButtonLinkProps) {
    return (
        <Link to={to} className={buttonClassName(variant, size, className)} {...rest}>
            {children}
        </Link>
    );
}
