package controller

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/yosekit/go-cawo/pkg/cawojob"
	"github.com/yosekit/go-cawo/pkg/orchestrator"
	"github.com/yosekit/go-cawo/pkg/scheduler"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/dynamic/dynamicinformer"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/util/workqueue"
)

// Controller реагирует на CAWOJob: планирует через scheduler, создаёт Pod в том же namespace.
type Controller struct {
	gvr            schema.GroupVersionResource
	dyn            dynamic.Interface
	dynamicFactory dynamicinformer.DynamicSharedInformerFactory
	informer       cache.SharedIndexInformer
	lister         cache.GenericLister
	queue          workqueue.RateLimitingInterface
	sched          *scheduler.Scheduler
	orch           *orchestrator.KubernetesOrchestrator
}

// New строит контроллер; watchNamespace — пустая строка означает все namespace.
func New(dyn dynamic.Interface, watchNamespace string, sched *scheduler.Scheduler, orch *orchestrator.KubernetesOrchestrator) (*Controller, error) {
	if dyn == nil || sched == nil || orch == nil {
		return nil, fmt.Errorf("controller: nil dependency")
	}
	gvr := schema.GroupVersionResource{Group: cawojob.Group, Version: cawojob.Version, Resource: cawojob.Resource}

	var factory dynamicinformer.DynamicSharedInformerFactory
	if strings.TrimSpace(watchNamespace) == "" {
		factory = dynamicinformer.NewDynamicSharedInformerFactory(dyn, 2*time.Minute)
	} else {
		factory = dynamicinformer.NewFilteredDynamicSharedInformerFactory(dyn, 2*time.Minute, watchNamespace, nil)
	}
	informer := factory.ForResource(gvr).Informer()
	lister := factory.ForResource(gvr).Lister()

	c := &Controller{
		gvr:            gvr,
		dyn:            dyn,
		dynamicFactory: factory,
		informer:       informer,
		lister:         lister,
		queue:          workqueue.NewRateLimitingQueue(workqueue.DefaultControllerRateLimiter()),
		sched:          sched,
		orch:           orch,
	}

	informer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc: func(obj interface{}) {
			c.enqueue(obj)
		},
		UpdateFunc: func(oldObj, newObj interface{}) {
			c.enqueue(newObj)
		},
	})

	return c, nil
}

func (c *Controller) enqueue(obj interface{}) {
	key, err := cache.MetaNamespaceKeyFunc(obj)
	if err != nil {
		return
	}
	c.queue.Add(key)
}

// Run запускает informer и workers до отмены ctx.
func (c *Controller) Run(ctx context.Context, workers int) {
	defer c.queue.ShutDown()

	c.dynamicFactory.Start(ctx.Done())
	if !cache.WaitForCacheSync(ctx.Done(), c.informer.HasSynced) {
		return
	}

	for i := 0; i < workers; i++ {
		go wait.UntilWithContext(ctx, c.runWorker, time.Second)
	}
	<-ctx.Done()
}

func (c *Controller) runWorker(ctx context.Context) {
	for c.processNextWorkItem(ctx) {
	}
}

func (c *Controller) processNextWorkItem(ctx context.Context) bool {
	item, shutdown := c.queue.Get()
	if shutdown {
		return false
	}
	defer c.queue.Done(item)
	key, ok := item.(string)
	if !ok {
		c.queue.Forget(item)
		return true
	}

	if err := c.reconcile(ctx, key); err != nil {
		c.queue.AddRateLimited(key)
		return true
	}
	c.queue.Forget(key)
	return true
}

