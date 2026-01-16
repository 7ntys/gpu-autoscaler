import { NextResponse } from 'next/server';
import { k8sCore } from '@/lib/k8s';

export async function GET() {
    try {
        const res = await k8sCore.listNamespacedEvent({ namespace: 'default' });

        // Sort by lastTimestamp descending
        const events = res.items.sort((a, b) => {
            const t1 = new Date(a.lastTimestamp || a.eventTime || 0).getTime();
            const t2 = new Date(b.lastTimestamp || b.eventTime || 0).getTime();
            return t2 - t1;
        }).map(e => ({
            id: e.metadata?.uid,
            reason: e.reason,
            message: e.message,
            type: e.type,
            object: e.involvedObject.name,
            kind: e.involvedObject.kind,
            count: e.count,
            time: e.lastTimestamp || e.eventTime,
        }));

        return NextResponse.json({ events: events.slice(0, 50) }); // Return top 50
    } catch (error) {
        console.error('Error fetching events:', error);
        return NextResponse.json({ error: 'Failed to fetch events' }, { status: 500 });
    }
}
