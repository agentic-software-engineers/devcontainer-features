# Changelog

## [7.3.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/dind-7.2.0...dind-7.3.0) (2026-12-22)


### Features

* **lean:** verify the toolchain and elan against release digests ([#470](https://github.com/agentic-software-engineers/devcontainer-features/issues/470)) ([@hansehart](https://github.com/hansehart)) ([5a87348](https://github.com/agentic-software-engineers/devcontainer-features/commit/5a87348ae6dd097f97328e883900bc78821740dc))
* **lib:** verify GitHub downloads against release digests ([#469](https://github.com/agentic-software-engineers/devcontainer-features/issues/469)) ([@hansehart](https://github.com/hansehart)) ([4a2c547](https://github.com/agentic-software-engineers/devcontainer-features/commit/4a2c547a6368c0dffd7c2a0421b798582f0bd1d9))


### Bug Fixes

* **lib:** resolve latest to the host's latest published release ([#461](https://github.com/agentic-software-engineers/devcontainer-features/issues/461)) ([@hansehart](https://github.com/hansehart)) ([3088f7e](https://github.com/agentic-software-engineers/devcontainer-features/commit/3088f7e7de97d379d94a81e5872efc651f7734f4))
* **lib:** stop when a host turns the download probe away ([#468](https://github.com/agentic-software-engineers/devcontainer-features/issues/468)) ([@hansehart](https://github.com/hansehart)) ([0f7cbaa](https://github.com/agentic-software-engineers/devcontainer-features/commit/0f7cbaa9a03a1d3c19402371fc1c772e7fd2e1ec))

## [7.2.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/dind-7.1.0...dind-7.2.0) (2026-12-19)


### Features

* **repo:** split each feature's o3s hosts into build and run ([#352](https://github.com/agentic-software-engineers/devcontainer-features/issues/352)) ([@hansehart](https://github.com/hansehart)) ([5eddaf3](https://github.com/agentic-software-engineers/devcontainer-features/commit/5eddaf3d2905d77e891972c2f607ced5c86345fc))

## [7.1.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/dind-7.0.0...dind-7.1.0) (2026-12-08)


### Features

* **repo:** put each o3s file in its tool's admin layer ([#358](https://github.com/agentic-software-engineers/devcontainer-features/issues/358)) ([f9cde44](https://github.com/agentic-software-engineers/devcontainer-features/commit/f9cde4436cd50a8647fb893790501496eee5eb6c))

## [7.0.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/dind-6.1.0...dind-7.0.0) (2026-12-02)


### ⚠ BREAKING CHANGES

* **dind:** name the docker-in-docker feature dind ([#321](https://github.com/agentic-software-engineers/devcontainer-features/issues/321))

### Features

* **dind:** name the docker-in-docker feature dind ([#321](https://github.com/agentic-software-engineers/devcontainer-features/issues/321)) ([ce627bb](https://github.com/agentic-software-engineers/devcontainer-features/commit/ce627bbe2a149e25e1e07c0e11ad94aaceb4194c))

## [6.1.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/docker-in-docker-6.0.0...docker-in-docker-6.1.0) (2026-11-30)


### Features

* **docker-in-docker:** run the NRI plugins the default folder holds ([#305](https://github.com/agentic-software-engineers/devcontainer-features/issues/305)) ([53f1335](https://github.com/agentic-software-engineers/devcontainer-features/commit/53f133576e812de39f728f1fe315ef82d8c80822))

## [6.0.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/docker-in-docker-5.0.3...docker-in-docker-6.0.0) (2026-11-29)


### ⚠ BREAKING CHANGES

* **docker-in-docker:** run rootful where the runtime allows it ([#294](https://github.com/agentic-software-engineers/devcontainer-features/issues/294))

### Features

* **docker-in-docker:** run rootful where the runtime allows it ([#294](https://github.com/agentic-software-engineers/devcontainer-features/issues/294)) ([8796e45](https://github.com/agentic-software-engineers/devcontainer-features/commit/8796e45a0bf9551e7aa4fe3dba01f2ceb8957dce))

## [5.0.3](https://github.com/agentic-software-engineers/devcontainer-features/compare/docker-in-docker-5.0.2...docker-in-docker-5.0.3) (2026-11-29)


### Bug Fixes

* **docker-in-docker:** pull through a proxy on the loopback ([#288](https://github.com/agentic-software-engineers/devcontainer-features/issues/288)) ([b29244a](https://github.com/agentic-software-engineers/devcontainer-features/commit/b29244a06e6ecaf5b63ded3fab51eb3109db21d4))

## [5.0.2](https://github.com/agentic-software-engineers/devcontainer-features/compare/docker-in-docker-5.0.1...docker-in-docker-5.0.2) (2026-11-29)


### Bug Fixes

* **repo:** name every feature under agentic-software-engineers ([#282](https://github.com/agentic-software-engineers/devcontainer-features/issues/282)) ([8e0c721](https://github.com/agentic-software-engineers/devcontainer-features/commit/8e0c72194bcef66ac4fe0a0477cf119b9ee3a912))

## [5.0.1](https://github.com/agentic-software-engineers/devcontainer-features/compare/docker-in-docker-5.0.0...docker-in-docker-5.0.1) (2026-11-23)


### Bug Fixes

* **docker-in-docker:** name the feature after its program ([#261](https://github.com/agentic-software-engineers/devcontainer-features/issues/261)) ([c113031](https://github.com/agentic-software-engineers/devcontainer-features/commit/c113031f0fd6000e5da5b29f9f65c122893b5a79))
* **docker-in-docker:** word the version options like the other features ([#253](https://github.com/agentic-software-engineers/devcontainer-features/issues/253)) ([fa1a9d6](https://github.com/agentic-software-engineers/devcontainer-features/commit/fa1a9d69027265171ee15c19a0db03ec2055de9c))

## [5.0.0](https://github.com/hansehart/devcontainer-features/compare/docker-in-docker-4.2.0...docker-in-docker-5.0.0) (2026-11-19)


### ⚠ BREAKING CHANGES

* **docker-in-docker:** drop the shared socket ([#206](https://github.com/hansehart/devcontainer-features/issues/206))

### Features

* **docker-in-docker:** drop the shared socket ([#206](https://github.com/hansehart/devcontainer-features/issues/206)) ([bde5003](https://github.com/hansehart/devcontainer-features/commit/bde5003898bfaab3b895a1d46f54c4e2bef3926f))

## [4.2.0](https://github.com/hansehart/devcontainer-features/compare/docker-in-docker-4.1.0...docker-in-docker-4.2.0) (2026-11-18)


### Features

* **lib:** keep a flat tarball's files when unpacking ([#199](https://github.com/hansehart/devcontainer-features/issues/199)) ([3ab7dbe](https://github.com/hansehart/devcontainer-features/commit/3ab7dbe8e2358c8a117ea710cdbc0f3270f86f8d))
* **lib:** name the oldest release each feature installs ([#195](https://github.com/hansehart/devcontainer-features/issues/195)) ([7741327](https://github.com/hansehart/devcontainer-features/commit/7741327bee9894b6ca67319389597a43b2edcea2))
* **opencode:** add the OpenCode CLI with o3s metadata ([#200](https://github.com/hansehart/devcontainer-features/issues/200)) ([b897e4d](https://github.com/hansehart/devcontainer-features/commit/b897e4d3680140c9d4d7826dd3e5ff907c355934))

## [4.1.0](https://github.com/hansehart/devcontainer-features/compare/docker-in-docker-4.0.0...docker-in-docker-4.1.0) (2026-11-17)


### Features

* **lib:** resolve release lines from the tag list ([#193](https://github.com/hansehart/devcontainer-features/issues/193)) ([fe2a8ce](https://github.com/hansehart/devcontainer-features/commit/fe2a8ceb0eff23a3283189ea41cf3ebeb9e32cff))


### Bug Fixes

* **lib:** resolve the latest release from git tags ([#192](https://github.com/hansehart/devcontainer-features/issues/192)) ([24e988e](https://github.com/hansehart/devcontainer-features/commit/24e988eb0cdfaa959d04f8c713a778f04d8fe333))

## [4.0.0](https://github.com/hansehart/devcontainer-features/compare/docker-in-docker-3.0.3...docker-in-docker-4.0.0) (2026-11-09)


### ⚠ BREAKING CHANGES

* **repo:** move the tools' config files into the o3s metadata ([#153](https://github.com/hansehart/devcontainer-features/issues/153))

### Features

* **repo:** move the tools' config files into the o3s metadata ([#153](https://github.com/hansehart/devcontainer-features/issues/153)) ([9c019d9](https://github.com/hansehart/devcontainer-features/commit/9c019d962658c35f0cc30d65d8fdf311ec1c0de3))

## [3.0.3](https://github.com/hansehart/devcontainer-features/compare/docker-in-docker-3.0.2...docker-in-docker-3.0.3) (2026-11-07)


### Bug Fixes

* **lib:** check every option before it reaches a command ([#140](https://github.com/hansehart/devcontainer-features/issues/140)) ([74cd0d5](https://github.com/hansehart/devcontainer-features/commit/74cd0d59131ddda8e12bc969764dcd6812a11af0))
* **lib:** give the dev user every folder the state-dir guard creates ([#139](https://github.com/hansehart/devcontainer-features/issues/139)) ([6961b16](https://github.com/hansehart/devcontainer-features/commit/6961b16e548c5723966421ecabeb996c334d3fb9))
* **lib:** replace earlier trees and tidy the library's helpers ([#142](https://github.com/hansehart/devcontainer-features/issues/142)) ([4c7a136](https://github.com/hansehart/devcontainer-features/commit/4c7a136c50183b2faf94667d4d6038a3ca6649c6))
