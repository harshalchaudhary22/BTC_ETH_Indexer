import { getLatestTransactions } from "@/lib/api";
import { TransactionTable } from "@/components/TransactionTable";

import { Pagination } from "@/components/Pagination";

export const revalidate = 0;

export default async function TransactionsPage({
    searchParams
}: {
    searchParams: { [key: string]: string | string[] | undefined }
}) {
    const page = typeof searchParams.page === 'string' ? Number(searchParams.page) : 1;
    const limit = typeof searchParams.limit === 'string' ? Number(searchParams.limit) : 10;

    const txs = await getLatestTransactions("", page, limit);

    return (
        <div className="space-y-6">
            <h1 className="text-2xl font-bold">All Transactions</h1>
            <TransactionTable transactions={txs} />
            <Pagination itemCount={txs.length} />
        </div>
    );
}
