# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.0] - 2026-12-10

### Added

- Add individual installation
- Add new function for handling responses

### Changed

- Update the `Menu` struct and how it is used
- Update the main function to use the new menu function
- Update the `render` function to display the state

### Removed

- Remove `Step` struct
- Remove TODO comments

## [0.3.0] - 2026-12-05

### Added

- Add git installation and configuration
- Add new `userName` and `userEmail` variables

## [0.2.0] - 2026-12-04

### Added

- Add `download` function
- Add `dir` package for manage user folder
- Use the `Init` function from the `dir` package within the `main` function to initialize `HomeDir` and `ConfigDir`
- Add new `vet-all` command to justfile
- Add `steps_linux` and `steps_darwin` depending on the GOOS
- Add `homebrew_darwin.go` to manage the Homebrew installation on Mac

### Changed

- Unify the `executor` function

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
