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
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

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

	BeforeEach(func() {
		gateway, svc, err := s.Deployer.CreateAdditionalGatewayWithOptions("standalone-cg", scaffold.DeployDataplaneOptions{
			ProviderType: framework.ProviderTypeAPISIXStandalone,
		})
		Expect(err).NotTo(HaveOccurred(), "creating Additional Gateway")

		var exists bool
		resources, exists = s.GetAdditionalGateway(gateway)
		Expect(exists).To(BeTrue(), "additional gateway group should exist")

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

			By("2. Update ApisixConsumerGroup (change description)")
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
		})
	})
})
