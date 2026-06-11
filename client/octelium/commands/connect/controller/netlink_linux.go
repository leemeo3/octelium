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
	stderrors "errors"
	"strings"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

var (
	netlinkRouteListFunc = netlink.RouteList
	netlinkAddrListFunc  = netlink.AddrList
)

func isNetlinkAddressFamilyUnsupported(err error) bool {
	if err == nil {
		return false
	}

	return stderrors.Is(err, unix.EAFNOSUPPORT) ||
		strings.Contains(strings.ToLower(err.Error()), "address family not supported")
}

func netlinkRouteList(link netlink.Link, family int) ([]netlink.Route, error) {
	routes, err := netlinkRouteListFunc(link, family)
	if err == nil || family != netlink.FAMILY_ALL || !isNetlinkAddressFamilyUnsupported(err) {
		return routes, err
	}

	return netlinkRouteListByFamily(link, err)
}

func netlinkRouteListByFamily(link netlink.Link, originalErr error) ([]netlink.Route, error) {
	var ret []netlink.Route
	var found bool

	for _, family := range []int{netlink.FAMILY_V4, netlink.FAMILY_V6} {
		routes, err := netlinkRouteListFunc(link, family)
		if err != nil {
			if isNetlinkAddressFamilyUnsupported(err) {
				continue
			}
			return nil, err
		}

		found = true
		ret = append(ret, routes...)
	}

	if found {
		return ret, nil
	}

	return nil, originalErr
}

func netlinkAddrList(link netlink.Link, family int) ([]netlink.Addr, error) {
	addrs, err := netlinkAddrListFunc(link, family)
	if err == nil || family != netlink.FAMILY_ALL || !isNetlinkAddressFamilyUnsupported(err) {
		return addrs, err
	}

	return netlinkAddrListByFamily(link, err)
}

func netlinkAddrListByFamily(link netlink.Link, originalErr error) ([]netlink.Addr, error) {
	var ret []netlink.Addr
	var found bool

	for _, family := range []int{netlink.FAMILY_V4, netlink.FAMILY_V6} {
		addrs, err := netlinkAddrListFunc(link, family)
		if err != nil {
			if isNetlinkAddressFamilyUnsupported(err) {
				continue
			}
			return nil, err
		}

		found = true
		ret = append(ret, addrs...)
	}

	if found {
		return ret, nil
	}

	return nil, originalErr
}
