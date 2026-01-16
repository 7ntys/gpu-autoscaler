import { NextResponse } from 'next/server';
import { k8sApps } from '@/lib/k8s';

export async function POST(req: Request) {
    try {
        const body = await req.json();
        console.log("Received load update request:", body);
        const { enabled, replicas } = body;
        const namespace = 'default';
        const deploymentName = 'gpu-autoscaler-producer'; // Adjust if fullname is different

        // We can scale the deployment to 0 to disable, or >0 to enable
        // Or we could update environment variables if we implemented that in the producer chart
        // For now, let's assume "enabled" means replicas=1 (or whatever user sets) and "disabled" means replicas=0

        let targetReplicas = 0;
        if (enabled) {
            targetReplicas = replicas || 1;
        }

        // Find the deployment first to get the exact name if needed, but we should know it
        // Actually, Helm release name is `gpu-autoscaler`, so deployment is likely `gpu-autoscaler-producer` depending on chart
        // Let's assume `gpu-autoscaler-producer` for now based on typical Helm logic

        // Use the Scale subresource which is more robust for just changing replicas
        const scaleRes = await k8sApps.readNamespacedDeploymentScale({
            name: deploymentName,
            namespace
        });

        const newScale = scaleRes;
        newScale.spec = newScale.spec || {};
        newScale.spec.replicas = targetReplicas;

        await k8sApps.replaceNamespacedDeploymentScale({
            name: deploymentName,
            namespace,
            body: newScale
        });

        return NextResponse.json({ success: true, replicas: targetReplicas });
    } catch (error) {
        console.error('Error updating load:', error);
        return NextResponse.json({ error: 'Failed to update load' }, { status: 500 });
    }
}
