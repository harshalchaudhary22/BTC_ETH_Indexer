import Link from "next/link";
import { Box } from "lucide-react";

export function Header() {
    return (
        <header className="border-b border-slate-800 bg-slate-950/50 backdrop-blur">
            <div className="container mx-auto px-4 h-16 flex items-center justify-between">
                <Link href="/" className="flex items-center gap-2 font-bold text-xl text-blue-400">
                    <Box className="w-6 h-6" />
                    <span>Indexer Explorer</span>
                </Link>

                <nav className="flex gap-6 text-sm font-medium text-slate-400">
                    <Link href="/" className="hover:text-blue-400 transition-colors">Home</Link>
                    <Link href="/blocks/btc" className="hover:text-blue-400 transition-colors">BTC Blocks</Link>
                    <Link href="/blocks/eth" className="hover:text-blue-400 transition-colors">ETH Blocks</Link>
                </nav>
            </div>
        </header>
    );
}
