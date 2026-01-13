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

package controller

import (
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

// DebugPredicate логирует причину, по которой контроллер проснулся
type DebugPredicate struct {
	predicate.Funcs
	Depends bool
}

// Create implements the predicate.Predicate interface.
func (d DebugPredicate) Create(e event.CreateEvent) bool {
	logf.Log.V(2).Info("Trigger: CREATE",
		"deps", d.Depends,
		"name", e.Object.GetName(),
		"kind", e.Object.GetObjectKind().GroupVersionKind())
	return true
}

// Delete implements the predicate.Predicate interface.
func (d DebugPredicate) Delete(e event.DeleteEvent) bool {
	logf.Log.V(2).Info("Trigger: DELETE",
		"deps", d.Depends,
		"name", e.Object.GetName(),
		"kind", e.Object.GetObjectKind().GroupVersionKind())
	return true
}

// Update implements the predicate.Predicate interface.
func (d DebugPredicate) Update(e event.UpdateEvent) bool {
	// Самое полезное: сравнить старую и новую версию
	if e.ObjectOld.GetGeneration() != e.ObjectNew.GetGeneration() {
		logf.Log.V(2).Info("Trigger: UPDATE (Spec Changed)",
			"deps", d.Depends,
			"name", e.ObjectNew.GetName(),
			"oldGen", e.ObjectOld.GetGeneration(),
			"newGen", e.ObjectNew.GetGeneration())
	} else {
		// Часто бывает Update статуса или метаданных (finalizers)
		logf.Log.V(2).Info("Trigger: UPDATE (Meta/Status)",
			"deps", d.Depends,
			"name", e.ObjectNew.GetName())
	}
	return true
}

// Generic implements the predicate.Predicate interface.
func (d DebugPredicate) Generic(e event.GenericEvent) bool {
	logf.Log.V(2).Info("Trigger: GENERIC",
		"deps", d.Depends,
		"name", e.Object.GetName())
	return true
}
