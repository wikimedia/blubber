package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"gitlab.wikimedia.org/repos/releng/blubber/build"
	"gitlab.wikimedia.org/repos/releng/blubber/config"
)

func TestPythonConfigYAMLMerge(t *testing.T) {
	cfg, err := config.ReadYAMLConfig([]byte(`---
    version: v4
    base: foo
    python:
      version: python2.7
      requirements: [requirements.txt]
      tox-version: 4.11.1
    variants:
      test:
        python:
          version: python3
          requirements: [other-requirements.txt, requirements-test.txt]
          pip-version: ">=26.0.1,==26.*"
          setuptools-version: "<=81.0.0"
          tox-version: 4.11.2
          wheel-version: "~=0.46"
          use-system-site-packages: true`))

	if assert.NoError(t, err) {
		assert.Equal(t, config.RequirementsConfig{
			{From: "local", Source: "requirements.txt"},
		}, cfg.Python.Requirements)
		assert.Equal(t, "python2.7", cfg.Python.Version)

		err = config.ExpandIncludesAndCopies(cfg, "test")
		assert.Nil(t, err)

		variant, err := config.GetVariant(cfg, "test")

		if assert.NoError(t, err) {
			assert.Equal(t, config.RequirementsConfig{
				{From: "local", Source: "other-requirements.txt"},
				{From: "local", Source: "requirements-test.txt"},
			}, variant.Python.Requirements)
			assert.Equal(t, "python3", variant.Python.Version)
			assert.Equal(t, true, variant.Python.UseSystemSitePackages.True)
			assert.Equal(t, ">=26.0.1,==26.*", variant.Python.PipVersion)
			assert.Equal(t, "<=81.0.0", variant.Python.SetuptoolsVersion)
			assert.Equal(t, "4.11.2", variant.Python.ToxVersion)
			assert.Equal(t, "~=0.46", variant.Python.WheelVersion)
		}
	}
}

func TestPythonConfigYAMLMergeEmpty(t *testing.T) {
	cfg, err := config.ReadYAMLConfig([]byte(`---
    version: v4
    base: foo
    python:
      requirements: [requirements.txt]
    variants:
      test:
        python:
          requirements: []`))

	if assert.NoError(t, err) {
		assert.Equal(t, config.RequirementsConfig{
			{From: "local", Source: "requirements.txt"},
		}, cfg.Python.Requirements)

		err = config.ExpandIncludesAndCopies(cfg, "test")
		assert.Nil(t, err)

		variant, err := config.GetVariant(cfg, "test")

		if assert.NoError(t, err) {
			assert.Equal(t, config.RequirementsConfig{}, variant.Python.Requirements)
		}
	}
}

func TestPythonConfigInstructionsNoRequirementsWithVersion(t *testing.T) {
	cfg := config.PythonConfig{
		Version: "python2.7",
	}

	t.Run("PhasePrivileged", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivileged))
	})

	t.Run("PhasePrivilegeDropped", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivilegeDropped))
	})

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePreInstall))
	})

	t.Run("PhasePostInstall", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePostInstall))
	})
}

func TestPythonConfigInstructionsNoRequirementsNoVersion(t *testing.T) {
	cfg := config.PythonConfig{}

	t.Run("PhasePrivileged", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivileged))
	})

	t.Run("PhasePrivilegeDropped", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivilegeDropped))
	})

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePreInstall))
	})

	t.Run("PhasePostInstall", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePostInstall))
	})
}

func TestPythonConfigInstructionsEmptyRequirementsWithVersion(t *testing.T) {
	cfg := config.PythonConfig{
		Version:      "python3",
		Requirements: config.RequirementsConfig{},
	}

	t.Run("PhasePrivileged", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivileged))
	})

	t.Run("PhasePrivilegeDropped", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivilegeDropped))
	})

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Run{Command: "python3", Arguments: []string{"-m", "venv", "/opt/lib/venv"}},
				build.Env{Definitions: map[string]string{"PATH": "/opt/lib/venv/bin:$PATH", "VIRTUAL_ENV": "/opt/lib/venv"}},
				build.RunAll{Runs: []build.Run{
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox", "pip"}}}}},
			cfg.InstructionsForPhase(build.PhasePreInstall))
	})

	t.Run("PhasePostInstall", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePostInstall))
	})
}

