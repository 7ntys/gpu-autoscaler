import { useState, useEffect } from "react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Activity, Server, Zap, List } from "lucide-react";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from "@/components/ui/dialog";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Button } from "@/components/ui/button";

import { LogViewer } from "@/components/LogViewer";

export function StatusCards({ pods, deployments }: { pods: any[], deployments: any[] }) {
    const runningPods = pods.filter(p => p.status === 'Running').length;
    const pendingPods = pods.filter(p => p.status === 'Pending').length;
    const errorPods = pods.filter(p => p.status !== 'Running' && p.status !== 'Pending' && p.status !== 'Succeeded').length;

    const producer = deployments.find(d => d.component === 'producer');
    const producerReplicas = producer?.readyReplicas || 0;

    // Modal State
    const [open, setOpen] = useState(false);
    const [allPods, setAllPods] = useState<any[]>([]);
    const [loading, setLoading] = useState(false);
    const [filterNamespace, setFilterNamespace] = useState<string>("all");
    const [selectedPod, setSelectedPod] = useState<{ name: string, namespace: string } | null>(null);

    const fetchAllPods = async () => {
        setLoading(true);
        try {
            const res = await fetch('/api/pods');
            const data = await res.json();
            setAllPods(data.pods || []);
        } catch (e) {
            console.error(e);
        } finally {
            setLoading(false);
        }
    }

    useEffect(() => {
        if (open) fetchAllPods();
    }, [open]);

    // Unique namespaces for filter
    const namespaces = Array.from(new Set(allPods.map(p => p.namespace))).sort();
    const filteredPods = filterNamespace === "all" ? allPods : allPods.filter(p => p.namespace === filterNamespace);

    return (
        <>
            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
                <Card
                    className="cursor-pointer hover:border-zinc-400 transition-colors"
                    onClick={() => setOpen(true)}
                >
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Total Pods</CardTitle>
                        <List className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">{pods.length}</div>
                        <p className="text-xs text-muted-foreground">
                            {runningPods} running, {pendingPods} pending
                        </p>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Producer Load</CardTitle>
                        <Zap className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">{producerReplicas} replicas</div>
                        <p className="text-xs text-muted-foreground">
                            Generating traffic
                        </p>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">System Health</CardTitle>
                        <Activity className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        <div className="text-2xl font-bold">{errorPods === 0 ? "Healthy" : "Issues"}</div>
                        <p className="text-xs text-muted-foreground">
                            {errorPods} pods in error state
                        </p>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                        <CardTitle className="text-sm font-medium">Triton Status</CardTitle>
                        <Server className="h-4 w-4 text-muted-foreground" />
                    </CardHeader>
                    <CardContent>
                        {(() => {
                            const triton = pods.find(p => p.component === 'triton');
                            return (
                                <>
                                    <div className="text-2xl font-bold">{triton?.status || 'Unknown'}</div>
                                    <p className="text-xs text-muted-foreground">
                                        GPU Inf. Server
                                    </p>
                                </>
                            )
                        })()}

                    </CardContent>
                </Card>
            </div>

            <Dialog open={open} onOpenChange={setOpen}>
                <DialogContent className="max-w-[90vw] md:max-w-4xl max-h-[85vh] flex flex-col">
                    <DialogHeader>
                        <DialogTitle>Cluster Pods ({filteredPods.length})</DialogTitle>
                        <DialogDescription>
                            List of all pods in the cluster.
                        </DialogDescription>
                    </DialogHeader>

                    <div className="flex items-center gap-4 py-4">
                        <Select value={filterNamespace} onValueChange={setFilterNamespace}>
                            <SelectTrigger className="w-[200px]">
                                <SelectValue placeholder="Filter by Namespace" />
                            </SelectTrigger>
                            <SelectContent>
                                <SelectItem value="all">All Namespaces</SelectItem>
                                {namespaces.map(ns => (
                                    <SelectItem key={ns} value={ns}>{ns}</SelectItem>
                                ))}
                            </SelectContent>
                        </Select>
                        <Button variant="outline" size="sm" onClick={fetchAllPods}>Refresh</Button>
                    </div>

                    <ScrollArea className="flex-1 border rounded-md">
                        <div className="overflow-x-auto">
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Namespace</TableHead>
                                        <TableHead>Name</TableHead>
                                        <TableHead>Status</TableHead>
                                        <TableHead>Restarts</TableHead>
                                        <TableHead>Node</TableHead>
                                        <TableHead>Actions</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {loading ? (
                                        <TableRow>
                                            <TableCell colSpan={6} className="text-center h-24">Loading...</TableCell>
                                        </TableRow>
                                    ) : filteredPods.map((pod) => (
                                        <TableRow key={pod.name}>
                                            <TableCell>{pod.namespace}</TableCell>
                                            <TableCell className="font-mono text-xs whitespace-nowrap">{pod.name}</TableCell>
                                            <TableCell>
                                                <span className={`px-2 py-1 rounded-full text-xs font-semibold whitespace-nowrap
                                                    ${pod.status === 'Running' ? 'bg-green-100 text-green-800' :
                                                        pod.status === 'Pending' ? 'bg-yellow-100 text-yellow-800' :
                                                            'bg-red-100 text-red-800'}`}>
                                                    {pod.status}
                                                </span>
                                            </TableCell>
                                            <TableCell>{pod.restarts}</TableCell>
                                            <TableCell className="text-xs text-muted-foreground whitespace-nowrap">{pod.node || '-'}</TableCell>
                                            <TableCell>
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    className="h-6 text-xs"
                                                    onClick={(e) => {
                                                        e.stopPropagation();
                                                        setSelectedPod({ name: pod.name, namespace: pod.namespace });
                                                    }}
                                                >
                                                    Logs
                                                </Button>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </div>
                    </ScrollArea>
                </DialogContent>
            </Dialog>

            <LogViewer
                open={!!selectedPod}
                onOpenChange={(open) => !open && setSelectedPod(null)}
                podName={selectedPod?.name || null}
                namespace={selectedPod?.namespace || null}
            />
        </>
    );
}
