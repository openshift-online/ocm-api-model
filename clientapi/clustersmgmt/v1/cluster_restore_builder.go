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

import (
	time "time"
)

// Representation of a restore of the hosted control plane of a cluster.
//
// It is a per-cluster singleton sub-resource, so the identifier of the restore is the
// identifier of the cluster.
type ClusterRestoreBuilder struct {
	fieldSet_         []bool
	id                string
	href              string
	creationTimestamp time.Time
	managementCluster string
	state             ClusterRestoreState
	stateDescription  string
	updateTimestamp   time.Time
}

// NewClusterRestore creates a new builder of 'cluster_restore' objects.
func NewClusterRestore() *ClusterRestoreBuilder {
	return &ClusterRestoreBuilder{
		fieldSet_: make([]bool, 8),
	}
}

// Link sets the flag that indicates if this is a link.
func (b *ClusterRestoreBuilder) Link(value bool) *ClusterRestoreBuilder {
	if len(b.fieldSet_) == 0 {
		b.fieldSet_ = make([]bool, 8)
	}
	b.fieldSet_[0] = true
	return b
}

// ID sets the identifier of the object.
func (b *ClusterRestoreBuilder) ID(value string) *ClusterRestoreBuilder {
	if len(b.fieldSet_) == 0 {
		b.fieldSet_ = make([]bool, 8)
	}
	b.id = value
	b.fieldSet_[1] = true
	return b
}

// HREF sets the link to the object.
func (b *ClusterRestoreBuilder) HREF(value string) *ClusterRestoreBuilder {
	if len(b.fieldSet_) == 0 {
		b.fieldSet_ = make([]bool, 8)
	}
	b.href = value
	b.fieldSet_[2] = true
	return b
}

// Empty returns true if the builder is empty, i.e. no attribute has a value.
func (b *ClusterRestoreBuilder) Empty() bool {
	if b == nil || len(b.fieldSet_) == 0 {
		return true
	}
	// Check all fields except the link flag (index 0)
	for i := 1; i < len(b.fieldSet_); i++ {
		if b.fieldSet_[i] {
			return false
		}
	}
	return true
}

// CreationTimestamp sets the value of the 'creation_timestamp' attribute to the given value.
func (b *ClusterRestoreBuilder) CreationTimestamp(value time.Time) *ClusterRestoreBuilder {
	if len(b.fieldSet_) == 0 {
		b.fieldSet_ = make([]bool, 8)
	}
	b.creationTimestamp = value
	b.fieldSet_[3] = true
	return b
}

// ManagementCluster sets the value of the 'management_cluster' attribute to the given value.
func (b *ClusterRestoreBuilder) ManagementCluster(value string) *ClusterRestoreBuilder {
	if len(b.fieldSet_) == 0 {
		b.fieldSet_ = make([]bool, 8)
	}
	b.managementCluster = value
	b.fieldSet_[4] = true
	return b
}

// State sets the value of the 'state' attribute to the given value.
//
// Phase of the hosted control plane restore workflow.
func (b *ClusterRestoreBuilder) State(value ClusterRestoreState) *ClusterRestoreBuilder {
	if len(b.fieldSet_) == 0 {
		b.fieldSet_ = make([]bool, 8)
	}
	b.state = value
	b.fieldSet_[5] = true
	return b
}

// StateDescription sets the value of the 'state_description' attribute to the given value.
func (b *ClusterRestoreBuilder) StateDescription(value string) *ClusterRestoreBuilder {
	if len(b.fieldSet_) == 0 {
		b.fieldSet_ = make([]bool, 8)
	}
	b.stateDescription = value
	b.fieldSet_[6] = true
	return b
}

// UpdateTimestamp sets the value of the 'update_timestamp' attribute to the given value.
func (b *ClusterRestoreBuilder) UpdateTimestamp(value time.Time) *ClusterRestoreBuilder {
	if len(b.fieldSet_) == 0 {
		b.fieldSet_ = make([]bool, 8)
	}
	b.updateTimestamp = value
	b.fieldSet_[7] = true
	return b
}

// Copy copies the attributes of the given object into this builder, discarding any previous values.
func (b *ClusterRestoreBuilder) Copy(object *ClusterRestore) *ClusterRestoreBuilder {
	if object == nil {
		return b
	}
	if len(object.fieldSet_) > 0 {
		b.fieldSet_ = make([]bool, len(object.fieldSet_))
		copy(b.fieldSet_, object.fieldSet_)
	}
	b.id = object.id
	b.href = object.href
	b.creationTimestamp = object.creationTimestamp
	b.managementCluster = object.managementCluster
	b.state = object.state
	b.stateDescription = object.stateDescription
	b.updateTimestamp = object.updateTimestamp
	return b
}

// Build creates a 'cluster_restore' object using the configuration stored in the builder.
func (b *ClusterRestoreBuilder) Build() (object *ClusterRestore, err error) {
	object = new(ClusterRestore)
	object.id = b.id
	object.href = b.href
	if len(b.fieldSet_) > 0 {
		object.fieldSet_ = make([]bool, len(b.fieldSet_))
		copy(object.fieldSet_, b.fieldSet_)
	}
	object.creationTimestamp = b.creationTimestamp
	object.managementCluster = b.managementCluster
	object.state = b.state
	object.stateDescription = b.stateDescription
	object.updateTimestamp = b.updateTimestamp
	return
}
