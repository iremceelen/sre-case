package main

import (
	"context"
	"fmt"
	"time"

	promapi "github.com/prometheus/client_golang/api"
	promv1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/apimachinery/pkg/util/rand"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

const (
	namespace      = "default"
	appLabel       = "test-app"
	errorThreshold = 10.0
	checkInterval  = 30 * time.Second
)

var lastRemediationTime time.Time

func main() {
	ctx := context.Background()

	config, err := rest.InClusterConfig()
	if err != nil {
		panic(err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		panic(err)
	}

	promClient, err := promapi.NewClient(promapi.Config{
		Address: "http://prometheus-kube-prometheus-prometheus.monitoring:9090",
	})
	if err != nil {
		panic(err)
	}

	promAPI := promv1.NewAPI(promClient)

	for {
		fmt.Println("----- health check started -----")

		errorValue, err := getErrorMetric(ctx, promAPI)
		if err != nil {
			fmt.Println("prometheus query error:", err)
		} else {
			fmt.Printf("Errors in last 5 minutes: %.0f\n", errorValue)

			if errorValue >= errorThreshold {

				if !lastRemediationTime.IsZero() &&
					time.Since(lastRemediationTime) < 5*time.Minute {

					remaining := 5*time.Minute - time.Since(lastRemediationTime)

					fmt.Printf(
						"Remediation cooldown active. Remaining: %.0f seconds\n",
						remaining.Seconds(),
					)

				} else {

					err := remediateTestAppPod(ctx, clientset)
					if err != nil {
						fmt.Println("pod remediation error:", err)
					} else {
						lastRemediationTime = time.Now()
					}
				}
			}
		}

		err = checkNodeHealthAndCreateEvent(ctx, clientset)
		if err != nil {
			fmt.Println("node health check error:", err)
		}

		fmt.Println("----- health check finished -----")
		time.Sleep(checkInterval)
	}
}

func getErrorMetric(ctx context.Context, promAPI promv1.API) (float64, error) {
	result, warnings, err := promAPI.Query(
		ctx,
		"increase(test_app_errors_total[5m])",
		time.Now(),
	)

	if len(warnings) > 0 {
		fmt.Println("prometheus warnings:", warnings)
	}

	if err != nil {
		return 0, err
	}

	vector, ok := result.(model.Vector)
	if !ok {
		return 0, fmt.Errorf("unexpected prometheus result type: %T", result)
	}

	if len(vector) == 0 {
		return 0, nil
	}

	return float64(vector[0].Value), nil
}

func remediateTestAppPod(ctx context.Context, clientset *kubernetes.Clientset) error {
	pods, err := clientset.CoreV1().
		Pods(namespace).
		List(ctx, metav1.ListOptions{
			LabelSelector: "app=" + appLabel,
		})

	if err != nil {
		return err
	}

	if len(pods.Items) == 0 {
		return fmt.Errorf("no pod found with label app=%s", appLabel)
	}

	pod := pods.Items[0]

	fmt.Printf("Auto-remediation triggered. Error count in last 5 minutes exceeded threshold %.0f\n", errorThreshold)
	fmt.Println("deleting unhealthy pod:", pod.Name)

	err = clientset.CoreV1().
		Pods(namespace).
		Delete(ctx, pod.Name, metav1.DeleteOptions{})

	if err != nil {
		return err
	}

	createRemediationEvent(ctx, clientset, pod.Name, "SpecificErrorDetected", "Pod deleted because SPECIFIC_ERROR metric exceeded threshold")

	return nil
}

func checkNodeHealthAndCreateEvent(ctx context.Context, clientset *kubernetes.Clientset) error {
	nodes, err := clientset.CoreV1().
		Nodes().
		List(ctx, metav1.ListOptions{})

	if err != nil {
		return err
	}

	for _, node := range nodes.Items {
		allocatableCPU := node.Status.Allocatable.Cpu()
		allocatableMemory := node.Status.Allocatable.Memory()

		if allocatableCPU == nil || allocatableMemory == nil {
			continue
		}

		cpuLimit := resource.MustParse("1")
		memoryLimit := resource.MustParse("1Gi")

		if allocatableCPU.Cmp(cpuLimit) <= 0 || allocatableMemory.Cmp(memoryLimit) <= 0 {
			message := fmt.Sprintf("Node %s is getting close to resource limits. Allocatable CPU: %s, Memory: %s",
				node.Name,
				allocatableCPU.String(),
				allocatableMemory.String(),
			)

			fmt.Println("node limit event queued:", message)

			createNodeLimitEvent(ctx, clientset, node.Name, message)
		}
	}

	return nil
}

func createRemediationEvent(ctx context.Context, clientset *kubernetes.Clientset, podName string, reason string, message string) {
	event := &corev1.Event{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "pod-remediation-" + rand.String(5),
			Namespace: namespace,
		},
		InvolvedObject: corev1.ObjectReference{
			Kind:      "Pod",
			Name:      podName,
			Namespace: namespace,
		},
		Reason:         reason,
		Message:        message,
		Type:           corev1.EventTypeWarning,
		FirstTimestamp: metav1.Now(),
		LastTimestamp:  metav1.Now(),
		Count:          1,
		Source: corev1.EventSource{
			Component: "health-controller",
		},
	}

	_, err := clientset.CoreV1().Events(namespace).Create(ctx, event, metav1.CreateOptions{})
	if err != nil {
		fmt.Println("failed to create remediation event:", err)
	}
}

func createNodeLimitEvent(ctx context.Context, clientset *kubernetes.Clientset, nodeName string, message string) {
	event := &corev1.Event{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "node-limit-" + rand.String(5),
			Namespace: namespace,
		},
		InvolvedObject: corev1.ObjectReference{
			Kind: "Node",
			Name: nodeName,
		},
		Reason:         "NodeGettingToLimits",
		Message:        message,
		Type:           corev1.EventTypeWarning,
		FirstTimestamp: metav1.Now(),
		LastTimestamp:  metav1.Now(),
		Count:          1,
		Source: corev1.EventSource{
			Component: "health-controller",
		},
	}

	_, err := clientset.CoreV1().Events(namespace).Create(ctx, event, metav1.CreateOptions{})
	if err != nil {
		fmt.Println("failed to create node limit event:", err)
	}
}

var _ = intstr.FromInt
