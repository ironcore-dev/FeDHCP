// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: MIT

package api

type IPAMConfig struct {
	Namespace string   `yaml:"namespace"`
	Subnets   []string `yaml:"subnets"`
}
