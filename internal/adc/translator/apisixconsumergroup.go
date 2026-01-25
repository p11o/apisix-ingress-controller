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

package translator

import (
	adctypes "github.com/apache/apisix-ingress-controller/api/adc"
	v2 "github.com/apache/apisix-ingress-controller/api/v2"
	"github.com/apache/apisix-ingress-controller/internal/controller/label"
	"github.com/apache/apisix-ingress-controller/internal/provider"
)

func (t *Translator) TranslateApisixConsumerGroup(tctx *provider.TranslateContext, acg *v2.ApisixConsumerGroup) (*TranslateResult, error) {
	result := &TranslateResult{}
	plugins := make(adctypes.Plugins)

	// Translate plugins
	for _, plugin := range acg.Spec.Plugins {
		if plugin.Enable {
			plugins[plugin.Name] = plugin.Config
		}
	}

	// Compose ID/Name
	// We use the same pattern as consumers: namespace_name
	name := adctypes.ComposeConsumerName(acg.Namespace, acg.Name)

	cg := &adctypes.ConsumerGroup{
		Name:    name,
		Plugins: plugins,
	}

	// Map Metadata
	cg.Labels = label.GenLabel(acg)

	// Merge user labels
	if acg.Spec.Labels != nil {
		if cg.Labels == nil {
			cg.Labels = make(map[string]string)
		}
		for k, v := range acg.Spec.Labels {
			cg.Labels[k] = v
		}
	}

	if acg.Spec.Desc != "" {
		cg.Desc = acg.Spec.Desc
	}
	// Also set ID to name for consistency in standalone mode
	cg.ID = name

	result.ConsumerGroups = append(result.ConsumerGroups, cg)
	return result, nil
}
