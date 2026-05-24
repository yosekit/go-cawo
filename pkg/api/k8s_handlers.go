package api

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yosekit/go-cawo/pkg/orchestrator"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
)

type K8sHandler struct {
	rt             *K8sRuntime
	demoLimits     DemoLimits
	activeJobCount func() int
}

func NewK8sHandler(rt *K8sRuntime, demo DemoLimits, activeJobCount func() int) *K8sHandler {
	return &K8sHandler{rt: rt, demoLimits: demo, activeJobCount: activeJobCount}
}

// K8sRegistration передаётся в RegisterK8sAPI: при Desired и без Runtime (ошибка инициализации) доступен только /meta с текстом ошибки.
type K8sRegistration struct {
	Desired        bool
	Namespace      string
	Runtime        *K8sRuntime
	InitError      error
	DemoLimits     DemoLimits
	ActiveJobCount func() int
}

// RegisterK8sAPI регистрирует /api/v1/k8s/*.
func RegisterK8sAPI(r *gin.RouterGroup, reg K8sRegistration) {
	g := r.Group("/k8s")
	if !reg.Desired {
		g.GET("/meta", func(c *gin.Context) {
			c.JSON(http.StatusOK, K8sMetaResponse{Enabled: false})
		})
		return
	}
	if reg.Runtime == nil {
		g.GET("/meta", func(c *gin.Context) {
			msg := ""
			if reg.InitError != nil {
				msg = reg.InitError.Error()
			}
			c.JSON(http.StatusOK, K8sMetaResponse{
				Enabled:   true,
				Namespace: reg.Namespace,
				Connected: false,
				Error:     msg,
			})
		})
		return
	}
	h := NewK8sHandler(reg.Runtime, reg.DemoLimits, reg.ActiveJobCount)
	g.GET("/meta", h.Meta)
	g.GET("/cawojobs", h.ListCAWOJobs)
	g.GET("/cawojobs/:name", h.GetCAWOJob)
	g.POST("/cawojobs", h.CreateCAWOJob)
	g.DELETE("/cawojobs/:name", h.DeleteCAWOJob)
	g.GET("/pods", h.ListPods)
	g.GET("/pods/:name/logs", h.PodLogs)
}

func (h *K8sHandler) ns(c *gin.Context) string {
	q := strings.TrimSpace(c.Query("namespace"))
	if q != "" {
		return q
	}
	return h.rt.DefaultNS
}

func (h *K8sHandler) Meta(c *gin.Context) {
	ctx := c.Request.Context()
	cctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	var gitVer string
	if v, err := h.rt.Client.Discovery().ServerVersion(); err == nil {
		gitVer = v.GitVersion
	}
	_, listErr := h.rt.Dyn.Resource(h.rt.GVR).Namespace(h.rt.DefaultNS).List(cctx, metav1.ListOptions{Limit: 1})
	resp := K8sMetaResponse{
		Enabled:         true,
		Namespace:       h.rt.DefaultNS,
		ClusterVersion:  gitVer,
		Connected:       listErr == nil,
	}
	if listErr != nil {
		resp.Error = listErr.Error()
	}
	c.JSON(http.StatusOK, resp)
}

func (h *K8sHandler) ListCAWOJobs(c *gin.Context) {
	ctx := c.Request.Context()
	ns := h.ns(c)
	list, err := h.rt.Dyn.Resource(h.rt.GVR).Namespace(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusBadGateway, ErrorResponse{Error: "k8s_list_failed", Message: err.Error()})
		return
	}
	out := make([]CAWOJobSummaryDTO, 0, len(list.Items))
	for _, item := range list.Items {
		out = append(out, summarizeCAWOJob(&item))
	}
	c.JSON(http.StatusOK, gin.H{"namespace": ns, "items": out})
}

func (h *K8sHandler) GetCAWOJob(c *gin.Context) {
	ctx := c.Request.Context()
	ns := h.ns(c)
	name := c.Param("name")
	obj, err := h.rt.Dyn.Resource(h.rt.GVR).Namespace(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "not_found", Message: name})
			return
		}
		c.JSON(http.StatusBadGateway, ErrorResponse{Error: "k8s_get_failed", Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, detailCAWOJob(obj))
}

