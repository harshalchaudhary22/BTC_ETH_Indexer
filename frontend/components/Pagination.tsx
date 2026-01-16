"use client";

import { useSearchParams, useRouter, usePathname } from "next/navigation";

export function Pagination({ itemCount = 10 }: { itemCount?: number }) {
    const searchParams = useSearchParams();
    const router = useRouter();
    const pathname = usePathname();

    const page = Number(searchParams.get("page")) || 1;

    const handlePageChange = (newPage: number) => {
        if (newPage < 1) return;

        const params = new URLSearchParams(searchParams.toString());
        params.set("page", newPage.toString());
        router.push(`${pathname}?${params.toString()}`);
    };

    return (
        <div className="flex items-center justify-center gap-4 mt-8 py-4 bg-slate-800/50 rounded-lg border border-slate-700/50">
            <button
                className={`px-4 py-2 text-sm font-medium rounded-md border transition-colors ${page <= 1
                        ? "bg-slate-900 text-slate-500 border-slate-800 cursor-not-allowed"
                        : "bg-slate-800 text-slate-200 border-slate-700 hover:bg-slate-700"
                    }`}
                onClick={() => handlePageChange(page - 1)}
                disabled={page <= 1}
            >
                Prev
            </button>
            <span className="text-sm font-medium text-slate-300">Page {page}</span>
            <button
                className={`px-4 py-2 text-sm font-medium rounded-md border transition-colors ${itemCount < 10
                        ? "bg-slate-900 text-slate-500 border-slate-800 cursor-not-allowed"
                        : "bg-slate-800 text-slate-200 border-slate-700 hover:bg-slate-700"
                    }`}
                onClick={() => handlePageChange(page + 1)}
                disabled={itemCount < 10}
            >
                Next
            </button>
        </div>
    );
}
