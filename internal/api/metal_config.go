// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: MIT

package api

type Inventory struct {
	Name       string `yaml:"name"`
	MacAddress string `yaml:"macAddress"`
}

type Filter struct {
	MacPrefix []string `yaml:"macPrefix"`
}

type MetalConfig struct {
	NamePrefix  string      `yaml:"namePrefix"`
	Inventories []Inventory `yaml:"hosts"`
	Filter      Filter      `yaml:"filter"`
}
