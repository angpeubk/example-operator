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

package v1alpha1

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"
)

// log is for logging in this package.
var examplelog = logf.Log.WithName("example-resource")

// SetupWebhookWithManager will setup the manager to manage the webhooks
func (r *Example) SetupWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).
		For(r).
		Complete()
}

// TODO(user): EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!

// +kubebuilder:webhook:path=/validate-apps-example-com-v1alpha1-example,mutating=false,failurePolicy=fail,sideEffects=None,groups=apps.example.com,resources=examples,verbs=create;update,versions=v1alpha1,name=vexample.kb.io,admissionReviewVersions=v1

var _ webhook.CustomValidator = &Example{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Example) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	e, ok := obj.(*Example)
	if !ok {
		return nil, fmt.Errorf("expected Example object but got %T", obj)
	}
	examplelog.Info("validate create", "name", e.Name)

	return e.validateExample()
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Example) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	e, ok := newObj.(*Example)
	if !ok {
		return nil, fmt.Errorf("expected Example object but got %T", newObj)
	}
	examplelog.Info("validate update", "name", e.Name)

	return e.validateExample()
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type
func (r *Example) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	e, ok := obj.(*Example)
	if !ok {
		return nil, fmt.Errorf("expected Example object but got %T", obj)
	}
	examplelog.Info("validate delete", "name", e.Name)

	// TODO(user): fill in your validation logic upon object deletion.
	return nil, nil
}

func (r *Example) validateExample() (admission.Warnings, error) {
	if r.Spec.Replicas != nil && *r.Spec.Replicas > 10 {
		return nil, fmt.Errorf("replicas cannot be greater than 10")
	}
	return nil, nil
}
