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

// ClusterRestoreKind is the name of the type used to represent objects
// of type 'cluster_restore'.
const ClusterRestoreKind = "ClusterRestore"

// ClusterRestoreLinkKind is the name of the type used to represent links
// to objects of type 'cluster_restore'.
const ClusterRestoreLinkKind = "ClusterRestoreLink"

// ClusterRestoreNilKind is the name of the type used to nil references
// to objects of type 'cluster_restore'.
const ClusterRestoreNilKind = "ClusterRestoreNil"

// ClusterRestore represents the values of the 'cluster_restore' type.
//
// Representation of a restore of the hosted control plane of a cluster.
//
// It is a per-cluster singleton sub-resource, so the identifier of the restore is the
// identifier of the cluster.
type ClusterRestore struct {
	fieldSet_         []bool
	id                string
	href              string
	creationTimestamp time.Time
	managementCluster string
	state             ClusterRestoreState
	stateDescription  string
	updateTimestamp   time.Time
}

// Kind returns the name of the type of the object.
func (o *ClusterRestore) Kind() string {
	if o == nil {
		return ClusterRestoreNilKind
	}
	if len(o.fieldSet_) > 0 && o.fieldSet_[0] {
		return ClusterRestoreLinkKind
	}
	return ClusterRestoreKind
}

// Link returns true if this is a link.
func (o *ClusterRestore) Link() bool {
	return o != nil && len(o.fieldSet_) > 0 && o.fieldSet_[0]
}

// ID returns the identifier of the object.
func (o *ClusterRestore) ID() string {
	if o != nil && len(o.fieldSet_) > 1 && o.fieldSet_[1] {
		return o.id
	}
	return ""
}

// GetID returns the identifier of the object and a flag indicating if the
// identifier has a value.
func (o *ClusterRestore) GetID() (value string, ok bool) {
	ok = o != nil && len(o.fieldSet_) > 1 && o.fieldSet_[1]
	if ok {
		value = o.id
	}
	return
}

// HREF returns the link to the object.
func (o *ClusterRestore) HREF() string {
	if o != nil && len(o.fieldSet_) > 2 && o.fieldSet_[2] {
		return o.href
	}
	return ""
}

// GetHREF returns the link of the object and a flag indicating if the
// link has a value.
func (o *ClusterRestore) GetHREF() (value string, ok bool) {
	ok = o != nil && len(o.fieldSet_) > 2 && o.fieldSet_[2]
	if ok {
		value = o.href
	}
	return
}

// Empty returns true if the object is empty, i.e. no attribute has a value.
func (o *ClusterRestore) Empty() bool {
	if o == nil || len(o.fieldSet_) == 0 {
		return true
	}

	// Check all fields except the link flag (index 0)
	for i := 1; i < len(o.fieldSet_); i++ {
		if o.fieldSet_[i] {
			return false
		}
	}
	return true
}

// CreationTimestamp returns the value of the 'creation_timestamp' attribute, or
// the zero value of the type if the attribute doesn't have a value.
//
// Date and time when the restore was created.
func (o *ClusterRestore) CreationTimestamp() time.Time {
	if o != nil && len(o.fieldSet_) > 3 && o.fieldSet_[3] {
		return o.creationTimestamp
	}
	return time.Time{}
}

// GetCreationTimestamp returns the value of the 'creation_timestamp' attribute and
// a flag indicating if the attribute has a value.
//
// Date and time when the restore was created.
func (o *ClusterRestore) GetCreationTimestamp() (value time.Time, ok bool) {
	ok = o != nil && len(o.fieldSet_) > 3 && o.fieldSet_[3]
	if ok {
		value = o.creationTimestamp
	}
	return
}

// ManagementCluster returns the value of the 'management_cluster' attribute, or
// the zero value of the type if the attribute doesn't have a value.
//
// Identifier of the management cluster where the hosted control plane will be restored.
// It can be optionally provided when the restore is created.
func (o *ClusterRestore) ManagementCluster() string {
	if o != nil && len(o.fieldSet_) > 4 && o.fieldSet_[4] {
		return o.managementCluster
	}
	return ""
}

// GetManagementCluster returns the value of the 'management_cluster' attribute and
// a flag indicating if the attribute has a value.
//
// Identifier of the management cluster where the hosted control plane will be restored.
// It can be optionally provided when the restore is created.
func (o *ClusterRestore) GetManagementCluster() (value string, ok bool) {
	ok = o != nil && len(o.fieldSet_) > 4 && o.fieldSet_[4]
	if ok {
		value = o.managementCluster
	}
	return
}

// State returns the value of the 'state' attribute, or
// the zero value of the type if the attribute doesn't have a value.
//
// Current state of the restore workflow.
func (o *ClusterRestore) State() ClusterRestoreState {
	if o != nil && len(o.fieldSet_) > 5 && o.fieldSet_[5] {
		return o.state
	}
	return ClusterRestoreState("")
}

// GetState returns the value of the 'state' attribute and
// a flag indicating if the attribute has a value.
//
// Current state of the restore workflow.
func (o *ClusterRestore) GetState() (value ClusterRestoreState, ok bool) {
	ok = o != nil && len(o.fieldSet_) > 5 && o.fieldSet_[5]
	if ok {
		value = o.state
	}
	return
}

