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

        // Helper to fetch HPA for a ScaledObject
        const getHpa = async (so: any) => {
            const hpaName = so?.status?.hpaName;
            if (!hpaName) return null;
            try {
                return await k8sCustom.getNamespacedCustomObject({
                    group: 'autoscaling',
                    version: 'v2',
                    namespace,
                    plural: 'horizontalpodautoscalers',
                    name: hpaName
                });
            } catch (e) {
                console.error(`Failed to fetch HPA ${hpaName}:`, e);
                return null;
            }
        };

        const tritonHpa = await getHpa(tritonRes);
        const workerHpa = await getHpa(workerRes);

        const formatMetric = (so: any, hpa: any) => {
            const status = so.status;
            const hpaStatus = hpa?.status;

            let currentValue = 'N/A';
            let metricName = 'unknown';

            if (hpaStatus?.currentMetrics?.length > 0) {
                const metric = hpaStatus.currentMetrics[0];
                if (metric.external) {
                    currentValue = metric.external.current.averageValue || metric.external.current.value || '0';
                    metricName = metric.external.metric.name;
                } else if (metric.resource) {
                    currentValue = metric.resource.current.averageUtilization || '0';
                    metricName = metric.resource.name;
                }
            }

            const parseMetric = (value: string) => {
                if (!value || value === 'N/A') return 'N/A';
                if (value.endsWith('m')) {
                    return Math.round(parseInt(value.slice(0, -1)) / 1000).toString();
                }
                // Handle plain numbers that might be decimal strings
                const num = parseFloat(value);
                return isNaN(num) ? value : Math.round(num).toString();
            };

            return {
                name: so.metadata.name,
                isActive: status?.conditions?.find((c: any) => c.type === 'Active' && c.status === 'True') ? true : false,
                ready: status?.conditions?.find((c: any) => c.type === 'Ready' && c.status === 'True') ? true : false,
                currentValue: parseMetric(currentValue),
                targetValue: so.spec?.triggers?.[0]?.metadata?.threshold || so.spec?.triggers?.[0]?.metadata?.targetSize || 'N/A',
                metricName: metricName
            };
        };

        return NextResponse.json({
            triton: formatMetric(tritonRes, tritonHpa),
            worker: formatMetric(workerRes, workerHpa)
        });

    } catch (error) {
        console.error('Error fetching KEDA metrics:', error);
        return NextResponse.json({ triton: null, worker: null });
    }
}
