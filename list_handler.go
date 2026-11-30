// Adapted from github.com/posteo/go-agentx/list_handler.go.
// Copyright 2018 The agentx authors. LGPLv3 with static-linking exception.
// See vendor/github.com/posteo/go-agentx/LICENSE.

package main

import (
	"sort"

	"github.com/posteo/go-agentx"
	"github.com/posteo/go-agentx/pdu"
	"github.com/posteo/go-agentx/value"
)

// ListHandler is an immutable subtree snapshot once its OIDs have been sorted.
type ListHandler struct {
	oids  []value.OID
	items map[string]*agentx.ListItem
}

func (l *ListHandler) set(oid value.OID, typ pdu.VariableType, v interface{}) {
	if l.items == nil {
		l.items = make(map[string]*agentx.ListItem)
	}
	l.oids = append(l.oids, oid)
	l.items[oid.String()] = &agentx.ListItem{Type: typ, Value: v}
}

func (l *ListHandler) Get(oid value.OID) (value.OID, pdu.VariableType, interface{}, error) {
	if item := l.items[oid.String()]; item != nil {
		return oid, item.Type, item.Value, nil
	}
	return nil, pdu.VariableTypeNoSuchObject, nil, nil
}

func (l *ListHandler) GetNext(from value.OID, includeFrom bool, to value.OID) (value.OID, pdu.VariableType, interface{}, error) {
	i := sort.Search(len(l.oids), func(i int) bool {
		order := compareOids(l.oids[i], from)
		return order > 0 || (includeFrom && order == 0)
	})
	if i < len(l.oids) && (len(to) == 0 || compareOids(l.oids[i], to) < 0) {
		return l.Get(l.oids[i])
	}
	return nil, pdu.VariableTypeEndOfMIBView, nil, nil
}
