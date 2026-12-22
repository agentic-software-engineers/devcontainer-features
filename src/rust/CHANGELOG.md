# Changelog

## [2.4.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/rust-2.3.0...rust-2.4.0) (2026-12-22)


### Features

* **lean:** verify the toolchain and elan against release digests ([#470](https://github.com/agentic-software-engineers/devcontainer-features/issues/470)) ([@hansehart](https://github.com/hansehart)) ([5a87348](https://github.com/agentic-software-engineers/devcontainer-features/commit/5a87348ae6dd097f97328e883900bc78821740dc))
* **lib:** verify GitHub downloads against release digests ([#469](https://github.com/agentic-software-engineers/devcontainer-features/issues/469)) ([@hansehart](https://github.com/hansehart)) ([4a2c547](https://github.com/agentic-software-engineers/devcontainer-features/commit/4a2c547a6368c0dffd7c2a0421b798582f0bd1d9))


### Bug Fixes

* **lib:** resolve latest to the host's latest published release ([#461](https://github.com/agentic-software-engineers/devcontainer-features/issues/461)) ([@hansehart](https://github.com/hansehart)) ([3088f7e](https://github.com/agentic-software-engineers/devcontainer-features/commit/3088f7e7de97d379d94a81e5872efc651f7734f4))
* **lib:** stop when a host turns the download probe away ([#468](https://github.com/agentic-software-engineers/devcontainer-features/issues/468)) ([@hansehart](https://github.com/hansehart)) ([0f7cbaa](https://github.com/agentic-software-engineers/devcontainer-features/commit/0f7cbaa9a03a1d3c19402371fc1c772e7fd2e1ec))

## [2.3.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/rust-2.2.1...rust-2.3.0) (2026-12-19)


### Features

* **repo:** split each feature's o3s hosts into build and run ([#352](https://github.com/agentic-software-engineers/devcontainer-features/issues/352)) ([@hansehart](https://github.com/hansehart)) ([5eddaf3](https://github.com/agentic-software-engineers/devcontainer-features/commit/5eddaf3d2905d77e891972c2f607ced5c86345fc))

## [2.2.1](https://github.com/agentic-software-engineers/devcontainer-features/compare/rust-2.2.0...rust-2.2.1) (2026-11-29)


### Bug Fixes

* **repo:** name every feature under agentic-software-engineers ([#282](https://github.com/agentic-software-engineers/devcontainer-features/issues/282)) ([8e0c721](https://github.com/agentic-software-engineers/devcontainer-features/commit/8e0c72194bcef66ac4fe0a0477cf119b9ee3a912))

## [2.2.0](https://github.com/hansehart/devcontainer-features/compare/rust-2.1.0...rust-2.2.0) (2026-11-18)


### Features

* **lib:** keep a flat tarball's files when unpacking ([#199](https://github.com/hansehart/devcontainer-features/issues/199)) ([3ab7dbe](https://github.com/hansehart/devcontainer-features/commit/3ab7dbe8e2358c8a117ea710cdbc0f3270f86f8d))
* **lib:** name the oldest release each feature installs ([#195](https://github.com/hansehart/devcontainer-features/issues/195)) ([7741327](https://github.com/hansehart/devcontainer-features/commit/7741327bee9894b6ca67319389597a43b2edcea2))
* **opencode:** add the OpenCode CLI with o3s metadata ([#200](https://github.com/hansehart/devcontainer-features/issues/200)) ([b897e4d](https://github.com/hansehart/devcontainer-features/commit/b897e4d3680140c9d4d7826dd3e5ff907c355934))

## [2.1.0](https://github.com/hansehart/devcontainer-features/compare/rust-2.0.0...rust-2.1.0) (2026-11-17)


### Features

* **lib:** resolve release lines from the tag list ([#193](https://github.com/hansehart/devcontainer-features/issues/193)) ([fe2a8ce](https://github.com/hansehart/devcontainer-features/commit/fe2a8ceb0eff23a3283189ea41cf3ebeb9e32cff))


### Bug Fixes

* **lib:** resolve the latest release from git tags ([#192](https://github.com/hansehart/devcontainer-features/issues/192)) ([24e988e](https://github.com/hansehart/devcontainer-features/commit/24e988eb0cdfaa959d04f8c713a778f04d8fe333))

## [2.0.0](https://github.com/hansehart/devcontainer-features/compare/rust-1.0.0...rust-2.0.0) (2026-11-09)


### ⚠ BREAKING CHANGES

* **repo:** move the tools' config files into the o3s metadata ([#153](https://github.com/hansehart/devcontainer-features/issues/153))
* **repo:** move the hardened defaults into the o3s metadata ([#151](https://github.com/hansehart/devcontainer-features/issues/151))

### Features

* **repo:** move the hardened defaults into the o3s metadata ([#151](https://github.com/hansehart/devcontainer-features/issues/151)) ([be747f0](https://github.com/hansehart/devcontainer-features/commit/be747f0d6cd8a72cdd8e28eb8adf6430bd896526))
* **repo:** move the tools' config files into the o3s metadata ([#153](https://github.com/hansehart/devcontainer-features/issues/153)) ([9c019d9](https://github.com/hansehart/devcontainer-features/commit/9c019d962658c35f0cc30d65d8fdf311ec1c0de3))
* **rust:** keep the toolchain in /opt/rust like Go and Node ([#154](https://github.com/hansehart/devcontainer-features/issues/154)) ([62f6028](https://github.com/hansehart/devcontainer-features/commit/62f60281a520f24b9021edb56b4803e3045c5490))

## 1.0.0 (2026-11-08)


### Features

* **rust:** add Rust as a programming language ([#149](https://github.com/hansehart/devcontainer-features/issues/149)) ([0b8c1bb](https://github.com/hansehart/devcontainer-features/commit/0b8c1bb1b35d6e4833f7efcede741e19af945eb0))
