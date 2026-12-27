# Changelog

<!-- markdownlint-disable MD013 -->

## [1.1.4](https://github.com/baragoon/webhook/compare/v1.1.3...v1.1.4) (2026-12-27)


### Miscellaneous Chores

* add release-please configuration and manifest files ([4bd2608](https://github.com/baragoon/webhook/commit/4bd2608bd8daf4779a9bc767f7a1a8b643d034af))
* **deps:** update actions/create-github-app-token action to v3.5.0 ([#68](https://github.com/baragoon/webhook/issues/68)) ([286ed4e](https://github.com/baragoon/webhook/commit/286ed4e6c0899d299fef726fe2202e1d25b2e6b8))
* **deps:** update alpine:3.25 docker digest to deacde4 ([#66](https://github.com/baragoon/webhook/issues/66)) ([fb5b15b](https://github.com/baragoon/webhook/commit/fb5b15b560e6fe302eb5644316bbbbb2f85f2d7c))
* **deps:** update golang:1.27.5-alpine docker digest to 116c17d ([#64](https://github.com/baragoon/webhook/issues/64)) ([36658dc](https://github.com/baragoon/webhook/commit/36658dcbbc049f046391001ba67ceacc4c33dbee))
* **deps:** update golang:1.27.5-alpine docker digest to 8a75a68 ([#67](https://github.com/baragoon/webhook/issues/67)) ([72a5629](https://github.com/baragoon/webhook/commit/72a5629c767d99d0400ca3c6b71d432c25a11ca0))
* **deps:** update googleapis/release-please-action action to v5.0.4 ([#65](https://github.com/baragoon/webhook/issues/65)) ([a7977ae](https://github.com/baragoon/webhook/commit/a7977aecea4feadb839c56932d545542b37cf2d3))

## [1.1.3](https://github.com/baragoon/webhook/compare/v1.1.2...v1.1.3) (2026-12-10)


### Bug Fixes

* **deps:** update module golang.org/x/sys to v0.51.0 ([#59](https://github.com/baragoon/webhook/issues/59)) ([9ee735c](https://github.com/baragoon/webhook/commit/9ee735c2e7c906544964060b1c76e6d3a8e3574f))
* **deps:** update module golang.org/x/text to v0.45.0 ([#60](https://github.com/baragoon/webhook/issues/60)) ([82ffc1d](https://github.com/baragoon/webhook/commit/82ffc1de3f674aafa31968a056b3bf5e41f2186f))

## [1.1.2](https://github.com/baragoon/webhook/compare/v1.1.1...v1.1.2) (2026-12-05)


### Bug Fixes

* **deps:** add YAML fork regression tests and adapter ([#39](https://github.com/baragoon/webhook/issues/39)) ([d34e376](https://github.com/baragoon/webhook/commit/d34e37638a5f3908d7e9a65e32a0041cc2f8db93))
* **deps:** remove remaining unused mxj vendor files ([#32](https://github.com/baragoon/webhook/issues/32)) ([51d1ed0](https://github.com/baragoon/webhook/commit/51d1ed02554f33cb58dbab23760609204cca0512))
* **deps:** replace gorilla/mux with ServeMux ([#33](https://github.com/baragoon/webhook/issues/33)) ([ce23bee](https://github.com/baragoon/webhook/commit/ce23bee222306407d3f8e9df025817f530107859))
* **deps:** stage YAML fork emitter and parser ([#36](https://github.com/baragoon/webhook/issues/36)) ([454dc66](https://github.com/baragoon/webhook/commit/454dc663119de9dfa2755533c70d8af64bc8c04d))
* **deps:** switch XML parsing from mxj to encoding/xml ([#40](https://github.com/baragoon/webhook/issues/40)) ([2210573](https://github.com/baragoon/webhook/commit/221057346d09ce46085bc275d1e412a92ea6652a))
* **deps:** update module github.com/coreos/go-systemd/v22 to v22.8.0 ([#53](https://github.com/baragoon/webhook/issues/53)) ([33c49fd](https://github.com/baragoon/webhook/commit/33c49fdbfee57fbc16e577e0bf83534fc3e797eb))
* **yaml:** address remaining review findings ([#54](https://github.com/baragoon/webhook/issues/54)) ([8cdd5f2](https://github.com/baragoon/webhook/commit/8cdd5f2a4e79030de176f42992ee63c1794c80d4))

## [1.1.1](https://github.com/baragoon/webhook/compare/v1.1.0...v1.1.1) (2026-11-26)


### Bug Fixes

* docker environment variables and polish docs ([#29](https://github.com/baragoon/webhook/issues/29)) ([7ac7313](https://github.com/baragoon/webhook/commit/7ac73136de77aecc3acf063c5de86c7553c5b3c7))

## [1.0.1](https://github.com/baragoon/webhook/compare/v1.0.0...v1.0.1) (2026-11-26)

### Bug Fixes

* **deps:** update module github.com/gofrs/uuid/v5 to v5.5.1 ([#16](https://github.com/baragoon/webhook/issues/16)) ([fabbbb6](https://github.com/baragoon/webhook/commit/fabbbb6f2add54497eba894316c3b0f11dd9c341))
* **release:** protect shared Docker tags ([#26](https://github.com/baragoon/webhook/issues/26)) ([2a2352a](https://github.com/baragoon/webhook/commit/2a2352a98aeb29a4aa24d1be71ab6dea925aef1a))
* **release:** publish Docker semver tags ([#24](https://github.com/baragoon/webhook/issues/24)) ([45783cd](https://github.com/baragoon/webhook/commit/45783cdaa277d66f36543eb5e17cf07c1ce98538))

## 1.0.0 (2026-11-26)

### Features

* Add Docker image build and update README with usage instructions ([#6](https://github.com/baragoon/webhook/issues/6)) ([91cd657](https://github.com/baragoon/webhook/commit/91cd657b922f3ba77f2ce53a4631e7d1441cd806))
* Add two template functions ([#712](https://github.com/baragoon/webhook/issues/712)) ([eb7e8f5](https://github.com/baragoon/webhook/commit/eb7e8f5ba827ee4c2b6dc687a4d9685d5f207386))
* added multiple sig support ([11e0031](https://github.com/baragoon/webhook/commit/11e0031a9f0eeb373f1f3b659946f27b6460f87b))
* added multiple sig support ([a818e29](https://github.com/baragoon/webhook/commit/a818e291131b3cdd34887688d653ac7a84487592))

### Bug Fixes

* 106 ([ecbcf11](https://github.com/baragoon/webhook/commit/ecbcf111538cef122f42dea3ac3e93515d727a03))
* 141 ([cfd138c](https://github.com/baragoon/webhook/commit/cfd138c96d44579623122653f8641791fd2ec3fd))
* additional typo ([#652](https://github.com/baragoon/webhook/issues/652)) ([6daf4c2](https://github.com/baragoon/webhook/commit/6daf4c29ac6b537988ca4214a675a14af0afcbb6))
* **deps:** update module github.com/coreos/go-systemd/v22 to v22.7.0 ([#13](https://github.com/baragoon/webhook/issues/13)) ([d2ad655](https://github.com/baragoon/webhook/commit/d2ad6550c34686a82ce7726187de52a98163f7d4))
* **deps:** update module github.com/dustin/go-humanize to v1.1.0 ([#14](https://github.com/baragoon/webhook/issues/14)) ([493c96b](https://github.com/baragoon/webhook/commit/493c96b67c7c84c9022c53792d5ad0a4cca57b38))
* **deps:** update module github.com/fsnotify/fsnotify to v1.10.1 ([#15](https://github.com/baragoon/webhook/issues/15)) ([76ae0ab](https://github.com/baragoon/webhook/commit/76ae0ab2b31baf91a1d135651543c4c064592f6c))
* **deps:** update module github.com/go-chi/chi/v5 to v5.4.0 [security] ([#3](https://github.com/baragoon/webhook/issues/3)) ([66f8e19](https://github.com/baragoon/webhook/commit/66f8e19dde68277682871ebbf0c1317a34ade4e4))
* **deps:** update module github.com/go-chi/chi/v5 to v5.5.0 ([#22](https://github.com/baragoon/webhook/issues/22)) ([492dc3b](https://github.com/baragoon/webhook/commit/492dc3bf4bbc0efdc4c1e6b27269a305b3916064))
* **deps:** update module github.com/microsoft/go-winio to v0.6.4 ([#9](https://github.com/baragoon/webhook/issues/9)) ([9b4073e](https://github.com/baragoon/webhook/commit/9b4073e4b010a4a8711029258db62e70b5edff7b))
* **deps:** update module golang.org/x/sys to v0.44.0 [security] ([#4](https://github.com/baragoon/webhook/issues/4)) ([e8645ea](https://github.com/baragoon/webhook/commit/e8645eafcd6696d95b8f49d7d392dce2de620c1b))
* **deps:** update module golang.org/x/sys to v0.50.0 ([#17](https://github.com/baragoon/webhook/issues/17)) ([444b5dc](https://github.com/baragoon/webhook/commit/444b5dcb0536a9ff12c95114f94506cdd6524c92))
* links for related doc pages ([8a3770d](https://github.com/baragoon/webhook/commit/8a3770db29658d13e1cf7e84d1fb856293dd49f2))
* simplify implementation ([6d3b81f](https://github.com/baragoon/webhook/commit/6d3b81fc61095a03e40e2c6fe15897f1c91002ca))
* simplify implementation ([2088f61](https://github.com/baragoon/webhook/commit/2088f61cbadbca2d50ce88ae8fa88e58e1e5bc40))
* spelling ([f8c8932](https://github.com/baragoon/webhook/commit/f8c8932866b7b31027c0c2729e2855a135dd1845))
* spelling ([c6e809a](https://github.com/baragoon/webhook/commit/c6e809a1a20077aae8f8fab8e03bea256fb2ec9e))
* Trim the cat output ([#720](https://github.com/baragoon/webhook/issues/720)) ([1b13355](https://github.com/baragoon/webhook/commit/1b1335519635bdd210a071404c8f05cb26026c3d))
* update GitHub Actions workflow and Renovate configuration for improved Go version management ([ab8cadb](https://github.com/baragoon/webhook/commit/ab8cadb3fedd76230c219cc267de939219693cd1))
* update Go version in build workflow and enhance Renovate configuration ([4a0f125](https://github.com/baragoon/webhook/commit/4a0f12595669c1ea62f67d1cb484b450152d3f00))
* updated based on review ([de626ab](https://github.com/baragoon/webhook/commit/de626ab2bb52097d5708af6ef959bb3cfd180a69))
* updated based on review ([3f5fee2](https://github.com/baragoon/webhook/commit/3f5fee20c0ebb19791dac669f7f75072d831ca48))
* use CGO_ENABLED=0 for release builds ([#705](https://github.com/baragoon/webhook/issues/705)) ([f89b09b](https://github.com/baragoon/webhook/commit/f89b09bef6d8d4d9d27728265fea1166aecc0fbd))
