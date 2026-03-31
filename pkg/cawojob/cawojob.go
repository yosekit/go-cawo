package cawojob

import (
	"fmt"
	"time"

	"github.com/yosekit/go-cawo/pkg/scheduler"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
)

// GVR для dynamic client / informer.
const (
	Group    = "cawo.io"
	Version  = "v1alpha1"
	Resource = "cawojobs"
)

// Spec отражает spec CAWOJob (camelCase как в CRD YAML).
type Spec struct {
	Name            string            `json:"name"`
	Type            string            `json:"type"`
	Resources       ResourceSpec      `json:"resources"`
	DurationMinutes int               `json:"durationMinutes"`
	Constraints     *ConstraintSpec   `json:"constraints,omitempty"`
	ContainerImage  string            `json:"containerImage"`
	Command         []string          `json:"command,omitempty"`
	Environment     map[string]string `json:"environment,omitempty"`
}

type ResourceSpec struct {
	CPU    int `json:"cpu"`
	RamMB  int `json:"ramMB"`
	DiskMB int `json:"diskMB,omitempty"`
}

type ConstraintSpec struct {
	MaxCarbonIntensity *float64 `json:"maxCarbonIntensity,omitempty"`
	PreferredRegions   []string `json:"preferredRegions,omitempty"`
	ExcludedRegions    []string `json:"excludedRegions,omitempty"`
	MaxLatencyMS       *int     `json:"maxLatencyMS,omitempty"`
}

// ParseSpec извлекает spec из Unstructured CAWOJob.
func ParseSpec(u *unstructured.Unstructured) (*Spec, error) {
	if u == nil {
		return nil, fmt.Errorf("object is nil")
	}
	specObj, found, err := unstructured.NestedMap(u.Object, "spec")
	if err != nil {
		return nil, err
	}
	if !found || len(specObj) == 0 {
		return nil, fmt.Errorf("spec missing")
	}
	var spec Spec
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(specObj, &spec); err != nil {
		return nil, fmt.Errorf("parse spec: %w", err)
	}
	return &spec, nil
}

// ToSchedulerJob маппит CAWOJob spec во внутреннюю модель. uid — metadata.uid CR (стабильный id задачи).
func (s *Spec) ToSchedulerJob(uid string) (*scheduler.Job, error) {
	if s == nil {
		return nil, fmt.Errorf("spec is nil")
	}
	t := scheduler.JobType(s.Type)
	if t != scheduler.JobTypeBatch && t != scheduler.JobTypeRealTime {
		return nil, fmt.Errorf("unsupported job type: %q", s.Type)
	}
	j := &scheduler.Job{
		ID:              uid,
		Name:            s.Name,
		Type:            t,
		Status:          scheduler.JobStatusPending,
		Resources:       scheduler.Resources{CPU: s.Resources.CPU, RAMMB: s.Resources.RamMB, DiskMB: s.Resources.DiskMB},
		DurationMinutes: s.DurationMinutes,
		ContainerImage:  s.ContainerImage,
		Command:         append([]string(nil), s.Command...),
		Environment:     map[string]string{},
		Volumes:         map[string]string{},
		Metadata:        map[string]interface{}{},
		CreatedAt:       time.Now(),
	}
	if len(s.Environment) > 0 {
		for k, v := range s.Environment {
			j.Environment[k] = v
		}
	}
	if s.Constraints != nil {
		j.Constraints = &scheduler.Constraints{
			MaxCarbonIntensity: s.Constraints.MaxCarbonIntensity,
			PreferredRegions:   append([]string(nil), s.Constraints.PreferredRegions...),
			ExcludedRegions:    append([]string(nil), s.Constraints.ExcludedRegions...),
			MaxLatencyMS:       s.Constraints.MaxLatencyMS,
		}
	}
	return j, nil
}
