package app

import (
	"github.com/helmfile/helmfile/pkg/environment"
	"github.com/helmfile/helmfile/pkg/state"
	"github.com/helmfile/helmfile/pkg/yaml"
)

type LoadOpts struct {
	Selectors   []string
	Environment state.SubhelmfileEnvironmentSpec

	// ParentEnvironment is the merged environment from the parent helmfile, used as template context for sub-helmfile values
	ParentEnvironment *environment.Environment

	RetainValuesFiles bool

	// CalleePath is the absolute path to the file being loaded
	CalleePath string

	Reverse bool

	Filter bool
}

func (o LoadOpts) DeepCopy() LoadOpts {
	bytes, err := yaml.Marshal(o)
	if err != nil {
		panic(err)
	}

	new := LoadOpts{}
	if err := yaml.Unmarshal(bytes, &new); err != nil {
		panic(err)
	}

	if o.ParentEnvironment != nil {
		envCopy := o.ParentEnvironment.DeepCopy()
		new.ParentEnvironment = &envCopy
	}

	return new
}
