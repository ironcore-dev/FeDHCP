// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: MIT

package api

type SubnetLabel struct {
	Key   string `yaml:"key"`
	Value string `yaml:"value"`
}

type OOBConfig struct {
	Namespace    string        `yaml:"namespace"`
	SubnetLabels []SubnetLabel `yaml:"subnetLabels"`
	LeaseTimes   LeaseTimes    `yaml:"leaseTimes"`
}
