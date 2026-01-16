import { getBlockByHash, getTransactionsByBlock } from "@/lib/api";
import { TransactionTable } from "@/components/TransactionTable";
import { ChainBadge } from "@/components/ChainBadge";
import { formatDistanceToNow } from "date-fns";
import { notFound } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import Link from "next/link";

export const revalidate = 60;

export default async function BlockDetailPage({ params }: { params: { chain: string; hash: string } }) {
    const chain = params.chain.toLowerCase();
    const hash = params.hash;

    if (chain !== "btc" && chain !== "eth") return notFound();

    const [block, txs] = await Promise.all([
        getBlockByHash(chain, hash),
        getTransactionsByBlock(chain, hash)
    ]);

    if (!block) return notFound();

    return (
        <div className="space-y-8">
            <div className="flex items-center gap-4">
                <Link href={`/blocks/${chain}`} className="p-2 hover:bg-slate-800 rounded-full transition-colors">
                    <ArrowLeft className="w-5 h-5" />
                </Link>
                <h1 className="text-2xl font-bold flex items-center gap-3">
                    Block <span className="text-blue-400">#{block.height}</span>
                    <ChainBadge chain={block.chain} />
                </h1>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <div className="bg-slate-900/50 p-6 rounded-xl border border-slate-800 space-y-4">
                    <h2 className="font-semibold text-slate-300 border-b border-slate-800 pb-2">Overview</h2>

                    <div className="space-y-3 text-sm">
                        <div className="flex justify-between">
                            <span className="text-slate-500">Hash</span>
                            <span className="font-mono text-slate-300 break-all text-right pl-4">{block.hash}</span>
                        </div>
                        <div className="flex justify-between">
                            <span className="text-slate-500">Parent Hash</span>
                            <span className="font-mono text-slate-300 break-all text-right pl-4">{block.parent_hash}</span>
                        </div>
                        <div className="flex justify-between">
                            <span className="text-slate-500">Timestamp</span>
                            <span className="text-slate-300">
                                {new Date(block.timestamp).toLocaleString()}
                                <span className="text-slate-500 ml-2">
                                    ({formatDistanceToNow(new Date(block.timestamp), { addSuffix: true })})
                                </span>
                            </span>
                        </div>
                    </div>
                </div>

                <div className="bg-slate-900/50 p-6 rounded-xl border border-slate-800 space-y-4">
                    <h2 className="font-semibold text-slate-300 border-b border-slate-800 pb-2">Stats</h2>
                    <div className="space-y-3 text-sm">
                        <div className="flex justify-between">
                            <span className="text-slate-500">Transactions</span>
                            <span className="text-slate-300">{txs.length}</span>
                        </div>
                        {/* Add more stats if available in model later */}
                    </div>
                </div>
            </div>

            <div className="space-y-4">
                <h2 className="text-xl font-bold">Transactions</h2>
                <TransactionTable transactions={txs} />
            </div>
        </div>
    );
}
