import { clsx } from "clsx";

export function ChainBadge({ chain }: { chain: string }) {
    const isBtc = chain.toLowerCase() === "btc";
    return (
        <span className={clsx(
            "px-2 py-0.5 rounded text-xs font-bold uppercase tracking-wide",
            isBtc ? "bg-orange-500/10 text-orange-500" : "bg-blue-500/10 text-blue-500"
        )}>
            {chain}
        </span>
    );
}
