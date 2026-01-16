import Link from "next/link";
import { getLatestBlocks, getLatestTransactions } from "@/lib/api";
import { BlockTable } from "@/components/BlockTable";
import { TransactionTable } from "@/components/TransactionTable";
import { ArrowRight } from "lucide-react";

export const revalidate = 10; // revalidate every 10 seconds

export default async function Home() {
    const [btcBlocks, ethBlocks, btcTxs, ethTxs] = await Promise.all([
        getLatestBlocks("btc"),
        getLatestBlocks("eth"),
        getLatestTransactions("btc"),
        getLatestTransactions("eth")
    ]);

    const latestBlocks = [...btcBlocks, ...ethBlocks].sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()).slice(0, 10);
    const latestTxs = [...btcTxs, ...ethTxs].sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime()).slice(0, 10);

    return (
        <div className="space-y-8">
            <section className="space-y-4">
                <div className="flex items-center justify-between">
                    <h2 className="text-2xl font-bold">Latest Blocks</h2>
                    <div className="flex gap-2 text-sm">
                        <Link href="/blocks/btc" className="text-blue-400 hover:text-blue-300">View BTC</Link>
                        <span className="text-slate-600">|</span>
                        <Link href="/blocks/eth" className="text-blue-400 hover:text-blue-300">View ETH</Link>
                    </div>
                </div>
                <BlockTable blocks={latestBlocks} />
            </section>

            <section className="space-y-4">
                <div className="flex items-center justify-between">
                    <h2 className="text-2xl font-bold">Latest Transactions</h2>
                    <Link href="/transactions" className="flex items-center text-sm text-blue-400 hover:text-blue-300">
                        View All <ArrowRight className="w-4 h-4 ml-1" />
                    </Link>
                </div>
                <TransactionTable transactions={latestTxs} />
            </section>
        </div>
    );
}