func TestPythonConfigInstructionsPythonPackageVersions(t *testing.T) {
	cfg := config.PythonConfig{
		Version:           "python3",
		Requirements:      config.RequirementsConfig{},
		PipVersion:        "~=26.0",
		SetuptoolsVersion: "~=81.0",
		ToxVersion:        "4.49.1",
		WheelVersion:      "~=0.46.3",
	}

	t.Run("PhasePrivileged", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivileged))
	})

	t.Run("PhasePrivilegeDropped", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivilegeDropped))
	})

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Contains(t,
			cfg.InstructionsForPhase(build.PhasePreInstall),
			build.RunAll{Runs: []build.Run{
				{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "setuptools~=81.0"}},
				{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "wheel~=0.46.3", "tox==4.49.1", "pip~=26.0"}}},
			},
		)
	})

	t.Run("PhasePostInstall", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePostInstall))
	})
}

func TestPythonConfigInstructionsWithRequirements(t *testing.T) {
	cfg := config.PythonConfig{
		Version: "python2.7",
		Requirements: config.RequirementsConfig{
			{From: "local", Source: "requirements.txt"},
			{From: "local", Source: "requirements-test.txt"},
			{From: "local", Source: "docs/requirements.txt"},
		},
	}

	t.Run("PhasePrivileged", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivileged))
	})

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Copy{Sources: []string{"requirements.txt", "requirements-test.txt"}, Destination: "./", Exclude: []string{}},
				build.Copy{Sources: []string{"docs/requirements.txt"}, Destination: "docs/", Exclude: []string{}},
				build.Run{Command: "python2.7", Arguments: []string{"-m", "venv", "/opt/lib/venv"}},
				build.Env{Definitions: map[string]string{"PATH": "/opt/lib/venv/bin:$PATH", "VIRTUAL_ENV": "/opt/lib/venv"}},
				build.RunAll{Runs: []build.Run{
					{Command: "python2.7", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
					{Command: "python2.7", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox", "pip<21"}},
				}},
				build.Run{
					Command: "python2.7",
					Arguments: []string{
						"-m",
						"pip",
						"install",
						"-r",
						"requirements.txt",
						"-r",
						"requirements-test.txt",
						"-r",
						"docs/requirements.txt",
					}},
			},
			cfg.InstructionsForPhase(build.PhasePreInstall),
		)
	})

	t.Run("PhasePrivilegeDropped", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivilegeDropped))
	})

	t.Run("PhasePostInstall", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePostInstall))
	})
}

