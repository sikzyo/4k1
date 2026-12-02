# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-12-02

### Added

- Add the `mainMenu` and implement options handling
- Add new package `steps`
- Add `FullInstall` function
- Add new commands to `justfile`
- Add `xcode` installer
- Add `executor` for Mac
- Add basic `executor` for Linux

### Changed

- Now `menu/render.go` return an error and executes `clear` command before show menu
- Update the main menu options

## [0.0.3] - 2026-12-01

### Added

- Add input package to capture user input

## [0.0.2] - 2026-12-01

### Added

- Add `shell` for execute commands

## [0.0.1] - 2026-12-01

### Added

- Add `go.mod`
- Add `justfile`
- Add `.gitignore`
- Add `README.md`
- Add `install.sh`
- Add types in `menu.go`
- Add rendering functions for the menu
