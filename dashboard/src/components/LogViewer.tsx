"use client";

import { useEffect, useState, useRef } from "react";
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetDescription } from "@/components/ui/sheet";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Terminal } from "lucide-react";

export function LogViewer({ podName, namespace, open, onOpenChange }: {
    podName: string | null,
    namespace: string | null,
    open: boolean,
    onOpenChange: (open: boolean) => void
}) {
    const [logs, setLogs] = useState<string>("");
    const [loading, setLoading] = useState(false);
    const scrollRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (open && podName) {
            setLoading(true);
            setLogs(""); // Clear previous

            const fetchLogs = async () => {
                try {
                    const res = await fetch(`/api/logs?name=${podName}&namespace=${namespace || 'default'}`);
                    const data = await res.json();
                    if (data.logs) {
                        setLogs(data.logs);
                    } else if (data.error) {
                        setLogs(`Error: ${data.error}`);
                    }
                } catch (e) {
                    setLogs("Failed to fetch logs.");
                } finally {
                    setLoading(false);
                }
            };

            fetchLogs();
            // Optional: poll logs? Maybe too heavy for this simple dash
        }
    }, [open, podName, namespace]);

    return (
        <Sheet open={open} onOpenChange={onOpenChange}>
            <SheetContent className="w-[800px] sm:max-w-[800px] flex flex-col pt-10">
                <SheetHeader className="pb-4">
                    <SheetTitle className="flex items-center gap-2 font-mono">
                        <Terminal className="h-4 w-4" />
                        {podName}
                    </SheetTitle>
                    <SheetDescription>
                        Latest 100 lines of logs.
                    </SheetDescription>
                </SheetHeader>
                <div className="flex-1 min-h-0 bg-zinc-950 text-zinc-50 rounded-md border border-zinc-800 p-4 font-mono text-xs overflow-hidden">
                    {loading ? (
                        <div className="flex items-center justify-center h-full text-zinc-500">Loading logs...</div>
                    ) : (
                        <ScrollArea className="h-full w-full">
                            <pre className="whitespace-pre-wrap">{logs || "No logs available."}</pre>
                        </ScrollArea>
                    )}
                </div>
            </SheetContent>
        </Sheet>
    );
}