func TestPythonConfigUseSystemSitePackages(t *testing.T) {
	cfg := config.PythonConfig{
		Version: "python2.7",
		Requirements: config.RequirementsConfig{
			{From: "local", Source: "requirements.txt"},
			{From: "local", Source: "requirements-test.txt"},
			{From: "local", Source: "docs/requirements.txt"},
		},
		UseSystemSitePackages: config.Flag{True: true},
	}

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Equal(t, []build.Instruction{
			build.Copy{Sources: []string{"requirements.txt", "requirements-test.txt"}, Destination: "./", Exclude: []string{}},
			build.Copy{Sources: []string{"docs/requirements.txt"}, Destination: "docs/", Exclude: []string{}},
			build.Run{Command: "python2.7", Arguments: []string{"-m", "venv", "/opt/lib/venv", "--system-site-packages"}},
			build.Env{Definitions: map[string]string{"PATH": "/opt/lib/venv/bin:$PATH", "VIRTUAL_ENV": "/opt/lib/venv"}},
			build.RunAll{Runs: []build.Run{
				{Command: "python2.7", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
				{Command: "python2.7", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox", "pip<21"}}}},
			build.Run{Command: "python2.7", Arguments: []string{"-m", "pip", "install", "-r", "requirements.txt", "-r", "requirements-test.txt", "-r", "docs/requirements.txt"}}},
			cfg.InstructionsForPhase(build.PhasePreInstall))
	})
}

func TestPythonConfigUseNoDepsFlag(t *testing.T) {
	cfg := config.PythonConfig{
		Version: "python3.9",
		Requirements: config.RequirementsConfig{
			{From: "local", Source: "requirements.txt"},
		},
		UseNoDepsFlag: config.Flag{True: true},
	}

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Copy{Sources: []string{"requirements.txt"}, Destination: "./", Exclude: []string{}},
				build.Run{Command: "python3.9", Arguments: []string{"-m", "venv", "/opt/lib/venv"}},
				build.Env{Definitions: map[string]string{"PATH": "/opt/lib/venv/bin:$PATH", "VIRTUAL_ENV": "/opt/lib/venv"}},
				build.RunAll{Runs: []build.Run{
					{Command: "python3.9", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
					{Command: "python3.9", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox", "pip"}}}},
				build.Run{Command: "python3.9", Arguments: []string{"-m", "pip", "install", "--no-deps", "-r", "requirements.txt"}}},
			cfg.InstructionsForPhase(build.PhasePreInstall),
		)
	})

	t.Run("PhasePostInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Run{"python3.9", []string{"-m", "pip", "check"}},
			},
			cfg.InstructionsForPhase(build.PhasePostInstall),
		)
	})

}

func TestPythonConfigRequirementsArgs(t *testing.T) {
	cfg := config.PythonConfig{
		Requirements: config.RequirementsConfig{
			{From: "local", Source: "foo"},
			{From: "local", Source: "bar"},
			{From: "local", Source: "baz/qux"},
		},
	}

	assert.Equal(t,
		[]string{
			"-r", "foo",
			"-r", "bar",
			"-r", "baz/qux",
		},
		cfg.RequirementsArgs(),
	)
}

func TestPythonConfigToxVersion(t *testing.T) {
	cfg := config.PythonConfig{
		Version: "python3",
		Requirements: config.RequirementsConfig{
			{From: "local", Source: "requirements.txt"},
		},
		ToxVersion: "1.23.4",
	}

	t.Run("tox version honored", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Copy{Sources: []string{"requirements.txt"}, Destination: "./", Exclude: []string{}},
				build.Run{Command: "python3", Arguments: []string{"-m", "venv", "/opt/lib/venv"}},
				build.Env{Definitions: map[string]string{"PATH": "/opt/lib/venv/bin:$PATH", "VIRTUAL_ENV": "/opt/lib/venv"}},
				build.RunAll{Runs: []build.Run{
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox==1.23.4", "pip"}}}},
				build.Run{Command: "python3", Arguments: []string{"-m", "pip", "install", "-r", "requirements.txt"}}},
			cfg.InstructionsForPhase(build.PhasePreInstall),
		)
	})
}

func TestPythonConfigInstructionsWithPoetry(t *testing.T) {
	cfg := config.PythonConfig{
		Version: "python3",
		Requirements: config.RequirementsConfig{
			{From: "local", Source: "pyproject.toml"},
			{From: "local", Source: "poetry.lock"},
		},
		Poetry: config.PoetryConfig{Version: "==1.0.1"},
	}

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Copy{Sources: []string{"pyproject.toml", "poetry.lock"}, Destination: "./", Exclude: []string{}},
				build.Run{Command: "python3", Arguments: []string{"-m", "venv", "/opt/lib/venv"}},
				build.Env{Definitions: map[string]string{"PATH": "/opt/lib/venv/bin:$PATH", "VIRTUAL_ENV": "/opt/lib/venv"}},
				build.RunAll{Runs: []build.Run{
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox", "pip"}}}},
				build.Env{Definitions: map[string]string{"POETRY_VIRTUALENVS_PATH": "/opt/lib/poetry"}},
				build.Run{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "poetry==1.0.1"}},
				build.Run{Command: "mkdir -p", Arguments: []string{"/opt/lib/poetry"}},
				build.Run{Command: "poetry", Arguments: []string{"install", "--no-root", "--no-dev"}}},
			cfg.InstructionsForPhase(build.PhasePreInstall),
		)
	})

	t.Run("PhasePrivilegeDropped", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivilegeDropped))
	})

	t.Run("PhasePostInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{},
			cfg.InstructionsForPhase(build.PhasePostInstall),
		)
	})
}

