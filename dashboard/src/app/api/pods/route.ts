import { NextResponse } from 'next/server';
import { k8sCore } from '@/lib/k8s';

export async function GET() {
    try {
        // Fetch pods from all namespaces
        const res = await k8sCore.listPodForAllNamespaces();

        const pods = res.items.map(pod => ({
            name: pod.metadata?.name,
            namespace: pod.metadata?.namespace,
            status: pod.status?.phase,
            component: pod.metadata?.labels?.['app.kubernetes.io/component'] || 'unknown',
            startTime: pod.status?.startTime,
            restarts: pod.status?.containerStatuses?.reduce((acc, c) => acc + c.restartCount, 0) || 0,
            node: pod.spec?.nodeName,
        }));

        return NextResponse.json({ pods });
    } catch (error) {
        console.error('Error fetching all pods:', error);
        return NextResponse.json({ error: 'Failed to fetch pods' }, { status: 500 });
    }
}
