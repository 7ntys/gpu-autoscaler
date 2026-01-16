import { KubeConfig, CoreV1Api, AppsV1Api, CustomObjectsApi } from '@kubernetes/client-node';

const kc = new KubeConfig();
kc.loadFromDefault();

export const k8sCore = kc.makeApiClient(CoreV1Api);
export const k8sApps = kc.makeApiClient(AppsV1Api);
export const k8sCustom = kc.makeApiClient(CustomObjectsApi);
