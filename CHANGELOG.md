# Changelog

## [1.0.1](https://github.com/flushwhy/updater3000/compare/v1.0.0...v1.0.1) (2026-12-24)


### Bug Fixes

* harden install staging, locking, and Windows handoff ([#38](https://github.com/flushwhy/updater3000/issues/38)) ([8f16286](https://github.com/flushwhy/updater3000/commit/8f16286481e429ef05ea7591847b803c2e661d85))
* **security:** harden release and install flows ([#42](https://github.com/flushwhy/updater3000/issues/42)) ([4e51980](https://github.com/flushwhy/updater3000/commit/4e51980b922a3cba04344e29b009bb66b1a7147b))

## 1.0.0 (2026-12-17)


### Features

* add cmd/updater3000/main.go ([feb129f](https://github.com/flushwhy/updater3000/commit/feb129fc8b5c3253f386f84d935f08be47fd1b42))
* add cross-platform C ABI reference host ([c4600ee](https://github.com/flushwhy/updater3000/commit/c4600eed6432a5194f6a287c9fd6428b5f1492d8))
* add docs/install.md ([46ccd70](https://github.com/flushwhy/updater3000/commit/46ccd7018f9278dd0c52febbb5b036d65903b3af))
* add include/updater3000.h ([6cf4168](https://github.com/flushwhy/updater3000/commit/6cf4168646504b7edcc64beed580de81e9519920))
* add install_test.go ([5616627](https://github.com/flushwhy/updater3000/commit/5616627be44eaab94d26840532b6140e752604e6))
* add install.go ([86f15e3](https://github.com/flushwhy/updater3000/commit/86f15e3fa0d34c12608a81531f82af8990dfcde8))
* add portable C ABI reference host ([1886782](https://github.com/flushwhy/updater3000/commit/1886782cba43af011772d643141a444f13861ae7))
* add safe installs and C ABI for beta core ([a5aef85](https://github.com/flushwhy/updater3000/commit/a5aef854ac3c939817657f658f64acc4824b08bd))
* add standalone Go updater CLI ([6a38163](https://github.com/flushwhy/updater3000/commit/6a3816301884868b18a54acaa4cd99c0031332fa))
* add standalone Go updater CLI ([db1d71a](https://github.com/flushwhy/updater3000/commit/db1d71aeaa3f22660af66af70142592fe3955b88))
* add standalone Go updater CLI ([356016b](https://github.com/flushwhy/updater3000/commit/356016bec23e84a68b2999e71d5339eb49601ffb))
* add TUF-backed update client ([331d313](https://github.com/flushwhy/updater3000/commit/331d3133bd5d5e819a0432283857aa8941628cac))
* add Windows restart helper for locked binaries ([d3eaec9](https://github.com/flushwhy/updater3000/commit/d3eaec9bfd778341aaec3f6c1625adbe1c67cc14))
* add Windows restart helper for locked binaries ([8da1f91](https://github.com/flushwhy/updater3000/commit/8da1f916be8a78dc0dd0129017aea9854935eaa8))
* cap verified target download size ([9b1c075](https://github.com/flushwhy/updater3000/commit/9b1c07541f5d5a2549d0be2396b0ea62c98432b0))
* declare signed target selection C API ([49067ea](https://github.com/flushwhy/updater3000/commit/49067eab9118cceaac9dc58552c25eab43559a6c))
* document C API error codes ([ba61fb2](https://github.com/flushwhy/updater3000/commit/ba61fb21f372dc04b45b9c524086115012920c28))
* expand cross-platform release assets and Linux packages ([#37](https://github.com/flushwhy/updater3000/issues/37)) ([0f7c376](https://github.com/flushwhy/updater3000/commit/0f7c3768b9433729ee88350e763fdcc3157f33c9))
* expose signed target selection in C ABI ([8da2ce6](https://github.com/flushwhy/updater3000/commit/8da2ce63a9b058a859680bd7fcbe1075af962253))
* expose stable C error codes ([65618a6](https://github.com/flushwhy/updater3000/commit/65618a69aef631bbc8e225d4d6836bc3bba02182))
* recover interrupted file replacements ([a82e214](https://github.com/flushwhy/updater3000/commit/a82e214eb335bcf851bbab906e206af0675e1e8f))
* recover interrupted file replacements ([6a662e5](https://github.com/flushwhy/updater3000/commit/6a662e50f945eb107a3c38442518a1c0796ddc75))
* replace cgo entrypoint with Go CLI ([7631962](https://github.com/flushwhy/updater3000/commit/7631962bc3d973ec6578b993e911dc137ad46046))
* select signed targets by product and platform ([2d31da6](https://github.com/flushwhy/updater3000/commit/2d31da6875472b859bf620b8b4a9630232658d5b))
* select signed update targets by product and platform ([26370b1](https://github.com/flushwhy/updater3000/commit/26370b11a2b1e9cdce3703b05d9ae06fca1b5d97))
* support waiting for the host process ([c012500](https://github.com/flushwhy/updater3000/commit/c012500a0e1940b5c05168d2790397cc8ef5c83e))
* support waiting for the host process ([73f9788](https://github.com/flushwhy/updater3000/commit/73f9788b8f45393f4e288213d78c354f93d84085))
* update .github/workflows/go.yml ([9f61fe8](https://github.com/flushwhy/updater3000/commit/9f61fe89a1cfe1e72890f9f86286a1329aef4bd0))
* update readme.md ([0e11e03](https://github.com/flushwhy/updater3000/commit/0e11e03ba12c6ecd0394215cc84b44021dd0218b))
* wait for the host process before replacing files ([dc93cc9](https://github.com/flushwhy/updater3000/commit/dc93cc9a526bfb83ae86e0203f3abf8b2e665ef1))


### Bug Fixes

* bind transaction paths to one generated ID ([abaf862](https://github.com/flushwhy/updater3000/commit/abaf862c2fb43f267baad6300879c10609dbacf2))
* bound trusted root file reads ([0988e20](https://github.com/flushwhy/updater3000/commit/0988e20a3fd53a2ebd938906a476a86af6d06813))
* bound trusted root reads and validate process handoff ([1834248](https://github.com/flushwhy/updater3000/commit/1834248251dec28a4bc1463a0dd5e92a83b7c458))
* bound trusted root reads and validate process handoff ([1bdde3d](https://github.com/flushwhy/updater3000/commit/1bdde3d2e45c92c19f4c4a91ea3e96ca6e40e104))
* correct signed target selection implementation ([db62840](https://github.com/flushwhy/updater3000/commit/db62840d9d8501de19cfd9c2059c1f875e5106cd))
* journal transactions before staging payloads ([0a3e956](https://github.com/flushwhy/updater3000/commit/0a3e9568ecb2934dfae38a3d5165dbd7b113ef62))
* read recovery journals through rooted files ([063129d](https://github.com/flushwhy/updater3000/commit/063129d1487c479de73984696cc6ec3b50738142))
* refresh TUF metadata once per client ([6888953](https://github.com/flushwhy/updater3000/commit/6888953456845fe81bab3ffa62b1a92e68b90783))
* reject unsupported process handoff before download ([cbf81a6](https://github.com/flushwhy/updater3000/commit/cbf81a69d99143627d6bc2fe7ddbaa453a4b151a))
* reject URL fragments before parsing ([df54622](https://github.com/flushwhy/updater3000/commit/df54622d86f19717c8cfbcfa4c36602eba09114d))
* restrict updater state directory permissions ([e710e21](https://github.com/flushwhy/updater3000/commit/e710e215e27ccabda23be32f148dd0182cad913a))
* serialize installs per updater context ([80257b2](https://github.com/flushwhy/updater3000/commit/80257b240050f749782a4b0ff5d323ea7dff9ac9))
* serialize installs per updater context ([0bfb15a](https://github.com/flushwhy/updater3000/commit/0bfb15a6d85920fc27398e5ea7a3bd70ba8c7a88))
* update transaction recovery test calls ([26094a2](https://github.com/flushwhy/updater3000/commit/26094a2aa01e5e7b2120a63757fabdf6dd8dbd88))
* use portable test paths and imports ([b0c4e2d](https://github.com/flushwhy/updater3000/commit/b0c4e2d1f464abea0d892dbcfb55b851c3c35760))
* wait for the host process during CLI updates ([a765770](https://github.com/flushwhy/updater3000/commit/a7657707e6130a9ee5fd524883dbb76f651defe9))

## Changelog

All notable changes to updater3000 are documented here. Release Please maintains this file from Conventional Commits.
