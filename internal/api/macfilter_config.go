// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: MIT

package api

type MACFilterConfig struct {
	AllowList []string `yaml:"allowList"`
	DenyList  []string `yaml:"denyList"`
}
