package config

import (
	"gitlab.wikimedia.org/repos/releng/blubber/build"
)

// PythonPoetryVenvs is the path where Poetry will create virtual environments.
const PythonPoetryVenvs = LocalLibPrefix + "/poetry"

// DefaultPythonVenv is the default path of the virtualenv managed by Blubber.
const DefaultPythonVenv = LocalLibPrefix + "/venv"

// DefaultPythonSetuptoolsVersion defines the default version specifier for
// setuptools.
const DefaultPythonSetuptoolsVersion = "!=60.9.0"

// PythonConfig holds configuration fields related to pre-installation of project
// dependencies via PIP.
type PythonConfig struct {
	// Python binary to use when installing dependencies
	Version string `json:"version"`

	// Install requirements from given files
	Requirements RequirementsConfig `json:"requirements" validate:"omitempty,uniqueartifacts,dive"`

	UseSystemSitePackages Flag `json:"use-system-site-packages"`

	UseNoDepsFlag Flag `json:"no-deps"`

	// Specify a specific version of pip to install (T418253)
	PipVersion string `json:"pip-version"`

	// Use Poetry for package management
	Poetry PoetryConfig `json:"poetry"`

	// Use uv for package management
	Uv UvConfig `json:"uv"`

	// Specify a specific version of setuptools to install (T418253)
	SetuptoolsVersion string `json:"setuptools-version"`

	// Specify a specific version of tox to install (T346226)
	ToxVersion string `json:"tox-version"`

	// Specify an existing venv path
	Venv string `json:"venv"`

	// Specify a specific version of wheel to install (T418253)
	WheelVersion string `json:"wheel-version"`
}

// PoetryConfig holds configuration fields related to installation of project
// dependencies via Poetry.
type PoetryConfig struct {
	Version   string `json:"version" validate:"omitempty,pypkgver"`
	Devel     Flag   `json:"devel"`
	Only      string `json:"only" validate:"omitempty"`
	Without   string `json:"without" validate:"omitempty"`
	NoInstall Flag   `json:"no-install"`
}

// UvConfig holds configuration fields related to installation of project
// dependencies via uv.
type UvConfig struct {
	Version string   `json:"version" validate:"omitempty,pypkgver"`
	NoGroup []string `json:"no-group"`
	UvPip   Flag     `json:"uvpip"`
}

// Dependencies returns variant dependencies.
func (pc PythonConfig) Dependencies() []string {
	return pc.Requirements.Dependencies()
}

// Merge takes another PythonConfig and merges its fields into this one's,
// overwriting both the dependencies flag and requirements.
func (pc *PythonConfig) Merge(pc2 PythonConfig) {
	pc.UseSystemSitePackages.Merge(pc2.UseSystemSitePackages)
	pc.UseNoDepsFlag.Merge(pc2.UseNoDepsFlag)
	pc.Poetry.Merge(pc2.Poetry)
	pc.Uv.Merge(pc2.Uv)
	if pc2.Version != "" {
		pc.Version = pc2.Version
	}

	if pc2.Requirements != nil {
		pc.Requirements = pc2.Requirements
	}

	if pc2.PipVersion != "" {
		pc.PipVersion = pc2.PipVersion
	}

	if pc2.SetuptoolsVersion != "" {
		pc.SetuptoolsVersion = pc2.SetuptoolsVersion
	}

	if pc2.ToxVersion != "" {
		pc.ToxVersion = pc2.ToxVersion
	}

	if pc2.WheelVersion != "" {
		pc.WheelVersion = pc2.WheelVersion
	}

	if pc2.Venv != "" {
		pc.Venv = pc2.Venv
	}
}

// Merge two PoetryConfig structs.
func (pc *PoetryConfig) Merge(pc2 PoetryConfig) {
	if pc2.Version != "" {
		pc.Version = pc2.Version
	}
	pc.Devel.Merge(pc2.Devel)
	if pc2.Only != "" {
		pc.Only = pc2.Only
	}
	if pc2.Without != "" {
		pc.Without = pc2.Without
	}
	pc.NoInstall.Merge(pc2.NoInstall)
}

