/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package controller defines the Example controller.
package controller

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	appsv1alpha1 "github.com/aepifanov/example-operator/api/v1alpha1"
)

// ExampleReconciler reconciles a Example object
type ExampleReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=apps.example.com,resources=examples,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.example.com,resources=examples/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps.example.com,resources=examples/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=pods,verbs=get;list;watch

// SetupWithManager sets up the controller with the Manager.
func (r *ExampleReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1alpha1.Example{}, builder.WithPredicates(
			DebugPredicate{},
			predicate.GenerationChangedPredicate{},
			DebugPredicate{})).
		Named("example").
		Owns(&appsv1.Deployment{}, builder.WithPredicates(
			DebugPredicate{})).
		Complete(r)
}

// Reconcile is part of the main kubernetes reconciliation loop for Example objects.
func (r *ExampleReconciler) Reconcile(
	ctx context.Context,
	req ctrl.Request,
) (result ctrl.Result, reconcileErr error) {
	lg := logf.FromContext(ctx)

	lg.V(1).Info("Reconcile start", "req", req)

	defer func() {
		lg.V(1).Info("Reconcile finished", "req", req, "result", result, "err", reconcileErr)
	}()

	example := &appsv1alpha1.Example{}
	if err := r.Get(ctx, req.NamespacedName, example); err != nil {
		if client.IgnoreNotFound(err) == nil {
			lg.V(1).Info("Resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		lg.V(1).Error(err, "Failed to get Example")
		return ctrl.Result{}, err
	}

	// Check if the object is being deleted
	if !example.DeletionTimestamp.IsZero() {
		lg.V(1).Info("Example is being deleted. Skipping reconciliation.")
		return ctrl.Result{}, nil
	}

	var currentDeployment *appsv1.Deployment
	defer func() {
		err := r.updateStatus(ctx, example, currentDeployment, reconcileErr)
		if reconcileErr == nil && err != nil {
			reconcileErr = err
		}
	}()

	// Check and update if the deployment already exists, if not create a new one
	if err := r.applyAppDeployment(ctx, example); err != nil {
		return ctrl.Result{}, err
	}

	app := &appsv1.Deployment{}
	if err := r.Get(ctx, req.NamespacedName, app); err != nil {
		return ctrl.Result{}, err
	}
	currentDeployment = app

	return ctrl.Result{}, nil
}

func (r *ExampleReconciler) applyAppDeployment(
	ctx context.Context,
	example *appsv1alpha1.Example,
) error {
	// Define a new deployment
	app, err := r.genAppDeployment(example)
	if err != nil {
		return err
	}
	applyOpts := []client.PatchOption{
		client.ForceOwnership,
		client.FieldOwner("ExampleController"),
	}
	return r.Patch(ctx, app, client.Apply, applyOpts...)
}

func (r *ExampleReconciler) genAppDeployment(
	example *appsv1alpha1.Example,
) (*appsv1.Deployment, error) {
	labels := map[string]string{
		"app.kubernetes.io/name":       example.Name,
		"app.kubernetes.io/managed-by": "example-operator",
	}

	app := &appsv1.Deployment{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "apps/v1",
			Kind:       "Deployment",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      example.Name,
			Namespace: example.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: int32Ptr(*example.Spec.Replicas),
			Selector: &metav1.LabelSelector{
				MatchLabels: labels,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: corev1.PodSpec{
					SecurityContext: &corev1.PodSecurityContext{
						RunAsNonRoot: &[]bool{true}[0],
						SeccompProfile: &corev1.SeccompProfile{
							Type: corev1.SeccompProfileTypeRuntimeDefault,
						},
					},
					Containers: []corev1.Container{{
						Image: example.Spec.Image,
						Name:  "app",
						SecurityContext: &corev1.SecurityContext{
							AllowPrivilegeEscalation: &[]bool{false}[0],
							Capabilities: &corev1.Capabilities{
								Drop: []corev1.Capability{
									"ALL",
								},
							},
						},
					}},
				},
			},
		},
	}

	if err := ctrl.SetControllerReference(example, app, r.Scheme); err != nil {
		return nil, err
	}

	return app, nil
}

func (r *ExampleReconciler) updateStatus(
	ctx context.Context,
	example *appsv1alpha1.Example,
	app *appsv1.Deployment,
	reconcileErr error,
) error {
	lg := logf.FromContext(ctx)

	cond := metav1.Condition{
		Type:               "Ready",
		Status:             metav1.ConditionTrue,
		Reason:             "Available",
		Message:            "Deployment is ready",
		ObservedGeneration: example.Generation,
	}

	if reconcileErr != nil {
		cond.Status = metav1.ConditionFalse
		cond.Reason = "ReconciliationFailed"
		cond.Message = reconcileErr.Error()
	} else if app == nil {
		cond.Status = metav1.ConditionFalse
		cond.Reason = "DeploymentMissing"
		cond.Message = "Deployment object not found"
	} else {
		desiredReplicas := int32(1)
		if example.Spec.Replicas != nil {
			desiredReplicas = *example.Spec.Replicas
		}

		if app.Status.AvailableReplicas != desiredReplicas {
			cond.Status = metav1.ConditionFalse
			cond.Reason = "Progressing"
			cond.Message = fmt.Sprintf("Waiting for replicas. Available: %d, Desired: %d",
				app.Status.AvailableReplicas, desiredReplicas)
		}

		example.Status.AvailableReplicas = app.Status.AvailableReplicas
	}

	meta.SetStatusCondition(&example.Status.Conditions, cond)

	example.Status.ObservedGeneration = example.Generation

	if err := r.Status().Update(ctx, example); err != nil {
		lg.V(1).Error(err, "Failed to update status")
		return err
	}

	return nil
}

func int32Ptr(i int32) *int32 { return &i }
