Feature: Python builder
  Blubber supports a specialized Python builder for easy and consistent
  dependency installation and setup for Python projects.

  Starting with Blubber `v0.23.0`, the Python builder creates and activates a
  virtual environment (`python -m venv`, at `/opt/lib/venv` by default) before
  installing dependencies. Base images that do not include Python's `ensurepip`
  module (such as Debian/Ubuntu images like `debian:trixie` or
  `docker-registry.wikimedia.org/python3-bookworm`) must explicitly install
  `python3-venv` under `apt.packages` (see the `use-system-site-packages`
  example below).

  **Upgrading from `v0.22.0` or earlier:** Prior to `v0.23.0`, Blubber did not
  create a virtual environment and did not require `python3-venv`. If your
  build fails after upgrading `# syntax` to `v0.23.0` or newer with
  `ensurepip is not available`, add `python3-venv` to `apt.packages`.

  Background:
    Given "examples/hello-world-python" as a working directory

  @set1
  Scenario: Installing Python application dependencies
    Given this "blubber.yaml"
      """
      version: v4
      variants:
        hello:
          base: python:3.14-trixie
          builders:
            - python:
                version: python3
                requirements: [requirements.txt]
          copies: [local]
          entrypoint: [python3, hello.py]
      """
    When you build and run the "hello" variant
    Then the entrypoint will have run successfully

  @set2
  Scenario: Installing Python application using use-system-site-packages
    Given this "blubber.yaml"
      """
      version: v4
      variants:
        hello:
          base: debian:trixie
          apt:
            packages:
            - python3-venv
            - python3-colors
          builders:
            - python:
                version: python3
                requirements: [alt-requirements.txt]
                use-system-site-packages: true
          copies: [local]
          entrypoint: [python3, hello.py]
      """
    When you build and run the "hello" variant
    Then the entrypoint will have run successfully

  @set1
  Scenario: Installing specific versions of core Python packages
    Given this "blubber.yaml"
      """
      version: v4
      variants:
        hello:
          base: python:3.14-trixie
          builders:
            - python:
                version: python3
                requirements: [requirements.txt]
                pip-version: "~=26.0"
                setuptools-version: "~=81.0"
                tox-version: "4.49.1"
                wheel-version: "~=0.46.3"
          copies: [local]
          entrypoint: [python3, hello.py]
      """
    When you build and run the "hello" variant
    Then the entrypoint will have run successfully

  @set2
  Scenario: Installing Python application dependencies via Poetry
    Given this "blubber.yaml"
      """
      version: v4
      variants:
        hello:
          base: python:3.14-trixie
          builders:
            - python:
                version: python3
                poetry:
                  version: ==1.5.1
                requirements: [pyproject.toml, poetry.lock]
          copies: [local]
          entrypoint: [poetry, run, python3, hello.py]
      """
    When you build and run the "hello" variant
    Then the entrypoint will have run successfully

  @set3
  Scenario: Installing Python application dependencies via Poetry 2 with only main
    Given this "blubber.yaml"
      """
      version: v4
      variants:
        hello:
          base: python:3.14-trixie
          builders:
            - python:
                version: python3
                poetry:
                  version: ==2.0.1
                  only: main
                requirements: [pyproject.toml, poetry.lock]
          copies: [local]
          entrypoint: [poetry, run, python3, hello.py]
      """
    When you build and run the "hello" variant
    Then the entrypoint will have run successfully

  @set4
  Scenario: Installing Python application dependencies via Poetry 2 without dev group
    Given this "blubber.yaml"
      """
      version: v4
      variants:
        hello:
          base: python:3.14-trixie
          builders:
            - python:
                version: python3
                poetry:
                  version: ==2.0.1
                  without: dev
                requirements: [pyproject.toml, poetry.lock]
          copies: [local]
          entrypoint: [poetry, run, python3, hello.py]
      """
    When you build and run the "hello" variant
    Then the entrypoint will have run successfully

  @set3
  Scenario: Installing Poetry without installing dependencies
    Given this "blubber.yaml"
      """
      version: v4
      variants:
        hello:
          base: python:3.14-trixie
          builders:
            - python:
                version: python3
                poetry:
                  version: ==2.0.1
                  no-install: true
          entrypoint: [poetry, --version]
      """
    When you build and run the "hello" variant
    Then the entrypoint will have run successfully
