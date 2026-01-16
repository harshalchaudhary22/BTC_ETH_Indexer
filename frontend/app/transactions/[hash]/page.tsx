import { getTransaction } from "@/lib/api";
import { ChainBadge } from "@/components/ChainBadge";
import { formatDistanceToNow } from "date-fns";
import { notFound } from "next/navigation";
import { ArrowLeft, ArrowRight } from "lucide-react";
import Link from "next/link";

export const revalidate = 60;

export default async function TransactionDetailPage({
    params,
    searchParams
}: {
    params: { hash: string },
    searchParams: { chain?: string }
}) {
    const hash = params.hash;
    const chain = searchParams.chain?.toLowerCase();

    if (!chain || (chain !== "btc" && chain !== "eth")) {
        // If chain is missing, we might want to try both or show an error. 
        // For simplicity, let's error or ask user to provide chain.
        // In a real explorer, we would check both DBs.
        return (
            <div className="text-center py-20 space-y-4">
                <h1 className="text-xl font-bold text-red-400">Chain param missing</h1>
                <p className="text-slate-500">Please access transactions via list view.</p>
            </div>
        );
    }

    const tx = await getTransaction(chain, hash);

    if (!tx) return notFound();

    return (
        <div className="space-y-8">
            <div className="flex items-center gap-4">
                <Link href="/transactions" className="p-2 hover:bg-slate-800 rounded-full transition-colors">
                    <ArrowLeft className="w-5 h-5" />
                </Link>
                <h1 className="text-2xl font-bold flex items-center gap-3">
                    Transaction
                    <ChainBadge chain={tx.chain} />
                </h1>
            </div>

            <div className="bg-slate-900/50 p-6 rounded-xl border border-slate-800 space-y-6">
                <div className="space-y-1">
                    <div className="text-sm text-slate-500">Transaction Hash</div>
                    <div className="font-mono text-lg text-slate-200 break-all">{tx.hash}</div>
                </div>

                <div className="grid grid-cols-1 md:grid-cols-2 gap-8 border-t border-slate-800 pt-6">
                    <div className="space-y-4">
                        <div>
                            <div className="text-sm text-slate-500 mb-1">Status</div>
                            <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${tx.status === 'success' ? 'bg-green-500/10 text-green-500' : 'bg-red-500/10 text-red-500'
                                }`}>
                                {tx.status}
                            </span>
                        </div>

                        <div>
                            <div className="text-sm text-slate-500 mb-1">Block</div>
                            <Link href={`/blocks/${tx.chain.toLowerCase()}/${tx.block_hash}`} className="text-blue-400 hover:text-blue-300 font-mono text-sm break-all">
                                {tx.block_hash}
                            </Link>
                        </div>

                        <div>
                            <div className="text-sm text-slate-500 mb-1">Timestamp</div>
                            <div className="text-slate-300 text-sm">
                                {new Date(tx.timestamp).toLocaleString()}
                                <span className="text-slate-500 ml-2">
                                    ({formatDistanceToNow(new Date(tx.timestamp), { addSuffix: true })})
                                </span>
                            </div>
                        </div>
                    </div>

                    <div className="space-y-4">
                        <div>
                            <div className="text-sm text-slate-500 mb-1">From</div>
                            <div className="font-mono text-sm text-slate-300 break-all bg-slate-950 p-3 rounded border border-slate-800">
                                {tx.from_address || "Coinbase"}
                            </div>
                        </div>

                        <div className="flex justify-center">
                            <ArrowRight className="text-slate-600 rotate-90 md:rotate-0" />
                        </div>

                        <div>
                            <div className="text-sm text-slate-500 mb-1">To</div>
                            <div className="font-mono text-sm text-slate-300 break-all bg-slate-950 p-3 rounded border border-slate-800">
                                {tx.to_address || (tx.chain === 'ETH' ? "Contract Creation" : "Unknown / Non-Standard")}
                            </div>
                        </div>

                        <div>
                            <div className="text-sm text-slate-500 mb-1">Value</div>
                            <div className="text-xl font-mono text-emerald-400">
                                {tx.value} <span className="text-sm text-emerald-600/70">{tx.chain}</span>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    );
}