func (c *Controller) reconcile(ctx context.Context, key string) error {
	ns, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return nil
	}

	obj, err := c.lister.ByNamespace(ns).Get(name)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil
		}
		return err
	}
	u, ok := obj.(*unstructured.Unstructured)
	if !ok {
		return fmt.Errorf("unexpected type %T", obj)
	}

	phase, _, _ := unstructured.NestedString(u.Object, "status", "phase")
	if phase == "Failed" {
		return nil
	}
	if phase == "Scheduled" {
		return nil
	}

	log.Printf("cawo-controller: reconcile %s/%s (phase=%q)", ns, name, phase)

	spec, err := cawojob.ParseSpec(u)
	if err != nil {
		log.Printf("cawo-controller: %s/%s parse spec: %v", ns, name, err)
		return c.writeStatus(ctx, ns, name, u.GetGeneration(), "Failed", statusPayload{Message: err.Error()})
	}

	job, err := spec.ToSchedulerJob(string(u.GetUID()))
	if err != nil {
		log.Printf("cawo-controller: %s/%s to scheduler job: %v", ns, name, err)
		return c.writeStatus(ctx, ns, name, u.GetGeneration(), "Failed", statusPayload{Message: err.Error()})
	}

	if err := c.sched.ScheduleJob(job); err != nil {
		log.Printf("cawo-controller: %s/%s ScheduleJob: %v", ns, name, err)
		return c.writeStatus(ctx, ns, name, u.GetGeneration(), "Failed", statusPayload{Message: err.Error()})
	}
	log.Printf("cawo-controller: %s/%s best region=%s (creating Pod if needed)", ns, name, job.ScheduledRegion)

	ctrl := true
	owners := []metav1.OwnerReference{
		{
			APIVersion:         "cawo.io/v1alpha1",
			Kind:               "CAWOJob",
			Name:               u.GetName(),
			UID:                u.GetUID(),
			Controller:         &ctrl,
			BlockOwnerDeletion: &ctrl,
		},
	}

	err = c.orch.CreatePod(ctx, ns, job, job.ScheduledRegion, owners)
	if err != nil && !apierrors.IsAlreadyExists(err) {
		log.Printf("cawo-controller: %s/%s CreatePod: %v", ns, name, err)
		return c.writeStatus(ctx, ns, name, u.GetGeneration(), "Failed", statusPayload{Message: err.Error()})
	}
	if err == nil {
		log.Printf("cawo-controller: %s/%s Pod created; if Pending, label nodes cawo.io/region=REGION or set env CAWO_K8S_RELAX_NODE_SELECTOR=true", ns, name)
	} else {
		log.Printf("cawo-controller: %s/%s Pod already exists", ns, name)
	}

	if err2 := c.writeStatus(ctx, ns, name, u.GetGeneration(), "Scheduled", statusPayload{
		Region:           job.ScheduledRegion,
		CarbonIntensity:  job.CarbonIntensity,
		EstimatedCO2:     job.EstimatedCO2KG,
	}); err2 != nil {
		log.Printf("cawo-controller: %s/%s update status: %v", ns, name, err2)
		return err2
	}
	return nil
}

type statusPayload struct {
	Region           string
	CarbonIntensity  float64
	EstimatedCO2     float64
	Message          string
}

func (c *Controller) writeStatus(ctx context.Context, ns, name string, generation int64, phase string, p statusPayload) error {
	ri := c.dyn.Resource(c.gvr).Namespace(ns)
	cur, err := ri.Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return err
	}

	st := map[string]interface{}{
		"phase":              phase,
		"observedGeneration": generation,
	}
	if p.Region != "" {
		st["scheduledRegion"] = p.Region
	}
	if phase == "Scheduled" || p.CarbonIntensity != 0 {
		st["carbonIntensity"] = p.CarbonIntensity
	}
	if phase == "Scheduled" || p.EstimatedCO2 != 0 {
		st["estimatedCO2"] = p.EstimatedCO2
	}
	if p.Message != "" {
		st["message"] = p.Message
	}

	if err := unstructured.SetNestedMap(cur.Object, st, "status"); err != nil {
		return err
	}
	_, err = ri.UpdateStatus(ctx, cur, metav1.UpdateOptions{})
	return err
}
