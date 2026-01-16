"use client";

import React, { useCallback, useEffect, useMemo } from 'react';
import ReactFlow, {
    useNodesState,
    useEdgesState,
    addEdge,
    Connection,
    Edge,
    Position,
    Handle,
    NodeProps,
    Background,
    Controls,
} from 'reactflow';

// Custom Node Components
const CustomNode = ({ data, label, status }: { data: any, label: string, status?: string }) => {
    let statusColor = "bg-zinc-200 border-zinc-400";
    if (status === "Running") statusColor = "bg-emerald-100 border-emerald-500 text-emerald-900";
    if (status === "Pending") statusColor = "bg-amber-100 border-amber-500 text-amber-900";
    if (status === "CrashLoopBackOff" || status === "Error") statusColor = "bg-red-100 border-red-500 text-red-900";

    return (
        <div className={`px-4 py-2 shadow-md rounded-md border-2 w-[150px] text-center font-bold text-sm ${statusColor}`}>
            <Handle type="target" position={Position.Left} className="w-3 h-3 !bg-zinc-400" />
            <div>{label}</div>
            {data.subLabel && <div className="text-xs font-normal opacity-80">{data.subLabel}</div>}
            <div className="text-[10px] mt-1 font-mono uppercase tracking-wider">{status || 'Unknown'}</div>
            <Handle type="source" position={Position.Right} className="w-3 h-3 !bg-zinc-400" />
        </div>
    );
};

// Node Types
const nodeTypes = {
    custom: (props: NodeProps) => <CustomNode {...props} {...props.data} />,
};

const initialEdges = [
    { id: 'e1-2', source: 'producer', target: 'kafka', animated: true },
    { id: 'e2-3', source: 'kafka', target: 'worker', animated: true },
    { id: 'e3-4', source: 'worker', target: 'triton', animated: true },
    { id: 'e4-5', source: 'triton', target: 'gpu', animated: true, style: { stroke: '#10b981', strokeWidth: 2 } },
    { id: 'e_scaler_kafka', source: 'scaler', target: 'kafka', animated: true, style: { strokeDasharray: '5,5' }, label: 'monitors' },
];

export function ArchitectureGraph({ pods, deployments }: { pods: any[], deployments: any[] }) {
    // Helper to find status
    const getStatus = (component: string) => {
        const pod = pods.find(p => p.component === component);
        if (pod) return pod.status;
        const dep = deployments.find(d => d.component === component);
        if (dep && dep.readyReplicas > 0) return "Running";
        if (dep && dep.replicas > 0) return "Pending";
        return "Stopped"; // or unknown
    };

    const getReplicas = (component: string) => {
        const dep = deployments.find(d => d.component === component);
        if (dep) return `${dep.readyReplicas}/${dep.replicas} ready`;
        return "";
    }

    const [nodes, setNodes, onNodesChange] = useNodesState([]);
    const [edges, setEdges, onEdgesChange] = useEdgesState(initialEdges);

    useEffect(() => {
        const producerStatus = getStatus('producer');
        const workerStatus = getStatus('kafka-worker');
        const tritonStatus = getStatus('triton'); // Pod name is triton-inference usually, label app.kubernetes.io/component=triton? No, helm chart values said component: triton?
        // Let's check status response structure
        // Actually triton pod has label app.kubernetes.io/name=triton-inference usually?
        // In this chart: app.kubernetes.io/component: triton (from template) -> yes.

        // Kafka is statefulset/strimzi
        const kafkaStatus = "Running"; // Hardcoded for now or fetch pod strimzi
        const scalerStatus = getStatus('scaler');

        // GPU is a Node?
        const gpuStatus = tritonStatus === "Running" ? "Active" : "Idle";


        const newNodes = [
            {
                id: 'scaler',
                type: 'custom',
                position: { x: 250, y: 0 },
                data: { label: 'KEDA Scaler', status: scalerStatus, subLabel: getReplicas('scaler') },
            },
            {
                id: 'producer',
                type: 'custom',
                position: { x: 0, y: 100 },
                data: { label: 'Producer', status: producerStatus, subLabel: getReplicas('producer') },
            },
            {
                id: 'kafka',
                type: 'custom',
                position: { x: 250, y: 100 },
                data: { label: 'Kafka', status: kafkaStatus }, // Hardcoded running for graph simplicity if no pod found in `pods` filter (since kafka is in 'kafka' namespace? No, default chart installs strimzi pods in kafka namespace maybe? Need to check status API)
            },
            {
                id: 'worker',
                type: 'custom',
                position: { x: 500, y: 100 },
                data: { label: 'Inference Worker', status: workerStatus, subLabel: getReplicas('kafka-worker') },
            },
            {
                id: 'triton',
                type: 'custom',
                position: { x: 750, y: 100 },
                data: { label: 'Triton Server', status: tritonStatus, subLabel: "GPU Inference" },
            },
            {
                id: 'gpu',
                type: 'custom',
                position: { x: 750, y: 250 },
                data: { label: 'NVIDIA T4', status: gpuStatus === "Active" ? "Running" : "Idle" },
            },
        ];
        setNodes(newNodes);
    }, [pods, deployments]);


    return (
        <div className="w-full h-[400px] border rounded-lg bg-zinc-50 dark:bg-zinc-900 shadow-inner">
            <ReactFlow
                nodes={nodes}
                edges={edges}
                nodeTypes={nodeTypes}
                fitView
                attributionPosition="bottom-right"
            >
                <Background gap={12} size={1} />
                <Controls />
            </ReactFlow>
        </div>
    );
}