func (h *K8sHandler) CreateCAWOJob(c *gin.Context) {
	ctx := c.Request.Context()
	ns := h.ns(c)
	var req CreateCAWOJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid_request", Message: err.Error()})
		return
	}
	name := strings.TrimSpace(req.MetadataName)
	if name == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid_request", Message: "metadata_name is required"})
		return
	}
	active := 0
	if h.activeJobCount != nil {
		active = h.activeJobCount()
	}
	if err := h.demoLimits.ValidateCAWOJobSpec(&req.Spec, active); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "demo_limit_exceeded", Message: err.Error()})
		return
	}
	obj := buildCAWOJobUnstructured(ns, name, &req.Spec, nil)
	created, err := h.rt.Dyn.Resource(h.rt.GVR).Namespace(ns).Create(ctx, obj, metav1.CreateOptions{})
	if err != nil {
		if apierrors.IsAlreadyExists(err) {
			c.JSON(http.StatusConflict, ErrorResponse{Error: "already_exists", Message: name})
			return
		}
		c.JSON(http.StatusBadGateway, ErrorResponse{Error: "k8s_create_failed", Message: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, summarizeCAWOJob(created))
}

func (h *K8sHandler) DeleteCAWOJob(c *gin.Context) {
	ctx := c.Request.Context()
	ns := h.ns(c)
	name := c.Param("name")
	err := h.rt.Dyn.Resource(h.rt.GVR).Namespace(ns).Delete(ctx, name, metav1.DeleteOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "not_found", Message: name})
			return
		}
		c.JSON(http.StatusBadGateway, ErrorResponse{Error: "k8s_delete_failed", Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": name, "namespace": ns})
}

func (h *K8sHandler) ListPods(c *gin.Context) {
	ctx := c.Request.Context()
	ns := h.ns(c)
	list, err := h.rt.Client.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{
		LabelSelector: orchestrator.LabelApp + "=cawo",
	})
	if err != nil {
		c.JSON(http.StatusBadGateway, ErrorResponse{Error: "k8s_list_pods_failed", Message: err.Error()})
		return
	}
	items := make([]PodSummaryDTO, 0, len(list.Items))
	for i := range list.Items {
		items = append(items, summarizePod(&list.Items[i]))
	}
	c.JSON(http.StatusOK, gin.H{"namespace": ns, "items": items})
}

