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
	"io"

	jsoniter "github.com/json-iterator/go"
	"github.com/openshift-online/ocm-api-model/clientapi/helpers"
)

// MarshalOvnConfig writes a value of the 'ovn_config' type to the given writer.
func MarshalOvnConfig(object *OvnConfig, writer io.Writer) error {
	stream := helpers.NewStream(writer)
	WriteOvnConfig(object, stream)
	err := stream.Flush()
	if err != nil {
		return err
	}
	return stream.Error
}

// WriteOvnConfig writes a value of the 'ovn_config' type to the given stream.
func WriteOvnConfig(object *OvnConfig, stream *jsoniter.Stream) {
	count := 0
	stream.WriteObjectStart()
	var present_ bool
	present_ = len(object.fieldSet_) > 0 && object.fieldSet_[0]
	if present_ {
		if count > 0 {
			stream.WriteMore()
		}
		stream.WriteObjectField("join_ipv4")
		stream.WriteString(object.joinIpv4)
		count++
	}
	present_ = len(object.fieldSet_) > 1 && object.fieldSet_[1]
	if present_ {
		if count > 0 {
			stream.WriteMore()
		}
		stream.WriteObjectField("masquerade_ipv4")
		stream.WriteString(object.masqueradeIpv4)
		count++
	}
	present_ = len(object.fieldSet_) > 2 && object.fieldSet_[2]
	if present_ {
		if count > 0 {
			stream.WriteMore()
		}
		stream.WriteObjectField("transit_ipv4")
		stream.WriteString(object.transitIpv4)
	}
	stream.WriteObjectEnd()
}

// UnmarshalOvnConfig reads a value of the 'ovn_config' type from the given
// source, which can be an slice of bytes, a string or a reader.
func UnmarshalOvnConfig(source interface{}) (object *OvnConfig, err error) {
	iterator, err := helpers.NewIterator(source)
	if err != nil {
		return
	}
	object = ReadOvnConfig(iterator)
	err = iterator.Error
	return
}

// ReadOvnConfig reads a value of the 'ovn_config' type from the given iterator.
func ReadOvnConfig(iterator *jsoniter.Iterator) *OvnConfig {
	object := &OvnConfig{
		fieldSet_: make([]bool, 3),
	}
	for {
		field := iterator.ReadObject()
		if field == "" {
			break
		}
		switch field {
		case "join_ipv4":
			value := iterator.ReadString()
			object.joinIpv4 = value
			object.fieldSet_[0] = true
		case "masquerade_ipv4":
			value := iterator.ReadString()
			object.masqueradeIpv4 = value
			object.fieldSet_[1] = true
		case "transit_ipv4":
			value := iterator.ReadString()
			object.transitIpv4 = value
			object.fieldSet_[2] = true
		default:
			iterator.ReadAny()
		}
	}
	return object
}
