package pods

import (
	corev1 "k8s.io/api/core/v1"
)

func transformPodsToPodInfo(pods *corev1.PodList) []PodInfo {
	result := make([]PodInfo, len(pods.Items))
	for i := range pods.Items {
		pod := pods.Items[i]
		podInfo := PodInfo{
			Name:      pod.Name,
			Namespace: pod.Namespace,
			Phase:     string(pod.Status.Phase),
			Node:      pod.Spec.NodeName,
		}
		result[i] = podInfo
	}
	return result
}

func getPodContainersNames(pod *corev1.Pod) []string {
	result := make([]string, len(pod.Spec.Containers))

	for i, container := range pod.Spec.Containers {
		result[i] = container.Name
	}

	return result
}
