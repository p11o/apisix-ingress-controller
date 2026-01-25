// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package controller

import (
	"context"
	"fmt"

	"github.com/go-logr/logr"
	networkingv1 "k8s.io/api/networking/v1"
	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	apiv2 "github.com/apache/apisix-ingress-controller/api/v2"
	"github.com/apache/apisix-ingress-controller/internal/controller/status"
	"github.com/apache/apisix-ingress-controller/internal/manager/readiness"
	"github.com/apache/apisix-ingress-controller/internal/provider"
	"github.com/apache/apisix-ingress-controller/internal/utils"
)

// ApisixConsumerGroupReconciler reconciles a ApisixConsumerGroup object
type ApisixConsumerGroupReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Log    logr.Logger

	Provider provider.Provider
	Updater  status.Updater
	Readier  readiness.ReadinessManager
}

// Reconcile implements the reconcile logic for ApisixConsumerGroup
func (r *ApisixConsumerGroupReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	defer r.Readier.Done(&apiv2.ApisixConsumerGroup{}, req.NamespacedName)
	r.Log.Info("reconcile", "request", req.NamespacedName)

	acg := &apiv2.ApisixConsumerGroup{}
	if err := r.Get(ctx, req.NamespacedName, acg); err != nil {
		if k8serrors.IsNotFound(err) {
			acg.Namespace = req.Namespace
			acg.Name = req.Name
			acg.TypeMeta = metav1.TypeMeta{
				Kind:       KindApisixConsumerGroup,
				APIVersion: apiv2.GroupVersion.String(),
			}
			if err := r.Provider.Delete(ctx, acg); err != nil {
				r.Log.Error(err, "failed to delete provider", "ApisixConsumerGroup", acg)
				return ctrl.Result{}, err
			}
			return ctrl.Result{}, nil
		}
		r.Log.Error(err, "failed to get ApisixConsumerGroup", "request", req.NamespacedName)
		return ctrl.Result{}, err
	}

	var (
		tctx         = provider.NewDefaultTranslateContext(ctx)
		ingressClass *networkingv1.IngressClass
		err          error
	)
	defer func() { r.updateStatus(acg, err) }()

	// Check IngressClassName match
	if ingressClass, err = r.findMatchingIngressClass(tctx, acg); err != nil {
		r.Log.Info("no matching IngressClass available",
			"ingressClassName", acg.Spec.IngressClassName,
			"error", err.Error())
		return ctrl.Result{}, nil
	}
	r.Log.Info("Found matching IngressClass", "name", ingressClass.Name, "controller", ingressClass.Spec.Controller)

	if err = ProcessIngressClassParameters(tctx, r.Client, r.Log, acg, ingressClass); err != nil {
		r.Log.Error(err, "failed to process IngressClass parameters", "ingressClass", ingressClass.Name)
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	if err = r.Provider.Update(ctx, tctx, acg); err != nil {
		r.Log.Error(err, "failed to update provider", "ApisixConsumerGroup", acg)
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ApisixConsumerGroupReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&apiv2.ApisixConsumerGroup{},
			builder.WithPredicates(
				MatchesIngressClassPredicate(r.Client, r.Log),
			)).
		WithEventFilter(
			predicate.Or(
				predicate.GenerationChangedPredicate{},
				predicate.AnnotationChangedPredicate{},
			),
		).
		Watches(
			&networkingv1.IngressClass{},
			handler.EnqueueRequestsFromMapFunc(r.listApisixConsumerGroupForIngressClass),
			builder.WithPredicates(
				predicate.NewPredicateFuncs(matchesIngressController),
			),
		).
		Named("apisixconsumergroup").
		Complete(r)
}

// findMatchingIngressClass is a helper to find if the CRD matches a valid IngressClass
func (r *ApisixConsumerGroupReconciler) findMatchingIngressClass(tctx *provider.TranslateContext, acg *apiv2.ApisixConsumerGroup) (*networkingv1.IngressClass, error) {
	return FindMatchingIngressClass(tctx, r.Client, r.Log, acg)
}

func (r *ApisixConsumerGroupReconciler) listApisixConsumerGroupForIngressClass(ctx context.Context, obj client.Object) []reconcile.Request {
	ingressClass, ok := obj.(*networkingv1.IngressClass)
	if !ok {
		return nil
	}

	return ListMatchingRequests(
		ctx,
		r.Client,
		r.Log,
		&apiv2.ApisixConsumerGroupList{},
		func(obj client.Object) bool {
			acg, ok := obj.(*apiv2.ApisixConsumerGroup)
			if !ok {
				r.Log.Error(fmt.Errorf("expected ApisixConsumerGroup, got %T", obj), "failed to match object type")
				return false
			}
			return (IsDefaultIngressClass(ingressClass) && acg.Spec.IngressClassName == "") || acg.Spec.IngressClassName == ingressClass.Name
		},
	)
}

func (r *ApisixConsumerGroupReconciler) updateStatus(group *apiv2.ApisixConsumerGroup, err error) {
	SetApisixCRDConditionAccepted(&group.Status, group.GetGeneration(), err)
	r.Updater.Update(status.Update{
		NamespacedName: utils.NamespacedName(group),
		Resource:       &apiv2.ApisixConsumerGroup{},
		Mutator: status.MutatorFunc(func(obj client.Object) client.Object {
			acg := obj.(*apiv2.ApisixConsumerGroup)
			acgCopy := acg.DeepCopy()
			acgCopy.Status = group.Status
			return acgCopy
		}),
	})
}