// Merge two UvConfig structs.
func (pc *UvConfig) Merge(pc2 UvConfig) {
	if pc2.Version != "" {
		pc.Version = pc2.Version
	}
	if pc2.NoGroup != nil {
		pc.NoGroup = pc2.NoGroup
	}
	pc.UvPip.Merge(pc2.UvPip)
}

// InstructionsForPhase injects instructions into the build related to Python
// dependency installation.
//
// # PhasePrivileged
//
// Ensures that the newest versions of setuptools, wheel, tox, and pip are
// installed.
//
// # PhasePreInstall
//
// Sets up Python wheels under the shared library directory (/opt/lib/python)
// for dependencies found in the declared requirements files. Installing
// dependencies during the build.PhasePreInstall phase allows a compiler
// implementation (e.g. Docker) to produce cache-efficient output so only
// changes to the given requirements files will invalidate these steps of the
// image build.
//
// Injects build.Env instructions for PIP_WHEEL_DIR and PIP_FIND_LINKS that
// will cause future executions of `pip install` (and by extension, `tox`) to
// consider packages from the shared library directory first.
//
// # PhasePostInstall
//
// Injects a build.Env instruction for PIP_NO_INDEX that will cause future
// executions of `pip install` and `tox` to consider _only_ packages from the
// shared library directory, helping to speed up image builds by reducing
// network requests from said commands.
func (pc PythonConfig) InstructionsForPhase(phase build.Phase) []build.Instruction {
	ins := []build.Instruction{}

	if !pc.isEnabled() {
		return ins
	}

	// This only does something for build.PhasePreInstall
	ins = append(ins, pc.Requirements.InstructionsForPhase(phase)...)

	python := pc.version()

	switch phase {
	case build.PhasePreInstall:
		venv := pc.venvPath()

		venvSetupCmd := []string{"-m", "venv", venv}
		if pc.UseSystemSitePackages.True {
			venvSetupCmd = append(venvSetupCmd, "--system-site-packages")
		}
		ins = append(ins, build.Run{python, venvSetupCmd})

		// "Activate" the virtualenv
		ins = append(ins, build.Env{map[string]string{
			"VIRTUAL_ENV": venv,
			"PATH":        venv + "/bin:$PATH",
		}})
		ins = append(ins, pc.setupPipAndPoetryAndUv()...)

		switch {
		case pc.usePoetry():
			ins = append(ins, build.CreateDirectory(PythonPoetryVenvs))

			if !pc.Poetry.NoInstall.True {
				cmd := []string{"install", "--no-root"}

				// Poetry 2.x
				if pc.Poetry.Only != "" {
					cmd = append(cmd, "--only", pc.Poetry.Only)
				}
				if pc.Poetry.Without != "" {
					cmd = append(cmd, "--without", pc.Poetry.Without)
				}

				// Poetry 1.x
				if pc.Poetry.Only == "" && pc.Poetry.Without == "" && !pc.Poetry.Devel.True {
					cmd = append(cmd, "--no-dev")
				}

				ins = append(ins, build.Run{"poetry", cmd})
			}

		case pc.useUv():
			var cmd []string

			if pc.Uv.UvPip.True {
				// Install using `uv pip install -r <requirements>`
				cmd = append(cmd, "pip", "install")
				cmd = append(cmd, pc.RequirementsArgs()...)
			} else {
				// Install using `uv sync`. --frozen fails the build if
				// uv.lock is out of date rather than re-resolving and
				// rewriting the lockfile inside the image. --inexact stops
				// uv from uninstalling packages absent from the lockfile,
				// preserving the tooling (e.g. tox) Blubber installs into
				// the shared venv, in line with the pip and Poetry paths.
				cmd = append(cmd, "sync", "--frozen", "--inexact")
				for _, group := range pc.Uv.NoGroup {
					cmd = append(cmd, "--no-group", group)
				}
			}

			ins = append(ins, build.Run{"uv", cmd})

		default:
			args := pc.RequirementsArgs()
			if args != nil {
				installCmd := []string{"-m", "pip", "install"}
				if pc.UseNoDepsFlag.True {
					installCmd = append(installCmd, "--no-deps")
				}
				ins = append(ins, build.Run{python, append(installCmd, args...)})
			}
		}

	case build.PhasePostInstall:
		if !pc.usePoetry() {
			if pc.UseNoDepsFlag.True {
				// Ensure requirements has all transitive dependencies
				ins = append(ins, build.Run{
					python, []string{
						"-m", "pip", "check",
					},
				})
			}
		}
	}

	return ins
}

