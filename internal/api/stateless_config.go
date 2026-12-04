// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: MIT

package api

// StatelessConfig holds the configuration for the stateless plugin.
type StatelessConfig struct {
	LeaseTimes LeaseTimes `yaml:"leaseTimes"`
}
