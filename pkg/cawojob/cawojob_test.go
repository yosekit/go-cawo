package cawojob

import (
	"encoding/json"
	"testing"

	"github.com/yosekit/go-cawo/pkg/scheduler"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

func TestParseSpecAndToSchedulerJob(t *testing.T) {
	// Числа в JSON-compatible виде (float64), как отдаёт API-сервер.
	raw := []byte(`{
		"spec": {
			"name": "n",
			"type": "batch",
			"durationMinutes": 5,
			"containerImage": "busybox",
			"resources": { "cpu": 1, "ramMB": 128 },
			"constraints": { "preferredRegions": ["DE"] }
		}
	}`)
	var u unstructured.Unstructured
	if err := json.Unmarshal(raw, &u.Object); err != nil {
		t.Fatal(err)
	}
	spec, err := ParseSpec(&u)
	if err != nil {
		t.Fatal(err)
	}
	job, err := spec.ToSchedulerJob("abc-def-uid")
	if err != nil {
		t.Fatal(err)
	}
	if job.ID != "abc-def-uid" || job.Type != scheduler.JobTypeBatch {
		t.Fatalf("%+v", job)
	}
	if job.Constraints == nil || len(job.Constraints.PreferredRegions) != 1 || job.Constraints.PreferredRegions[0] != "DE" {
		t.Fatalf("constraints: %+v", job.Constraints)
	}
}