func TestPythonConfigWithPoetry2Only(t *testing.T) {
	cfg := config.PythonConfig{
		Version: "python3",
		Requirements: config.RequirementsConfig{
			{From: "local", Source: "pyproject.toml"},
			{From: "local", Source: "poetry.lock"},
		},
		Poetry: config.PoetryConfig{
			Version: "==2.2.1",
			Only:    "main",
		},
	}

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Copy{Sources: []string{"pyproject.toml", "poetry.lock"}, Destination: "./", Exclude: []string{}},
				build.Run{Command: "python3", Arguments: []string{"-m", "venv", "/opt/lib/venv"}},
				build.Env{Definitions: map[string]string{"PATH": "/opt/lib/venv/bin:$PATH", "VIRTUAL_ENV": "/opt/lib/venv"}},
				build.RunAll{Runs: []build.Run{
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox", "pip"}}}},
				build.Env{Definitions: map[string]string{"POETRY_VIRTUALENVS_PATH": "/opt/lib/poetry"}},
				build.Run{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "poetry==2.2.1"}},
				build.Run{Command: "mkdir -p", Arguments: []string{"/opt/lib/poetry"}},
				build.Run{Command: "poetry", Arguments: []string{"install", "--no-root", "--only", "main"}}},
			cfg.InstructionsForPhase(build.PhasePreInstall),
		)
	})
}

func TestPythonConfigWithPoetry2Without(t *testing.T) {
	cfg := config.PythonConfig{
		Version: "python3",
		Requirements: config.RequirementsConfig{
			{From: "local", Source: "pyproject.toml"},
			{From: "local", Source: "poetry.lock"},
		},
		Poetry: config.PoetryConfig{
			Version: "==2.2.1",
			Without: "dev,test",
		},
	}

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Copy{Sources: []string{"pyproject.toml", "poetry.lock"}, Destination: "./", Exclude: []string{}},
				build.Run{Command: "python3", Arguments: []string{"-m", "venv", "/opt/lib/venv"}},
				build.Env{Definitions: map[string]string{"PATH": "/opt/lib/venv/bin:$PATH", "VIRTUAL_ENV": "/opt/lib/venv"}},
				build.RunAll{Runs: []build.Run{
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox", "pip"}}}},
				build.Env{Definitions: map[string]string{"POETRY_VIRTUALENVS_PATH": "/opt/lib/poetry"}},
				build.Run{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "poetry==2.2.1"}},
				build.Run{Command: "mkdir -p", Arguments: []string{"/opt/lib/poetry"}},
				build.Run{Command: "poetry", Arguments: []string{"install", "--no-root", "--without", "dev,test"}}},
			cfg.InstructionsForPhase(build.PhasePreInstall),
		)
	})
}

func TestPythonConfigWithPoetryNoInstall(t *testing.T) {
	cfg := config.PythonConfig{
		Version: "python3",
		Poetry: config.PoetryConfig{
			Version:   "==2.2.1",
			NoInstall: config.Flag{True: true, Set: true},
		},
	}

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Run{Command: "python3", Arguments: []string{"-m", "venv", "/opt/lib/venv"}},
				build.Env{Definitions: map[string]string{"PATH": "/opt/lib/venv/bin:$PATH", "VIRTUAL_ENV": "/opt/lib/venv"}},
				build.RunAll{Runs: []build.Run{
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox", "pip"}}}},
				build.Env{Definitions: map[string]string{"POETRY_VIRTUALENVS_PATH": "/opt/lib/poetry"}},
				build.Run{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "poetry==2.2.1"}},
				build.Run{Command: "mkdir -p", Arguments: []string{"/opt/lib/poetry"}}},
			cfg.InstructionsForPhase(build.PhasePreInstall),
		)
	})

	t.Run("PhasePrivilegeDropped", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivilegeDropped))
	})

	t.Run("PhasePostInstall", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePostInstall))
	})
}

