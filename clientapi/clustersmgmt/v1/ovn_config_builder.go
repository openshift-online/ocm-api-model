/*
Copyright (c) 2020 Red Hat, Inc.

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

// IMPORTANT: This file has been generated automatically, refrain from modifying it manually as all
// your changes will be lost when the file is generated again.

package v1 // github.com/openshift-online/ocm-api-model/clientapi/clustersmgmt/v1

// OVN IPv4 subnet configuration for ROSA HCP clusters using OVNKubernetes.
type OvnConfigBuilder struct {
	fieldSet_      []bool
	joinIpv4       string
	masqueradeIpv4 string
	transitIpv4    string
}

// NewOvnConfig creates a new builder of 'ovn_config' objects.
func NewOvnConfig() *OvnConfigBuilder {
	return &OvnConfigBuilder{
		fieldSet_: make([]bool, 3),
	}
}

// Empty returns true if the builder is empty, i.e. no attribute has a value.
func (b *OvnConfigBuilder) Empty() bool {
	if b == nil || len(b.fieldSet_) == 0 {
		return true
	}
	for _, set := range b.fieldSet_ {
		if set {
			return false
		}
	}
	return true
}

// JoinIpv4 sets the value of the 'join_ipv_4' attribute to the given value.
func (b *OvnConfigBuilder) JoinIpv4(value string) *OvnConfigBuilder {
	if len(b.fieldSet_) == 0 {
		b.fieldSet_ = make([]bool, 3)
	}
	b.joinIpv4 = value
	b.fieldSet_[0] = true
	return b
}

// MasqueradeIpv4 sets the value of the 'masquerade_ipv_4' attribute to the given value.
func (b *OvnConfigBuilder) MasqueradeIpv4(value string) *OvnConfigBuilder {
	if len(b.fieldSet_) == 0 {
		b.fieldSet_ = make([]bool, 3)
	}
	b.masqueradeIpv4 = value
	b.fieldSet_[1] = true
	return b
}

// TransitIpv4 sets the value of the 'transit_ipv_4' attribute to the given value.
func (b *OvnConfigBuilder) TransitIpv4(value string) *OvnConfigBuilder {
	if len(b.fieldSet_) == 0 {
		b.fieldSet_ = make([]bool, 3)
	}
	b.transitIpv4 = value
	b.fieldSet_[2] = true
	return b
}

// Copy copies the attributes of the given object into this builder, discarding any previous values.
func (b *OvnConfigBuilder) Copy(object *OvnConfig) *OvnConfigBuilder {
	if object == nil {
		return b
	}
	if len(object.fieldSet_) > 0 {
		b.fieldSet_ = make([]bool, len(object.fieldSet_))
		copy(b.fieldSet_, object.fieldSet_)
	}
	b.joinIpv4 = object.joinIpv4
	b.masqueradeIpv4 = object.masqueradeIpv4
	b.transitIpv4 = object.transitIpv4
	return b
}

// Build creates a 'ovn_config' object using the configuration stored in the builder.
func (b *OvnConfigBuilder) Build() (object *OvnConfig, err error) {
	object = new(OvnConfig)
	if len(b.fieldSet_) > 0 {
		object.fieldSet_ = make([]bool, len(b.fieldSet_))
		copy(object.fieldSet_, b.fieldSet_)
	}
	object.joinIpv4 = b.joinIpv4
	object.masqueradeIpv4 = b.masqueradeIpv4
	object.transitIpv4 = b.transitIpv4
	return
}
