package api

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/yosekit/go-cawo/pkg/scheduler"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const cawoAppJobIDAnnotation = "cawo.io/app-job-id"

// cawoMetadataNameForAppJobId возвращает стабильное metadata.name CAWOJob, связанный с app job UUID.
func cawoMetadataNameForAppJobId(jobID string) string {
	hex := strings.ReplaceAll(jobID, "-", "")
	if len(hex) < 8 {
		hex = hex + "00000000"
	}
	hex = strings.ToLower(hex[:8])
	return "cawo-" + hex
}

func appJobToCAWOJobSpecDTO(job *scheduler.Job) *CAWOJobSpecDTO {
	if job == nil {
		return nil
	}
	spec := &CAWOJobSpecDTO{
		Name:            job.Name,
		Type:            string(job.Type),
		DurationMinutes: job.DurationMinutes,
		ContainerImage:  strings.TrimSpace(job.ContainerImage),
		Resources: CAWOJobSpecResourcesDTO{
			CPU:    job.Resources.CPU,
			RamMB:  job.Resources.RAMMB,
			DiskMB: job.Resources.DiskMB,
		},
	}
	if spec.ContainerImage == "" {
		spec.ContainerImage = "busybox:1.36"
	}
	if len(job.Command) > 0 {
		spec.Command = append([]string(nil), job.Command...)
	} else {
		spec.Command = []string{
			"sh", "-c",
			fmt.Sprintf("echo cawo && sleep %d", max(30, job.DurationMinutes*60)),
		}
	}
	if len(job.Environment) > 0 {
		spec.Environment = job.Environment
	}
	if job.Constraints != nil {
		c := &CAWOJobSpecConstraintsDTO{
			MaxCarbonIntensity: job.Constraints.MaxCarbonIntensity,
			PreferredRegions:   append([]string(nil), job.Constraints.PreferredRegions...),
			ExcludedRegions:    append([]string(nil), job.Constraints.ExcludedRegions...),
			MaxLatencyMS:       job.Constraints.MaxLatencyMS,
		}
		if c.MaxCarbonIntensity != nil || len(c.PreferredRegions) > 0 || len(c.ExcludedRegions) > 0 || c.MaxLatencyMS != nil {
			spec.Constraints = c
		}
	}
	return spec
}

// createCAWOJobForApp создаёт CAWOJob, если h.k8s != nil. Иначе (K8s выключен / клиент не поднят) — ("", nil).
func (h *Handler) createCAWOJobForApp(ctx context.Context, job *scheduler.Job) (metadataName string, err error) {
	if h == nil || h.k8s == nil || job == nil {
		return "", nil
	}
	name := cawoMetadataNameForAppJobId(job.ID)
	spec := appJobToCAWOJobSpecDTO(job)
	if spec == nil {
		return "", fmt.Errorf("CAWO spec from app job: nil")
	}
	obj := buildCAWOJobUnstructured(h.k8s.DefaultNS, name, spec, map[string]string{
		cawoAppJobIDAnnotation: job.ID,
	})
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	_, err = h.k8s.Dyn.Resource(h.k8s.GVR).Namespace(h.k8s.DefaultNS).Create(cctx, obj, metav1.CreateOptions{})
	if err != nil {
		log.Printf("cawo: CAWOJob Create error name=%s appJobId=%s: %v", name, job.ID, err)
		return "", err
	}
	log.Printf("cawo: CAWOJob created name=%s appJobId=%s ns=%s (waiting for cawo-controller to reconcile)", name, job.ID, h.k8s.DefaultNS)
	return name, nil
}

// deleteCAWOJobForApp удаляет связанный CAWOJob, если h.k8s != nil. Иначе no-op.
func (h *Handler) deleteCAWOJobForApp(ctx context.Context, jobID string) error {
	if h == nil || h.k8s == nil {
		return nil
	}
	name := cawoMetadataNameForAppJobId(jobID)
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	err := h.k8s.Dyn.Resource(h.k8s.GVR).Namespace(h.k8s.DefaultNS).Delete(cctx, name, metav1.DeleteOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}
	return nil
}
