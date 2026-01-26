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

package v2

import (
	"context"
	"fmt"
	"net/http"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	apiv2 "github.com/apache/apisix-ingress-controller/api/v2"
	"github.com/apache/apisix-ingress-controller/test/e2e/framework"
	"github.com/apache/apisix-ingress-controller/test/e2e/scaffold"
)

var _ = Describe("Test ApisixConsumerGroup Standalone", Label("apisix.apache.org", "v2", "apisixconsumergroup", "standalone"), func() {
	var (
		s       = scaffold.NewDefaultScaffold()
		applier = framework.NewApplier(s.GinkgoT, s.K8sClient, s.CreateResourceFromString)

		resources *scaffold.GatewayResources
	)

	var gatewayProxyStandaloneYaml = `
apiVersion: apisix.apache.org/v1alpha1
kind: GatewayProxy
metadata:
  name: apisix-proxy-config
spec:
  provider:
    type: ControlPlane
    controlPlane:
      mode: %s
      service:
        name: %s
        port: 9180
      auth:
        type: AdminKey
        adminKey:
          value: "%s"
`

	var ingressClassStandaloneYaml = `
apiVersion: networking.k8s.io/v1
kind: IngressClass
metadata:
  name: %s
spec:
  controller: apisix.apache.org/apisix-ingress-controller
  parameters:
    apiGroup: apisix.apache.org
    kind: GatewayProxy
    name: apisix-proxy-config
    namespace: %s
    scope: Namespace
`

	BeforeEach(func() {
		gateway, svc, err := s.Deployer.CreateAdditionalGatewayWithOptions("standalone-cg", scaffold.DeployDataplaneOptions{
			ProviderType: framework.ProviderTypeAPISIXStandalone,
		})
		Expect(err).NotTo(HaveOccurred(), "creating Additional Gateway")

		var exists bool
		resources, exists = s.GetAdditionalGateway(gateway)
		Expect(exists).To(BeTrue(), "additional gateway group should exist")

		By("create IngressClass for standalone mode")
		err = s.CreateResourceFromStringWithNamespace(fmt.Sprintf(ingressClassStandaloneYaml, resources.Namespace, resources.Namespace), "")
		Expect(err).NotTo(HaveOccurred(), "creating IngressClass")
		time.Sleep(5 * time.Second)

		By("create GatewayProxy for standalone mode")
		err = s.CreateResourceFromStringWithNamespace(
			fmt.Sprintf(gatewayProxyStandaloneYaml, framework.ProviderTypeAPISIXStandalone, svc.Name, resources.AdminAPIKey),
			resources.Namespace,
		)
		Expect(err).NotTo(HaveOccurred(), "creating GatewayProxy")
		time.Sleep(5 * time.Second)

		By("create IngressClass for standalone mode")
		ingressClassYaml := fmt.Sprintf(`
apiVersion: networking.k8s.io/v1
kind: IngressClass
metadata:
  name: %s
spec:
  controller: %s
  parameters:
    apiGroup: "apisix.apache.org"
    kind: "GatewayProxy"
    name: "apisix-proxy-config"
    namespace: %s
    scope: Namespace
`, resources.Namespace, s.GetControllerName(), resources.Namespace)
		err = s.CreateResourceFromStringWithNamespace(ingressClassYaml, "")
		Expect(err).NotTo(HaveOccurred(), "creating IngressClass")
		time.Sleep(5 * time.Second)
	})

	Context("Test Basic CRUD Standalone", func() {
		const consumerGroupSpec = `
apiVersion: apisix.apache.org/v2
kind: ApisixConsumerGroup
metadata:
  name: test-consumer-group-standalone
spec:
  ingressClassName: %s
  desc: "test-description-standalone"
  labels:
    test: "standalone-label"
  plugins:
  - name: limit-count
    enable: true
    config:
      count: 2
      time_window: 60
      rejected_code: 503
      key: remote_addr
`

		It("should create and delete ApisixConsumerGroup correctly in standalone mode", func() {
			By("1. Create ApisixConsumerGroup")
			applier.MustApplyAPIv2(types.NamespacedName{Namespace: s.Namespace(), Name: "test-consumer-group-standalone"}, &apiv2.ApisixConsumerGroup{}, fmt.Sprintf(consumerGroupSpec, resources.Namespace))

			By("2. Wait for status update")
			Eventually(func() bool {
				cg := &apiv2.ApisixConsumerGroup{}
				err := s.K8sClient.Get(context.TODO(), types.NamespacedName{
					Namespace: s.Namespace(),
					Name:      "test-consumer-group-standalone",
				}, cg)
				if err != nil {
					return false
				}
				for _, cond := range cg.Status.Conditions {
					if cond.Type == "Accepted" && cond.Status == metav1.ConditionTrue {
						return true
					}
				}
				return false
			}, 30*time.Second, 1*time.Second).Should(BeTrue(), "waiting for ApisixConsumerGroup status Accepted")

			By("3. Delete ApisixConsumerGroup")
			err := s.DeleteResourceFromString(fmt.Sprintf(consumerGroupSpec, s.Namespace()))
			Expect(err).NotTo(HaveOccurred(), "deleting ApisixConsumerGroup")
			time.Sleep(2 * time.Second)

			By("4. Verify deletion")
			Eventually(func() bool {
				cg := &apiv2.ApisixConsumerGroup{}
				err := s.K8sClient.Get(context.TODO(), types.NamespacedName{
					Namespace: s.Namespace(),
					Name:      "test-consumer-group-standalone",
				}, cg)
				return err != nil
			}, 30*time.Second, 1*time.Second).Should(BeTrue(), "waiting for ApisixConsumerGroup deletion")
		})

		It("should update ApisixConsumerGroup correctly in standalone mode", func() {
			By("1. Create ApisixConsumerGroup")
			applier.MustApplyAPIv2(types.NamespacedName{Namespace: s.Namespace(), Name: "test-consumer-group-standalone"}, &apiv2.ApisixConsumerGroup{}, fmt.Sprintf(consumerGroupSpec, resources.Namespace))

			By("2. Wait for status update")
			Eventually(func() bool {
				cg := &apiv2.ApisixConsumerGroup{}
				err := s.K8sClient.Get(context.TODO(), types.NamespacedName{
					Namespace: s.Namespace(),
					Name:      "test-consumer-group-standalone",
				}, cg)
				if err != nil {
					return false
				}
				for _, cond := range cg.Status.Conditions {
					if cond.Type == "Accepted" && cond.Status == metav1.ConditionTrue {
						return true
					}
				}
				return false
			}, 30*time.Second, 1*time.Second).Should(BeTrue(), "waiting for ApisixConsumerGroup status Accepted")

			By("3. Update ApisixConsumerGroup (change description)")
			updatedSpec := `
apiVersion: apisix.apache.org/v2
kind: ApisixConsumerGroup
metadata:
  name: test-consumer-group-standalone
spec:
  ingressClassName: %s
  desc: "updated-description-standalone"
  plugins:
  - name: limit-count
    enable: false
    config:
      count: 5
      time_window: 120
      rejected_code: 503
      key: remote_addr
`
			applier.MustApplyAPIv2(types.NamespacedName{Namespace: s.Namespace(), Name: "test-consumer-group-standalone"}, &apiv2.ApisixConsumerGroup{}, fmt.Sprintf(updatedSpec, resources.Namespace))

			By("4. Wait for status update again")
			Eventually(func() bool {
				cg := &apiv2.ApisixConsumerGroup{}
				err := s.K8sClient.Get(context.TODO(), types.NamespacedName{
					Namespace: s.Namespace(),
					Name:      "test-consumer-group-standalone",
				}, cg)
				if err != nil {
					return false
				}
				for _, cond := range cg.Status.Conditions {
					if cond.Type == "Accepted" && cond.Status == metav1.ConditionTrue {
						return true
					}
				}
				return false
			}, 30*time.Second, 1*time.Second).Should(BeTrue(), "waiting for ApisixConsumerGroup status Accepted")
		})

		It("should apply consumer group plugins correctly in standalone mode", func() {
			By("1. Create ApisixConsumerGroup with limit-count")
			cgSpec := `
apiVersion: apisix.apache.org/v2
kind: ApisixConsumerGroup
metadata:
  name: test-cg-standalone
spec:
  ingressClassName: %s
  plugins:
  - name: limit-count
    enable: true
    config:
      count: 2
      time_window: 60
      rejected_code: 503
      key: remote_addr
      policy: local
`
			applier.MustApplyAPIv2(types.NamespacedName{Namespace: s.Namespace(), Name: "test-cg-standalone"}, &apiv2.ApisixConsumerGroup{}, fmt.Sprintf(cgSpec, resources.Namespace))

			By("2. Create ApisixConsumer using the consumer group")
			consumerSpec := `
apiVersion: apisix.apache.org/v2
kind: ApisixConsumer
metadata:
  name: test-consumer-standalone
spec:
  ingressClassName: %s
  authParameter:
    keyAuth:
      value:
        key: test-key-standalone
  consumerGroupName: test-cg-standalone
`
			applier.MustApplyAPIv2(types.NamespacedName{Namespace: s.Namespace(), Name: "test-consumer-standalone"}, &apiv2.ApisixConsumer{}, fmt.Sprintf(consumerSpec, resources.Namespace))

			By("3. Create ApisixRoute with keyAuth")
			routeSpec := `
apiVersion: apisix.apache.org/v2
kind: ApisixRoute
metadata:
  name: test-route-standalone
spec:
  ingressClassName: %s
  http:
  - name: rule1
    match:
      hosts:
      - httpbin.org
      paths:
      - /get
    backends:
    - serviceName: httpbin-service-e2e-test
      servicePort: 80
    authentication:
      enable: true
      type: keyAuth
`
			applier.MustApplyAPIv2(types.NamespacedName{Namespace: s.Namespace(), Name: "test-route-standalone"}, &apiv2.ApisixRoute{}, fmt.Sprintf(routeSpec, resources.Namespace))

			By("4. Verify status for all resources")
			Eventually(func() bool {
				cg := &apiv2.ApisixConsumerGroup{}
				_ = s.K8sClient.Get(context.TODO(), types.NamespacedName{Namespace: s.Namespace(), Name: "test-cg-standalone"}, cg)
				for _, cond := range cg.Status.Conditions {
					if cond.Type == "Accepted" && cond.Status == metav1.ConditionTrue {
						return true
					}
				}
				return false
			}, 30*time.Second, 1*time.Second).Should(BeTrue(), "waiting for ApisixConsumerGroup status Accepted")

			By("5. Verify functional rate limiting")
			client, err := s.NewAPISIXClientForGateway(resources.Namespace)
			Expect(err).NotTo(HaveOccurred(), "creating client for standalone gateway")

			// Request 1: OK
			client.GET("/get").WithHost("httpbin.org").WithHeader("apikey", "test-key-standalone").Expect().Status(http.StatusOK)
			// Request 2: OK
			client.GET("/get").WithHost("httpbin.org").WithHeader("apikey", "test-key-standalone").Expect().Status(http.StatusOK)
			// Request 3: Service Unavailable (Rate Limit Triggered)
			client.GET("/get").WithHost("httpbin.org").WithHeader("apikey", "test-key-standalone").Expect().Status(http.StatusServiceUnavailable)
		})
	})
})
