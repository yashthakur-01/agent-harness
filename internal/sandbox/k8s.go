package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/remotecommand"
	executil "k8s.io/client-go/util/exec"
)

type K8sSandbox struct {
	cfg       Config
	namespace string
	podName   string
	clientset *kubernetes.Clientset
	restCfg   *rest.Config
}

func NewK8sSandbox(cfg Config) (*K8sSandbox, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("get home dir: %w", err)
	}

	// Read ~/.kube/config (created automatically by `kind create cluster`)
	kubeconfig := filepath.Join(home, ".kube", "config")
	restCfg, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("load kubeconfig: %w", err)
	}

	clientset, err := kubernetes.NewForConfig(restCfg)
	if err != nil {
		return nil, fmt.Errorf("create k8s client: %w", err)
	}

	return &K8sSandbox{
		cfg:       cfg,
		namespace: "default",
		clientset: clientset,
		restCfg:   restCfg,
	}, nil
}

func (k *K8sSandbox) Create(ctx context.Context) error {
	podName := fmt.Sprintf("sandbox-%d", time.Now().UnixNano())

	container := corev1.Container{
		Name:    "sandbox",
		Image:   k.cfg.Image,
		Command: []string{"sleep", "infinity"},
	}

	if k.cfg.MemoryMB > 0 {
		container.Resources = corev1.ResourceRequirements{
			Limits: corev1.ResourceList{
				corev1.ResourceMemory: resource.MustParse(fmt.Sprintf("%dMi", k.cfg.MemoryMB)),
			},
		}
	}

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName,
			Namespace: k.namespace,
		},
		Spec: corev1.PodSpec{
			RestartPolicy: corev1.RestartPolicyNever,
			Containers:    []corev1.Container{container},
		},
	}

	if _, err := k.clientset.CoreV1().Pods(k.namespace).Create(ctx, pod, metav1.CreateOptions{}); err != nil {
		return fmt.Errorf("create pod: %w", err)
	}
	k.podName = podName

	// Unlike `docker run`, K8s Pods take a moment to schedule & pull the image.
	// Poll until the Pod phase becomes Running.
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		p, err := k.clientset.CoreV1().Pods(k.namespace).Get(ctx, k.podName, metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("get pod status: %w", err)
		}
		if p.Status.Phase == corev1.PodRunning {
			return nil
		}
		if p.Status.Phase == corev1.PodFailed || p.Status.Phase == corev1.PodSucceeded {
			return fmt.Errorf("pod exited early with phase: %s", p.Status.Phase)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (k *K8sSandbox) Exec(ctx context.Context, command []string) (ExecResult, error) {
	if k.podName == "" {
		return ExecResult{}, errors.New("sandbox pod not created yet")
	}

	req := k.clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(k.podName).
		Namespace(k.namespace).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: "sandbox",
			Command:   command,
			Stdout:    true,
			Stderr:    true,
		}, scheme.ParameterCodec)

	executor, err := remotecommand.NewSPDYExecutor(k.restCfg, "POST", req.URL())
	if err != nil {
		return ExecResult{}, fmt.Errorf("create executor: %w", err)
	}

	var stdout, stderr bytes.Buffer
	err = executor.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdout: &stdout,
		Stderr: &stderr,
	})

	result := ExecResult{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if err != nil {
		var exitErr executil.CodeExitError
		if errors.As(err, &exitErr) {
			result.ExitCode = exitErr.ExitStatus()
			return result, nil
		}
		return result, fmt.Errorf("k8s exec failed: %w", err)
	}

	return result, nil
}

func (k *K8sSandbox) Destroy(ctx context.Context) error {
	if k.podName == "" {
		return nil
	}

	// GracePeriodSeconds=0 deletes immediately instead of waiting 30s for `sleep infinity`
	grace := int64(0)
	err := k.clientset.CoreV1().Pods(k.namespace).Delete(ctx, k.podName, metav1.DeleteOptions{
		GracePeriodSeconds: &grace,
	})
	if err != nil {
		return fmt.Errorf("delete pod: %w", err)
	}

	k.podName = ""
	return nil
}
