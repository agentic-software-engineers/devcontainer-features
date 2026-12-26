# Changelog

## [1.6.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/gh-1.5.0...gh-1.6.0) (2026-12-25)


### Features

* **repo:** bind each feature's o3s secrets to their headers ([#501](https://github.com/agentic-software-engineers/devcontainer-features/issues/501)) ([@hansehart](https://github.com/hansehart)) ([bd2b1d1](https://github.com/agentic-software-engineers/devcontainer-features/commit/bd2b1d1ae5e4a48fdc997cdfd88b08f7ed515365))
* **repo:** describe OAuth sign-in credentials for o3s ([#508](https://github.com/agentic-software-engineers/devcontainer-features/issues/508)) ([@hansehart](https://github.com/hansehart)) ([5f4c6d5](https://github.com/agentic-software-engineers/devcontainer-features/commit/5f4c6d516798a9d5ab263658d30ea32df8624259))

## [1.5.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/gh-1.4.0...gh-1.5.0) (2026-12-22)


### Features

* **lean:** verify the toolchain and elan against release digests ([#470](https://github.com/agentic-software-engineers/devcontainer-features/issues/470)) ([@hansehart](https://github.com/hansehart)) ([5a87348](https://github.com/agentic-software-engineers/devcontainer-features/commit/5a87348ae6dd097f97328e883900bc78821740dc))
* **lib:** verify GitHub downloads against release digests ([#469](https://github.com/agentic-software-engineers/devcontainer-features/issues/469)) ([@hansehart](https://github.com/hansehart)) ([4a2c547](https://github.com/agentic-software-engineers/devcontainer-features/commit/4a2c547a6368c0dffd7c2a0421b798582f0bd1d9))


### Bug Fixes

* **lib:** resolve latest to the host's latest published release ([#461](https://github.com/agentic-software-engineers/devcontainer-features/issues/461)) ([@hansehart](https://github.com/hansehart)) ([3088f7e](https://github.com/agentic-software-engineers/devcontainer-features/commit/3088f7e7de97d379d94a81e5872efc651f7734f4))
* **lib:** stop when a host turns the download probe away ([#468](https://github.com/agentic-software-engineers/devcontainer-features/issues/468)) ([@hansehart](https://github.com/hansehart)) ([0f7cbaa](https://github.com/agentic-software-engineers/devcontainer-features/commit/0f7cbaa9a03a1d3c19402371fc1c772e7fd2e1ec))

## [1.4.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/gh-1.3.1...gh-1.4.0) (2026-12-19)


### Features

* **repo:** split each feature's o3s hosts into build and run ([#352](https://github.com/agentic-software-engineers/devcontainer-features/issues/352)) ([@hansehart](https://github.com/hansehart)) ([5eddaf3](https://github.com/agentic-software-engineers/devcontainer-features/commit/5eddaf3d2905d77e891972c2f607ced5c86345fc))

## [1.3.1](https://github.com/agentic-software-engineers/devcontainer-features/compare/gh-1.3.0...gh-1.3.1) (2026-12-10)


### Bug Fixes

* **gh:** bind the token to github.com for Git over HTTPS ([#365](https://github.com/agentic-software-engineers/devcontainer-features/issues/365)) ([8eee5b6](https://github.com/agentic-software-engineers/devcontainer-features/commit/8eee5b61276f3aa322eb4c8a455980926aa9a17b))

## [1.3.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/gh-1.2.1...gh-1.3.0) (2026-12-02)


### Features

* **repo:** name each feature after its id ([#320](https://github.com/agentic-software-engineers/devcontainer-features/issues/320)) ([cdc330d](https://github.com/agentic-software-engineers/devcontainer-features/commit/cdc330d46c726f42fc165b1f5af372b0e164cc03))

## [1.2.1](https://github.com/agentic-software-engineers/devcontainer-features/compare/gh-1.2.0...gh-1.2.1) (2026-11-29)


### Bug Fixes

* **repo:** name every feature under agentic-software-engineers ([#282](https://github.com/agentic-software-engineers/devcontainer-features/issues/282)) ([8e0c721](https://github.com/agentic-software-engineers/devcontainer-features/commit/8e0c72194bcef66ac4fe0a0477cf119b9ee3a912))

## [1.2.0](https://github.com/agentic-software-engineers/devcontainer-features/compare/gh-1.1.0...gh-1.2.0) (2026-11-23)


### Features

* **gh:** accept a release line as the version ([#245](https://github.com/agentic-software-engineers/devcontainer-features/issues/245)) ([b94728d](https://github.com/agentic-software-engineers/devcontainer-features/commit/b94728dfa9fd6ae20a2bbb12a17547aeef21209b))

## [1.1.0](https://github.com/hansehart/devcontainer-features/compare/gh-1.0.0...gh-1.1.0) (2026-11-18)


### Features

* **lib:** keep a flat tarball's files when unpacking ([#199](https://github.com/hansehart/devcontainer-features/issues/199)) ([3ab7dbe](https://github.com/hansehart/devcontainer-features/commit/3ab7dbe8e2358c8a117ea710cdbc0f3270f86f8d))
* **lib:** name the oldest release each feature installs ([#195](https://github.com/hansehart/devcontainer-features/issues/195)) ([7741327](https://github.com/hansehart/devcontainer-features/commit/7741327bee9894b6ca67319389597a43b2edcea2))
* **opencode:** add the OpenCode CLI with o3s metadata ([#200](https://github.com/hansehart/devcontainer-features/issues/200)) ([b897e4d](https://github.com/hansehart/devcontainer-features/commit/b897e4d3680140c9d4d7826dd3e5ff907c355934))

## 1.0.0 (2026-11-17)


### Features

* **gh:** add the GitHub CLI with o3s metadata ([#188](https://github.com/hansehart/devcontainer-features/issues/188)) ([c366c0d](https://github.com/hansehart/devcontainer-features/commit/c366c0dc9911c29fc5d939b0941d722824ee65d6))
* **lib:** resolve release lines from the tag list ([#193](https://github.com/hansehart/devcontainer-features/issues/193)) ([fe2a8ce](https://github.com/hansehart/devcontainer-features/commit/fe2a8ceb0eff23a3283189ea41cf3ebeb9e32cff))


### Bug Fixes

* **lib:** resolve the latest release from git tags ([#192](https://github.com/hansehart/devcontainer-features/issues/192)) ([24e988e](https://github.com/hansehart/devcontainer-features/commit/24e988eb0cdfaa959d04f8c713a778f04d8fe333))
