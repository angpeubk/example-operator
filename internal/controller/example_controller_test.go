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
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/format"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	appsv1alpha1 "github.com/aepifanov/example-operator/api/v1alpha1"
)

var _ = Describe("Example Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-resource"
		var defaultReplicase int32 = 1

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: "default",
		}
		example := &appsv1alpha1.Example{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind Example")
			err := k8sClient.Get(ctx, typeNamespacedName, example)
			if err != nil && errors.IsNotFound(err) {
				resource := &appsv1alpha1.Example{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: "default",
					},
					Spec: appsv1alpha1.ExampleSpec{
						Image:    "nginx:alpine",
						Replicas: &defaultReplicase,
					},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			example := &appsv1alpha1.Example{}
			err := k8sClient.Get(ctx, typeNamespacedName, example)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance Example")
			Expect(k8sClient.Delete(ctx, example)).To(Succeed())
		})

		It("should successfully reconcile the resource", func() {

			By("Reconciling the created resource")
			exampleReconciler := &ExampleReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := exampleReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Checking if the Deployment was created")
			appDeployment := &appsv1.Deployment{}
			Eventually(func() error {
				return k8sClient.Get(ctx, typeNamespacedName, appDeployment)
			}, time.Second*10, time.Millisecond*500).Should(Succeed())

			Expect(appDeployment.Spec.Template.Spec.Containers[0].Image).To(Equal("nginx:alpine"))
			Expect(appDeployment.Spec.Replicas).NotTo(BeNil())
			Expect(*appDeployment.Spec.Replicas).To(Equal(defaultReplicase))

			By("Simulating Deployment status update")
			appDeployment.Status.Replicas = defaultReplicase
			appDeployment.Status.ReadyReplicas = defaultReplicase
			appDeployment.Status.AvailableReplicas = defaultReplicase
			Expect(k8sClient.Status().Update(ctx, appDeployment)).To(Succeed())

			By("Reconciling again to update Example status")
			_, err = exampleReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Checking if the Example status was updated")
			foundExample := &appsv1alpha1.Example{}
			Eventually(func() int32 {
				err := k8sClient.Get(ctx, typeNamespacedName, foundExample)
				if err != nil {
					return -1
				}
				return foundExample.Status.AvailableReplicas
			}, time.Second*10, time.Millisecond*500).Should(Equal(defaultReplicase))

			GinkgoWriter.Println(format.Object(foundExample, 1))

			By("Checking if the Condition Ready is True")
			cond := foundExample.Status.Conditions[0]
			Expect(cond.Type).To(Equal("Ready"))
			Expect(cond.Status).To(Equal(metav1.ConditionTrue))

			By("Updating the Example replicas")
			Expect(k8sClient.Get(ctx, typeNamespacedName, foundExample)).To(Succeed())

			var newReplicas int32 = 2
			foundExample.Spec.Replicas = &newReplicas
			Expect(k8sClient.Update(ctx, foundExample)).To(Succeed())

			By("Reconciling after update")
			_, err = exampleReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Checking if the Deployment replicas were updated")
			Eventually(func() int32 {
				err := k8sClient.Get(ctx, typeNamespacedName, appDeployment)
				if err != nil {
					return -1
				}
				if appDeployment.Spec.Replicas == nil {
					return 0
				}
				return *appDeployment.Spec.Replicas
			}, time.Second*10, time.Millisecond*500).Should(Equal(newReplicas))
		})
	})
})
