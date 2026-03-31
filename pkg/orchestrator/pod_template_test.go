package orchestrator

import (
	"strings"
	"testing"

	"github.com/yosekit/go-cawo/pkg/scheduler"
)

func TestCreateJobPod(t *testing.T) {
	job := scheduler.NewJob("test", scheduler.JobTypeBatch, scheduler.Resources{CPU: 1, RAMMB: 512}, 10)
	job.ContainerImage = "busybox:latest"
	job.MarkScheduled("eu-north", 42.5)

	pod, err := CreateJobPod(job, job.ScheduledRegion, "cawo", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(pod.Name, "cawo-job-") {
		t.Fatalf("name: %q", pod.Name)
	}
	if pod.Namespace != "cawo" {
		t.Fatalf("namespace: %q", pod.Namespace)
	}
	if got := pod.Spec.NodeSelector[RegionNodeLabel]; got != "eu-north" {
		t.Fatalf("node selector region: %q", got)
	}
	if len(pod.Spec.Tolerations) != 1 || pod.Spec.Tolerations[0].Value != "eu-north" {
		t.Fatalf("tolerations: %+v", pod.Spec.Tolerations)
	}
	if pod.Spec.Containers[0].Image != "busybox:latest" {
		t.Fatalf("image: %q", pod.Spec.Containers[0].Image)
	}
}

func TestCreateJobPod_errors(t *testing.T) {
	_, err := CreateJobPod(nil, "r", "ns", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	j := scheduler.NewJob("x", scheduler.JobTypeBatch, scheduler.Resources{}, 1)
	_, err = CreateJobPod(j, "r", "ns", nil)
	if err == nil {
		t.Fatal("expected error without image")
	}
}
