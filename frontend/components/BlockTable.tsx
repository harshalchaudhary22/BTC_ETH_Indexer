import Link from "next/link";
import { formatDistanceToNow } from "date-fns";
import { Block } from "@/lib/api";
import { ChainBadge } from "./ChainBadge";

export function BlockTable({ blocks }: { blocks: Block[] }) {
    if (!blocks || blocks.length === 0) {
        return <div className="text-center py-8 text-slate-500">No blocks found</div>;
    }

    return (
        <div className="overflow-x-auto rounded-lg border border-slate-800">
            <table className="w-full text-left text-sm">
                <thead className="bg-slate-900 text-slate-400 font-medium">
                    <tr>
                        <th className="px-4 py-3">Height</th>
                        <th className="px-4 py-3">Chain</th>
                        <th className="px-4 py-3">Hash</th>
                        <th className="px-4 py-3">Time</th>
                    </tr>
                </thead>
                <tbody className="divide-y divide-slate-800">
                    {blocks.map((block) => (
                        <tr key={`${block.chain}-${block.hash}`} className="hover:bg-slate-800/50">
                            <td className="px-4 py-3 text-blue-400">
                                {/* Fixed path to match folder structure blocks/[chain]/hash/[hash] or similar */}
                                {/* The prompt requested /blocks AND /blocks/[chain] but didn't specify detailed route structure for detail pages completely */}
                                {/* Let's assume /blocks/[chain]/[hash] based on structure provided in prompt */}
                                <Link href={`/blocks/${block.chain.toLowerCase()}/${block.hash}`}>
                                    {block.height}
                                </Link>
                            </td>
                            <td className="px-4 py-3">
                                <ChainBadge chain={block.chain} />
                            </td>
                            <td className="px-4 py-3 font-mono text-slate-500 truncate max-w-[150px]">
                                {block.hash.substring(0, 16)}...
                            </td>
                            <td className="px-4 py-3 text-slate-500">
                                {formatDistanceToNow(new Date(block.timestamp), { addSuffix: true })}
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}
