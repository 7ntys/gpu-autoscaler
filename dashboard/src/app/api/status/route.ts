import { NextResponse } from 'next/server';
import { k8sCore, k8sApps } from '@/lib/k8s';

export async function GET() {
    try {
        const namespace = 'default';

        // Fetch Pods
        // Using minimal args to avoid signature issues
        const podsRes = await k8sCore.listNamespacedPod({ namespace });

        // Fetch Deployments
        const deploymentsRes = await k8sApps.listNamespacedDeployment({ namespace });

        const pods = podsRes.items
            .filter(pod => pod.metadata?.labels?.['app.kubernetes.io/instance'] === 'gpu-autoscaler')
            .map(pod => ({
                name: pod.metadata?.name,
                status: pod.status?.phase,
                component: pod.metadata?.labels?.['app.kubernetes.io/component'] || 'unknown',
                startTime: pod.status?.startTime,
                restarts: pod.status?.containerStatuses?.[0]?.restartCount || 0,
            }));

        const deployments = deploymentsRes.items
            .filter(dep => dep.metadata?.labels?.['app.kubernetes.io/instance'] === 'gpu-autoscaler')
            .map(dep => ({
                name: dep.metadata?.name,
                component: dep.metadata?.labels?.['app.kubernetes.io/component'],
                replicas: dep.spec?.replicas,
                readyReplicas: dep.status?.readyReplicas || 0,
            }));

        return NextResponse.json({ pods, deployments });
    } catch (error) {
        console.error('Error fetching status:', error);
        return NextResponse.json({ error: 'Failed to fetch status' }, { status: 500 });
    }
}