func TestPythonConfigWithPoetryNoInstallAndRequirements(t *testing.T) {
	cfg := config.PythonConfig{
		Version: "python3",
		Requirements: config.RequirementsConfig{
			{From: "local", Source: "pyproject.toml"},
			{From: "local", Source: "poetry.lock"},
		},
		Poetry: config.PoetryConfig{
			Version:   "==2.2.1",
			NoInstall: config.Flag{True: true, Set: true},
		},
	}

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Copy{Sources: []string{"pyproject.toml", "poetry.lock"}, Destination: "./", Exclude: []string{}},
				build.Run{Command: "python3", Arguments: []string{"-m", "venv", "/opt/lib/venv"}},
				build.Env{Definitions: map[string]string{"PATH": "/opt/lib/venv/bin:$PATH", "VIRTUAL_ENV": "/opt/lib/venv"}},
				build.RunAll{Runs: []build.Run{
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox", "pip"}}}},
				build.Env{Definitions: map[string]string{"POETRY_VIRTUALENVS_PATH": "/opt/lib/poetry"}},
				build.Run{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "poetry==2.2.1"}},
				build.Run{Command: "mkdir -p", Arguments: []string{"/opt/lib/poetry"}}},
			cfg.InstructionsForPhase(build.PhasePreInstall),
		)
	})
}

func TestPythonConfigYAMLMergePoetryNoInstall(t *testing.T) {
	cfg, err := config.ReadYAMLConfig([]byte(`---
    version: v4
    base: foo
    python:
      version: python3
      requirements: [pyproject.toml, poetry.lock]
      poetry:
        version: ==2.2.1
        no-install: true
    variants:
      test:
        python:
          poetry:
            version: ==2.2.1
      prod:
        python:
          poetry:
            no-install: false`))

	if assert.NoError(t, err) {
		err = config.ExpandIncludesAndCopies(cfg, "test")
		assert.Nil(t, err)

		testVariant, err := config.GetVariant(cfg, "test")
		if assert.NoError(t, err) {
			assert.Equal(t, "==2.2.1", testVariant.Python.Poetry.Version)
			assert.Equal(t, true, testVariant.Python.Poetry.NoInstall.True)
		}

		err = config.ExpandIncludesAndCopies(cfg, "prod")
		assert.Nil(t, err)

		prodVariant, err := config.GetVariant(cfg, "prod")
		if assert.NoError(t, err) {
			assert.Equal(t, "==2.2.1", prodVariant.Python.Poetry.Version)
			assert.Equal(t, false, prodVariant.Python.Poetry.NoInstall.True)
		}
	}
}

func TestPythonConfigInstructionsWithUv(t *testing.T) {
	cfg := config.PythonConfig{
		Version: "python3",
		Requirements: config.RequirementsConfig{
			{From: "local", Source: "pyproject.toml"},
			{From: "local", Source: "uv.lock"},
		},
		Uv: config.UvConfig{Version: "==0.11.28", NoGroup: []string{"dev", "docs"}},
	}

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Copy{Sources: []string{"pyproject.toml", "uv.lock"}, Destination: "./", Exclude: []string{}},
				build.Run{Command: "python3", Arguments: []string{"-m", "venv", "/opt/lib/venv"}},
				build.Env{Definitions: map[string]string{"PATH": "/opt/lib/venv/bin:$PATH", "VIRTUAL_ENV": "/opt/lib/venv"}},
				build.RunAll{Runs: []build.Run{
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox", "pip"}}}},
				build.Env{Definitions: map[string]string{"UV_PROJECT_ENVIRONMENT": "/opt/lib/venv"}},
				build.Run{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "uv==0.11.28"}},
				build.Run{Command: "uv", Arguments: []string{"sync", "--frozen", "--inexact", "--no-group", "dev", "--no-group", "docs"}}},
			cfg.InstructionsForPhase(build.PhasePreInstall),
		)
	})

	t.Run("PhasePrivilegeDropped", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivilegeDropped))
	})

	t.Run("PhasePostInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{},
			cfg.InstructionsForPhase(build.PhasePostInstall),
		)
	})
}