func (pc PythonConfig) isEnabled() bool {
	return pc.Version != "" && (pc.Requirements != nil || (pc.usePoetry() && pc.Poetry.NoInstall.True))
}

func (pc PythonConfig) setupPipAndPoetryAndUv() []build.Instruction {
	ins := []build.Instruction{}

	ins = append(ins, build.RunAll{[]build.Run{
		{pc.version(), []string{"-m", "pip", "install", "-U", pc.setuptoolsPackage()}},
		{pc.version(), []string{"-m", "pip", "install", "-U", pc.wheelPackage(), pc.toxPackage(), pc.pipPackage()}},
	}})

	if pc.usePoetry() {
		ins = append(ins, build.Env{map[string]string{
			"POETRY_VIRTUALENVS_PATH": PythonPoetryVenvs,
		}})
		ins = append(ins, build.Run{
			pc.version(), []string{
				"-m", "pip", "install", "-U", pc.poetryPackage(),
			},
		})
	} else if pc.useUv() {
		// uv ignores the active virtualenv when syncing a project; point it
		// at the Blubber managed venv so dependencies land in the same
		// environment used by the pip and Poetry code paths.
		ins = append(ins, build.Env{map[string]string{
			"UV_PROJECT_ENVIRONMENT": pc.venvPath(),
		}})
		ins = append(ins, build.Run{
			pc.version(), []string{
				"-m", "pip", "install", "-U", pc.uvPackage(),
			},
		})
	}

	return ins
}

// RequirementsArgs returns the configured requirements as pip `-r` arguments.
func (pc PythonConfig) RequirementsArgs() []string {
	if pc.Requirements == nil || len(pc.Requirements) == 0 {
		return nil
	}

	args := make([]string, len(pc.Requirements)*2)

	for i, req := range pc.Requirements {
		args[i*2] = "-r"
		args[(i*2)+1] = req.EffectiveDestination()
	}

	return args
}

func (pc PythonConfig) pipPackage() string {
	if pc.PipVersion == "" && pc.version()[0:7] == "python2" {
		return "pip<21"
	}

	return "pip" + pyVersionSpecifier(pc.PipVersion)
}

func (pc PythonConfig) version() string {
	if pc.Version == "" {
		return "python"
	}

	return pc.Version
}

func (pc PythonConfig) venvPath() string {
	if pc.Venv == "" {
		return DefaultPythonVenv
	}

	return pc.Venv
}

func (pc PythonConfig) usePoetry() bool {
	return pc.Poetry.Version != ""
}

func (pc PythonConfig) poetryPackage() string {
	return "poetry" + pyVersionSpecifier(pc.Poetry.Version)
}

func (pc PythonConfig) useUv() bool {
	return pc.Uv.Version != ""
}

func (pc PythonConfig) uvPackage() string {
	return "uv" + pyVersionSpecifier(pc.Uv.Version)
}

func (pc PythonConfig) setuptoolsPackage() string {
	if pc.SetuptoolsVersion == "" {
		return "setuptools" + DefaultPythonSetuptoolsVersion
	}

	return "setuptools" + pyVersionSpecifier(pc.SetuptoolsVersion)
}

func (pc PythonConfig) toxPackage() string {
	return "tox" + pyVersionSpecifier(pc.ToxVersion)
}

func (pc PythonConfig) wheelPackage() string {
	return "wheel" + pyVersionSpecifier(pc.WheelVersion)
}

// pyVersionSpecifier converts bare numeric versions to "=={version}" and
// assumes all else to be a valid Python package version requirement.
func pyVersionSpecifier(version string) string {
	if version != "" && '0' <= version[0] && version[0] <= '9' {
		return "==" + version
	}

	return version
}
