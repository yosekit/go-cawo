package api

import (
	"testing"

	"github.com/yosekit/go-cawo/pkg/scheduler"
)

func TestDemoLimits_ValidateCreateJob(t *testing.T) {
	d := DemoLimits{Enabled: true}

	req := &CreateJobRequest{
		Name:            "stress-demo",
		Type:            scheduler.JobTypeBatch,
		Resources:       scheduler.Resources{CPU: 2, RAMMB: 512, DiskMB: 0},
		DurationMinutes: 5,
		ContainerImage:  "polinux/stress",
		ContainerCommand: []string{"stress", "--cpu", "2", "--timeout", "300s"},
	}
	if err := d.ValidateCreateJob(req, 0); err != nil {
		t.Fatalf("expected ok: %v", err)
	}

	req.Resources.CPU = 8
	if err := d.ValidateCreateJob(req, 0); err == nil {
		t.Fatal("expected cpu limit error")
	}
	req.Resources.CPU = 2

	req.ContainerImage = "alpine:latest"
	if err := d.ValidateCreateJob(req, 0); err == nil {
		t.Fatal("expected image allowlist error")
	}

	req.ContainerImage = "busybox:1.36"
	req.ContainerCommand = []string{"sh", "-c", "rm -rf /"}
	if err := d.ValidateCreateJob(req, 0); err == nil {
		t.Fatal("expected busybox command restriction")
	}
}

func TestDemoLimits_Disabled(t *testing.T) {
	d := DemoLimits{Enabled: false}
	req := &CreateJobRequest{
		Name:            "x",
		Type:            scheduler.JobTypeBatch,
		Resources:       scheduler.Resources{CPU: 100, RAMMB: 99999, DiskMB: 0},
		DurationMinutes: 999,
		ContainerImage:  "alpine",
	}
	if err := d.ValidateCreateJob(req, 100); err != nil {
		t.Fatalf("disabled should skip: %v", err)
	}
}
