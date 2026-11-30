// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: MIT

package api

import "net"

type NTPConfig struct {
	Servers   []net.IP `yaml:"servers"`
	ServersV6 []net.IP `yaml:"servers_v6"`
}