// StateDescription returns the value of the 'state_description' attribute, or
// the zero value of the type if the attribute doesn't have a value.
//
// Human readable description of the current state of the restore.
func (o *ClusterRestore) StateDescription() string {
	if o != nil && len(o.fieldSet_) > 6 && o.fieldSet_[6] {
		return o.stateDescription
	}
	return ""
}

// GetStateDescription returns the value of the 'state_description' attribute and
// a flag indicating if the attribute has a value.
//
// Human readable description of the current state of the restore.
func (o *ClusterRestore) GetStateDescription() (value string, ok bool) {
	ok = o != nil && len(o.fieldSet_) > 6 && o.fieldSet_[6]
	if ok {
		value = o.stateDescription
	}
	return
}

// UpdateTimestamp returns the value of the 'update_timestamp' attribute, or
// the zero value of the type if the attribute doesn't have a value.
//
// Date and time when the restore was last updated.
func (o *ClusterRestore) UpdateTimestamp() time.Time {
	if o != nil && len(o.fieldSet_) > 7 && o.fieldSet_[7] {
		return o.updateTimestamp
	}
	return time.Time{}
}

// GetUpdateTimestamp returns the value of the 'update_timestamp' attribute and
// a flag indicating if the attribute has a value.
//
// Date and time when the restore was last updated.
func (o *ClusterRestore) GetUpdateTimestamp() (value time.Time, ok bool) {
	ok = o != nil && len(o.fieldSet_) > 7 && o.fieldSet_[7]
	if ok {
		value = o.updateTimestamp
	}
	return
}

// ClusterRestoreListKind is the name of the type used to represent list of objects of
// type 'cluster_restore'.
const ClusterRestoreListKind = "ClusterRestoreList"

// ClusterRestoreListLinkKind is the name of the type used to represent links to list
// of objects of type 'cluster_restore'.
const ClusterRestoreListLinkKind = "ClusterRestoreListLink"

// ClusterRestoreNilKind is the name of the type used to nil lists of objects of
// type 'cluster_restore'.
const ClusterRestoreListNilKind = "ClusterRestoreListNil"

// ClusterRestoreList is a list of values of the 'cluster_restore' type.
type ClusterRestoreList struct {
	href  string
	link  bool
	items []*ClusterRestore
}

// Kind returns the name of the type of the object.
func (l *ClusterRestoreList) Kind() string {
	if l == nil {
		return ClusterRestoreListNilKind
	}
	if l.link {
		return ClusterRestoreListLinkKind
	}
	return ClusterRestoreListKind
}

// Link returns true iif this is a link.
func (l *ClusterRestoreList) Link() bool {
	return l != nil && l.link
}

// HREF returns the link to the list.
func (l *ClusterRestoreList) HREF() string {
	if l != nil {
		return l.href
	}
	return ""
}

// GetHREF returns the link of the list and a flag indicating if the
// link has a value.
func (l *ClusterRestoreList) GetHREF() (value string, ok bool) {
	ok = l != nil && l.href != ""
	if ok {
		value = l.href
	}
	return
}

// Len returns the length of the list.
func (l *ClusterRestoreList) Len() int {
	if l == nil {
		return 0
	}
	return len(l.items)
}

// Items sets the items of the list.
func (l *ClusterRestoreList) SetLink(link bool) {
	l.link = link
}

// Items sets the items of the list.
func (l *ClusterRestoreList) SetHREF(href string) {
	l.href = href
}

// Items sets the items of the list.
func (l *ClusterRestoreList) SetItems(items []*ClusterRestore) {
	l.items = items
}

// Items returns the items of the list.
func (l *ClusterRestoreList) Items() []*ClusterRestore {
	if l == nil {
		return nil
	}
	return l.items
}

// Empty returns true if the list is empty.
func (l *ClusterRestoreList) Empty() bool {
	return l == nil || len(l.items) == 0
}

// Get returns the item of the list with the given index. If there is no item with
// that index it returns nil.
func (l *ClusterRestoreList) Get(i int) *ClusterRestore {
	if l == nil || i < 0 || i >= len(l.items) {
		return nil
	}
	return l.items[i]
}

// Slice returns an slice containing the items of the list. The returned slice is a
// copy of the one used internally, so it can be modified without affecting the
// internal representation.
//
// If you don't need to modify the returned slice consider using the Each or Range
// functions, as they don't need to allocate a new slice.
func (l *ClusterRestoreList) Slice() []*ClusterRestore {
	var slice []*ClusterRestore
	if l == nil {
		slice = make([]*ClusterRestore, 0)
	} else {
		slice = make([]*ClusterRestore, len(l.items))
		copy(slice, l.items)
	}
	return slice
}

// Each runs the given function for each item of the list, in order. If the function
// returns false the iteration stops, otherwise it continues till all the elements
// of the list have been processed.
func (l *ClusterRestoreList) Each(f func(item *ClusterRestore) bool) {
	if l == nil {
		return
	}
	for _, item := range l.items {
		if !f(item) {
			break
		}
	}
}

// Range runs the given function for each index and item of the list, in order. If
// the function returns false the iteration stops, otherwise it continues till all
// the elements of the list have been processed.
func (l *ClusterRestoreList) Range(f func(index int, item *ClusterRestore) bool) {
	if l == nil {
		return
	}
	for index, item := range l.items {
		if !f(index, item) {
			break
		}
	}
}
