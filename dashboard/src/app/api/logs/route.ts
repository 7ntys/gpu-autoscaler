import { NextResponse } from 'next/server';
import { k8sCore } from '@/lib/k8s';

export async function GET(req: Request) {
    try {
        const { searchParams } = new URL(req.url);
        const name = searchParams.get('name');
        const namespace = searchParams.get('namespace') || 'default';

        if (!name) {
            return NextResponse.json({ error: 'Pod name required' }, { status: 400 });
        }

        const res = await k8sCore.readNamespacedPodLog({
            name,
            namespace,
            tailLines: 100
        });

        return NextResponse.json({ logs: res });
    } catch (error) {
        console.error('Error fetching logs:', error);
        return NextResponse.json({ error: 'Failed to fetch logs' }, { status: 500 });
    }
}
