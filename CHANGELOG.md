# Changelog

## [0.5.1] - 2026-12-31

### Fixed
- macOS: the sidebar now reaches the top of the window, behind the window buttons, instead of starting halfway through them.
- The version number and the integrity result line up with the app name.

## [0.5.0] - 2026-12-29

### Changed
- **New look**: new colours for the dark and light themes, clearer selected items and a new icon.

### Fixed
- **Factory MAC address**: if saving it fails, the app says so and tries again next time; before, it believed the address was saved.
- **Empty memory file**: a file that contains only `null` no longer stops the first MAC change.

### Security
- **Memory file**: the saved addresses and their `.bak` copy are written through a private temporary file, then swapped in one step.

Earlier versions are on the [releases page](https://github.com/TrismegistoOpenSource/NetworkToolkit/releases).

[0.5.1]: https://github.com/TrismegistoOpenSource/NetworkToolkit/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/TrismegistoOpenSource/NetworkToolkit/compare/v0.4.0...v0.5.0