func (h *K8sHandler) PodLogs(c *gin.Context) {
	ctx := c.Request.Context()
	ns := h.ns(c)
	name := c.Param("name")
	tail := int64(500)
	if v := c.Query("tail"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 && n <= 100000 {
			tail = n
		}
	}
	req := h.rt.Client.CoreV1().Pods(ns).GetLogs(name, &corev1.PodLogOptions{
		Container: "job",
		TailLines: &tail,
	})
	stream, err := req.Stream(ctx)
	if err != nil {
		c.JSON(http.StatusBadGateway, ErrorResponse{Error: "k8s_logs_failed", Message: err.Error()})
		return
	}
	defer stream.Close()
	b, err := io.ReadAll(stream)
	if err != nil {
		c.JSON(http.StatusBadGateway, ErrorResponse{Error: "read_logs_failed", Message: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"namespace": ns, "pod": name, "container": "job", "log": string(b)})
}

func summarizeCAWOJob(u *unstructured.Unstructured) CAWOJobSummaryDTO {
	uid := string(u.GetUID())
	phase, _, _ := unstructured.NestedString(u.Object, "status", "phase")
	region, _, _ := unstructured.NestedString(u.Object, "status", "scheduledRegion")
	msg, _, _ := unstructured.NestedString(u.Object, "status", "message")
	specName, _, _ := unstructured.NestedString(u.Object, "spec", "name")
	img, _, _ := unstructured.NestedString(u.Object, "spec", "containerImage")
	jt, _, _ := unstructured.NestedString(u.Object, "spec", "type")
	appJobID := ""
	if ann := u.GetAnnotations(); ann != nil {
		appJobID = ann[cawoAppJobIDAnnotation]
	}
	return CAWOJobSummaryDTO{
		Namespace:       u.GetNamespace(),
		Name:            u.GetName(),
		UID:             uid,
		Generation:      u.GetGeneration(),
		Phase:           phase,
		ScheduledRegion: region,
		Message:         msg,
		SpecName:        specName,
		ContainerImage:  img,
		Type:            jt,
		PodName:         orchestrator.JobPodName(uid),
		AppJobID:        appJobID,
	}
}

func detailCAWOJob(u *unstructured.Unstructured) gin.H {
	raw := summarizeCAWOJob(u)
	ci, _, _ := unstructured.NestedFloat64(u.Object, "status", "carbonIntensity")
	co2, _, _ := unstructured.NestedFloat64(u.Object, "status", "estimatedCO2")
	obs, _, _ := unstructured.NestedInt64(u.Object, "status", "observedGeneration")
	spec, _, _ := unstructured.NestedMap(u.Object, "spec")
	status, _, _ := unstructured.NestedMap(u.Object, "status")
	return gin.H{
		"summary":             raw,
		"spec":                spec,
		"status":              status,
		"carbon_intensity":    ci,
		"estimated_co2":       co2,
		"observed_generation": obs,
	}
}

func buildCAWOJobUnstructured(ns, metaName string, spec *CAWOJobSpecDTO, extraAnnotations map[string]string) *unstructured.Unstructured {
	md := map[string]interface{}{
		"name":      metaName,
		"namespace": ns,
	}
	if len(extraAnnotations) > 0 {
		ann := make(map[string]interface{}, len(extraAnnotations))
		for k, v := range extraAnnotations {
			ann[k] = v
		}
		md["annotations"] = ann
	}
	m := map[string]interface{}{
		"apiVersion": "cawo.io/v1alpha1",
		"kind":       "CAWOJob",
		"metadata":   md,
		"spec":       spec.toMap(),
	}
	return &unstructured.Unstructured{Object: m}
}

func (s *CAWOJobSpecDTO) toMap() map[string]interface{} {
	if s == nil {
		return map[string]interface{}{}
	}
	res := map[string]interface{}{
		"name":            s.Name,
		"type":            s.Type,
		"durationMinutes": s.DurationMinutes,
		"containerImage":  s.ContainerImage,
		"resources": map[string]interface{}{
			"cpu":   s.Resources.CPU,
			"ramMB": s.Resources.RamMB,
		},
	}
	if s.Resources.DiskMB > 0 {
		res["resources"].(map[string]interface{})["diskMB"] = s.Resources.DiskMB
	}
	if s.Command != nil {
		res["command"] = s.Command
	}
	if len(s.Environment) > 0 {
		res["environment"] = s.Environment
	}
	if s.Constraints != nil {
		c := map[string]interface{}{}
		if s.Constraints.MaxCarbonIntensity != nil {
			c["maxCarbonIntensity"] = *s.Constraints.MaxCarbonIntensity
		}
		if len(s.Constraints.PreferredRegions) > 0 {
			c["preferredRegions"] = toIfaceSlice(s.Constraints.PreferredRegions)
		}
		if len(s.Constraints.ExcludedRegions) > 0 {
			c["excludedRegions"] = toIfaceSlice(s.Constraints.ExcludedRegions)
		}
		if s.Constraints.MaxLatencyMS != nil {
			c["maxLatencyMS"] = *s.Constraints.MaxLatencyMS
		}
		if len(c) > 0 {
			res["constraints"] = c
		}
	}
	return res
}

func toIfaceSlice(s []string) []interface{} {
	out := make([]interface{}, len(s))
	for i, x := range s {
		out[i] = x
	}
	return out
}

func summarizePod(p *corev1.Pod) PodSummaryDTO {
	region := ""
	if p.Labels != nil {
		region = p.Labels[orchestrator.LabelCawoRegion]
	}
	jobID := ""
	if p.Labels != nil {
		jobID = p.Labels[orchestrator.LabelJobID]
	}
	img := ""
	if len(p.Spec.Containers) > 0 {
		img = p.Spec.Containers[0].Image
	}
	return PodSummaryDTO{
		Namespace:       p.Namespace,
		Name:            p.Name,
		Phase:           string(p.Status.Phase),
		PodIP:           p.Status.PodIP,
		Region:          region,
		JobID:           jobID,
		ContainerImage:  img,
		Started:         formatTimePtr(p.Status.StartTime),
	}
}

func formatTimePtr(t *metav1.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02T15:04:05Z07:00")
}