func TestPythonConfigInstructionsWithUvPip(t *testing.T) {
	cfg := config.PythonConfig{
		Version: "python3",
		Requirements: config.RequirementsConfig{
			{From: "local", Source: "requirements.txt"},
		},
		Uv: config.UvConfig{Version: "==0.11.28", UvPip: config.Flag{True: true}},
	}

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Copy{Sources: []string{"requirements.txt"}, Destination: "./", Exclude: []string{}},
				build.Run{Command: "python3", Arguments: []string{"-m", "venv", "/opt/lib/venv"}},
				build.Env{Definitions: map[string]string{"PATH": "/opt/lib/venv/bin:$PATH", "VIRTUAL_ENV": "/opt/lib/venv"}},
				build.RunAll{Runs: []build.Run{
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox", "pip"}}}},
				build.Env{Definitions: map[string]string{"UV_PROJECT_ENVIRONMENT": "/opt/lib/venv"}},
				build.Run{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "uv==0.11.28"}},
				build.Run{Command: "uv", Arguments: []string{"pip", "install", "-r", "requirements.txt"}}},
			cfg.InstructionsForPhase(build.PhasePreInstall),
		)
	})
}

func TestPythonConfigYAMLMergeUv(t *testing.T) {
	cfg, err := config.ReadYAMLConfig([]byte(`---
    version: v4
    base: foo
    python:
      version: python3
      requirements: [pyproject.toml, uv.lock]
      uv:
        version: ==0.11.28
        no-group: [dev]
    variants:
      test:
        python:
          uv:
            uvpip: true`))

	if assert.NoError(t, err) {
		err = config.ExpandIncludesAndCopies(cfg, "test")
		assert.Nil(t, err)

		variant, err := config.GetVariant(cfg, "test")

		if assert.NoError(t, err) {
			assert.Equal(t, "==0.11.28", variant.Python.Uv.Version)
			assert.Equal(t, []string{"dev"}, variant.Python.Uv.NoGroup)
			assert.Equal(t, true, variant.Python.Uv.UvPip.True)
		}
	}
}

func TestPythonConfigWithVenv(t *testing.T) {
	cfg := config.PythonConfig{
		Version:      "python3",
		Requirements: config.RequirementsConfig{},
		Venv:         "/some/other/venv",
	}

	t.Run("PhasePrivileged", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivileged))
	})

	t.Run("PhasePrivilegeDropped", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePrivilegeDropped))
	})

	t.Run("PhasePreInstall", func(t *testing.T) {
		assert.Equal(t,
			[]build.Instruction{
				build.Run{Command: "python3", Arguments: []string{"-m", "venv", "/some/other/venv"}},
				build.Env{Definitions: map[string]string{"PATH": "/some/other/venv/bin:$PATH", "VIRTUAL_ENV": "/some/other/venv"}},
				build.RunAll{Runs: []build.Run{
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "setuptools!=60.9.0"}},
					{Command: "python3", Arguments: []string{"-m", "pip", "install", "-U", "wheel", "tox", "pip"}}}}},
			cfg.InstructionsForPhase(build.PhasePreInstall))
	})

	t.Run("PhasePostInstall", func(t *testing.T) {
		assert.Empty(t, cfg.InstructionsForPhase(build.PhasePostInstall))
	})
}
