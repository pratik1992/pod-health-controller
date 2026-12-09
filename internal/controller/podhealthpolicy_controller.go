/*
Copyright 2026.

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

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	podhealthv1alpha1 "github.com/pratik1992/pod-health-controller/api/v1alpha1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

// PodHealthPolicyReconciler reconciles a PodHealthPolicy object
type PodHealthPolicyReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=podhealth.podhealth.dev,resources=podhealthpolicies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=podhealth.podhealth.dev,resources=podhealthpolicies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=podhealth.podhealth.dev,resources=podhealthpolicies/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the PodHealthPolicy object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.0/pkg/reconcile
func (r *PodHealthPolicyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var policy podhealthv1alpha1.PodHealthPolicy

	err := r.Get(ctx, req.NamespacedName, &policy)

	if err != nil {
		if apierrors.IsNotFound(err) {
			// Resource was deleted. Nothing to reconcile
			return ctrl.Result{}, nil
		}

		log.Error(err, "Unable to fetch PodHealthPolicy")
		return ctrl.Result{}, err
	}

	log.Info(
		"Successfully fetched PodHealthPolicy",
		"name", policy.Name,
		"namespace", policy.Namespace,
	)

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *PodHealthPolicyReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&podhealthv1alpha1.PodHealthPolicy{}).
		Named("podhealthpolicy").
		Complete(r)
}
