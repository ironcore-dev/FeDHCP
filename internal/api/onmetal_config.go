// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: MIT

package api

type PrefixDelegation struct {
	Length int `yaml:"length"`
}

type OnMetalConfig struct {
	PrefixDelegation PrefixDelegation `yaml:"prefixDelegation"`
	LeaseTimes       LeaseTimes       `yaml:"leaseTimes"`
}
