// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: MIT

package api

type BluefieldConfig struct {
	BluefieldIP string     `yaml:"bluefieldIP"`
	LeaseTimes  LeaseTimes `yaml:"leaseTimes"`
}
