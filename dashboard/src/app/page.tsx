"use client";

import { useEffect, useState } from "react";
import { ArchitectureGraph } from "@/components/ArchitectureGraph";
import { LoadControl } from "@/components/LoadControl";
import { StatusCards } from "@/components/StatusCards";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { RefreshCw } from "lucide-react";
import { EventsFeed } from "@/components/EventsFeed";
import { KedaMetrics } from "@/components/KedaMetrics";

export default function DashboardPage() {
  const [pods, setPods] = useState<any[]>([]);
  const [deployments, setDeployments] = useState<any[]>([]);
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null);
  const [loading, setLoading] = useState(true);

  const fetchData = async () => {
    try {
      const res = await fetch('/api/status');
      const data = await res.json();
      if (data.pods) setPods(data.pods);
      if (data.deployments) setDeployments(data.deployments);
      setLastUpdated(new Date());
    } catch (error) {
      console.error("Failed to fetch data", error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 2000); // Poll every 2s
    return () => clearInterval(interval);
  }, []);

  const producer = deployments.find(d => d.component === 'producer');
  const producerEnabled = (producer?.replicas || 0) > 0;
  const producerReplicas = producer?.replicas || 0;

  return (
    <div className="min-h-screen bg-zinc-50 dark:bg-zinc-950 p-8 font-sans">
      <header className="flex items-center justify-between mb-8">
        <div>
          <h1 className="text-3xl font-bold tracking-tight text-zinc-900 dark:text-zinc-50">GPU Autoscaler</h1>
          <p className="text-zinc-500 dark:text-zinc-400 mt-1">Real-time cluster monitoring and control</p>
        </div>
        <div className="flex items-center gap-4">
          <Badge variant="outline" className="text-xs font-mono">
            Last update: {lastUpdated ? lastUpdated.toLocaleTimeString() : '...'}
          </Badge>
          <Button variant="ghost" size="icon" onClick={() => fetchData()}>
            <RefreshCw className={`h-4 w-4 ${loading ? 'animate-spin' : ''}`} />
          </Button>
        </div>
      </header>

      <div className="space-y-8">
        {/* Status Cards */}
        <section>
          <StatusCards pods={pods} deployments={deployments} />
        </section>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* Main Visualization */}
          <section className="lg:col-span-2 space-y-8">
            <div className="space-y-4">
              <div className="flex items-center justify-between">
                <h2 className="text-xl font-semibold">Architecture View</h2>
              </div>
              <ArchitectureGraph pods={pods} deployments={deployments} />
            </div>

            {/* Events Feed Section */}
            <div className="space-y-4">
              <h2 className="text-xl font-semibold">Cluster Events</h2>
              <EventsFeed />
            </div>
          </section>

          {/* Controls & Metrics */}
          <section className="space-y-8">
            <div className="space-y-4">
              <h2 className="text-xl font-semibold">Load Controls</h2>
              <LoadControl
                enabled={producerEnabled}
                replicas={producerReplicas}
                onUpdate={fetchData}
              />
            </div>

            <div className="space-y-4">
              <KedaMetrics />
            </div>

            {/* Debug Info (Optional) */}
            <div className="p-4 rounded-lg border bg-white dark:bg-zinc-900 text-xs font-mono text-zinc-500">
              <div className="font-bold mb-2">Cluster Refs</div>
              <div>Scaler: {pods.find(p => p.component === 'scaler')?.status || 'N/A'}</div>
              <div>Worker: {deployments.find(d => d.component === 'kafka-worker')?.readyReplicas}/{deployments.find(d => d.component === 'kafka-worker')?.replicas}</div>
              <div>GKE Node: {pods.some(p => p.component === 'triton' && p.status === 'Running') ? 'Provisioned' : 'Pending'}</div>
            </div>
          </section>
        </div>
      </div>
    </div>
  );
}
