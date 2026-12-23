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

// OvnConfigListBuilder contains the data and logic needed to build
// 'ovn_config' objects.
type OvnConfigListBuilder struct {
	items []*OvnConfigBuilder
}

// NewOvnConfigList creates a new builder of 'ovn_config' objects.
func NewOvnConfigList() *OvnConfigListBuilder {
	return new(OvnConfigListBuilder)
}

// Items sets the items of the list.
func (b *OvnConfigListBuilder) Items(values ...*OvnConfigBuilder) *OvnConfigListBuilder {
	b.items = make([]*OvnConfigBuilder, len(values))
	copy(b.items, values)
	return b
}

// Empty returns true if the list is empty.
func (b *OvnConfigListBuilder) Empty() bool {
	return b == nil || len(b.items) == 0
}

// Copy copies the items of the given list into this builder, discarding any previous items.
func (b *OvnConfigListBuilder) Copy(list *OvnConfigList) *OvnConfigListBuilder {
	if list == nil || list.items == nil {
		b.items = nil
	} else {
		b.items = make([]*OvnConfigBuilder, len(list.items))
		for i, v := range list.items {
			b.items[i] = NewOvnConfig().Copy(v)
		}
	}
	return b
}

// Build creates a list of 'ovn_config' objects using the
// configuration stored in the builder.
func (b *OvnConfigListBuilder) Build() (list *OvnConfigList, err error) {
	items := make([]*OvnConfig, len(b.items))
	for i, item := range b.items {
		items[i], err = item.Build()
		if err != nil {
			return
		}
	}
	list = new(OvnConfigList)
	list.items = items
	return
}
