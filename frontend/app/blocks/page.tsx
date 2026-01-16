import { getLatestBlocks } from "@/lib/api";
import { BlockTable } from "@/components/BlockTable";
import { Pagination } from "@/components/Pagination";

export const revalidate = 0;

export default async function BlocksPage({
    searchParams
}: {
    searchParams: { [key: string]: string | string[] | undefined }
}) {
    const page = typeof searchParams.page === 'string' ? Number(searchParams.page) : 1;
    const limit = typeof searchParams.limit === 'string' ? Number(searchParams.limit) : 10;

    const blocks = await getLatestBlocks("", page, limit);

    return (
        <div className="space-y-6">
            <h1 className="text-2xl font-bold">All Blocks</h1>
            <BlockTable blocks={blocks} />
            <Pagination itemCount={blocks.length} />
        </div>
    );
}
