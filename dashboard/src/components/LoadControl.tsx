"use client";

import { useState } from "react";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Slider } from "@/components/ui/slider";
import { Label } from "@/components/ui/label";
import { Loader2 } from "lucide-react";

export function LoadControl({ enabled, replicas, onUpdate }: { enabled: boolean, replicas: number, onUpdate: () => void }) {
    const [loading, setLoading] = useState(false);
    const [targetReplicas, setTargetReplicas] = useState(replicas || 1);

    const toggleLoad = async () => {
        setLoading(true);
        console.log("Toggling load...", { enabled: !enabled, replicas: targetReplicas });
        try {
            const res = await fetch('/api/load', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ enabled: !enabled, replicas: targetReplicas }),
            });
            const data = await res.json();
            console.log("Toggle load response:", data);
            onUpdate();
        } catch (error) {
            console.error("Failed to toggle load", error);
        } finally {
            setLoading(false);
        }
    };

    const updateReplicas = async () => {
        setLoading(true);
        try {
            await fetch('/api/load', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ enabled: true, replicas: targetReplicas }),
            });
            onUpdate();
        } catch (error) {
            console.error("Failed to update replicas", error);
        } finally {
            setLoading(false);
        }
    };

    return (
        <Card className="w-full">
            <CardHeader>
                <CardTitle>Load Control</CardTitle>
                <CardDescription>Manage the producer workload to trigger autoscaling.</CardDescription>
            </CardHeader>
            <CardContent className="space-y-6">
                <div className="flex items-center justify-between">
                    <div className="space-y-1">
                        <Label>Status</Label>
                        <div className={`text-sm font-medium ${enabled ? 'text-green-600' : 'text-zinc-500'}`}>
                            {enabled ? "Active" : "Inactive"}
                        </div>
                    </div>
                    <Button
                        variant={enabled ? "destructive" : "default"}
                        onClick={toggleLoad}
                        disabled={loading}
                    >
                        {loading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                        {enabled ? "Stop Load" : "Start Load"}
                    </Button>
                </div>

                {enabled && (
                    <div className="space-y-4 pt-4 border-t">
                        <div className="flex justify-between">
                            <Label>Intensity (Replicas)</Label>
                            <span className="text-sm font-mono">{targetReplicas}</span>
                        </div>
                        <Slider
                            value={[targetReplicas]}
                            min={1}
                            max={10}
                            step={1}
                            onValueChange={(vals) => setTargetReplicas(vals[0])}
                        />
                        <Button
                            variant="secondary"
                            size="sm"
                            className="w-full mt-2"
                            onClick={updateReplicas}
                            disabled={loading || targetReplicas === replicas}
                        >
                            Apply Changes
                        </Button>
                    </div>
                )}
            </CardContent>
        </Card>
    );
}
