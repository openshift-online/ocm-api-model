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

// OvnConfig represents the values of the 'ovn_config' type.
//
// OVN IPv4 subnet configuration for ROSA HCP clusters using OVNKubernetes.
type OvnConfig struct {
	fieldSet_      []bool
	joinIpv4       string
	masqueradeIpv4 string
	transitIpv4    string
}

// Empty returns true if the object is empty, i.e. no attribute has a value.
func (o *OvnConfig) Empty() bool {
	if o == nil || len(o.fieldSet_) == 0 {
		return true
	}
	for _, set := range o.fieldSet_ {
		if set {
			return false
		}
	}
	return true
}

// JoinIpv4 returns the value of the 'join_ipv_4' attribute, or
// the zero value of the type if the attribute doesn't have a value.
//
// Internal join subnet IPv4 CIDR.
func (o *OvnConfig) JoinIpv4() string {
	if o != nil && len(o.fieldSet_) > 0 && o.fieldSet_[0] {
		return o.joinIpv4
	}
	return ""
}

// GetJoinIpv4 returns the value of the 'join_ipv_4' attribute and
// a flag indicating if the attribute has a value.
//
// Internal join subnet IPv4 CIDR.
func (o *OvnConfig) GetJoinIpv4() (value string, ok bool) {
	ok = o != nil && len(o.fieldSet_) > 0 && o.fieldSet_[0]
	if ok {
		value = o.joinIpv4
	}
	return
}

// MasqueradeIpv4 returns the value of the 'masquerade_ipv_4' attribute, or
// the zero value of the type if the attribute doesn't have a value.
//
// Internal masquerade subnet IPv4 CIDR.
func (o *OvnConfig) MasqueradeIpv4() string {
	if o != nil && len(o.fieldSet_) > 1 && o.fieldSet_[1] {
		return o.masqueradeIpv4
	}
	return ""
}

// GetMasqueradeIpv4 returns the value of the 'masquerade_ipv_4' attribute and
// a flag indicating if the attribute has a value.
//
// Internal masquerade subnet IPv4 CIDR.
func (o *OvnConfig) GetMasqueradeIpv4() (value string, ok bool) {
	ok = o != nil && len(o.fieldSet_) > 1 && o.fieldSet_[1]
	if ok {
		value = o.masqueradeIpv4
	}
	return
}

// TransitIpv4 returns the value of the 'transit_ipv_4' attribute, or
// the zero value of the type if the attribute doesn't have a value.
//
// Internal transit switch subnet IPv4 CIDR.
func (o *OvnConfig) TransitIpv4() string {
	if o != nil && len(o.fieldSet_) > 2 && o.fieldSet_[2] {
		return o.transitIpv4
	}
	return ""
}

// GetTransitIpv4 returns the value of the 'transit_ipv_4' attribute and
// a flag indicating if the attribute has a value.
//
// Internal transit switch subnet IPv4 CIDR.
func (o *OvnConfig) GetTransitIpv4() (value string, ok bool) {
	ok = o != nil && len(o.fieldSet_) > 2 && o.fieldSet_[2]
	if ok {
		value = o.transitIpv4
	}
	return
}

// OvnConfigListKind is the name of the type used to represent list of objects of
// type 'ovn_config'.
const OvnConfigListKind = "OvnConfigList"

// OvnConfigListLinkKind is the name of the type used to represent links to list
// of objects of type 'ovn_config'.
const OvnConfigListLinkKind = "OvnConfigListLink"

// OvnConfigNilKind is the name of the type used to nil lists of objects of
// type 'ovn_config'.
const OvnConfigListNilKind = "OvnConfigListNil"

// OvnConfigList is a list of values of the 'ovn_config' type.
type OvnConfigList struct {
	href  string
	link  bool
	items []*OvnConfig
}

// Len returns the length of the list.
func (l *OvnConfigList) Len() int {
	if l == nil {
		return 0
	}
	return len(l.items)
}

// Items sets the items of the list.
func (l *OvnConfigList) SetLink(link bool) {
	l.link = link
}

// Items sets the items of the list.
func (l *OvnConfigList) SetHREF(href string) {
	l.href = href
}

// Items sets the items of the list.
func (l *OvnConfigList) SetItems(items []*OvnConfig) {
	l.items = items
}

// Items returns the items of the list.
func (l *OvnConfigList) Items() []*OvnConfig {
	if l == nil {
		return nil
	}
	return l.items
}

// Empty returns true if the list is empty.
func (l *OvnConfigList) Empty() bool {
	return l == nil || len(l.items) == 0
}

// Get returns the item of the list with the given index. If there is no item with
// that index it returns nil.
func (l *OvnConfigList) Get(i int) *OvnConfig {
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
func (l *OvnConfigList) Slice() []*OvnConfig {
	var slice []*OvnConfig
	if l == nil {
		slice = make([]*OvnConfig, 0)
	} else {
		slice = make([]*OvnConfig, len(l.items))
		copy(slice, l.items)
	}
	return slice
}

// Each runs the given function for each item of the list, in order. If the function
// returns false the iteration stops, otherwise it continues till all the elements
// of the list have been processed.
func (l *OvnConfigList) Each(f func(item *OvnConfig) bool) {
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
func (l *OvnConfigList) Range(f func(index int, item *OvnConfig) bool) {
	if l == nil {
		return
	}
	for index, item := range l.items {
		if !f(index, item) {
			break
		}
	}
}
