import { NextResponse } from 'next/server';
import { k8sCustom } from '@/lib/k8s';

export async function GET() {
    try {
        const namespace = 'default';
        const group = 'keda.sh';
        const version = 'v1alpha1';
        const plural = 'scaledobjects';

        // Fetch Triton Scaler
        const tritonRes = await k8sCustom.getNamespacedCustomObject({
            group, version, namespace, plural, name: 'gpu-autoscaler-triton-scaler'
        });

        // Fetch Worker Scaler
        const workerRes = await k8sCustom.getNamespacedCustomObject({
            group, version, namespace, plural, name: 'gpu-autoscaler-worker-scaler'
        });

        // Helper to extract data, assuming response is the object directly (or handle structure)
        // The client returns the object directly usually
        const formatMetric = (obj: any) => {
            const status = obj.status;
            const externalMetric = status?.externalMetrics?.[0]; // Assuming 1 metric for simplicity

            return {
                name: obj.metadata.name,
                isActive: status?.conditions?.find((c: any) => c.type === 'Active' && c.status === 'True') ? true : false,
                ready: status?.conditions?.find((c: any) => c.type === 'Ready' && c.status === 'True') ? true : false,
                currentValue: externalMetric?.currentValue || 'N/A',
                targetValue: obj.spec?.triggers?.[0]?.metadata?.threshold || 'N/A', // Simplified
                metricName: externalMetric?.metricName || 'unknown'
            };
        };

        return NextResponse.json({
            triton: formatMetric(tritonRes),
            worker: formatMetric(workerRes)
        });

    } catch (error) {
        console.error('Error fetching KEDA metrics:', error);
        // Return empty/safe data instead of 500 to not break the whole dash
        return NextResponse.json({ triton: null, worker: null });
    }
}
