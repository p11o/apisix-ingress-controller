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
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ApisixConsumerGroupSpec defines the desired state of ApisixConsumerGroup.
type ApisixConsumerGroupSpec struct {
	// IngressClassName is the name of an IngressClass cluster resource.
	// The controller uses this field to decide whether the resource should be managed.
	IngressClassName string `json:"ingressClassName,omitempty" yaml:"ingressClassName,omitempty"`

	// Plugins contains the plugins configuration for the consumer group.
	// +optional
	Plugins []ApisixConsumerGroupPlugin `json:"plugins,omitempty" yaml:"plugins,omitempty"`

	// Labels contains the labels to be attached to the consumer group in APISIX.
	// +optional
	Labels map[string]string `json:"labels,omitempty" yaml:"labels,omitempty"`

	// Desc is the description of the consumer group.
	// +optional
	Desc string `json:"desc,omitempty" yaml:"desc,omitempty"`
}

// ApisixConsumerGroupPlugin defines a plugin configuration for the consumer group.
type ApisixConsumerGroupPlugin struct {
	// Name is the name of the plugin.
	Name string `json:"name" yaml:"name"`
	// Config is the configuration of the plugin.
	// +optional
	Config apiextensionsv1.JSON `json:"config,omitempty" yaml:"config,omitempty"`
	// Enable indicates whether the plugin is enabled.
	// +optional
	Enable bool `json:"enable,omitempty" yaml:"enable,omitempty"`
}

// ApisixConsumerGroupStatus defines the observed state of ApisixConsumerGroup.
type ApisixConsumerGroupStatus = ApisixStatus

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=acg

// ApisixConsumerGroup defines configuration of a consumer group.
type ApisixConsumerGroup struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// ApisixConsumerGroupSpec defines the consumer group configuration.
	Spec   ApisixConsumerGroupSpec   `json:"spec,omitempty"`
	Status ApisixConsumerGroupStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// ApisixConsumerGroupList contains a list of ApisixConsumerGroup.
type ApisixConsumerGroupList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ApisixConsumerGroup `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ApisixConsumerGroup{}, &ApisixConsumerGroupList{})
}
