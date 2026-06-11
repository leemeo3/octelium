// Copyright Octelium Labs, LLC. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

func TestNetlinkRouteListRetriesSpecificFamiliesWhenFamilyAllUnsupported(t *testing.T) {
	oldRouteList := netlinkRouteListFunc
	defer func() {
		netlinkRouteListFunc = oldRouteList
	}()

	var calls []int
	netlinkRouteListFunc = func(link netlink.Link, family int) ([]netlink.Route, error) {
		calls = append(calls, family)
		switch family {
		case netlink.FAMILY_ALL:
			return nil, unix.EAFNOSUPPORT
		case netlink.FAMILY_V4:
			return []netlink.Route{{Table: 254}}, nil
		case netlink.FAMILY_V6:
			return nil, unix.EAFNOSUPPORT
		default:
			return nil, nil
		}
	}

	routes, err := netlinkRouteList(nil, netlink.FAMILY_ALL)
	require.NoError(t, err)
	require.Len(t, routes, 1)
	assert.Equal(t, 254, routes[0].Table)
	assert.Equal(t, []int{netlink.FAMILY_ALL, netlink.FAMILY_V4, netlink.FAMILY_V6}, calls)
}

func TestNetlinkAddrListRetriesSpecificFamiliesWhenFamilyAllUnsupported(t *testing.T) {
	oldAddrList := netlinkAddrListFunc
	defer func() {
		netlinkAddrListFunc = oldAddrList
	}()

	var calls []int
	netlinkAddrListFunc = func(link netlink.Link, family int) ([]netlink.Addr, error) {
		calls = append(calls, family)
		switch family {
		case netlink.FAMILY_ALL:
			return nil, unix.EAFNOSUPPORT
		case netlink.FAMILY_V4:
			return []netlink.Addr{{Label: "v4"}}, nil
		case netlink.FAMILY_V6:
			return []netlink.Addr{{Label: "v6"}}, nil
		default:
			return nil, nil
		}
	}

	addrs, err := netlinkAddrList(nil, netlink.FAMILY_ALL)
	require.NoError(t, err)
	require.Len(t, addrs, 2)
	assert.Equal(t, []int{netlink.FAMILY_ALL, netlink.FAMILY_V4, netlink.FAMILY_V6}, calls)
}
