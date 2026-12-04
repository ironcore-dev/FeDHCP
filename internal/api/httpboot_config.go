// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: MIT

package api

type HttpBootConfig struct {
	BootFile       string `yaml:"bootFile"`
	ClientSpecific bool   `yaml:"clientSpecific"`
}
