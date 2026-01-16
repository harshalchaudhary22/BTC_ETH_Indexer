import Link from "next/link";
import { formatDistanceToNow } from "date-fns";
import { Transaction } from "@/lib/api";
import { ChainBadge } from "./ChainBadge";

export function TransactionTable({ transactions }: { transactions: Transaction[] }) {
    if (!transactions || transactions.length === 0) {
        return <div className="text-center py-8 text-slate-500">No transactions found</div>;
    }

    return (
        <div className="overflow-x-auto rounded-lg border border-slate-800">
            <table className="w-full text-left text-sm">
                <thead className="bg-slate-900 text-slate-400 font-medium">
                    <tr>
                        <th className="px-4 py-3">Hash</th>
                        <th className="px-4 py-3">Chain</th>
                        <th className="px-4 py-3">Block</th>
                        <th className="px-4 py-3">From / To</th>
                        <th className="px-4 py-3">Value</th>
                        <th className="px-4 py-3">Time</th>
                    </tr>
                </thead>
                <tbody className="divide-y divide-slate-800">
                    {transactions.map((tx) => (
                        <tr key={`${tx.chain}-${tx.hash}`} className="hover:bg-slate-800/50">
                            <td className="px-4 py-3 text-blue-400 font-mono truncate max-w-[150px]">
                                <Link href={`/transactions/${tx.hash}?chain=${tx.chain.toLowerCase()}`}>
                                    {tx.hash.substring(0, 10)}...
                                </Link>
                            </td>
                            <td className="px-4 py-3">
                                <ChainBadge chain={tx.chain} />
                            </td>
                            <td className="px-4 py-3 text-blue-400 font-mono">
                                <Link href={`/blocks/${tx.chain.toLowerCase()}/${tx.block_hash}`}>
                                    ...{tx.block_hash.slice(-8)}
                                </Link>
                            </td>
                            <td className="px-4 py-3 max-w-[200px]">
                                <div className="truncate text-slate-300" title={tx.from_address}>{tx.from_address || "Coinbase"}</div>
                                <div className="truncate text-slate-500" title={tx.to_address}>{tx.to_address || "Unknown"}</div>
                            </td>
                            <td className="px-4 py-3 font-mono text-emerald-400">
                                {tx.value}
                            </td>
                            <td className="px-4 py-3 text-slate-500">
                                {formatDistanceToNow(new Date(tx.timestamp), { addSuffix: true })}
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}
