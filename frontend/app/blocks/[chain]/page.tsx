import { getLatestBlocks } from "@/lib/api";
import { BlockTable } from "@/components/BlockTable";
import { notFound } from "next/navigation";

import { Pagination } from "@/components/Pagination";

export const revalidate = 0; // Disable static optimization for pagination to work dynamically or use searchParams

export default async function ChainBlocksPage({
    params,
    searchParams
}: {
    params: { chain: string },
    searchParams: { [key: string]: string | string[] | undefined }
}) {
    const chain = params.chain.toLowerCase();
    const page = typeof searchParams.page === 'string' ? Number(searchParams.page) : 1;
    const limit = typeof searchParams.limit === 'string' ? Number(searchParams.limit) : 10;

    if (chain !== "btc" && chain !== "eth") return notFound();

    const blocks = await getLatestBlocks(chain, page, limit);

    return (
        <div className="space-y-6">
            <h1 className="text-2xl font-bold uppercase">{chain} Blocks</h1>
            <BlockTable blocks={blocks} />
            <Pagination itemCount={blocks.length} />
        </div>
    );
}
