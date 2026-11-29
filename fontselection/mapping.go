package fontselection

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/npillmayer/khipu/dimen"
	"gopkg.in/yaml.v3"
)

type fontMap struct {
	Default   string   `yaml:"default"`
	Fallbacks []string `yaml:"fallbacks"`
	Rules     []struct {
		Family string `yaml:"family"`
		Weight int    `yaml:"weight"`
		Slant  string `yaml:"slant"`
		Path   string `yaml:"path"`
	} `yaml:"rules"`
}

// LoadMapping reads the local YAML format shared by tycli and demo. Font paths
// resolve relative to the YAML file; rules and fallbacks retain authored order.
// This constructs a request only: Prepare loads and validates the named fonts.
// Unknown fields, duplicate keys and multiple YAML documents are rejected.
func LoadMapping(path string) (request *Request, err error) {
	if path == "" {
		return nil, fmt.Errorf("font mapping file is required")
	}
	defer func() {
		if err != nil {
			err = fmt.Errorf("font mapping %q: %w", path, err)
		}
	}()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m fontMap
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	if err := d.Decode(&m); err != nil {
		return nil, err
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("expected exactly one YAML document")
	}
	resolve := func(p string) string {
		if p == "" || filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(filepath.Dir(path), p)
	}
	r := &Request{Settings: Settings{DefaultPath: resolve(m.Default), Size: 12 * dimen.BP}}
	if m.Default == "" {
		return nil, fmt.Errorf("default font path required")
	}
	for _, p := range m.Fallbacks {
		if p == "" {
			return nil, fmt.Errorf("empty fallback path")
		}
		r.Fallbacks = append(r.Fallbacks, resolve(p))
	}
	for _, rule := range m.Rules {
		r.Rules = append(r.Rules, Rule{Family: rule.Family, Weight: rule.Weight, Slant: rule.Slant, Path: resolve(rule.Path)})
	}
	return r, nil
}
