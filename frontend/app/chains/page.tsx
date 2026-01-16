import Link from "next/link";
import { ArrowRight } from "lucide-react";

export default function ChainsPage() {
    return (
        <div className="space-y-8">
            <h1 className="text-2xl font-bold">Supported Chains</h1>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <Link href="/blocks/btc" className="group block">
                    <div className="bg-orange-500/5 border border-orange-500/20 rounded-xl p-6 hover:bg-orange-500/10 transition-colors">
                        <div className="flex items-center justify-between mb-4">
                            <h2 className="text-xl font-bold text-orange-500">Bitcoin</h2>
                            <ArrowRight className="text-orange-500/50 group-hover:translate-x-1 transition-transform" />
                        </div>
                        <p className="text-slate-400 text-sm">
                            View latest Bitcoin blocks and transactions.
                        </p>
                    </div>
                </Link>

                <Link href="/blocks/eth" className="group block">
                    <div className="bg-blue-500/5 border border-blue-500/20 rounded-xl p-6 hover:bg-blue-500/10 transition-colors">
                        <div className="flex items-center justify-between mb-4">
                            <h2 className="text-xl font-bold text-blue-500">Ethereum</h2>
                            <ArrowRight className="text-blue-500/50 group-hover:translate-x-1 transition-transform" />
                        </div>
                        <p className="text-slate-400 text-sm">
                            View latest Ethereum blocks and transactions.
                        </p>
                    </div>
                </Link>
            </div>
        </div>
    );
}
