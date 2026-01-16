"use client";

import { useEffect, useState } from "react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Gauge, ArrowUpRight } from "lucide-react";

export function KedaMetrics() {
    const [metrics, setMetrics] = useState<any>({ triton: null, worker: null });

    const fetchMetrics = async () => {
        try {
            const res = await fetch('/api/keda');
            const data = await res.json();
            setMetrics(data);
        } catch (e) {
            console.error(e);
        }
    };

    useEffect(() => {
        fetchMetrics();
        const interval = setInterval(fetchMetrics, 3000);
        return () => clearInterval(interval);
    }, []);

    const MetricRow = ({ label, data }: { label: string, data: any }) => {
        if (!data) return (
            <div className="flex items-center justify-between p-2 rounded-md bg-zinc-50 dark:bg-zinc-900 opacity-50">
                <span className="text-xs font-medium">{label}</span>
                <span className="text-xs">N/A</span>
            </div>
        );

        return (
            <div className={`flex items-center justify-between p-3 rounded-md border ${data.isActive ? 'border-primary/50 bg-primary/5' : 'border-zinc-200 dark:border-zinc-800'}`}>
                <div className="flex flex-col">
                    <span className="text-xs font-medium uppercase tracking-wider text-muted-foreground">{label}</span>
                    <span className="text-sm font-bold flex items-center mt-1">
                        {data.metricName}
                        {data.isActive && <ArrowUpRight className="ml-1 h-3 w-3 text-primary" />}
                    </span>
                </div>
                <div className="text-right">
                    <div className="text-lg font-bold">{data.currentValue}</div>
                    <div className="text-[10px] text-muted-foreground">Target: {data.targetValue}</div>
                </div>
            </div>
        )
    }

    return (
        <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                <CardTitle className="text-sm font-medium">Autoscaler Metrics (KEDA)</CardTitle>
                <Gauge className="h-4 w-4 text-muted-foreground" />
            </CardHeader>
            <CardContent className="space-y-4 pt-4">
                <MetricRow label="GPU Scaler (Triton)" data={metrics.triton} />
                <MetricRow label="Worker Scaler (Kafka)" data={metrics.worker} />
            </CardContent>
        </Card>
    );
}
