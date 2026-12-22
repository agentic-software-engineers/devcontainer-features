# Changelog

## [3.4.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/python-3.3.0...python-3.4.0) (2026-12-22)


### Features

* **lean:** verify the toolchain and elan against release digests ([#470](https://github.com/agentic-software-engineers/devcontainer-features/issues/470)) ([@hansehart](https://github.com/hansehart)) ([5a87348](https://github.com/agentic-software-engineers/devcontainer-features/commit/5a87348ae6dd097f97328e883900bc78821740dc))
* **lib:** verify GitHub downloads against release digests ([#469](https://github.com/agentic-software-engineers/devcontainer-features/issues/469)) ([@hansehart](https://github.com/hansehart)) ([4a2c547](https://github.com/agentic-software-engineers/devcontainer-features/commit/4a2c547a6368c0dffd7c2a0421b798582f0bd1d9))


### Bug Fixes

* **lib:** resolve latest to the host's latest published release ([#461](https://github.com/agentic-software-engineers/devcontainer-features/issues/461)) ([@hansehart](https://github.com/hansehart)) ([3088f7e](https://github.com/agentic-software-engineers/devcontainer-features/commit/3088f7e7de97d379d94a81e5872efc651f7734f4))
* **lib:** stop when a host turns the download probe away ([#468](https://github.com/agentic-software-engineers/devcontainer-features/issues/468)) ([@hansehart](https://github.com/hansehart)) ([0f7cbaa](https://github.com/agentic-software-engineers/devcontainer-features/commit/0f7cbaa9a03a1d3c19402371fc1c772e7fd2e1ec))

## [3.3.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/python-3.2.2...python-3.3.0) (2026-12-19)


### Features

* **repo:** split each feature's o3s hosts into build and run ([#352](https://github.com/agentic-software-engineers/devcontainer-features/issues/352)) ([@hansehart](https://github.com/hansehart)) ([5eddaf3](https://github.com/agentic-software-engineers/devcontainer-features/commit/5eddaf3d2905d77e891972c2f607ced5c86345fc))

## [3.2.2](https://github.com/agentic-software-engineers/devcontainer-features/compare/python-3.2.1...python-3.2.2) (2026-12-08)


### Bug Fixes

* **python:** name the feature's interpreter for VS Code ([#343](https://github.com/agentic-software-engineers/devcontainer-features/issues/343)) ([813c01a](https://github.com/agentic-software-engineers/devcontainer-features/commit/813c01ae58f53dcc220739c436063e53966fc106))

## [3.2.1](https://github.com/agentic-software-engineers/devcontainer-features/compare/python-3.2.0...python-3.2.1) (2026-11-29)


### Bug Fixes

* **repo:** name every feature under agentic-software-engineers ([#282](https://github.com/agentic-software-engineers/devcontainer-features/issues/282)) ([8e0c721](https://github.com/agentic-software-engineers/devcontainer-features/commit/8e0c72194bcef66ac4fe0a0477cf119b9ee3a912))

## [3.2.0](https://github.com/hansehart/devcontainer-features/compare/python-3.1.0...python-3.2.0) (2026-11-18)


### Features

* **lib:** keep a flat tarball's files when unpacking ([#199](https://github.com/hansehart/devcontainer-features/issues/199)) ([3ab7dbe](https://github.com/hansehart/devcontainer-features/commit/3ab7dbe8e2358c8a117ea710cdbc0f3270f86f8d))
* **lib:** name the oldest release each feature installs ([#195](https://github.com/hansehart/devcontainer-features/issues/195)) ([7741327](https://github.com/hansehart/devcontainer-features/commit/7741327bee9894b6ca67319389597a43b2edcea2))
* **opencode:** add the OpenCode CLI with o3s metadata ([#200](https://github.com/hansehart/devcontainer-features/issues/200)) ([b897e4d](https://github.com/hansehart/devcontainer-features/commit/b897e4d3680140c9d4d7826dd3e5ff907c355934))

## [3.1.0](https://github.com/hansehart/devcontainer-features/compare/python-3.0.0...python-3.1.0) (2026-11-17)


### Features

* **lib:** resolve release lines from the tag list ([#193](https://github.com/hansehart/devcontainer-features/issues/193)) ([fe2a8ce](https://github.com/hansehart/devcontainer-features/commit/fe2a8ceb0eff23a3283189ea41cf3ebeb9e32cff))


### Bug Fixes

* **lib:** resolve the latest release from git tags ([#192](https://github.com/hansehart/devcontainer-features/issues/192)) ([24e988e](https://github.com/hansehart/devcontainer-features/commit/24e988eb0cdfaa959d04f8c713a778f04d8fe333))

## [3.0.0](https://github.com/hansehart/devcontainer-features/compare/uv-2.1.0...python-3.0.0) (2026-11-09)


### ⚠ BREAKING CHANGES

* **python:** rename uv to python and install Python through it ([#161](https://github.com/hansehart/devcontainer-features/issues/161))

### Features

* **python:** rename uv to python and install Python through it ([#161](https://github.com/hansehart/devcontainer-features/issues/161)) ([4aa87b3](https://github.com/hansehart/devcontainer-features/commit/4aa87b30661aa39921b309941919218aad5dad8d))

## [2.1.0](https://github.com/hansehart/devcontainer-features/compare/uv-2.0.8...uv-2.1.0) (2026-11-09)


### Features

* **repo:** give every feature its o3s metadata ([#156](https://github.com/hansehart/devcontainer-features/issues/156)) ([9bbeb86](https://github.com/hansehart/devcontainer-features/commit/9bbeb86e199232b96ea6002532bb1ff24468dd28))

## [2.0.8](https://github.com/hansehart/devcontainer-features/compare/uv-2.0.7...uv-2.0.8) (2026-11-07)


### Bug Fixes

* **lib:** check every option before it reaches a command ([#140](https://github.com/hansehart/devcontainer-features/issues/140)) ([74cd0d5](https://github.com/hansehart/devcontainer-features/commit/74cd0d59131ddda8e12bc969764dcd6812a11af0))
* **lib:** give the dev user every folder the state-dir guard creates ([#139](https://github.com/hansehart/devcontainer-features/issues/139)) ([6961b16](https://github.com/hansehart/devcontainer-features/commit/6961b16e548c5723966421ecabeb996c334d3fb9))
* **lib:** replace earlier trees and tidy the library's helpers ([#142](https://github.com/hansehart/devcontainer-features/issues/142)) ([4c7a136](https://github.com/hansehart/devcontainer-features/commit/4c7a136c50183b2faf94667d4d6038a3ca6649c6))
