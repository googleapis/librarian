# Changelog

## [1.2.0](https://github.com/googleapis/librarian/compare/v1.1.0...v1.2.0) (2026-12-23)


### Features

* **internal/librarian:** reject mixin protos listed in additional_protos ([#8102](https://github.com/googleapis/librarian/issues/8102)) ([30d8eed](https://github.com/googleapis/librarian/commit/30d8eed2617c2025c2a90ea7c6f6c173d86733d6))
* **internal/librarian:** use API-level mixins for Node.js ([#8101](https://github.com/googleapis/librarian/issues/8101)) ([416e9d2](https://github.com/googleapis/librarian/commit/416e9d29260a2043708e0c4a4d132b68af95e5cc)), refs [#8052](https://github.com/googleapis/librarian/issues/8052)
* **librarian:** load showcase release archive ([#8093](https://github.com/googleapis/librarian/issues/8093)) ([4fcee47](https://github.com/googleapis/librarian/commit/4fcee470ed54abb2e7a3eded48c7bc03fb7f915b))
* **librarian:** update showcase via releases ([#8107](https://github.com/googleapis/librarian/issues/8107)) ([606064b](https://github.com/googleapis/librarian/commit/606064b59ca6d4bc46816181803d83a7ac4a5be1))


### Bug Fixes

* **cmd/librarian/Dockerfile:** update Python to 3.11.18 ([#8096](https://github.com/googleapis/librarian/issues/8096)) ([efdc328](https://github.com/googleapis/librarian/commit/efdc3288dfa9dc54e66444c1c9baf580231640d3))
* **internal/librarian:** merge nodejs default_version from preview config ([#8105](https://github.com/googleapis/librarian/issues/8105)) ([cdf3b8d](https://github.com/googleapis/librarian/commit/cdf3b8d4f1e3689d905b2d39419d475cbe1ea5b8)), refs [#8106](https://github.com/googleapis/librarian/issues/8106)

## [1.1.0](https://github.com/googleapis/librarian/compare/v0.58.0...v1.1.0) (2026-12-18)


### Features

* **fetch:** add release checksum lookup API ([#8092](https://github.com/googleapis/librarian/issues/8092)) ([c55dbdd](https://github.com/googleapis/librarian/commit/c55dbdd2bf8addea94d2f95ad6c35d519a2a300d))
* **internal/librarian:** stop writing mixins to additional_protos on add ([#8079](https://github.com/googleapis/librarian/issues/8079)) ([2823e4e](https://github.com/googleapis/librarian/commit/2823e4e4170a241ef141b166e0d46d7b945c6dfa)), refs [#8052](https://github.com/googleapis/librarian/issues/8052)
* **librarian:** add offboard command ([#8075](https://github.com/googleapis/librarian/issues/8075)) ([16c35ca](https://github.com/googleapis/librarian/commit/16c35ca11276d8026d62fcbaad9dd75f5239481e))
* **librarian:** handle offboarded in generate ([#8071](https://github.com/googleapis/librarian/issues/8071)) ([6597817](https://github.com/googleapis/librarian/commit/65978179b3b667e60be99a67b6285e73ef1f87e9))
* **librarian:** support single-API offboarding ([#8076](https://github.com/googleapis/librarian/issues/8076)) ([9445da6](https://github.com/googleapis/librarian/commit/9445da6f29d89f862003a585c17f797f769d6416))
* **sidekick/apitest:** add IgnoreProtoMetadata ([#8089](https://github.com/googleapis/librarian/issues/8089)) ([4f2a702](https://github.com/googleapis/librarian/commit/4f2a702d7c3dfa5581c555844564db1afaa76d06))
* **sidekick/parser:** add descriptor parser ([#8088](https://github.com/googleapis/librarian/issues/8088)) ([9f601c9](https://github.com/googleapis/librarian/commit/9f601c9c4db7e02939819550535708fd277baf0e))
* **sidekick/parser:** capture source locations ([#8042](https://github.com/googleapis/librarian/issues/8042)) ([b69aa9f](https://github.com/googleapis/librarian/commit/b69aa9fe262805f3780556ec5017d3894e8b51f2))
* **sidekick/parser:** index discovery locations ([#8073](https://github.com/googleapis/librarian/issues/8073)) ([dcde613](https://github.com/googleapis/librarian/commit/dcde613b84984eeff12628f4c77cecb8f9979f60))
* **sidekick/parser:** index OpenAPI locations ([#8077](https://github.com/googleapis/librarian/issues/8077)) ([78213eb](https://github.com/googleapis/librarian/commit/78213eb6ac3b2e55ce3cdbdb833b22069c19c40f))
* **sidekick/parser:** support explicit protos ([#8090](https://github.com/googleapis/librarian/issues/8090)) ([164c423](https://github.com/googleapis/librarian/commit/164c4234a480d995602c82f3afabaef5d1f0933d))
* **sidekick/parser:** track discovery lines  ([#8043](https://github.com/googleapis/librarian/issues/8043)) ([b66dad0](https://github.com/googleapis/librarian/commit/b66dad0acfa40e0a24145ee31ac218a269fb037c))
* **sidekick:** capture API version ([#8086](https://github.com/googleapis/librarian/issues/8086)) ([5ff3fc6](https://github.com/googleapis/librarian/commit/5ff3fc6dc84341ef6ac7c20dcb76485fb41e2e44))
* **sidekick:** capture scalar proto options ([#8091](https://github.com/googleapis/librarian/issues/8091)) ([1d85e6c](https://github.com/googleapis/librarian/commit/1d85e6ca7b6a254868599f252114f56fceb349d4))
* **sidekick:** capture service OAuth scopes ([#8087](https://github.com/googleapis/librarian/issues/8087)) ([f92b2ad](https://github.com/googleapis/librarian/commit/f92b2adabd2af27f7fef6f1f21b06827bac92f70))


### Bug Fixes

* **librarian/swift:** resolve split root files per commit ([#8078](https://github.com/googleapis/librarian/issues/8078)) ([5e88828](https://github.com/googleapis/librarian/commit/5e88828ce4b45d26c840a8a0591d786838122e2f))


### Miscellaneous Chores

* **go.mod:** continue releases from v1.1.0 ([c7c0b4e](https://github.com/googleapis/librarian/commit/c7c0b4eed7f911f540741fdedf43ab81e2257a5a))

## [0.58.0](https://github.com/googleapis/librarian/compare/v0.57.0...v0.58.0) (2026-12-13)


### Features

* **internal/librarian:** derive mixins on generate for Java and PHP ([#8061](https://github.com/googleapis/librarian/issues/8061)) ([0133a56](https://github.com/googleapis/librarian/commit/0133a562eb128789ee9755a484aa0da3c8b22382)), refs [#8052](https://github.com/googleapis/librarian/issues/8052)
* **librarian/ruby:** detect active wrappers ([#8058](https://github.com/googleapis/librarian/issues/8058)) ([1737d94](https://github.com/googleapis/librarian/commit/1737d9425c1423b8e5561699576bbe364bc1bc00))
* **librarian/swift:** add offboard support ([#8068](https://github.com/googleapis/librarian/issues/8068)) ([8ec074f](https://github.com/googleapis/librarian/commit/8ec074fe770fc31b3aa86f6f6fd47f5fd42c88b4))
* **librarian:** add API offboard helpers ([#8059](https://github.com/googleapis/librarian/issues/8059)) ([4494a09](https://github.com/googleapis/librarian/commit/4494a09d3af6389bb349abf18333fb0193ae7e03))
* **librarian:** add offboarded library config ([#8046](https://github.com/googleapis/librarian/issues/8046)) ([63a6e25](https://github.com/googleapis/librarian/commit/63a6e25a34efb039ca4817ab401cf80b087c3da7))
* **librarian:** handle offboarded in bump ([#8060](https://github.com/googleapis/librarian/issues/8060)) ([3ce9a7e](https://github.com/googleapis/librarian/commit/3ce9a7e21d434ed813f9205ab8c622ca3b2c3145))
* **rust:** add tombstone crate support ([#8056](https://github.com/googleapis/librarian/issues/8056)) ([f5629e1](https://github.com/googleapis/librarian/commit/f5629e1105bb75fe85de4abbf19acaa0a3cf6c00))
* **sidekick/swift:** add tombstone templates ([#8057](https://github.com/googleapis/librarian/issues/8057)) ([cfb8ce8](https://github.com/googleapis/librarian/commit/cfb8ce8a2b9b155afe25f9a42d4b0a6f512c1a77))

## [0.57.0](https://github.com/googleapis/librarian/compare/v0.56.0...v0.57.0) (2026-12-10)


### Features

* **internal/config:** add Mixins field to API config ([#8051](https://github.com/googleapis/librarian/issues/8051)) ([0a81dd5](https://github.com/googleapis/librarian/commit/0a81dd597095bf00e7ea4ec82b747360cea7401c))

## [0.56.0](https://github.com/googleapis/librarian/compare/v0.55.0...v0.56.0) (2026-12-10)


### Features

* **dart:** add timeout options to methods ([#8047](https://github.com/googleapis/librarian/issues/8047)) ([bec732f](https://github.com/googleapis/librarian/commit/bec732f069c7b174478c6914713015e531cb1ea4))
* **fetch:** support flat and subdir extraction ([#8033](https://github.com/googleapis/librarian/issues/8033)) ([1831e82](https://github.com/googleapis/librarian/commit/1831e82537abd8e7cfa5933607dc4aa7905caed1))
* **serviceconfig:** use direct issue_tracker component links in sdk.yaml ([#8044](https://github.com/googleapis/librarian/issues/8044)) ([0bb0333](https://github.com/googleapis/librarian/commit/0bb03333537985487d9908af3c44cbc0df92298c)), refs [#6689](https://github.com/googleapis/librarian/issues/6689)
* **sidekick/api:** add model backref to elements ([#8036](https://github.com/googleapis/librarian/issues/8036)) ([7ab701e](https://github.com/googleapis/librarian/commit/7ab701e63c4c148aeaa03b04d01c9470fcd2efd3))
* **sidekick/api:** add source locations ([#8038](https://github.com/googleapis/librarian/issues/8038)) ([35cd67f](https://github.com/googleapis/librarian/commit/35cd67f210c8e036056a8291bc2677812176575e))


### Bug Fixes

* **dart:** prefix `protobuf` types with `'Wkt'` ([#8041](https://github.com/googleapis/librarian/issues/8041)) ([1489653](https://github.com/googleapis/librarian/commit/14896532e2715207c0e52ea62af221cd075a317b))
* **sidekick/swift:** drop Foundation in snippets ([#8040](https://github.com/googleapis/librarian/issues/8040)) ([a56277d](https://github.com/googleapis/librarian/commit/a56277d319243c6e2ea88c414c25fc16657d7cd8))
* **sidekick/swift:** route oneofs and wrappers ([#8020](https://github.com/googleapis/librarian/issues/8020)) ([40f1a95](https://github.com/googleapis/librarian/commit/40f1a95bd680918c3e18279636fdd748848ad1bc))
* **sidekick/swift:** scope LRO converter imports ([#8034](https://github.com/googleapis/librarian/issues/8034)) ([f5777ba](https://github.com/googleapis/librarian/commit/f5777baafd1d2534011da048bce180023b9cf236))
* **sidekick/swift:** tighten conversion imports ([#8019](https://github.com/googleapis/librarian/issues/8019)) ([0fedd5d](https://github.com/googleapis/librarian/commit/0fedd5d8d33cfbbd4dc04f077aece9d73120579f))

## [0.55.0](https://github.com/googleapis/librarian/compare/v0.54.0...v0.55.0) (2026-12-04)


### Features

* **java:** harden Maven downloads and caching ([#8005](https://github.com/googleapis/librarian/issues/8005)) ([2753d72](https://github.com/googleapis/librarian/commit/2753d72f8528bdba8a744bb11412bfa2f773324e))
* **librarian:** add filler entry to python individual manifest ([#8016](https://github.com/googleapis/librarian/issues/8016)) ([6a383c1](https://github.com/googleapis/librarian/commit/6a383c1c1e93f5bc140e8ec437e77428af416090))
* **sidekick/parser:** capture protobuf go_package option ([#8011](https://github.com/googleapis/librarian/issues/8011)) ([27f853a](https://github.com/googleapis/librarian/commit/27f853a3b4775d239706d1e96557f83a2cdff400)), refs [#8006](https://github.com/googleapis/librarian/issues/8006)


### Bug Fixes

* **sidekick/api:** panic on duplicate codec ([#7993](https://github.com/googleapis/librarian/issues/7993)) ([16510b5](https://github.com/googleapis/librarian/commit/16510b57cbb052700d07ca013ce12228b801d39f))
* **sidekick/api:** panic on duplicate codec ([#8004](https://github.com/googleapis/librarian/issues/8004)) ([a508f14](https://github.com/googleapis/librarian/commit/a508f14cbea1418744aa8cbdf3e9cd8d6bb733ba))
* **sidekick/language:** normalize CRLF line endings in Go templates ([#8012](https://github.com/googleapis/librarian/issues/8012)) ([1161ac5](https://github.com/googleapis/librarian/commit/1161ac5c5a678b8c4201be66247fe49a41d9d241)), refs [#8006](https://github.com/googleapis/librarian/issues/8006)
* **sidekick/rust:** set tracing target for veneer templates ([#8002](https://github.com/googleapis/librarian/issues/8002)) ([756f328](https://github.com/googleapis/librarian/commit/756f3287d69ffac7bb68eb4c5d3516083161f955))
* **sidekick/swift:** honor name_overrides ([#7971](https://github.com/googleapis/librarian/issues/7971)) ([0859fd9](https://github.com/googleapis/librarian/commit/0859fd958a90e88f4c941a6159e23723c97b399b))
* **sidekick/swift:** route scalar and enum fields ([#7975](https://github.com/googleapis/librarian/issues/7975)) ([f15a84d](https://github.com/googleapis/librarian/commit/f15a84d2b7292b53fe629f3ae0cc4e758f5c0f70))
* **sidekick/swift:** tighten stub imports ([#8009](https://github.com/googleapis/librarian/issues/8009)) ([c2bc6b4](https://github.com/googleapis/librarian/commit/c2bc6b42012fa70a4ed043919363b245e4f2b982))
* **sidekick/swift:** trim Foundation imports ([#7992](https://github.com/googleapis/librarian/issues/7992)) ([6397d93](https://github.com/googleapis/librarian/commit/6397d937ad668427dbc5889253daae7edefd03ff))

## [0.54.0](https://github.com/googleapis/librarian/compare/v0.53.0...v0.54.0) (2026-12-02)


### Features

* **cmd/librarian/Dockerfile:** pin language runtimes and add php, ruby and swift images ([#7972](https://github.com/googleapis/librarian/issues/7972)) ([e801de5](https://github.com/googleapis/librarian/commit/e801de5afbb0ff8080c77eb406e87fde22d100c6))
* **cmd/librarian:** add Cloud Build configs for the librarian-env images ([#7976](https://github.com/googleapis/librarian/issues/7976)) ([3d03934](https://github.com/googleapis/librarian/commit/3d039346ca65b82f9d9b64979a88871c8a741edb))
* **dart:** add "sdk_version" config ([#7973](https://github.com/googleapis/librarian/issues/7973)) ([b493b46](https://github.com/googleapis/librarian/commit/b493b46daa0d845027c637209a44bfad33922e9b))
* **internal/librarian/ruby:** add DefaultLibraryName to derive Ruby library names ([#7938](https://github.com/googleapis/librarian/issues/7938)) ([7e6411f](https://github.com/googleapis/librarian/commit/7e6411fb9a6eabb5d805758182ced25dd8e4c4d7))
* **internal/librarian:** derive Ruby library names in librarian add ([#7959](https://github.com/googleapis/librarian/issues/7959)) ([be88e93](https://github.com/googleapis/librarian/commit/be88e937d165f0b685aeb42163781d71636bd6e7))
* **sidekick/api:** add APIBuilder for parsers ([#7970](https://github.com/googleapis/librarian/issues/7970)) ([ab13635](https://github.com/googleapis/librarian/commit/ab136353265b238f279bdfb7d92cc19a16ad12cb))


### Bug Fixes

* **internal/librarian/java:** copy IssueTracker from shared repo metadata ([#7974](https://github.com/googleapis/librarian/issues/7974)) ([65e10b3](https://github.com/googleapis/librarian/commit/65e10b35a8239ab2058e23a2c601497861626417)), refs [#6689](https://github.com/googleapis/librarian/issues/6689)
* **internal/librarian/php:** remove backslashes from nested Cloud component names ([#7948](https://github.com/googleapis/librarian/issues/7948)) ([fd62ad3](https://github.com/googleapis/librarian/commit/fd62ad39d3fd0e09e20ce4f02ae18e3c59e3f701)), refs [#7901](https://github.com/googleapis/librarian/issues/7901)
* **internal/librarian:** only return configured libraries in config get libraries ([#7965](https://github.com/googleapis/librarian/issues/7965)) ([37a6445](https://github.com/googleapis/librarian/commit/37a6445aeb6d156a0c3ff811b580f3970f9bd9af)), refs [#7958](https://github.com/googleapis/librarian/issues/7958)
* **internal/sidekick:** reject empty field names in routing parameters ([#7928](https://github.com/googleapis/librarian/issues/7928)) ([fac562c](https://github.com/googleapis/librarian/commit/fac562ccb8ebbf8c3db16ec6906bc0e08c49dc0a))
* **librarian/rust:** avoid manifest format race ([#7946](https://github.com/googleapis/librarian/issues/7946)) ([75cdf2d](https://github.com/googleapis/librarian/commit/75cdf2dc9d0baff1067de584ff25bc64fe16e213))
* **sidekick/api:** prevent slice aliasing in Method.RoutingCombos ([#7935](https://github.com/googleapis/librarian/issues/7935)) ([20fdb69](https://github.com/googleapis/librarian/commit/20fdb6912b3a087d5d6e93495b8145bf04d4d2ef))
* **sidekick/parser:** validate routing templates ([#7947](https://github.com/googleapis/librarian/issues/7947)) ([5a64e54](https://github.com/googleapis/librarian/commit/5a64e54a32f45ad3208f35080f9fa9d62a5701da))
* **sidekick/rust:** encode implicit HTTP routing ([#7950](https://github.com/googleapis/librarian/issues/7950)) ([8b8c6a1](https://github.com/googleapis/librarian/commit/8b8c6a1cf2cdd0d27276c9e6f52bd496e97eade7))
* **sidekick/rust:** preserve routing boundaries ([#7963](https://github.com/googleapis/librarian/issues/7963)) ([40c5096](https://github.com/googleapis/librarian/commit/40c5096357bbd41e9b807706d5f385f67ebdb709))
* **sidekick/swift:** drop Codable from *OneOf ([#7921](https://github.com/googleapis/librarian/issues/7921)) ([b071290](https://github.com/googleapis/librarian/commit/b071290415f397ae0dae525949b73b2f48ab5811))
* **sidekick/swift:** drop unused GoogleAuth ([#7991](https://github.com/googleapis/librarian/issues/7991)) ([e2dff92](https://github.com/googleapis/librarian/commit/e2dff928fb7459598ccd4be25e1e597f1afc77a3))
* **sidekick/swift:** format xrefs in API docs ([#7936](https://github.com/googleapis/librarian/issues/7936)) ([8404267](https://github.com/googleapis/librarian/commit/840426749abe2635d5130729e57a5bf2230d20d0))
* **sidekick/swift:** omit default enum values ([#7968](https://github.com/googleapis/librarian/issues/7968)) ([90c3a4e](https://github.com/googleapis/librarian/commit/90c3a4e969fad150272705525b5c43a4e55ff7c7))
* **sidekick/swift:** route additional bindings ([#7967](https://github.com/googleapis/librarian/issues/7967)) ([2a2c781](https://github.com/googleapis/librarian/commit/2a2c7814f3cd4f30f454f21898c4ecdee6b5623d))

## [0.53.0](https://github.com/googleapis/librarian/compare/v0.52.0...v0.53.0) (2026-11-16)


### Features

* **ruby:** batch rubocop formatting across generated libraries ([#7807](https://github.com/googleapis/librarian/issues/7807)) ([94d52a0](https://github.com/googleapis/librarian/commit/94d52a087798988704c8a640afcc363f97d723d9))


### Bug Fixes

* **internal/sidekick:** preserve explicit empty routing annotations ([#7927](https://github.com/googleapis/librarian/issues/7927)) ([4c09196](https://github.com/googleapis/librarian/commit/4c09196249cba51799fcf9a6b2807aeadc329cde))
* **sidekick/swift:** preserve null WKT presence ([#7919](https://github.com/googleapis/librarian/issues/7919)) ([d4f31e9](https://github.com/googleapis/librarian/commit/d4f31e98e7b8bf2629d463732cf210c171d98273))

## [0.52.0](https://github.com/googleapis/librarian/compare/v0.51.0...v0.52.0) (2026-11-07)


### Features

* **internal/librarian/nodejs:** parallelize API generation across library.APIs ([#7812](https://github.com/googleapis/librarian/issues/7812)) ([b08dd20](https://github.com/googleapis/librarian/commit/b08dd20b82eacf25696fd6d5ce3693832887bbd0))


### Bug Fixes

* **golang:** retry go install and mod tidy ([#7900](https://github.com/googleapis/librarian/issues/7900)) ([335be0b](https://github.com/googleapis/librarian/commit/335be0ba2b560e3bdc94df7b1e21bfa9258e49b0))
* **rust:** clone services in generateProstHybrid  ([#7889](https://github.com/googleapis/librarian/issues/7889)) ([202690c](https://github.com/googleapis/librarian/commit/202690c07af9e101f7a225932e76e4a96ea1767e))

## [0.51.0](https://github.com/googleapis/librarian/compare/v0.50.0...v0.51.0) (2026-10-31)


### Features

* **dart:** support per-call retry ([#7787](https://github.com/googleapis/librarian/issues/7787)) ([24344b6](https://github.com/googleapis/librarian/commit/24344b6370454f4f7c8b8b650a7da786406515b3))
* **sidekick/rust:** convert proto2 optionals ([#7867](https://github.com/googleapis/librarian/issues/7867)) ([c9629b6](https://github.com/googleapis/librarian/commit/c9629b60a8ee46654cff9b889d4aaaa6a2d7c691))
* **sidekick:** mark `proto2` optional fields ([#7865](https://github.com/googleapis/librarian/issues/7865)) ([b91651f](https://github.com/googleapis/librarian/commit/b91651f66da138c46d2b027a4d8e05c2c3eef767))


### Bug Fixes

* **dart:** do not delete CHANGELOG.md ([#7817](https://github.com/googleapis/librarian/issues/7817)) ([4f027cb](https://github.com/googleapis/librarian/commit/4f027cb2384dde8a76c60a7bc66f492fb317bea6))
* **dart:** restore package description position ([#7370](https://github.com/googleapis/librarian/issues/7370)) ([bac42b7](https://github.com/googleapis/librarian/commit/bac42b7b30a6d0c35cb3a932a42135f2fe6c348c))
* **internal/librarian/dart:** set initial `librarian.yaml` version on `bump` ([#7808](https://github.com/googleapis/librarian/issues/7808)) ([9f9042e](https://github.com/googleapis/librarian/commit/9f9042ef8169e47682dbcfa4ac485358a8007c00))
* **internal/serviceconfig:** add title for shopping merchant reviews v1 ([#7805](https://github.com/googleapis/librarian/issues/7805)) ([bf53ece](https://github.com/googleapis/librarian/commit/bf53ecebfd4c3dba61a8bfff5ae5251af2b8b3a2))
* **internal/serviceconfig:** add title for shopping merchant reviews v1 ([#7805](https://github.com/googleapis/librarian/issues/7805)) ([affbeb4](https://github.com/googleapis/librarian/commit/affbeb413399398d9acde4f0ec14b6d5af0eaabd))
* **sidekick/swift:** use fast WKTAny helpers ([#7826](https://github.com/googleapis/librarian/issues/7826)) ([b6c93c5](https://github.com/googleapis/librarian/commit/b6c93c5a0d5f06a596a48a8524dc4d94eb5668cf))

## [0.50.0](https://github.com/googleapis/librarian/compare/v0.49.0...v0.50.0) (2026-10-27)


### Features

* **internal/librarian/java:** parallelize generation and formatting ([#7813](https://github.com/googleapis/librarian/issues/7813)) ([bf3b603](https://github.com/googleapis/librarian/commit/bf3b6034ee47d5f1776013e55b8c296438b10473))


### Bug Fixes

* **internal/librarian:** check explicit API paths in findExistingLibraryForAPI ([#7816](https://github.com/googleapis/librarian/issues/7816)) ([00ae0ab](https://github.com/googleapis/librarian/commit/00ae0ab2bf5e506433ccfcbb7030b1748e87abc8)), refs [#7814](https://github.com/googleapis/librarian/issues/7814)
* **internal/sidekick/rust_prost:** map BytesValue ([#7798](https://github.com/googleapis/librarian/issues/7798)) ([7080958](https://github.com/googleapis/librarian/commit/70809581943f00b16202f7f31ee39e4fca8d3103))
* **internal/sidekick/rust:** match prost-build module snake_case ([#7806](https://github.com/googleapis/librarian/issues/7806)) ([8790f1b](https://github.com/googleapis/librarian/commit/8790f1b3a1b8ee5407117ae475d5a09170cd3c5c))
* **sidekick/swift:** support google.api.HttpBody in REST ([#7811](https://github.com/googleapis/librarian/issues/7811)) ([d427811](https://github.com/googleapis/librarian/commit/d427811683db9112a2c4ad5d9ae8779262bb6042))
* **swift:** strip backticks from DocC xref links ([#7804](https://github.com/googleapis/librarian/issues/7804)) ([6a931c5](https://github.com/googleapis/librarian/commit/6a931c5a0bb6fb46f5d24a615031903638dd41f7)), refs [#751](https://github.com/googleapis/librarian/issues/751)

## [0.49.0](https://github.com/googleapis/librarian/compare/v0.48.0...v0.49.0) (2026-10-19)


### Features

* **internal/librarian/ruby:** copy sibling API `ruby_cloud_opts` ([#7789](https://github.com/googleapis/librarian/issues/7789)) ([108eacd](https://github.com/googleapis/librarian/commit/108eacd5b94422f0766421b0a247b21df064b325))
* **internal/sidekick/rust:** extensible builders for module ([#7784](https://github.com/googleapis/librarian/issues/7784)) ([7f41f9c](https://github.com/googleapis/librarian/commit/7f41f9c03270c747f583f6bf7285fd052da46fe6))
* **internal/sidekick/rust:** make GAPIC builders extensible ([#7782](https://github.com/googleapis/librarian/issues/7782)) ([f64425b](https://github.com/googleapis/librarian/commit/f64425b9a042e337c62d981ec8be0238978f5253))
* **internal/sidekick/rust:** mark keep modules as internal ([#7781](https://github.com/googleapis/librarian/issues/7781)) ([6b0bf3b](https://github.com/googleapis/librarian/commit/6b0bf3b43336e58be104ecc2e358d803242f6efa))
* **sidekick/swift:** mark .with helper as [@inlinable](https://github.com/inlinable) ([#7785](https://github.com/googleapis/librarian/issues/7785)) ([984188e](https://github.com/googleapis/librarian/commit/984188ef724e707146280a0702a8a8d0e8cfb5f3))


### Bug Fixes

* **internal/librarian/java:** strip google/devicesandservices/ prefix ([#7788](https://github.com/googleapis/librarian/issues/7788)) ([49220d5](https://github.com/googleapis/librarian/commit/49220d534cf561e076465c5bbd121f83d8180e06))
* **parser/protobuf:** resolve HttpBody wildcards ([#7780](https://github.com/googleapis/librarian/issues/7780)) ([a30365b](https://github.com/googleapis/librarian/commit/a30365b7eda4cfd3b5988074282c59826b72e5e9)), refs [#7779](https://github.com/googleapis/librarian/issues/7779)
* **sidekick/swift:** configure client header at init ([#7792](https://github.com/googleapis/librarian/issues/7792)) ([7b9c44c](https://github.com/googleapis/librarian/commit/7b9c44c06ee1528665bb224ba11661d54aad5768))

## [0.48.0](https://github.com/googleapis/librarian/compare/v0.47.0...v0.48.0) (2026-10-09)


### Features

* **sidekick/swift:** add doc comments for init(fromAny:) ([#7767](https://github.com/googleapis/librarian/issues/7767)) ([effccd5](https://github.com/googleapis/librarian/commit/effccd554d55bf97a44257d075c04491c614b831))
* **sidekick/swift:** support ExistentialAny ([#7762](https://github.com/googleapis/librarian/issues/7762)) ([d8be62b](https://github.com/googleapis/librarian/commit/d8be62b8b83ffd619217bf652255620b1457fad4))


### Bug Fixes

* **python:** force using tools installed pandoc binary ([#7765](https://github.com/googleapis/librarian/issues/7765)) ([d264768](https://github.com/googleapis/librarian/commit/d2647684eec5494833609d023fd4f7cf58075d3f))
* **sidekick/swift:** note Discovery LRO return type ([#7763](https://github.com/googleapis/librarian/issues/7763)) ([a6ef617](https://github.com/googleapis/librarian/commit/a6ef6178eb85ebc1d77bdd5c1ac27fb13e578ff0))

## [0.47.0](https://github.com/googleapis/librarian/compare/v0.46.0...v0.47.0) (2026-10-06)


### Features

* **librarian/swift/publish:** parallelize publish with topological sort ([#7740](https://github.com/googleapis/librarian/issues/7740)) ([0b2d680](https://github.com/googleapis/librarian/commit/0b2d680a7e46163f5c7addb5c13960491c20948f))
* **sidekick/swift:** enable MemberImportVisibility ([#7754](https://github.com/googleapis/librarian/issues/7754)) ([c79cd37](https://github.com/googleapis/librarian/commit/c79cd374b1965ce6f6ba407eb6c5a8d3e7ebddb7))
* **sidekick/swift:** handle duplicate names ([#7736](https://github.com/googleapis/librarian/issues/7736)) ([42dc482](https://github.com/googleapis/librarian/commit/42dc48284952022420dd48b93fe9c33f79e25687))


### Bug Fixes

* **rust:** publish dry runs ([#7735](https://github.com/googleapis/librarian/issues/7735)) ([7e63426](https://github.com/googleapis/librarian/commit/7e63426757f3d19e49c03a7e4e07e741adf79e44)), refs [#7734](https://github.com/googleapis/librarian/issues/7734)
* **sidekick/rust:** support reserved raw idents ([#7752](https://github.com/googleapis/librarian/issues/7752)) ([8462101](https://github.com/googleapis/librarian/commit/846210126594b287952cabfb69bd8fe161d7ec65))
* **sidekick/swift:** pass initial pageToken ([#7745](https://github.com/googleapis/librarian/issues/7745)) ([65e3b6c](https://github.com/googleapis/librarian/commit/65e3b6c145ea05d1e4a0270bd0e6d2388804e029))

## [0.46.0](https://github.com/googleapis/librarian/compare/v0.45.0...v0.46.0) (2026-09-29)


### Features

* **internal/librarian/java:** tidy redundant issue_tracker_override matching sdk.yaml ([#7652](https://github.com/googleapis/librarian/issues/7652)) ([8c9f0b2](https://github.com/googleapis/librarian/commit/8c9f0b211601fe34a76439863d71ab7cebc80e52)), refs [#6689](https://github.com/googleapis/librarian/issues/6689)
* **internal/sidekick/rust:** generate string-only enums for Discovery services ([#7684](https://github.com/googleapis/librarian/issues/7684)) ([dc53971](https://github.com/googleapis/librarian/commit/dc53971e5e14b1ea8fb9bd7407727ed8c17c89ef))
* **internal/sidekick/swift:** conform generated enums to Hashable ([#7681](https://github.com/googleapis/librarian/issues/7681)) ([ec3d876](https://github.com/googleapis/librarian/commit/ec3d876baf1cea721b889daa4ca91348e2d82372))
* **rust:** add message_module_name_overrides to customize model modules ([#7724](https://github.com/googleapis/librarian/issues/7724)) ([e778f27](https://github.com/googleapis/librarian/commit/e778f271b6466091164b3876537b42d709e3fee3)), refs [#7664](https://github.com/googleapis/librarian/issues/7664)
* **sidekick/swift:** annotate transport entry points with [@concurrent](https://github.com/concurrent) ([#7688](https://github.com/googleapis/librarian/issues/7688)) ([8773f3b](https://github.com/googleapis/librarian/commit/8773f3bf9033724236ba7b8ad20fbf4b81850df7))
* **sidekick/swift:** auto populated fields ([#7707](https://github.com/googleapis/librarian/issues/7707)) ([24c1e26](https://github.com/googleapis/librarian/commit/24c1e26d279baf0cc08ef1140c8125c34b60f2e2))
* **sidekick/swift:** configure strict-memory-safety for generated packages ([#7683](https://github.com/googleapis/librarian/issues/7683)) ([24a3a5e](https://github.com/googleapis/librarian/commit/24a3a5efddb2c580614584923e9af4771fa00055))
* **sidekick/swift:** emit @Sendable on LRO status and polling closures ([#7687](https://github.com/googleapis/librarian/issues/7687)) ([507d497](https://github.com/googleapis/librarian/commit/507d497b7b69b5b9b2ec127456fe12ad1c3a7b5a))
* **sidekick/swift:** enable InternalImportsByDefault and public imports ([#7648](https://github.com/googleapis/librarian/issues/7648)) ([c41d434](https://github.com/googleapis/librarian/commit/c41d4341800efc7d0545e58c0cccf263a1a3fc40))
* **sidekick/swift:** generate paginated methods with Sendable types ([#7676](https://github.com/googleapis/librarian/issues/7676)) ([9f21bc2](https://github.com/googleapis/librarian/commit/9f21bc2f56372d88c776bc6008acef05253e37e7))
* **sidekick/swift:** import GoogleWKTConvert with SPI attribute ([#7708](https://github.com/googleapis/librarian/issues/7708)) ([5af14c4](https://github.com/googleapis/librarian/commit/5af14c437539563805b2bb14720318c61f208523))
* **sidekick/swift:** improve README and DocC ([#7712](https://github.com/googleapis/librarian/issues/7712)) ([d16aff3](https://github.com/googleapis/librarian/commit/d16aff394bfcd895eb20d5fcc9bea45e5c35efea))
* **sidekick/swift:** poll until done in LROs ([#7710](https://github.com/googleapis/librarian/issues/7710)) ([9a3b691](https://github.com/googleapis/librarian/commit/9a3b6914988652e916ec4d0cceb202165889b8d3))
* **sidekick/swift:** prefix WKT types with WKT ([b53e04f](https://github.com/googleapis/librarian/commit/b53e04f3d8c3bde0d7f542f4387943e5a35c062f))
* **sidekick/swift:** reduce LRO helpers protocol bloat ([#7678](https://github.com/googleapis/librarian/issues/7678)) ([c5e76d2](https://github.com/googleapis/librarian/commit/c5e76d2b9168fdbd720fce3dbcb638641f97f8b1))
* **sidekick/swift:** reduce protocol bloat ([#7654](https://github.com/googleapis/librarian/issues/7654)) ([1e8a5f8](https://github.com/googleapis/librarian/commit/1e8a5f8e586ff88f5aa528a4d5ffff32e124318f))
* **sidekick/swift:** rename LRO helpers ([#7674](https://github.com/googleapis/librarian/issues/7674)) ([4dbe623](https://github.com/googleapis/librarian/commit/4dbe623803611fec189dba45955bee8bc86529b7))
* **sidekick/swift:** return some AsyncSequence in pagination methods ([#7701](https://github.com/googleapis/librarian/issues/7701)) ([d266dcc](https://github.com/googleapis/librarian/commit/d266dcc4c1c554dabc13d81d1d9740907576dda5))
* **sidekick/swift:** support idempotency hook ([#7711](https://github.com/googleapis/librarian/issues/7711)) ([91a307d](https://github.com/googleapis/librarian/commit/91a307d7ed0daba6dad8e3f1fa1b298aa11d87bd))
* **sidekick/swift:** use &lt;methodName&gt;ByItems for paginated APIs ([#7672](https://github.com/googleapis/librarian/issues/7672)) ([14d789d](https://github.com/googleapis/librarian/commit/14d789ddd26eecb3ceb3fb1b19513f129a4a480c))
* **sidekick/swift:** use PollingBackoffPolicy ([#7721](https://github.com/googleapis/librarian/issues/7721)) ([bfd0a7b](https://github.com/googleapis/librarian/commit/bfd0a7b10a3ba4e0d969cbe753adc4ed76df6ce6))


### Bug Fixes

* **generate:** race related to `docindex` ([#7691](https://github.com/googleapis/librarian/issues/7691)) ([227f13c](https://github.com/googleapis/librarian/commit/227f13c6157362d5a2432092a948696961caaa07))
* **internal/librarian/swift:** do not force push by default in publish ([#7686](https://github.com/googleapis/librarian/issues/7686)) ([c34e6bb](https://github.com/googleapis/librarian/commit/c34e6bbb06ffbb9fcce6b575cce6b96dd7cf6860))
* **internal/sidekick:** restore protocol method ([#7689](https://github.com/googleapis/librarian/issues/7689)) ([1844d22](https://github.com/googleapis/librarian/commit/1844d227af9ccbafad0ad1f4949b71092204c068))
* **sidekick/swift:** discovery enum strings ([#7690](https://github.com/googleapis/librarian/issues/7690)) ([8fca08c](https://github.com/googleapis/librarian/commit/8fca08cb910bfbbcc6be3a3707195593d29899d5))
* **sidekick/swift:** import `GoogleWKT` in snippets ([#7658](https://github.com/googleapis/librarian/issues/7658)) ([cc5aa92](https://github.com/googleapis/librarian/commit/cc5aa92f886cbf399f528c6acfdf38a3774cec4f))
* **sidekick/swift:** import GoogleGax with @_spi(GoogleCloudInternal) ([#7725](https://github.com/googleapis/librarian/issues/7725)) ([7c65269](https://github.com/googleapis/librarian/commit/7c65269b376473a74bb502e5b2188b97f5b5d559))
* **sidekick/swift:** name oneof enums with a OneOf suffix ([#7682](https://github.com/googleapis/librarian/issues/7682)) ([9123a70](https://github.com/googleapis/librarian/commit/9123a70e188e72c4598c280a3a41d6dbb995a781))
* **sidekick/swift:** no ints for discovery `enum`s ([#7660](https://github.com/googleapis/librarian/issues/7660)) ([7bc8b6d](https://github.com/googleapis/librarian/commit/7bc8b6d5ac3eb2f0ca5baf51bd8ebd92f4a2804b))
* **sidekick/swift:** remove optional in oneof ([#7714](https://github.com/googleapis/librarian/issues/7714)) ([58171d0](https://github.com/googleapis/librarian/commit/58171d07aced1ec8ae537f3a0158700361a78956))
* **sidekick/swift:** remove spurious throws from generated paginated methods ([#7661](https://github.com/googleapis/librarian/issues/7661)) ([49d5f70](https://github.com/googleapis/librarian/commit/49d5f703d3e0efa50de4e1c2b940618d16c9ed7c))
* **sidekick/swift:** skip streaming RPCs automatically ([#7677](https://github.com/googleapis/librarian/issues/7677)) ([fc7cc02](https://github.com/googleapis/librarian/commit/fc7cc025d938eccb903af780b33d5d6abe962e2e))
* **sidekick/swift:** use typeURL for LRO Any ([#7709](https://github.com/googleapis/librarian/issues/7709)) ([d3931fe](https://github.com/googleapis/librarian/commit/d3931fe272c78d1a714016b03f5c42bb5270fa17))

## [0.45.0](https://github.com/googleapis/librarian/compare/v0.44.0...v0.45.0) (2026-09-22)


### Features

* **internal/config:** define Go internal copy settings ([#7605](https://github.com/googleapis/librarian/issues/7605)) ([1799f8a](https://github.com/googleapis/librarian/commit/1799f8a9ff31d5e5c10acae0812600f1cc81136a))
* **internal/librarian/golang:** clean internal copy directories ([#7607](https://github.com/googleapis/librarian/issues/7607)) ([1aacd83](https://github.com/googleapis/librarian/commit/1aacd83ffc5bea325723b7b2d9c1df73255fefdb))
* **internal/librarian/golang:** derive default library name from proto option ([#7594](https://github.com/googleapis/librarian/issues/7594)) ([71cf10d](https://github.com/googleapis/librarian/commit/71cf10dc6ffcb58223d4214fc805aeb5ddaad946)), refs [#7466](https://github.com/googleapis/librarian/issues/7466)
* **internal/librarian/golang:** derive import path from proto option ([#7599](https://github.com/googleapis/librarian/issues/7599)) ([cbe019c](https://github.com/googleapis/librarian/commit/cbe019c2365982ee680efb1d47df9650db5303c6)), refs [#7466](https://github.com/googleapis/librarian/issues/7466)
* **internal/librarian/golang:** derive versioned import path from proto ([#7598](https://github.com/googleapis/librarian/issues/7598)) ([f3613e4](https://github.com/googleapis/librarian/commit/f3613e4d30290b3dbc9aa08962dffb5cdd49650c)), refs [#7466](https://github.com/googleapis/librarian/issues/7466)
* **internal/librarian/golang:** generate private protobuf copies ([#7613](https://github.com/googleapis/librarian/issues/7613)) ([8aa1ee4](https://github.com/googleapis/librarian/commit/8aa1ee4df6baa2c40fbda5e4283d0fc0ff378f0d))
* **internal/librarian/golang:** rewrite internal copy descriptors ([#7606](https://github.com/googleapis/librarian/issues/7606)) ([562be84](https://github.com/googleapis/librarian/commit/562be840ff2267631f3b4c6773ae0dc850de563d))
* **internal/librarian/java:** make min_java_version a repository default ([#7633](https://github.com/googleapis/librarian/issues/7633)) ([1c2496d](https://github.com/googleapis/librarian/commit/1c2496d570a32b2b9685fea575d789b1831a3775))
* **internal/librarian/python:** allow adding APIs to custom GAPIC libs ([#7611](https://github.com/googleapis/librarian/issues/7611)) ([b49e8f4](https://github.com/googleapis/librarian/commit/b49e8f4141fa845682a1be5b1b79125a2800793b)), refs [#7600](https://github.com/googleapis/librarian/issues/7600)
* **internal/librarian/python:** copy opt_args_by_api when adding new APIs ([#7612](https://github.com/googleapis/librarian/issues/7612)) ([60f76ef](https://github.com/googleapis/librarian/commit/60f76ef4f0d956789af24fa5c4769a8c0d52c062)), refs [#7600](https://github.com/googleapis/librarian/issues/7600)
* **internal/librarian:** Swift and Rust generate the libraries index ([#7596](https://github.com/googleapis/librarian/issues/7596)) ([2425013](https://github.com/googleapis/librarian/commit/2425013230a1b3825146a4db801f89d302a1b82d))
* **internal/proto:** add Search helper function ([#7592](https://github.com/googleapis/librarian/issues/7592)) ([372a1c7](https://github.com/googleapis/librarian/commit/372a1c72390e851eb300bb1dfc2261c464ff17ee)), refs [#7466](https://github.com/googleapis/librarian/issues/7466)
* **sidekick/swift:** convert long-running operation payloads ([#7603](https://github.com/googleapis/librarian/issues/7603)) ([c76cf29](https://github.com/googleapis/librarian/commit/c76cf2954204b9f514896a88de9963a180ed2044))
* **sidekick/swift:** document package traits ([#7645](https://github.com/googleapis/librarian/issues/7645)) ([a55b2f1](https://github.com/googleapis/librarian/commit/a55b2f12c6b771b7de877601b4412001be480fe1))
* **sidekick/swift:** enum usage docs ([#7640](https://github.com/googleapis/librarian/issues/7640)) ([b147053](https://github.com/googleapis/librarian/commit/b14705360e44b647254af3311375cb3dd61edf51))
* **sidekick/swift:** generate `.spi.yml` file ([#7637](https://github.com/googleapis/librarian/issues/7637)) ([bd04b53](https://github.com/googleapis/librarian/commit/bd04b53417856506b99b3c0752c97657d65dd8c0))
* **sidekick/swift:** generate unknown field deserialization ([#7586](https://github.com/googleapis/librarian/issues/7586)) ([aa0aad8](https://github.com/googleapis/librarian/commit/aa0aad83eb975d0b9d434911db61f3117d915e33))
* **sidekick/swift:** suppress `deprecated` diagnostics ([#7638](https://github.com/googleapis/librarian/issues/7638)) ([979e0b1](https://github.com/googleapis/librarian/commit/979e0b1f56b2b33df2889e4c20fa4fc95ddb44c8))
* **sidekick/swift:** validate and encode URL paths ([#7589](https://github.com/googleapis/librarian/issues/7589)) ([b53c490](https://github.com/googleapis/librarian/commit/b53c490f3e6b2514fccfac6054ac97ffd8ea8797))
* **sidekick/swift:** version type-only packages ([#7619](https://github.com/googleapis/librarian/issues/7619)) ([639e65e](https://github.com/googleapis/librarian/commit/639e65e45720a3daa59e44d48520fef6e04596c8))


### Bug Fixes

* **internal/tool/pnpm:** prevent corepack from overriding pnpm version ([#7627](https://github.com/googleapis/librarian/issues/7627)) ([aabffb8](https://github.com/googleapis/librarian/commit/aabffb86da8c98eff14d29c69d68ad0cdcb54b10)), refs [#7623](https://github.com/googleapis/librarian/issues/7623)
* **librarian/swift:** fix bump command for Swift ([#7604](https://github.com/googleapis/librarian/issues/7604)) ([1d440c3](https://github.com/googleapis/librarian/commit/1d440c3600ad42165491511ba6ed92fa0e5b4af7))
* **sidekick/swift:** generate internal methods with @_spi ([#7635](https://github.com/googleapis/librarian/issues/7635)) ([eda9633](https://github.com/googleapis/librarian/commit/eda963358ecc94505cd1a9976794f8d4958d3604))
* **sidekick/swift:** generate Package.swift with conditional local or remote deps ([#7615](https://github.com/googleapis/librarian/issues/7615)) ([b0aa5eb](https://github.com/googleapis/librarian/commit/b0aa5eb2423c39999e0085f24ca4071f34db2dba))
* **sidekick/swift:** path parameters and body ([#7595](https://github.com/googleapis/librarian/issues/7595)) ([f2209f8](https://github.com/googleapis/librarian/commit/f2209f8f5161b3f48d39aacf47eb1b24c736eea6))

## [0.44.0](https://github.com/googleapis/librarian/compare/v0.43.0...v0.44.0) (2026-09-14)


### Features

* **librarian/swift:** track directory moves for publish command ([#7579](https://github.com/googleapis/librarian/issues/7579)) ([62b6966](https://github.com/googleapis/librarian/commit/62b69660d3663977842a3352d81fdfb05bfb9729))
* **sidekick/swift:** multiple HTTP bindings ([#7584](https://github.com/googleapis/librarian/issues/7584)) ([c76ba2f](https://github.com/googleapis/librarian/commit/c76ba2f1909c4b71d5f94c8e162d39aa026e40be))

## [0.43.0](https://github.com/googleapis/librarian/compare/v0.42.0...v0.43.0) (2026-09-14)


### Features

* **internal/config:** add comment field to configuration schema ([#7539](https://github.com/googleapis/librarian/issues/7539)) ([b1deabc](https://github.com/googleapis/librarian/commit/b1deabc796318a7e7717531f0222581715984a2d))
* **internal/config:** add NodejsDefault with custom_scopes ([#7525](https://github.com/googleapis/librarian/issues/7525)) ([f0fd2d4](https://github.com/googleapis/librarian/commit/f0fd2d40031f45ed70e25629dbc6bee61255c180))
* **internal/config:** rename custom_scopes to custom_package_prefixes ([#7536](https://github.com/googleapis/librarian/issues/7536)) ([8b73142](https://github.com/googleapis/librarian/commit/8b7314210503f312aee7c81bc1df4abb2385d903))
* **internal/librarian/nodejs:** derive package name from custom prefixes ([#7553](https://github.com/googleapis/librarian/issues/7553)) ([f877089](https://github.com/googleapis/librarian/commit/f877089af2bc9ccf3622e62fe87d6c02be60f78b))
* **internal/librarian/nodejs:** support excluding protos from generation ([#7574](https://github.com/googleapis/librarian/issues/7574)) ([fd91f7a](https://github.com/googleapis/librarian/commit/fd91f7adf3161acefc1800a15a74c45735bade71)), refs [#7217](https://github.com/googleapis/librarian/issues/7217)
* **internal/sidekick/rust:** support default_transport configuration ([#7503](https://github.com/googleapis/librarian/issues/7503)) ([5480d3f](https://github.com/googleapis/librarian/commit/5480d3f7c314fc3f6def9de9066a5345cef344e1))
* **internal/tool/pip:** force reinstall git packages ([#7538](https://github.com/googleapis/librarian/issues/7538)) ([2bf3435](https://github.com/googleapis/librarian/commit/2bf3435004bea4dd66274b093b562c4d7bf591f5))
* **sidekick/rust:** allow fields to be renamed on BigQuery template ([#7563](https://github.com/googleapis/librarian/issues/7563)) ([6fc6200](https://github.com/googleapis/librarian/commit/6fc6200a40bb4d5642876ae1b8d7347058638f82))
* **sidekick/rust:** allow fields to be renamed with name_overrides ([#7562](https://github.com/googleapis/librarian/issues/7562)) ([1ee6462](https://github.com/googleapis/librarian/commit/1ee6462082cdc301930d9f3b8d0cf7fd9f516cff))
* **sidekick/rust:** support unified idempotency_hook configuration ([#7523](https://github.com/googleapis/librarian/issues/7523)) ([4a95ea9](https://github.com/googleapis/librarian/commit/4a95ea9201b45a0d90401b7a07ebe583c4ff1f98))
* **sidekick/swift:** pass request options to newRequest ([#7573](https://github.com/googleapis/librarian/issues/7573)) ([92b5ee5](https://github.com/googleapis/librarian/commit/92b5ee559d33713d7d35101eb1cf6b021571220e))
* **sidekick/swift:** rename DocC landing page ([#7557](https://github.com/googleapis/librarian/issues/7557)) ([9f72f4f](https://github.com/googleapis/librarian/commit/9f72f4f37f908b0bfa12d825a81e0d3f4bbbf5af))
* **sidekick/swift:** Storage Control retry policy ([#7529](https://github.com/googleapis/librarian/issues/7529)) ([efaf46c](https://github.com/googleapis/librarian/commit/efaf46ca275d875d56ecf8eba49451721a2de74a))
* **sidekick/swift:** use `setBody()` helper ([#7561](https://github.com/googleapis/librarian/issues/7561)) ([d8392c2](https://github.com/googleapis/librarian/commit/d8392c22ca48af842303828274c5046d57b31505))
* **swift:** add convenience methods without options to StorageControlProtocol ([#7537](https://github.com/googleapis/librarian/issues/7537)) ([a7e2bb7](https://github.com/googleapis/librarian/commit/a7e2bb7558490180b5aed978a35db1f0bafef979))
* **swift:** generate LRO polling helpers for StorageControl ([#7560](https://github.com/googleapis/librarian/issues/7560)) ([fedb08b](https://github.com/googleapis/librarian/commit/fedb08b3d46a73fbc1b55c610ce6a656ec1ac386))


### Bug Fixes

* **.github/workflows:** trigger issue creation on go integration failure ([#7554](https://github.com/googleapis/librarian/issues/7554)) ([ced1712](https://github.com/googleapis/librarian/commit/ced171297f7153a78c2b9742f4bc49767513cae5)), refs [#7484](https://github.com/googleapis/librarian/issues/7484)
* **internal/librarian/ruby:** omit copyright_year from librarian.yaml ([#7542](https://github.com/googleapis/librarian/issues/7542)) ([65f3767](https://github.com/googleapis/librarian/commit/65f3767c5615913162811461fede7bdcfcf4ad3c))
* **internal/postprocessing:** add support of copy_and_rename as method_operations ([#7555](https://github.com/googleapis/librarian/issues/7555)) ([b10b439](https://github.com/googleapis/librarian/commit/b10b43925705fc4f9e9f1c8a5546e788b958bd13))
* **rust:** avoid use conflicts in setter samples ([#7548](https://github.com/googleapis/librarian/issues/7548)) ([4c72bcc](https://github.com/googleapis/librarian/commit/4c72bccefff1442f572f7e795fa3288cbb429e30))
* **sidekick/swift:** normalize monorepo root to forward slashes ([#7566](https://github.com/googleapis/librarian/issues/7566)) ([d6d0250](https://github.com/googleapis/librarian/commit/d6d02509e1804a5fb37702a14ba3503d2c416f91))
* **sidekick/swift:** serialize enums as strings in ProtoJSON ([#7569](https://github.com/googleapis/librarian/issues/7569)) ([fafac18](https://github.com/googleapis/librarian/commit/fafac18890d5edaed4bda9fd4d67a76a6f57c6ba))

## [0.42.0](https://github.com/googleapis/librarian/compare/v0.41.0...v0.42.0) (2026-09-08)


### Features

* **internal/librarian/ruby:** support toys tasks in library declaration ([#7513](https://github.com/googleapis/librarian/issues/7513)) ([c99d2c9](https://github.com/googleapis/librarian/commit/c99d2c95d753c09335770b1fed164ff3e14dd133))
* **internal/librarian/swift:** resolve dependency version from library declaration ([#7522](https://github.com/googleapis/librarian/issues/7522)) ([5dfd571](https://github.com/googleapis/librarian/commit/5dfd57156174d2d1aec2221d8013048c85576b01))


### Bug Fixes

* **internal/librarian/php:** use library output in generate and postprocessing ([#7516](https://github.com/googleapis/librarian/issues/7516)) ([681d25f](https://github.com/googleapis/librarian/commit/681d25fd1f3badfbf64dbe299ac2a19fda9dbeed))
* **swift/publish:** fix library detection for renamed folders ([#7518](https://github.com/googleapis/librarian/issues/7518)) ([e9285a4](https://github.com/googleapis/librarian/commit/e9285a422d089ab6856706df05aad8eceef8edda))

## [0.41.0](https://github.com/googleapis/librarian/compare/v0.40.0...v0.41.0) (2026-09-07)


### Features

* **internal/librarian/php:** populate library output on add ([#7494](https://github.com/googleapis/librarian/issues/7494)) ([6db88be](https://github.com/googleapis/librarian/commit/6db88bee902c54faf1fc21c1454fe9517ec55cc8))
* **internal/librarian/ruby:** add ruby-cloud-renamed-from option ([#7500](https://github.com/googleapis/librarian/issues/7500)) ([5cdfd77](https://github.com/googleapis/librarian/commit/5cdfd772da6931d4e70dbcb13a74866d242753d1))
* **internal/librarian/ruby:** prepareMultiWrapper for multi-wrapper Gems ([#7483](https://github.com/googleapis/librarian/issues/7483)) ([a325c53](https://github.com/googleapis/librarian/commit/a325c538d9126766f1738a676098801a486c16b6))
* **internal/librarian/ruby:** ruby-cloud-gem-name for multi-wrapper Gems ([#7486](https://github.com/googleapis/librarian/issues/7486)) ([37e5b25](https://github.com/googleapis/librarian/commit/37e5b250f5ca9ec787087222410c3ab5df51a8d9))
* **internal/librarian/ruby:** support deleting output paths in library declaration ([#7506](https://github.com/googleapis/librarian/issues/7506)) ([39fbb3f](https://github.com/googleapis/librarian/commit/39fbb3f6fecb6032bd71c20745bfa37d2e14d1dc))
* **internal/librarian/rust:** batch unsupported any field errors ([#7479](https://github.com/googleapis/librarian/issues/7479)) ([09b2729](https://github.com/googleapis/librarian/commit/09b272923808d92319800cf6d6e88d35da6862b7))
* **sidekick/rust:** support grpc_client option  ([#7492](https://github.com/googleapis/librarian/issues/7492)) ([45d06df](https://github.com/googleapis/librarian/commit/45d06df00775fbc891138d2ecb9f8d6be04d8d79))
* **sidekick/swift:** generate better README with links to monorepo ([#7520](https://github.com/googleapis/librarian/issues/7520)) ([99a427e](https://github.com/googleapis/librarian/commit/99a427e969ffe31c7dee64cc09ad50c890c30100))
* **sidekick/swift:** propagate `deprecated` tags ([#7472](https://github.com/googleapis/librarian/issues/7472)) ([2a98183](https://github.com/googleapis/librarian/commit/2a98183779356dcb971b3dbfaedc427f652bc06e))


### Bug Fixes

* **internal/librarian/python:** flatten nested gapic_version paths ([#7501](https://github.com/googleapis/librarian/issues/7501)) ([c57fa98](https://github.com/googleapis/librarian/commit/c57fa98e4908fbd7d51440e56bc16f3fa6530ba5))
* **internal/librarian/rust:** batch unsupported any field errors ([#7479](https://github.com/googleapis/librarian/issues/7479)) ([#7512](https://github.com/googleapis/librarian/issues/7512)) ([bb4aa18](https://github.com/googleapis/librarian/commit/bb4aa18ca34a5c98d50d4b37cc34760fa920702b))
* **internal/librarian:** update bulk release-please config for existing python libraries ([#7508](https://github.com/googleapis/librarian/issues/7508)) ([e7edd83](https://github.com/googleapis/librarian/commit/e7edd832e2bad44633adb7c1e822d109c751d7cc))
* **internal/sidekick/rust:** skip doc links for omitted methods and services ([#7485](https://github.com/googleapis/librarian/issues/7485)) ([5eb5644](https://github.com/googleapis/librarian/commit/5eb5644014a7d5095d5acb580dd4aa465612f6cc))

## [0.40.0](https://github.com/googleapis/librarian/compare/v0.39.0...v0.40.0) (2026-09-01)


### Features

* **dart:** enable client api version tracking ([#7403](https://github.com/googleapis/librarian/issues/7403)) ([1cdc990](https://github.com/googleapis/librarian/commit/1cdc9901f973c987d426f768a710ab4fc631009b))
* **internal/librarian/php:** allow skipping gRPC service config ([#7435](https://github.com/googleapis/librarian/issues/7435)) ([66e70b0](https://github.com/googleapis/librarian/commit/66e70b0248a7db82267b13aceb9846f709a04d8c)), refs [#7405](https://github.com/googleapis/librarian/issues/7405)
* **internal/librarian/python:** add tool installation directory helper ([#7431](https://github.com/googleapis/librarian/issues/7431)) ([4a43666](https://github.com/googleapis/librarian/commit/4a436660c46086bed2fd218236640f5f963c116f)), refs [#7424](https://github.com/googleapis/librarian/issues/7424)
* **internal/librarian/python:** embed local synthtool templates ([#7432](https://github.com/googleapis/librarian/issues/7432)) ([228e3ed](https://github.com/googleapis/librarian/commit/228e3edeff678d641f43b3cd648555164f8c649b))
* **internal/librarian/ruby:** support ruby-cloud-generic-endpoint option ([#7404](https://github.com/googleapis/librarian/issues/7404)) ([ac994bb](https://github.com/googleapis/librarian/commit/ac994bb1d7f197e6ea070d991ef2b8879f16e6f3))
* **internal/librarian/rust:** support allow_streaming_any_types config ([#7434](https://github.com/googleapis/librarian/issues/7434)) ([b23e203](https://github.com/googleapis/librarian/commit/b23e203825920b508c39202207f2edd528e57581))
* **internal/sidekick/rust:** support server-side streaming in grpc-client ([#7408](https://github.com/googleapis/librarian/issues/7408)) ([9acd367](https://github.com/googleapis/librarian/commit/9acd367c5252fec8f81fb56ece31df1716e7fd70))
* **rust:** support bidi streaming in grpc-client ([#7426](https://github.com/googleapis/librarian/issues/7426)) ([7ca440a](https://github.com/googleapis/librarian/commit/7ca440aa069328317e9f596baaf35c220a19be42)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **rust:** support default streaming configuration and explicit overrides ([#7425](https://github.com/googleapis/librarian/issues/7425)) ([a4bf9cd](https://github.com/googleapis/librarian/commit/a4bf9cd6b7411caf40c0d871b366a69fa082bd99))
* **sidekick/swift:** default output uses `swift-*` ([#7414](https://github.com/googleapis/librarian/issues/7414)) ([b88e4a2](https://github.com/googleapis/librarian/commit/b88e4a2f3de640df9517f79a7724be4c3908566e))
* **sidekick/swift:** rename `GoogleCloudWkt` ([#7406](https://github.com/googleapis/librarian/issues/7406)) ([71dcf6e](https://github.com/googleapis/librarian/commit/71dcf6eaa7851baf28c296f49c92bce4309d003b))
* **swift:** add librarian publish command ([#7387](https://github.com/googleapis/librarian/issues/7387)) ([dfa2676](https://github.com/googleapis/librarian/commit/dfa26766c5f1e489cb8bc01c48da141722c72138))
* **tool/cmd/migrate/php:** set copyright_year to 2026 for PHP libraries ([#7371](https://github.com/googleapis/librarian/issues/7371)) ([cf60f11](https://github.com/googleapis/librarian/commit/cf60f113640c4bba543dc6749eb77bd70f2169cf))
* **tool/cmd/migrate/php:** support longrunning operations in PHP ([#7397](https://github.com/googleapis/librarian/issues/7397)) ([df9c084](https://github.com/googleapis/librarian/commit/df9c084bc1893aca65f710ec1073911c6970d4f9)), refs [#7369](https://github.com/googleapis/librarian/issues/7369)


### Bug Fixes

* **internal/librarian/java:** validate required libraries google-cloud-java and google-cloud-pom-parent ([#7420](https://github.com/googleapis/librarian/issues/7420)) ([6193599](https://github.com/googleapis/librarian/commit/619359992cb2ae2b33275facda281c9e256f2a5f)), refs [#6615](https://github.com/googleapis/librarian/issues/6615)
* **internal/librarian/ruby:** do not pass grpc options for rest-only transport ([#7455](https://github.com/googleapis/librarian/issues/7455)) ([509cd77](https://github.com/googleapis/librarian/commit/509cd77c24878da9cfeea7c5eddcb7813903e431))
* **internal/sidekick/rust:** avoid clippy warnings in bidi-only services ([#7428](https://github.com/googleapis/librarian/issues/7428)) ([4770d3c](https://github.com/googleapis/librarian/commit/4770d3c581cbf25d6c71a5012e9126837694f154))
* **internal/sidekick/rust:** emit grpc client header for streaming apis ([#7471](https://github.com/googleapis/librarian/issues/7471)) ([723a3ee](https://github.com/googleapis/librarian/commit/723a3eebe6c276ae588514b3197db0c21f1c42c6))
* **internal/sidekick/rust:** support boxed oneof fields in to_proto ([#7427](https://github.com/googleapis/librarian/issues/7427)) ([5305545](https://github.com/googleapis/librarian/commit/5305545406e67d01b256317a291b5772c8524191))
* **internal/sidekick/rust:** use prost-aware type naming in convert.rs ([#7441](https://github.com/googleapis/librarian/issues/7441)) ([af41346](https://github.com/googleapis/librarian/commit/af41346e8cfd57ab196ba9c49be8f4f6f2196f1b))
* **librarian:** add validates path existence in sources ([#7413](https://github.com/googleapis/librarian/issues/7413)) ([ad247cc](https://github.com/googleapis/librarian/commit/ad247cccee483d2c257b849792f1ab5ca05de37c))
* **migrate:** preserve ErrorReporting smoketest ([#7399](https://github.com/googleapis/librarian/issues/7399)) ([a5a9707](https://github.com/googleapis/librarian/commit/a5a97077683966017df8451779f7a9ccc8efcebd)), refs [#7400](https://github.com/googleapis/librarian/issues/7400)
* **rust:** identfy new crates better ([#7395](https://github.com/googleapis/librarian/issues/7395)) ([ca96e1f](https://github.com/googleapis/librarian/commit/ca96e1f7e566d3f2d230a46e3dffeca11d3f13a4)), refs [#7124](https://github.com/googleapis/librarian/issues/7124)
* **tool/cmd/migrate/php:** correctly map operations_proto for Dataform ([#7411](https://github.com/googleapis/librarian/issues/7411)) ([13f29c7](https://github.com/googleapis/librarian/commit/13f29c7f4e14d269b71992ea6cb557db362e3fd8))
* **tool/cmd/migrate/php:** preserve Datastore ReadOnly.php alias ([#7396](https://github.com/googleapis/librarian/issues/7396)) ([740f228](https://github.com/googleapis/librarian/commit/740f22865141e1ce30f47afe2095b0315cc27acb))
* **tool/cmd/migrate/php:** preserve Logging smoketest ([#7407](https://github.com/googleapis/librarian/issues/7407)) ([b12fdf1](https://github.com/googleapis/librarian/commit/b12fdf1325850d0e07c087db0aec843005859de9))

## [0.39.0](https://github.com/googleapis/librarian/compare/v0.38.0...v0.39.0) (2026-08-25)


### Features

* **dart:** exclude all generate files ([#7367](https://github.com/googleapis/librarian/issues/7367)) ([7d03e50](https://github.com/googleapis/librarian/commit/7d03e50a4c96f1c1f576ce486de7e3119b517826))
* **go:** add control for the protobuf code generation level ([#7351](https://github.com/googleapis/librarian/issues/7351)) ([1476dd0](https://github.com/googleapis/librarian/commit/1476dd00b384f67edb59b4e92b008c3a7bb3e5f5))
* **internal/librarian/php:** allow skipping GAPIC client generation ([#7332](https://github.com/googleapis/librarian/issues/7332)) ([8702675](https://github.com/googleapis/librarian/commit/8702675baa83752973c97ea431b77fad9964c48c))
* **internal/librarian/php:** allow skipping sample generation ([#7348](https://github.com/googleapis/librarian/issues/7348)) ([8ac4c94](https://github.com/googleapis/librarian/commit/8ac4c946a2dcced9ba6c1191f901b248610d38dc))
* **internal/librarian/php:** explicitly set copyright years during post-processing ([#7328](https://github.com/googleapis/librarian/issues/7328)) ([5df5834](https://github.com/googleapis/librarian/commit/5df5834cd6b44905871c12ec0409d88dddee3c35))
* **internal/librarian/php:** initialize default library version on add ([#7381](https://github.com/googleapis/librarian/issues/7381)) ([1baf7d9](https://github.com/googleapis/librarian/commit/1baf7d92dfdaa725df3947f3013efc0e8c2c40ac)), refs [#7382](https://github.com/googleapis/librarian/issues/7382)
* **internal/librarian/php:** support excluding protos from generation ([#7335](https://github.com/googleapis/librarian/issues/7335)) ([f3a328b](https://github.com/googleapis/librarian/commit/f3a328be2b9d6b5466577c61ae8d4fec42bc2407))
* **internal/librarian/ruby:** forward ruby cloud title option and add beyondcorp titles ([#7364](https://github.com/googleapis/librarian/issues/7364)) ([14f8e33](https://github.com/googleapis/librarian/commit/14f8e33621923527e0456c97994d5f19a7253559))
* **internal/sidekick/rust:** refactor bidi streaming templates ([#7312](https://github.com/googleapis/librarian/issues/7312)) ([1119b7a](https://github.com/googleapis/librarian/commit/1119b7a55a47467e20851ae04517ff8273b8590b)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **internal/sidekick/rust:** support server-side streaming in gapics ([#7372](https://github.com/googleapis/librarian/issues/7372)) ([7e1065d](https://github.com/googleapis/librarian/commit/7e1065dccdcde56204e7624c55901f91118ec90f)), refs [#7373](https://github.com/googleapis/librarian/issues/7373)
* **internal/sidekick/rust:** support used_if streaming package deps ([#7345](https://github.com/googleapis/librarian/issues/7345)) ([084470b](https://github.com/googleapis/librarian/commit/084470b210566118c3b70ea008a0fa291c09258c)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **sidekick/rust:** bigquery generated types will move to model_ext ([#7365](https://github.com/googleapis/librarian/issues/7365)) ([4eaeba5](https://github.com/googleapis/librarian/commit/4eaeba5d8e1a9a0ed9400945245474263044f899))
* **sidekick/swift:** clients are `Sendable` ([#7390](https://github.com/googleapis/librarian/issues/7390)) ([605505f](https://github.com/googleapis/librarian/commit/605505fa328718311b309b3475cd887733ab2c1a))
* **sidekick/swift:** generate doc landing page ([#7353](https://github.com/googleapis/librarian/issues/7353)) ([50fae5d](https://github.com/googleapis/librarian/commit/50fae5d7ce310381ae6e2588a521e371d1582e0f))
* **sidekick/swift:** generate smaller LROs ([#7334](https://github.com/googleapis/librarian/issues/7334)) ([f945e9d](https://github.com/googleapis/librarian/commit/f945e9db60a68a3e2ba847b6f8772bb52e5d6ad4))
* **sidekick/swift:** use `_QueryParameterEncoder` ([#7356](https://github.com/googleapis/librarian/issues/7356)) ([bed3922](https://github.com/googleapis/librarian/commit/bed3922764a24c9db1d44f0cccc250430c8dbab8))
* **sidekick/swift:** use `@_spi` for some imports ([#7318](https://github.com/googleapis/librarian/issues/7318)) ([9d4a5b3](https://github.com/googleapis/librarian/commit/9d4a5b3eb5e5efb3655f3cedb30c8b2a7c869ef0))
* **sidekick/swift:** use `@_spi` in retry stub ([#7357](https://github.com/googleapis/librarian/issues/7357)) ([c5c8aed](https://github.com/googleapis/librarian/commit/c5c8aedbee221b1886a7caaa52de4092507516f5))
* **swift:** support gRPC routing parameter extraction ([#7346](https://github.com/googleapis/librarian/issues/7346)) ([2aa5ef5](https://github.com/googleapis/librarian/commit/2aa5ef5d4033ce2c41201c7786f6f4880de10623))
* **swift:** support service name overrides for doc link resolution ([#7319](https://github.com/googleapis/librarian/issues/7319)) ([7637cf6](https://github.com/googleapis/librarian/commit/7637cf65fd254676f2806651b3a709e02c955133))


### Bug Fixes

* **dart:** use `[@doc](https://github.com/doc)Import` for service exceptions ([#7322](https://github.com/googleapis/librarian/issues/7322)) ([f72812a](https://github.com/googleapis/librarian/commit/f72812a888ca83f83e582123f1c992a58188b497))
* **internal/librarian/ruby:** forward all ruby cloud opts to generator ([#7360](https://github.com/googleapis/librarian/issues/7360)) ([ba46b05](https://github.com/googleapis/librarian/commit/ba46b0534756a394d5ee7402c9c18bf058df00aa))
* **internal/sidekick/rust:** use anyhow::Result in bidi streaming samples ([#7347](https://github.com/googleapis/librarian/issues/7347)) ([2c61bae](https://github.com/googleapis/librarian/commit/2c61baeaa4e4cf3178ac6bb5af734643b49c86ec))
* **librarian/swift:** support showcase generation ([#7338](https://github.com/googleapis/librarian/issues/7338)) ([50aa62e](https://github.com/googleapis/librarian/commit/50aa62e53ea98ecf864f127e2844ae955b724041))
* **sidekick/rust:** redundant body fields ([#7378](https://github.com/googleapis/librarian/issues/7378)) ([65ff2ca](https://github.com/googleapis/librarian/commit/65ff2ca5401eb211c4e68107957af2ca67ba8177))
* **tool/cmd/migrate/php:** parse and extract gapic_yaml from BUILD.bazel ([#7355](https://github.com/googleapis/librarian/issues/7355)) ([1a47f13](https://github.com/googleapis/librarian/commit/1a47f13f330a6bb9c2c15b2dda98244412849113))

## [0.38.0](https://github.com/googleapis/librarian/compare/v0.37.0...v0.38.0) (2026-08-18)


### Features

* **internal/librarian/nodejs:** set initial version for new libraries ([#7304](https://github.com/googleapis/librarian/issues/7304)) ([f996886](https://github.com/googleapis/librarian/commit/f99688645f9666b96c46db889c5a07cea0ff0e3d))
* **internal/librarian/nodejs:** use protoc version from librarian.yaml ([#7249](https://github.com/googleapis/librarian/issues/7249)) ([2c9470c](https://github.com/googleapis/librarian/commit/2c9470c9dc6fe2b8638de5120e83841628398efe))
* **internal/librarian/python:** use protoc version from librarian.yaml ([#7248](https://github.com/googleapis/librarian/issues/7248)) ([7dcde79](https://github.com/googleapis/librarian/commit/7dcde790c5e04b95d7ac1fcf5950a86318be7f2b))
* **internal/librarian:** allow specifying library name in add command ([#7305](https://github.com/googleapis/librarian/issues/7305)) ([083dcdd](https://github.com/googleapis/librarian/commit/083dcddd96f689b83f2c2dcc2245d91e8ce0aabf))
* **internal/sidekick/rust:** make request on BidiStreamBuilder optional ([#7264](https://github.com/googleapis/librarian/issues/7264)) ([2b06192](https://github.com/googleapis/librarian/commit/2b06192109d702d3a39b552b807306f77f07268a)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **internal/sidekick/rust:** support BidiStreamOptions for bidi streaming ([#7246](https://github.com/googleapis/librarian/issues/7246)) ([3c30001](https://github.com/googleapis/librarian/commit/3c300011520c5a050496d6fe8d198f539aac814c)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **internal/sidekick/rust:** support request headers for bidi streaming ([#7273](https://github.com/googleapis/librarian/issues/7273)) ([f8beaf0](https://github.com/googleapis/librarian/commit/f8beaf0627a76a756bc859c0916b594baa0c869f)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **internal/sidekick/rust:** use RequestOptions for bidi streaming ([#7310](https://github.com/googleapis/librarian/issues/7310)) ([5c90564](https://github.com/googleapis/librarian/commit/5c90564c28558716aa91391653867c532f2c9fc2)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **internal/sidekick/rust:** wrap stream closed errors in BrokenPipe io error ([#7291](https://github.com/googleapis/librarian/issues/7291)) ([27c21e3](https://github.com/googleapis/librarian/commit/27c21e38de2f35dbf317aa013a188eeb6e4441d5)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **internal/tool/protoc:** add BinaryPath and BinaryPathOrSystem helpers ([#7247](https://github.com/googleapis/librarian/issues/7247)) ([819e8c8](https://github.com/googleapis/librarian/commit/819e8c8b4a6dc4345fa97ffe567b346196dadc67))
* **librarian:** install tools for Swift ([#7296](https://github.com/googleapis/librarian/issues/7296)) ([60c3bb6](https://github.com/googleapis/librarian/commit/60c3bb69dacc98f5cb4c0270317da6b665d7aed1))
* **librarian:** support SHA256-by-OS for protoc ([#7283](https://github.com/googleapis/librarian/issues/7283)) ([2dc70ba](https://github.com/googleapis/librarian/commit/2dc70bafe2e7ea33e2d19a7c080ac54393c86776))
* **sidekick/rust:** add samples for bidi streaming methods and builders ([#7301](https://github.com/googleapis/librarian/issues/7301)) ([b901b7f](https://github.com/googleapis/librarian/commit/b901b7f152781d0a97ab74e040ebc497f5b97e29)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **sidekick/rust:** derive Debug for generated types ([#7258](https://github.com/googleapis/librarian/issues/7258)) ([4fab542](https://github.com/googleapis/librarian/commit/4fab542fba933b5b40cb075e462992bfdb72817c))
* **sidekick/rust:** skip convert for Any fields ([#7292](https://github.com/googleapis/librarian/issues/7292)) ([54acc44](https://github.com/googleapis/librarian/commit/54acc44453450853acf83a62cca858782a146204))
* **sidekick:** install protoc via librarian ([#7286](https://github.com/googleapis/librarian/issues/7286)) ([ac64c4c](https://github.com/googleapis/librarian/commit/ac64c4c5861531e3e1fae8062a02f786e04c6930))
* **sidekick:** support fields in skipped_ids ([#7295](https://github.com/googleapis/librarian/issues/7295)) ([85d1716](https://github.com/googleapis/librarian/commit/85d1716233af7d0b1cc32bfe59aaba991c0555bc))
* **swift:** support gRPC transport template ([#7245](https://github.com/googleapis/librarian/issues/7245)) ([681ad71](https://github.com/googleapis/librarian/commit/681ad7177ec52ff33e0fd3475bd0c4bf48ee30b5))
* **swift:** support included_ids in package and module configuration ([#7274](https://github.com/googleapis/librarian/issues/7274)) ([b79332c](https://github.com/googleapis/librarian/commit/b79332c799c44af7c66f6f830665b8d8ac4127ce))
* **swift:** support unified StorageControlClient generation ([#7309](https://github.com/googleapis/librarian/issues/7309)) ([858b4d4](https://github.com/googleapis/librarian/commit/858b4d49dc615d7e7bbeb29afff52ace44695417))


### Bug Fixes

* **.github:** install protoc in rust integration ([#7290](https://github.com/googleapis/librarian/issues/7290)) ([231308c](https://github.com/googleapis/librarian/commit/231308c6aa60f3e9f1bdd5ecd96bc47e448349a9)), refs [#7289](https://github.com/googleapis/librarian/issues/7289)
* **internal/filesystem:** skip unzip execution for empty archives ([#7307](https://github.com/googleapis/librarian/issues/7307)) ([78bd51d](https://github.com/googleapis/librarian/commit/78bd51d27276e6705698ef92d65d424f0cf89a8a)), refs [#7308](https://github.com/googleapis/librarian/issues/7308)
* **internal/librarian/php:** ignore unmatched patterns in prettier ([#7315](https://github.com/googleapis/librarian/issues/7315)) ([224be1b](https://github.com/googleapis/librarian/commit/224be1bb09f752b242bde3d2f5111771a174f27c)), refs [#7314](https://github.com/googleapis/librarian/issues/7314)
* **internal/librarian/php:** run post-processor in API staging directories before owlbot ([#7272](https://github.com/googleapis/librarian/issues/7272)) ([8922ba8](https://github.com/googleapis/librarian/commit/8922ba836a4a9cfa5e7b81a372920685a7f3aaf9))
* **internal/proto:** enable recursive proto gathering for google/rpc ([#7320](https://github.com/googleapis/librarian/issues/7320)) ([e2b3baf](https://github.com/googleapis/librarian/commit/e2b3bafc01c6163e890b1597e029e6e1e77b4c80)), refs [#7321](https://github.com/googleapis/librarian/issues/7321)
* **java:** add uses cfg.Default.Java group ids ([#7311](https://github.com/googleapis/librarian/issues/7311)) ([f4a39ca](https://github.com/googleapis/librarian/commit/f4a39caa5e0c513ad7c4aa5520107843a9187fc0))
* **sidekick/rust:** discovery LROs and features ([#7275](https://github.com/googleapis/librarian/issues/7275)) ([cecd47a](https://github.com/googleapis/librarian/commit/cecd47a9776c46fc7159b49275b917f95acffd04))
* **sidekick/rust:** lints in generated code ([#7299](https://github.com/googleapis/librarian/issues/7299)) ([01e160e](https://github.com/googleapis/librarian/commit/01e160eba49a8e46334c2d5ff9925c75662ed696))
* **sidekick/swift:** doc links for `oneofs` ([#7306](https://github.com/googleapis/librarian/issues/7306)) ([1ea77db](https://github.com/googleapis/librarian/commit/1ea77db576903f47c75db82efd1080a87e124854))
* **sidekick/swift:** mangling for `Type ([#7267](https://github.com/googleapis/librarian/issues/7267)) ([fa21f5b](https://github.com/googleapis/librarian/commit/fa21f5b744766c18201498269c9211e8feb6c69b))
* **swift:** support included_ids in package and module configuration ([#7294](https://github.com/googleapis/librarian/issues/7294)) ([e70eda5](https://github.com/googleapis/librarian/commit/e70eda5ba2d60860a711cb616db9340508f1c4aa))
* **tool/cmd/migrate/php:** programmatically set explicit Output during PHP migration ([#7268](https://github.com/googleapis/librarian/issues/7268)) ([3766f3f](https://github.com/googleapis/librarian/commit/3766f3fa614c33b6a5f7e36bc557b56a27fb5feb)), refs [#7262](https://github.com/googleapis/librarian/issues/7262)
* update go-git to 5.19.2 ([#7302](https://github.com/googleapis/librarian/issues/7302)) ([2bde6b9](https://github.com/googleapis/librarian/commit/2bde6b9a3c001f684aa83d3a88d4dcb3203a8e7c))

## [0.37.0](https://github.com/googleapis/librarian/compare/v0.36.0...v0.37.0) (2026-08-12)


### Features

* **internal/librarian/php:** install and execute the post-processor ([#7244](https://github.com/googleapis/librarian/issues/7244)) ([5b51a25](https://github.com/googleapis/librarian/commit/5b51a25eeaa2be4ff5a6b6045281d36e077665dd)), refs [#7103](https://github.com/googleapis/librarian/issues/7103)


### Bug Fixes

* **internal/librarian:** preserve skip_generate on mixed libraries in tidy ([#7256](https://github.com/googleapis/librarian/issues/7256)) ([7e6db73](https://github.com/googleapis/librarian/commit/7e6db73b9c97aaaf240351dbcbff726880b98ba0))
* **sidekick/rust:** preserve message priority when dedup BQ unified message fields ([#7255](https://github.com/googleapis/librarian/issues/7255)) ([89eb457](https://github.com/googleapis/librarian/commit/89eb4573ef499ae1cd048896bc71fd76bbab3071))

## [0.36.0](https://github.com/googleapis/librarian/compare/v0.35.0...v0.36.0) (2026-08-11)


### Features

* **internal/librarian/php:** add google-cloud-php/dev as a tool to install ([#7122](https://github.com/googleapis/librarian/issues/7122)) ([97ed7e2](https://github.com/googleapis/librarian/commit/97ed7e2c604e3f65ca8d41e34f219b11dc1f6e72))
* **sidekick/impl:** use `GoogleCloudGax._HTTPClient` ([#7237](https://github.com/googleapis/librarian/issues/7237)) ([7e0dc84](https://github.com/googleapis/librarian/commit/7e0dc84099ab7941e5bbe0f5d848af4ff1a1913c))
* **swift:** qualify external package types in module conversions ([#7240](https://github.com/googleapis/librarian/issues/7240)) ([23f3754](https://github.com/googleapis/librarian/commit/23f3754b4d81f7d01cc44735e8e98f45dbf8a331))


### Bug Fixes

* **internal/librarian/php:** remove --side_loaded_root_dir option in install ([#7141](https://github.com/googleapis/librarian/issues/7141)) ([bf82078](https://github.com/googleapis/librarian/commit/bf8207875912ad1b79395ee655672f44a8a63689))
* **sidekick/rust:** BQ query creation metadata not checking skip field id ([#7232](https://github.com/googleapis/librarian/issues/7232)) ([bda2a49](https://github.com/googleapis/librarian/commit/bda2a49b472957c7a4c82702e6132577685d77dc))
* **sidekick/swift:** correct doc links for services ([#7236](https://github.com/googleapis/librarian/issues/7236)) ([f421d6c](https://github.com/googleapis/librarian/commit/f421d6c8b97c83f82479fe166a39c5f369eee70d))

## [0.35.0](https://github.com/googleapis/librarian/compare/v0.34.0...v0.35.0) (2026-08-10)


### Features

* **swift:** split +stub into +transport.swift ([#7230](https://github.com/googleapis/librarian/issues/7230)) ([7898c6d](https://github.com/googleapis/librarian/commit/7898c6dd38c24bdf0fdc9bac680cf40b60f4bc06))

## [0.34.0](https://github.com/googleapis/librarian/compare/v0.33.0...v0.34.0) (2026-08-08)


### Features

* **dart:** add a setup skill ([#7193](https://github.com/googleapis/librarian/issues/7193)) ([d322aa0](https://github.com/googleapis/librarian/commit/d322aa0d2095c853c0bba5eaea1207a2d6079630))
* **dart:** implement bump ([#6989](https://github.com/googleapis/librarian/issues/6989)) ([5505997](https://github.com/googleapis/librarian/commit/5505997dcc497d012ed176ef04add0cec3694905))
* **internal/librarian/php:** derive component name with config override in generate ([#7197](https://github.com/googleapis/librarian/issues/7197)) ([557e664](https://github.com/googleapis/librarian/commit/557e66440e7f60a474f8fae43985ecd296e7f551)), refs [#7025](https://github.com/googleapis/librarian/issues/7025)
* **internal/librarian/php:** derive lowercase hyphenated php library names from api path ([#7215](https://github.com/googleapis/librarian/issues/7215)) ([4669112](https://github.com/googleapis/librarian/commit/4669112aeffacc6bdcc4a170a067c4daf4d5de6e))
* **internal/librarian/php:** initialize new component before generation ([#7225](https://github.com/googleapis/librarian/issues/7225)) ([b6c50b4](https://github.com/googleapis/librarian/commit/b6c50b4fdc048186f255a9ce1c3f5382131d865f))
* **internal/librarian/ruby:** support deleting output paths after generation ([#7223](https://github.com/googleapis/librarian/issues/7223)) ([609ffb7](https://github.com/googleapis/librarian/commit/609ffb7a31d92c9b6b5d5f10a4a4e2c97ac4a954)), refs [#6633](https://github.com/googleapis/librarian/issues/6633)
* **internal/librarian/rust:** support external type conversions  ([#7212](https://github.com/googleapis/librarian/issues/7212)) ([5b72c52](https://github.com/googleapis/librarian/commit/5b72c52fcfd8adbb69026c5fbb8921a3db132871)), refs [#7144](https://github.com/googleapis/librarian/issues/7144)
* **internal/proto:** add package to gather proto files ([#7218](https://github.com/googleapis/librarian/issues/7218)) ([9646f09](https://github.com/googleapis/librarian/commit/9646f093a8f3cb8181f6fe1dd0b90c4c9dc0c09f)), refs [#7217](https://github.com/googleapis/librarian/issues/7217)
* **internal/sidekick/rust:** initialize bidi streaming RPCs eagerly ([#7221](https://github.com/googleapis/librarian/issues/7221)) ([cbfa368](https://github.com/googleapis/librarian/commit/cbfa3683de7ca5f8ed7ce728316742bb1d86896f)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **internal/sidekick/rust:** support type-erased streaming handles ([#7229](https://github.com/googleapis/librarian/issues/7229)) ([17f5a3d](https://github.com/googleapis/librarian/commit/17f5a3d7567138003496afb18f038e00437e0c34)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **internal/sidekick/rust:** use builder pattern for bidi methods ([#7203](https://github.com/googleapis/librarian/issues/7203)) ([bc90045](https://github.com/googleapis/librarian/commit/bc90045c1b6a87f1d4ee3f3880ced71753650d89)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **internal/tool/composer:** use entrypoint configuration instead of package names ([#7156](https://github.com/googleapis/librarian/issues/7156)) ([e33192f](https://github.com/googleapis/librarian/commit/e33192f4783fdd80f5bd8925bcdaacbe51be2fbd))
* **sidekick/rust:** bigquery query creation metadata ([#7167](https://github.com/googleapis/librarian/issues/7167)) ([d70f2a2](https://github.com/googleapis/librarian/commit/d70f2a289604ed095000a8156450a0c1ea9d2b65))
* **swift:** conversions support map fields ([#7222](https://github.com/googleapis/librarian/issues/7222)) ([341f1e5](https://github.com/googleapis/librarian/commit/341f1e5082c5ae7d152e38b10557ace9ea64c457))
* **swift:** protobuf conversions support oneofs ([#7205](https://github.com/googleapis/librarian/issues/7205)) ([40c48df](https://github.com/googleapis/librarian/commit/40c48dff907ca7ab3c9a04692508e5f6c17c0614))
* **swift:** support skipped_ids in configuration ([#7206](https://github.com/googleapis/librarian/issues/7206)) ([95d3464](https://github.com/googleapis/librarian/commit/95d34648b22e177dc482ec26b402a4b80965668c))


### Bug Fixes

* **internal/librarian/php:** remove version suffix from init namespace ([#7227](https://github.com/googleapis/librarian/issues/7227)) ([7fb3b46](https://github.com/googleapis/librarian/commit/7fb3b46ccb0b5e1b5b96c6b1139b2c707e47793c))
* **internal/librarian/ruby:** pass gem namespace option to generator ([#7210](https://github.com/googleapis/librarian/issues/7210)) ([817146f](https://github.com/googleapis/librarian/commit/817146fcb38f11ab4251d15ca4e73a1fa62fbae7))
* **internal/librarian/ruby:** pass service override option to generator ([#7208](https://github.com/googleapis/librarian/issues/7208)) ([e9886bf](https://github.com/googleapis/librarian/commit/e9886bf0c493c13693d1c7dab77e16c598f3ade6)), refs [#6633](https://github.com/googleapis/librarian/issues/6633)
* **internal/librarian/ruby:** search proto recursively in API path ([#7220](https://github.com/googleapis/librarian/issues/7220)) ([3d4a4a1](https://github.com/googleapis/librarian/commit/3d4a4a19464190984a8844ebe4f22f8f86f63d61)), refs [#7219](https://github.com/googleapis/librarian/issues/7219) [#7217](https://github.com/googleapis/librarian/issues/7217)
* **internal/librarian/rust:** preserve parent messages of used types ([#7170](https://github.com/googleapis/librarian/issues/7170)) ([e51520c](https://github.com/googleapis/librarian/commit/e51520ca8d92976e2535da1a5b0506168c52e86d)), refs [#7143](https://github.com/googleapis/librarian/issues/7143)
* **internal/serviceconfig:** update config for compute ([#7200](https://github.com/googleapis/librarian/issues/7200)) ([a08e565](https://github.com/googleapis/librarian/commit/a08e565983cef56aa49ea8508755187b89675be5))
* **internal/sidekick/rust:** use from for repeated enum conversions in convert-prost ([#7211](https://github.com/googleapis/librarian/issues/7211)) ([ee4fb71](https://github.com/googleapis/librarian/commit/ee4fb71cfa61ac27635d53c7d30b241c3d3f4abf))


### Performance Improvements

* **java:** batch format all libraries using argument file ([#7186](https://github.com/googleapis/librarian/issues/7186)) ([5a7775a](https://github.com/googleapis/librarian/commit/5a7775a1535a48df6a6fc0197cd8a1d3ac045df7))

## [0.33.0](https://github.com/googleapis/librarian/compare/v0.32.0...v0.33.0) (2026-08-05)


### Features

* **internal/config:** support php component_name config and migration override ([#7196](https://github.com/googleapis/librarian/issues/7196)) ([48ef7df](https://github.com/googleapis/librarian/commit/48ef7dfbda61414fa44a52db7152133364819ba2)), refs [#7025](https://github.com/googleapis/librarian/issues/7025)
* **internal/librarian/php:** derive proto package and version in initParams ([#7198](https://github.com/googleapis/librarian/issues/7198)) ([811b4fb](https://github.com/googleapis/librarian/commit/811b4fbc758450a772c3d1d51bdc254b653c15a9))
* **librarian/swift:** modules with service configs ([#7194](https://github.com/googleapis/librarian/issues/7194)) ([3cacaac](https://github.com/googleapis/librarian/commit/3cacaacd05528a3caaf67eb493cd028d488cdfd3))

## [0.32.0](https://github.com/googleapis/librarian/compare/v0.31.1...v0.32.0) (2026-08-04)


### Features

* **dart:** generate a testing skill ([#6997](https://github.com/googleapis/librarian/issues/6997)) ([53093a7](https://github.com/googleapis/librarian/commit/53093a776d71d996cd5849ece74e981fc0813896))
* **internal/librarian/php:** implement code formatting using prettier ([#7119](https://github.com/googleapis/librarian/issues/7119)) ([dd2b2f7](https://github.com/googleapis/librarian/commit/dd2b2f7391ce2a4ff4922f595688e8129639bd3d))
* **internal/librarian/php:** resolve API short name and product URLs ([#7179](https://github.com/googleapis/librarian/issues/7179)) ([a14298b](https://github.com/googleapis/librarian/commit/a14298b0e18263b27c6207b4a5923302baf7f843))
* **internal/librarian/ruby:** add library initialization and wrappers ([#7181](https://github.com/googleapis/librarian/issues/7181)) ([3f99679](https://github.com/googleapis/librarian/commit/3f9967952920baa76e731aca6bef34010aa9d906)), refs [#7182](https://github.com/googleapis/librarian/issues/7182) [#6635](https://github.com/googleapis/librarian/issues/6635)
* **internal/librarian/ruby:** add tidy function for ruby configuration ([#7115](https://github.com/googleapis/librarian/issues/7115)) ([aba444f](https://github.com/googleapis/librarian/commit/aba444f28efa7bc6d757240e53097dacc8027785)), refs [#6919](https://github.com/googleapis/librarian/issues/6919)
* **internal/librarian/ruby:** support release please synchronization ([#7184](https://github.com/googleapis/librarian/issues/7184)) ([f3c1707](https://github.com/googleapis/librarian/commit/f3c170714402bfb994c86ce2d29532e427361ed4)), refs [#7185](https://github.com/googleapis/librarian/issues/7185) [#6635](https://github.com/googleapis/librarian/issues/6635)
* **internal/librarian/ruby:** support ruby.wrapper_of main client gem wrapper generation ([#7110](https://github.com/googleapis/librarian/issues/7110)) ([fa48762](https://github.com/googleapis/librarian/commit/fa4876292d6d7571a931ffd0b953c80e71b1995d))
* **internal/sidekick/rust:** support google.rpc.Status in hybrid crates ([#7142](https://github.com/googleapis/librarian/issues/7142)) ([fa8a0e6](https://github.com/googleapis/librarian/commit/fa8a0e61fd8cce2126309e3411925836e2ded4a6)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **internal/sidekick/rust:** support per_service_features in hybrid crates ([#7112](https://github.com/googleapis/librarian/issues/7112)) ([0eb263a](https://github.com/googleapis/librarian/commit/0eb263a544ce5c99ca2ffc4f348570bd980de62a)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **internal/tool/composer:** add verification for composer tools ([#7109](https://github.com/googleapis/librarian/issues/7109)) ([9c7f0b1](https://github.com/googleapis/librarian/commit/9c7f0b14df5a2d73fcf390f0ca02738987d4b0bd))
* **internal/tool/composer:** support local_path in ComposerTool configuration ([#7131](https://github.com/googleapis/librarian/issues/7131)) ([e0d526e](https://github.com/googleapis/librarian/commit/e0d526edc69d68e1721aba11b63deec6b9f9fbde))
* **librarian/rust:** parallelize formatting ([#7192](https://github.com/googleapis/librarian/issues/7192)) ([625fdf8](https://github.com/googleapis/librarian/commit/625fdf8e10113e8f98c9afe29caad657cf3a33ed))
* **librarian/swift:** implement bump command ([#7136](https://github.com/googleapis/librarian/issues/7136)) ([72aaae1](https://github.com/googleapis/librarian/commit/72aaae1232a8dff8e6870e0775f79e7fa3611613))
* **rust:** exclude non-streaming types from prost generation ([#7097](https://github.com/googleapis/librarian/issues/7097)) ([a74e30f](https://github.com/googleapis/librarian/commit/a74e30fe259e6c64cd712daccf4448afa280d4a3)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **rust:** generate conversion traits for hybrid crates ([#7071](https://github.com/googleapis/librarian/issues/7071)) ([98d1549](https://github.com/googleapis/librarian/commit/98d154903c24bf2f7362fc8b04d36f7ada1bb4ad)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **sidekick/rust:** bigquery skipped fields via librarian.yaml ([#7189](https://github.com/googleapis/librarian/issues/7189)) ([b07a8a7](https://github.com/googleapis/librarian/commit/b07a8a79b63a36e552c1afcceaa0a369bd388145))
* **sidekick/rust:** implement bidi streaming transport stubs ([#7078](https://github.com/googleapis/librarian/issues/7078)) ([5042693](https://github.com/googleapis/librarian/commit/5042693f735f6785a56e9dc55a559054440a80bb)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **sidekick/swift:** error on suspect library names ([#7107](https://github.com/googleapis/librarian/issues/7107)) ([b4df72d](https://github.com/googleapis/librarian/commit/b4df72df1c1b474f53d8724c1d820d64dd3894da)), refs [#6229](https://github.com/googleapis/librarian/issues/6229)
* **sidekick/swift:** generate repo metadata ([#6940](https://github.com/googleapis/librarian/issues/6940)) ([0ea54b4](https://github.com/googleapis/librarian/commit/0ea54b41a63bae8af425b9fe3e2f79329eb52121))
* **sidekick/swift:** support overrides for library names ([#7066](https://github.com/googleapis/librarian/issues/7066)) ([e9234a3](https://github.com/googleapis/librarian/commit/e9234a3c0c8b6952c14772f180a59ba61ab816f6))
* **sidekick/swift:** use polling policies ([#7123](https://github.com/googleapis/librarian/issues/7123)) ([fa34184](https://github.com/googleapis/librarian/commit/fa34184d746948b1da7df000ffcf832979a3c488))
* **sidekick:** capture C#, PHP, and Ruby file options ([#7081](https://github.com/googleapis/librarian/issues/7081)) ([1d27ba8](https://github.com/googleapis/librarian/commit/1d27ba8ab3b47073741c4ca4fab16dffd24b8109))
* **sidekick:** capture C#, PHP, and Ruby file options ([#7092](https://github.com/googleapis/librarian/issues/7092)) ([9415901](https://github.com/googleapis/librarian/commit/94159019fdca7be5a58530fd32f39999db871140))
* **swift:** Improve module generation ([#7129](https://github.com/googleapis/librarian/issues/7129)) ([a0c420d](https://github.com/googleapis/librarian/commit/a0c420d05eacebbe860f224efd18d30687815d08))
* **swift:** support optional, nested fields ([#7164](https://github.com/googleapis/librarian/issues/7164)) ([26e5c8a](https://github.com/googleapis/librarian/commit/26e5c8a755c603198ce513427414572a9eccbbc4))
* **swift:** support repeated fields in Protobuf conversions ([#7188](https://github.com/googleapis/librarian/issues/7188)) ([3ee87fc](https://github.com/googleapis/librarian/commit/3ee87fcd7ad6b6fbf47f468874451a32a0fbf909))


### Bug Fixes

* **cmd/librarian/Dockerfile:** bump protoc to 33.5 for Python ([#7139](https://github.com/googleapis/librarian/issues/7139)) ([e9da697](https://github.com/googleapis/librarian/commit/e9da697881de7de6ebf9e5b17ef6704a4c0dbc52))
* **internal/librarian/ruby:** normalize newlines into spaces in description and summary options ([#7134](https://github.com/googleapis/librarian/issues/7134)) ([f52568e](https://github.com/googleapis/librarian/commit/f52568e7df469fa81067a70f9d1ec2058246246f))
* **internal/librarian/ruby:** pass documentation summary as ruby-cloud-description option ([#7105](https://github.com/googleapis/librarian/issues/7105)) ([d10f2f3](https://github.com/googleapis/librarian/commit/d10f2f38f528aaa19bfac37185e35bd94a200ee9))
* **internal/librarian/ruby:** pass ruby-cloud-summary generator option alongside description ([#7114](https://github.com/googleapis/librarian/issues/7114)) ([ff3a6d1](https://github.com/googleapis/librarian/commit/ff3a6d1add878bb551a16f85bf7cb5eceeeddb22))
* **internal/librarian/ruby:** preserve snippet metadata files during regeneration ([#7085](https://github.com/googleapis/librarian/issues/7085)) ([d250f2b](https://github.com/googleapis/librarian/commit/d250f2b67dfe92ea331962fd91d9a4144d236e59))
* **java:** batch formatting and run GJF twice ([#7155](https://github.com/googleapis/librarian/issues/7155)) ([f627180](https://github.com/googleapis/librarian/commit/f62718059977ee552ed7339a93321283d7b14b87))
* **sdk.yaml:** configure ftp rest-only transport ([#7191](https://github.com/googleapis/librarian/issues/7191)) ([f933c87](https://github.com/googleapis/librarian/commit/f933c87a3310d94e56c760f8a0a99979f820d16f))
* **sdk.yaml:** fix all shopping merchant titles ([#7190](https://github.com/googleapis/librarian/issues/7190)) ([0e22c54](https://github.com/googleapis/librarian/commit/0e22c5458df14e7e18846cb484ff2af23631f4a9))
* **sidekick/rust:** fix prost oneof field conversion in templates ([#7093](https://github.com/googleapis/librarian/issues/7093)) ([709074c](https://github.com/googleapis/librarian/commit/709074cbf009bb57ed89da0afaa1a7712a119c04)), refs [#6835](https://github.com/googleapis/librarian/issues/6835)
* **sidekick/swift:** discovery enums encoding ([#7126](https://github.com/googleapis/librarian/issues/7126)) ([8a4ed11](https://github.com/googleapis/librarian/commit/8a4ed11e314ebd2b3ebdce55f33cf8c7ecac384b))
* **swift:** fix sub-module imports ([#7140](https://github.com/googleapis/librarian/issues/7140)) ([a02c282](https://github.com/googleapis/librarian/commit/a02c28273b3c9ddb33bbe5849a44b6a678d28404))
* **swift:** use let for messages without converted fields ([#7175](https://github.com/googleapis/librarian/issues/7175)) ([662b048](https://github.com/googleapis/librarian/commit/662b048ce902d8603767f2ba3d069347570a548c))
* **tool/cmd/migrate:** exclude `.owlbot.rb` from ruby keep list ([#7108](https://github.com/googleapis/librarian/issues/7108)) ([e2f27e1](https://github.com/googleapis/librarian/commit/e2f27e1a4ca0d3f2b57ef0463046920aa4057609)), refs [#6632](https://github.com/googleapis/librarian/issues/6632)
* **tool/cmd/migrate:** parse WrapperOf from BUILD.bazel ([#7125](https://github.com/googleapis/librarian/issues/7125)) ([855a04b](https://github.com/googleapis/librarian/commit/855a04b91504390444326a177c7c57dde37e33ef)), refs [#7127](https://github.com/googleapis/librarian/issues/7127) [#6632](https://github.com/googleapis/librarian/issues/6632)

## [0.31.1](https://github.com/googleapis/librarian/compare/v0.31.0...v0.31.1) (2026-07-28)


### Bug Fixes

* **internal/serviceconfig:** skip rest numeric enums for nodejs compute ([#7074](https://github.com/googleapis/librarian/issues/7074)) ([8399304](https://github.com/googleapis/librarian/commit/8399304ae1385c9e71a6ecbb152ee7daa4e9dd1a))

## [0.31.0](https://github.com/googleapis/librarian/compare/v0.30.1...v0.31.0) (2026-07-28)


### Features

* **dart:** export rpc exceptions ([#7044](https://github.com/googleapis/librarian/issues/7044)) ([8d98203](https://github.com/googleapis/librarian/commit/8d982033d13cdccf0d3bc5d68a57544f576e9d0a))
* **internal/librarian/php:** fill default staging subdir ([#7069](https://github.com/googleapis/librarian/issues/7069)) ([e56ef3f](https://github.com/googleapis/librarian/commit/e56ef3f5519b7b0e48cb248e1330ff7dbe5d9c39))
* **internal/librarian/php:** parse and populate additional protos in add ([#7002](https://github.com/googleapis/librarian/issues/7002)) ([fc0fef2](https://github.com/googleapis/librarian/commit/fc0fef21fa231aee16e4375f7c79489b166bb315))
* **internal/librarian/ruby:** automatically include common_resources.proto and remove generated pb file ([#7059](https://github.com/googleapis/librarian/issues/7059)) ([702a9d6](https://github.com/googleapis/librarian/commit/702a9d629d97f5ce020ba0df2cffb420158f949e))
* **internal/librarian/ruby:** support additional_protos in librarian.yaml ([#7018](https://github.com/googleapis/librarian/issues/7018)) ([df3b941](https://github.com/googleapis/librarian/commit/df3b94174e4ab8c94e17a497530ed6ba355c40d4))
* **internal/librarian/ruby:** support ruby-cloud-migration-version in librarian.yaml ([#7080](https://github.com/googleapis/librarian/issues/7080)) ([bb57ff7](https://github.com/googleapis/librarian/commit/bb57ff7b4f60ae4441047612602db5dcc6f82b5d))
* **python:** read python tools from librarian.yaml config ([#7019](https://github.com/googleapis/librarian/issues/7019)) ([c9127b9](https://github.com/googleapis/librarian/commit/c9127b9c37a2f62799e348a57d60da56cbeebc66))
* **rust:** generate prost submodule for hybrid clients ([#6992](https://github.com/googleapis/librarian/issues/6992)) ([746740d](https://github.com/googleapis/librarian/commit/746740de6003184715cad99105a56f49bdfe5716)), refs [#6838](https://github.com/googleapis/librarian/issues/6838)


### Bug Fixes

* **internal/librarian/php:** install dev dependencies and create wrapper script for php generator ([#6941](https://github.com/googleapis/librarian/issues/6941)) ([a7106a6](https://github.com/googleapis/librarian/commit/a7106a609810ffb66feabe7cb21a13939ee9a0b2))
* **internal/librarian/php:** optimize generated file marker detection ([#7036](https://github.com/googleapis/librarian/issues/7036)) ([424d53b](https://github.com/googleapis/librarian/commit/424d53b308739896531fc3f97937401b486438cd)), refs [#7017](https://github.com/googleapis/librarian/issues/7017)
* **internal/librarian/php:** remove php fallback generator installation ([#7038](https://github.com/googleapis/librarian/issues/7038)) ([cf36be0](https://github.com/googleapis/librarian/commit/cf36be033ed08f287506197d517a227918f654ee))
* **internal/librarian/ruby:** pass client library version to snippet metadata ([#7026](https://github.com/googleapis/librarian/issues/7026)) ([3a52836](https://github.com/googleapis/librarian/commit/3a52836d8500633247d29fe70e9a76c9c2f4c3b2))
* **internal/librarian/ruby:** preserve .repo-metadata.json during regeneration ([#7077](https://github.com/googleapis/librarian/issues/7077)) ([bf22946](https://github.com/googleapis/librarian/commit/bf22946d8c8f5f32b7f15b1045a01bfef95285a0))
* **internal/librarian/ruby:** preserve existing version.rb file on regeneration ([#7032](https://github.com/googleapis/librarian/issues/7032)) ([583b27e](https://github.com/googleapis/librarian/commit/583b27e10d23fc2ac397424d8c4b3dd65346c5d0))
* **internal/librarian:** relax unique API path validation for Ruby ([#7053](https://github.com/googleapis/librarian/issues/7053)) ([6bdf861](https://github.com/googleapis/librarian/commit/6bdf861442015d16463ce5cb208b6ababa5c9e14)), refs [#6632](https://github.com/googleapis/librarian/issues/6632)
* **sidekick/rust:** support oneof fields in binding substitutions ([#7049](https://github.com/googleapis/librarian/issues/7049)) ([8380265](https://github.com/googleapis/librarian/commit/838026511bd75f4615dbf7421ba4e49c7f858032)), refs [#7045](https://github.com/googleapis/librarian/issues/7045)
* **sidekick/swift:** docc warnings in generated code ([#7060](https://github.com/googleapis/librarian/issues/7060)) ([038a417](https://github.com/googleapis/librarian/commit/038a41743d1f0fc3ddb7fddd5d05ed5c8fc506c7))
* **sidekick/swift:** modules and library name ([#7047](https://github.com/googleapis/librarian/issues/7047)) ([c8a1e3e](https://github.com/googleapis/librarian/commit/c8a1e3e31a79c8e8121886110fe0b9f0c845002e))

## [0.30.1](https://github.com/googleapis/librarian/compare/v0.30.0...v0.30.1) (2026-07-24)


### Bug Fixes

* **internal/librarian/ruby:** handle default output directory for Ruby libraries ([#7009](https://github.com/googleapis/librarian/issues/7009)) ([db36fb2](https://github.com/googleapis/librarian/commit/db36fb2f97e00ecf9bc5b3e13c41e219dab4af09))
* **internal/librarian/ruby:** handle pre-existing CHANGELOG.md during generation ([#7008](https://github.com/googleapis/librarian/issues/7008)) ([7c7045a](https://github.com/googleapis/librarian/commit/7c7045a81976a5c854606c7c673557e5433dd8d8))
* **internal/librarian/ruby:** pass lib directory to protoc for ruby_out and grpc_out ([#7010](https://github.com/googleapis/librarian/issues/7010)) ([32fc428](https://github.com/googleapis/librarian/commit/32fc428803d861f3a79081036c76b665b4acd596))
* **internal/librarian/ruby:** pass ruby-cloud-generate-transports to gapic-generator-cloud ([#7013](https://github.com/googleapis/librarian/issues/7013)) ([267b088](https://github.com/googleapis/librarian/commit/267b088b6f5bd5fdc7686b14448ec7a1447d5517))
* **internal/librarian:** complete slice field merging in ResolvePreview ([#6973](https://github.com/googleapis/librarian/issues/6973)) ([3041f1a](https://github.com/googleapis/librarian/commit/3041f1ad40920005595a55947fa4edac80af2c82))
* **internal/librarian:** set canDeriveAPIPath to false for Ruby ([#7007](https://github.com/googleapis/librarian/issues/7007)) ([aceab2e](https://github.com/googleapis/librarian/commit/aceab2e5b61ddb5c8ddf84852e8c49a875d60c92))
* **librarian/swift:** default library name ([#6994](https://github.com/googleapis/librarian/issues/6994)) ([1dd1bdc](https://github.com/googleapis/librarian/commit/1dd1bdc3a35eaf980eb1dda15b22a8ac0728b864))
* **librarian:** add to individual release for python ([#6991](https://github.com/googleapis/librarian/issues/6991)) ([c226cdf](https://github.com/googleapis/librarian/commit/c226cdf18bb2f68a0c26bf53c509a073034b80e8))
* **nodejs:** isolate staging subdirectories per api version ([#6993](https://github.com/googleapis/librarian/issues/6993)) ([b592226](https://github.com/googleapis/librarian/commit/b59222688b388325be32825d9b6c8f7bb03dfb24))

## [0.30.0](https://github.com/googleapis/librarian/compare/v0.29.1...v0.30.0) (2026-07-23)


### Features

* **internal/librarian/generate:** cap goroutine concurrency during `generate --all` ([#6942](https://github.com/googleapis/librarian/issues/6942)) ([4365f05](https://github.com/googleapis/librarian/commit/4365f0536eacd97fdaee2d0b68f857a7da8bcd2e)), closes [#6952](https://github.com/googleapis/librarian/issues/6952)
* **internal/librarian/php:** implement add command support ([#6974](https://github.com/googleapis/librarian/issues/6974)) ([df5ce1e](https://github.com/googleapis/librarian/commit/df5ce1ed2fc5576f5b4e94c2fd6498ab5eb1787e)), closes [#6972](https://github.com/googleapis/librarian/issues/6972)
* **rust:** generate method signatures for bidi streaming ([#6958](https://github.com/googleapis/librarian/issues/6958)) ([853dab0](https://github.com/googleapis/librarian/commit/853dab0ebe901453338dda697df8f9609a374f27)), closes [#6835](https://github.com/googleapis/librarian/issues/6835)


### Bug Fixes

* **cmd/librarian/Dockerfile:** go build in Dockerfile not to use Git ([#6986](https://github.com/googleapis/librarian/issues/6986)) ([c0e67d1](https://github.com/googleapis/librarian/commit/c0e67d1f3a9884067a64152b07b2cf7bf80a8748))

## [0.29.1](https://github.com/googleapis/librarian/compare/v0.29.0...v0.29.1) (2026-07-22)


### Bug Fixes

* **internal/librarian/python:** gapic-generator 1.37.1 ([#6966](https://github.com/googleapis/librarian/issues/6966)) ([ec8df9a](https://github.com/googleapis/librarian/commit/ec8df9a62c3cbc169bd9f2d2a3c57418a5981a6c))
* **sdk.yaml:** remove all language restrictions ([#6959](https://github.com/googleapis/librarian/issues/6959)) ([84e171c](https://github.com/googleapis/librarian/commit/84e171c1934f13a4f1705a3a931bfb58e8753a93))

## [0.29.0](https://github.com/googleapis/librarian/compare/v0.28.0...v0.29.0) (2026-07-22)


### Features

* **dart:** implement publish ([#6865](https://github.com/googleapis/librarian/issues/6865)) ([9c46c5d](https://github.com/googleapis/librarian/commit/9c46c5d09b913fb1f238f6b4067f897e6227df25))
* **internal/librarian/php:** remove empty directories during cleanup ([#6947](https://github.com/googleapis/librarian/issues/6947)) ([13c7e38](https://github.com/googleapis/librarian/commit/13c7e3802bd5ab1c2c24886724ab7281578c8480))
* **internal/librarian/ruby:** implement clean functionality ([#6943](https://github.com/googleapis/librarian/issues/6943)) ([2daa5d8](https://github.com/googleapis/librarian/commit/2daa5d80eeee5bf6e32b39a8a4f03e1f3ea56971))
* **tool/cmd/migrate:** parse path override for ruby migration ([#6956](https://github.com/googleapis/librarian/issues/6956)) ([cf9e6fe](https://github.com/googleapis/librarian/commit/cf9e6feece8a57ab74a066c98989c93b1f70d417)), closes [#6632](https://github.com/googleapis/librarian/issues/6632)
* **tool/cmd/migrate:** parse service override for ruby migration ([#6963](https://github.com/googleapis/librarian/issues/6963)) ([1cde964](https://github.com/googleapis/librarian/commit/1cde964d63fdf1696240d4ebebdc3c1985bd6a4b))


### Bug Fixes

* **internal/librarian/java:** customize README template for storage library dual dependencies ([#6950](https://github.com/googleapis/librarian/issues/6950)) ([fb88de3](https://github.com/googleapis/librarian/commit/fb88de386deac7198922616f72089e4906b51766))
* **sidekick/swift:** deps added via method signatures ([#6946](https://github.com/googleapis/librarian/issues/6946)) ([10e25bc](https://github.com/googleapis/librarian/commit/10e25bcf5642cc8c87767bba15e8f708a674a9d9))
* **sidekick/swift:** snippets and repeated fields ([#6945](https://github.com/googleapis/librarian/issues/6945)) ([bd90a4e](https://github.com/googleapis/librarian/commit/bd90a4e4553b35071ce9fa3024df569a0dc4429a))
* **tool/cmd/migrate:** skip PHP libraries with no APIs during migration ([#6951](https://github.com/googleapis/librarian/issues/6951)) ([5280de4](https://github.com/googleapis/librarian/commit/5280de4f7816b9aa8c1324b6ede4d7a83cad54b8)), closes [#6746](https://github.com/googleapis/librarian/issues/6746)

## [0.28.0](https://github.com/googleapis/librarian/compare/v0.27.1...v0.28.0) (2026-07-21)


### Features

* **internal/librarian/php:** implement selective clean before generate ([#6939](https://github.com/googleapis/librarian/issues/6939)) ([1553269](https://github.com/googleapis/librarian/commit/1553269ca71a2b2f5db2d715d69e68129e902fcf))
* **rust:** add hybrid transport initialization for bidi streaming ([#6914](https://github.com/googleapis/librarian/issues/6914)) ([85f9227](https://github.com/googleapis/librarian/commit/85f92278988777192f5adf3953b7b524f50d9049)), closes [#6835](https://github.com/googleapis/librarian/issues/6835)
* **rust:** add opt-in include_bidi_streaming_methods config option ([#6838](https://github.com/googleapis/librarian/issues/6838)) ([454473f](https://github.com/googleapis/librarian/commit/454473ffd2f9c9891caf983effd1dd123b7c78a9)), closes [#6835](https://github.com/googleapis/librarian/issues/6835)
* **sidekick/swift:** default version on `add` ([#6890](https://github.com/googleapis/librarian/issues/6890)) ([000c0e0](https://github.com/googleapis/librarian/commit/000c0e0462e26bd83d5df7ffc265bafdb63dc5ca))
* **swift:** convert message structs ([#6894](https://github.com/googleapis/librarian/issues/6894)) ([2ca6df3](https://github.com/googleapis/librarian/commit/2ca6df34a9bba743928f1f053a6e407a7692ceb7))
* **tool/cmd/migrate:** parse common resources for php libraries ([#6904](https://github.com/googleapis/librarian/issues/6904)) ([f62507d](https://github.com/googleapis/librarian/commit/f62507d8b309d79fc78b808d8e719982700fc65b)), closes [#6813](https://github.com/googleapis/librarian/issues/6813)


### Bug Fixes

* **internal/librarian/php:** check error and add test case for TestGatherGAPICProtos_Error ([#6933](https://github.com/googleapis/librarian/issues/6933)) ([d969c59](https://github.com/googleapis/librarian/commit/d969c59e837e3834b40fd258359d7238f7b31777)), closes [#6629](https://github.com/googleapis/librarian/issues/6629)
* **internal/librarian/php:** split protoc compilation for gapic and proto ([#6929](https://github.com/googleapis/librarian/issues/6929)) ([c8256f7](https://github.com/googleapis/librarian/commit/c8256f77d8680782292eb4341eb89e7660f870ef)), closes [#6927](https://github.com/googleapis/librarian/issues/6927)
* **internal/librarian/php:** update instructions and recursively create folder structure ([#6843](https://github.com/googleapis/librarian/issues/6843)) ([542c972](https://github.com/googleapis/librarian/commit/542c972713f3cfae185e4116e97ce36a68ff7be5))
* **librarian:** another API that is not allow listed ([#6937](https://github.com/googleapis/librarian/issues/6937)) ([e59cd3c](https://github.com/googleapis/librarian/commit/e59cd3c4206cf8ba74d70846172a11f5cc56e6e8))
* **librarian:** enable `google/cloud/batch/v1` for all ([#6901](https://github.com/googleapis/librarian/issues/6901)) ([c4f21fd](https://github.com/googleapis/librarian/commit/c4f21fdde13a11c89dd44a6a0d751774d35b9e94))
* **sidekick/rust:** no repo metadata for showcase ([#6936](https://github.com/googleapis/librarian/issues/6936)) ([44abb27](https://github.com/googleapis/librarian/commit/44abb271c86b13a632d3d775127a37d103dc7583))
* **sidekick/swift:** pagination dependencies ([#6920](https://github.com/googleapis/librarian/issues/6920)) ([4fee381](https://github.com/googleapis/librarian/commit/4fee38136a6d12e363a56b3d8b538015782aa9b1))
* **sidekick/swift:** unqualified String type ([#6925](https://github.com/googleapis/librarian/issues/6925)) ([8387337](https://github.com/googleapis/librarian/commit/838733783f2a075a06ab9cd650d10734a7bca74c))
* **sidekick/swift:** warnings in enums with dups ([#6911](https://github.com/googleapis/librarian/issues/6911)) ([6795c76](https://github.com/googleapis/librarian/commit/6795c7691ddac3484db1382dab5a36a262cb0a67))
* **tool/cmd/migrate:** resolve staging subdir for library-root destinations ([#6881](https://github.com/googleapis/librarian/issues/6881)) ([6159c06](https://github.com/googleapis/librarian/commit/6159c0615bf6b2383c9c9c9e683f8f15b98d4f13)), closes [#6773](https://github.com/googleapis/librarian/issues/6773)
* **tool/cmd/migrate:** validate version suffix for ruby wrapper libraries ([#6926](https://github.com/googleapis/librarian/issues/6926)) ([5d2daf1](https://github.com/googleapis/librarian/commit/5d2daf1efb495d8a88e7144ee9780a4affcf2527))

## [0.27.1](https://github.com/googleapis/librarian/compare/v0.27.0...v0.27.1) (2026-07-17)


### Bug Fixes

* **nodejs:** require cached tools and prevent host binary fallback ([#6874](https://github.com/googleapis/librarian/issues/6874)) ([599bde4](https://github.com/googleapis/librarian/commit/599bde4b85c6ca6bda5c694e29bb29b3a165a231))
* **nodejs:** unify pnpm v7 and v8+ global bin environment configuration ([#6873](https://github.com/googleapis/librarian/issues/6873)) ([ac5d9cc](https://github.com/googleapis/librarian/commit/ac5d9cc9bd1f5638e7c8d969338e6bd1789f96c5))

## [0.27.0](https://github.com/googleapis/librarian/compare/v0.26.0...v0.27.0) (2026-07-17)


### Features

* **internal/config:** add additional_protos configuration support for php ([#6801](https://github.com/googleapis/librarian/issues/6801)) ([26c1029](https://github.com/googleapis/librarian/commit/26c1029998095e3a4b9b0884b87c7adfb06c061c)), closes [#6743](https://github.com/googleapis/librarian/issues/6743)
* **internal/librarian/golang:** support protoc tool configuration ([#6767](https://github.com/googleapis/librarian/issues/6767)) ([7013350](https://github.com/googleapis/librarian/commit/7013350d238e507cbd2b8a2b108873ff7dd8d569))
* **internal/librarian/java:** populate RequiresBilling from API config in README template ([#6737](https://github.com/googleapis/librarian/issues/6737)) ([da3bc04](https://github.com/googleapis/librarian/commit/da3bc04ef2c4b1ff7eaf9da3d9f7a735baf51440))
* **internal/librarian/java:** pre-validate java libraries bom version in config ([#6674](https://github.com/googleapis/librarian/issues/6674)) ([620a505](https://github.com/googleapis/librarian/commit/620a505367f2f6141e8605668a7c42a9f7d7f8e9))
* **internal/librarian/nodejs:** support src_dir for pnpm tool sourcebuilds ([#6877](https://github.com/googleapis/librarian/issues/6877)) ([c58e52d](https://github.com/googleapis/librarian/commit/c58e52d4fb5bd2348e737f859556bcb124842371))
* **internal/librarian/php:** add tidying logic for additional_protos ([#6819](https://github.com/googleapis/librarian/issues/6819)) ([ec61444](https://github.com/googleapis/librarian/commit/ec61444c1fe8e2516240dcc0e756b06a264a9afc)), closes [#6743](https://github.com/googleapis/librarian/issues/6743)
* **internal/librarian/php:** install tools using composer ([#6799](https://github.com/googleapis/librarian/issues/6799)) ([482238f](https://github.com/googleapis/librarian/commit/482238f63fc23785324c11f6626a5b39676df7dc))
* **internal/librarian/php:** integrate additional_protos into client generation ([#6810](https://github.com/googleapis/librarian/issues/6810)) ([51bfdd2](https://github.com/googleapis/librarian/commit/51bfdd20e2dde592dbb71c7aedbf3a0144d49f8f)), closes [#6743](https://github.com/googleapis/librarian/issues/6743)
* **internal/librarian/php:** make CommonResources configurable for php ([#6823](https://github.com/googleapis/librarian/issues/6823)) ([f30d232](https://github.com/googleapis/librarian/commit/f30d232684436cded93b71b70d3f11bae0b830de)), closes [#6813](https://github.com/googleapis/librarian/issues/6813)
* **internal/librarian/php:** run owlbot.py in generate phase ([#6869](https://github.com/googleapis/librarian/issues/6869)) ([2d4b208](https://github.com/googleapis/librarian/commit/2d4b20874adbd2e66e691b122dcd3009fdbeca6e)), closes [#6773](https://github.com/googleapis/librarian/issues/6773)
* **internal/librarian/php:** support install PNPM tools ([#6839](https://github.com/googleapis/librarian/issues/6839)) ([192e469](https://github.com/googleapis/librarian/commit/192e469301a2bae0761ba0388923d6b823ac719e)), closes [#6830](https://github.com/googleapis/librarian/issues/6830)
* **librarian:** config get libraries apiPath ([#6655](https://github.com/googleapis/librarian/issues/6655)) ([e5cd774](https://github.com/googleapis/librarian/commit/e5cd774a50337bc2e9392d3704d9598dca2b457a))
* **sidekick/rust:** generate LRO `Poller` for bigquery `InsertJob` ([#6841](https://github.com/googleapis/librarian/issues/6841)) ([d5ce8a9](https://github.com/googleapis/librarian/commit/d5ce8a9d2faad987ad1ab1d61b54c915db03644d))
* **sidekick/swift:** `oneof` in method signatures ([#6863](https://github.com/googleapis/librarian/issues/6863)) ([9ebd4bc](https://github.com/googleapis/librarian/commit/9ebd4bc82f846af802c54896d2431e0b00b73ca6))
* **sidekick/swift:** generate core package versions ([#6812](https://github.com/googleapis/librarian/issues/6812)) ([1a08672](https://github.com/googleapis/librarian/commit/1a08672e0ccc004ac5d72a90a8be8ca0b2e38762)), closes [#5940](https://github.com/googleapis/librarian/issues/5940)
* **sidekick/swift:** generate telemetry headers ([#6820](https://github.com/googleapis/librarian/issues/6820)) ([b24d086](https://github.com/googleapis/librarian/commit/b24d086b214ba14df165d07481bbf92759c94537))
* **sidekick/swift:** use `$apiVersion` ([#6794](https://github.com/googleapis/librarian/issues/6794)) ([0b309b8](https://github.com/googleapis/librarian/commit/0b309b813e97f625d43e2e8efec314266460ce9d))
* **sidekick/swift:** use internal import over @_implementationOnly ([#6817](https://github.com/googleapis/librarian/issues/6817)) ([096d91c](https://github.com/googleapis/librarian/commit/096d91c81da87053cf4b11c2e77aec2476daa186))
* **swift:** add convert-swift functionality ([#6802](https://github.com/googleapis/librarian/issues/6802)) ([7813442](https://github.com/googleapis/librarian/commit/781344218cd1744fb46bdbc0ea0389f98564e7ec))
* **swift:** format all module output directories ([#6840](https://github.com/googleapis/librarian/issues/6840)) ([eb684c9](https://github.com/googleapis/librarian/commit/eb684c96123bdf925191694e1092ae80d9bb0723))
* **too/cmd/migrate:** specify protoc version in tools section ([#6793](https://github.com/googleapis/librarian/issues/6793)) ([201fa99](https://github.com/googleapis/librarian/commit/201fa99928ef26bd669e130089e1d2a8cf1b7546)), closes [#6791](https://github.com/googleapis/librarian/issues/6791)
* **tool/cmd/migrate:** add prettier formatting tools to PHP migration template ([#6831](https://github.com/googleapis/librarian/issues/6831)) ([9c06b20](https://github.com/googleapis/librarian/commit/9c06b20eeb454dda36fb8449ec61d8622708961c))
* **tool/cmd/migrate:** discover ruby libraries during migration ([#6856](https://github.com/googleapis/librarian/issues/6856)) ([fefcc0e](https://github.com/googleapis/librarian/commit/fefcc0eb387afed0412ad32311d90bfb1446c0ef)), closes [#6632](https://github.com/googleapis/librarian/issues/6632)
* **tool/cmd/migrate:** parse BUILD.bazel and populate AdditionalProtos for php ([#6814](https://github.com/googleapis/librarian/issues/6814)) ([53e3f4b](https://github.com/googleapis/librarian/commit/53e3f4b07a3732229582579590c97919c4bbe502)), closes [#6743](https://github.com/googleapis/librarian/issues/6743)
* **tool/cmd/migrate:** set php default for common_resources ([#6836](https://github.com/googleapis/librarian/issues/6836)) ([b2df615](https://github.com/googleapis/librarian/commit/b2df6153b76ce0b6ec71a563c20d3661941e19fa)), closes [#6813](https://github.com/googleapis/librarian/issues/6813)


### Bug Fixes

* **.github:** restore pnpm version ([#6851](https://github.com/googleapis/librarian/issues/6851)) ([0735cac](https://github.com/googleapis/librarian/commit/0735cac5691c433e449968a5479f4e1cfadb463b))
* **internal/config:** remove PHPPackage.AdditionalProtos and simplify logic ([#6818](https://github.com/googleapis/librarian/issues/6818)) ([19c4a93](https://github.com/googleapis/librarian/commit/19c4a9313aade80040bea86d3397f6fc71f82cab)), closes [#6743](https://github.com/googleapis/librarian/issues/6743)
* **internal/librarian/nodejs:** fallback to Checksum if SHA256 is empty ([#6804](https://github.com/googleapis/librarian/issues/6804)) ([cf906e6](https://github.com/googleapis/librarian/commit/cf906e68395726b82f7ad8be28329b4dee4ebd04)), closes [#6803](https://github.com/googleapis/librarian/issues/6803)
* **internal/librarian/nodejs:** pass --no-comments to compileProtos ([#6866](https://github.com/googleapis/librarian/issues/6866)) ([e749b3e](https://github.com/googleapis/librarian/commit/e749b3ed2e385f119f85443dc4dedd2e15db6ec3))
* **sidekick/swift:** clashes for `Logging` ([#6878](https://github.com/googleapis/librarian/issues/6878)) ([faf0c22](https://github.com/googleapis/librarian/commit/faf0c22f4a55d6cdfb675d8a464c2a99ed601084))
* **sidekick/swift:** dependencies on `Clients.swift` ([#6864](https://github.com/googleapis/librarian/issues/6864)) ([c5bca34](https://github.com/googleapis/librarian/commit/c5bca346e5b7ee074f09ec95e181fad38813b261))
* **sidekick/swift:** no escaping for `GateExpression` ([#6829](https://github.com/googleapis/librarian/issues/6829)) ([b26b680](https://github.com/googleapis/librarian/commit/b26b68022f12d8a4859de0b5fbfa325c9813c2e7))
* **sidekick/swift:** skip external package traits ([#6848](https://github.com/googleapis/librarian/issues/6848)) ([ba9041c](https://github.com/googleapis/librarian/commit/ba9041c6fe2739f14575c8b5ecd9f56adacbfef4))
* **tool/cmd/migrate:** add SHA256 for protoc version in php migrate ([#6798](https://github.com/googleapis/librarian/issues/6798)) ([0a47b2f](https://github.com/googleapis/librarian/commit/0a47b2f6b7f5202df79758b1e04184d57b31c59f))

## [0.26.0](https://github.com/googleapis/librarian/compare/v0.25.0...v0.26.0) (2026-07-13)


### Features

* **internal/gem:** add gem package to install Ruby gem tools ([#6724](https://github.com/googleapis/librarian/issues/6724)) ([40ba6df](https://github.com/googleapis/librarian/commit/40ba6dffd7c0d48792d7c1fdaac4fd7646881103))
* **internal/librarian/java:** add ApplyMoveActionsToLibrary helper and unit tests ([#6731](https://github.com/googleapis/librarian/issues/6731)) ([f25bd33](https://github.com/googleapis/librarian/commit/f25bd339cee587043ec4f7ef54478eadc7c5d9a9))
* **internal/librarian/java:** add RestructureToLibrary helper and unit tests ([#6757](https://github.com/googleapis/librarian/issues/6757)) ([b2ff68c](https://github.com/googleapis/librarian/commit/b2ff68c80cd763ae4eebd56fda0c8b40ca1200cc)), closes [#6516](https://github.com/googleapis/librarian/issues/6516)
* **internal/librarian/java:** add ToKeepSet helper and unit tests ([#6730](https://github.com/googleapis/librarian/issues/6730)) ([df99304](https://github.com/googleapis/librarian/commit/df99304a051796b6808f3ed3c1d93be3d2644eed)), closes [#6516](https://github.com/googleapis/librarian/issues/6516)
* **internal/librarian/java:** integrate native Go postprocessor into Java generator ([#6768](https://github.com/googleapis/librarian/issues/6768)) ([074059d](https://github.com/googleapis/librarian/commit/074059de0c7d06b417d42cf8ef975c19eac23f5b)), closes [#6516](https://github.com/googleapis/librarian/issues/6516)
* **internal/librarian/java:** mark legacy postprocessing for deprecation ([#6716](https://github.com/googleapis/librarian/issues/6716)) ([78a4ab6](https://github.com/googleapis/librarian/commit/78a4ab65d9fff5b7e31f5069e0ee24c005921de7)), closes [#6516](https://github.com/googleapis/librarian/issues/6516)
* **internal/librarian/nodejs:** use cache and bin directories for nodejs install ([#6680](https://github.com/googleapis/librarian/issues/6680)) ([7f88869](https://github.com/googleapis/librarian/commit/7f8886914595192f0c75eeeffd1d319faa2ed780))
* **internal/librarian/php:** add inital PHP client library generator ([#6703](https://github.com/googleapis/librarian/issues/6703)) ([9a45ab1](https://github.com/googleapis/librarian/commit/9a45ab13b3f65d5f655e4f1a531cd7906a1b10f1))
* **internal/librarian/php:** add tool installation directory helpers ([#6717](https://github.com/googleapis/librarian/issues/6717)) ([9cdf0b5](https://github.com/googleapis/librarian/commit/9cdf0b5aa31e1dadfb89481bc1ca8b440f2d6855)), closes [#6630](https://github.com/googleapis/librarian/issues/6630)
* **internal/librarian/ruby:** support installing Ruby gem dependencies ([#6751](https://github.com/googleapis/librarian/issues/6751)) ([bbce2c4](https://github.com/googleapis/librarian/commit/bbce2c444450041618c560d677cedb814b0ad517)), closes [#6634](https://github.com/googleapis/librarian/issues/6634)
* **internal/librarian:** add ruby tools directory to env output ([#6781](https://github.com/googleapis/librarian/issues/6781)) ([c220d71](https://github.com/googleapis/librarian/commit/c220d71060fb25e8fcb03f95046c19089ce8c39d))
* **internal/postprocessing:** add Apply pipeline runner and tests ([#6714](https://github.com/googleapis/librarian/issues/6714)) ([5cb8f66](https://github.com/googleapis/librarian/commit/5cb8f66b3fcc7d4e44e4f8e6a516e4eb29be3448)), closes [#6516](https://github.com/googleapis/librarian/issues/6516)
* **internal/postprocessing:** add ApplyMethodOperations batch runner and tests ([#6698](https://github.com/googleapis/librarian/issues/6698)) ([8377d53](https://github.com/googleapis/librarian/commit/8377d530f1a2da8f36347fb2b1155220aa0f7c4d)), closes [#6516](https://github.com/googleapis/librarian/issues/6516)
* **internal/postprocessing:** add applyToFiles and RemoveFiles ([#6673](https://github.com/googleapis/librarian/issues/6673)) ([2f4b437](https://github.com/googleapis/librarian/commit/2f4b43763d21de94bcd3c6601f7fe2ac10a76f7a)), closes [#6516](https://github.com/googleapis/librarian/issues/6516)
* **internal/postprocessing:** add CopyFiles batch runner and tests ([#6686](https://github.com/googleapis/librarian/issues/6686)) ([20c3a1a](https://github.com/googleapis/librarian/commit/20c3a1a51727c8219335b83358544981f5da57f3))
* **internal/postprocessing:** add ReplaceAll and ReplaceRegexAll batch runners and tests ([#6688](https://github.com/googleapis/librarian/issues/6688)) ([bb18f06](https://github.com/googleapis/librarian/commit/bb18f06485b1b1f791f1a3a136e57e998e4185c5))
* **internal/protoc:** add protoc installation and use installed `protoc` in Java generation ([#6622](https://github.com/googleapis/librarian/issues/6622)) ([00ee24d](https://github.com/googleapis/librarian/commit/00ee24d1705d19b32fc49dc14df9d59c601c1ba6))
* **internal/protoc:** add Run function ([#6699](https://github.com/googleapis/librarian/issues/6699)) ([cd8a1d4](https://github.com/googleapis/librarian/commit/cd8a1d4bd53b8d5185e21c2a28f6897e755f28ac)), closes [#6558](https://github.com/googleapis/librarian/issues/6558)
* **internal/serviceconfig:** allowlist API paths for php ([#6789](https://github.com/googleapis/librarian/issues/6789)) ([7907686](https://github.com/googleapis/librarian/commit/790768673d7f7cfafbe53e19ab759810d6ef6dff)), closes [#6629](https://github.com/googleapis/librarian/issues/6629)
* **internal/tool/gem:** verify input directories and tools before installation ([#6778](https://github.com/googleapis/librarian/issues/6778)) ([3086d63](https://github.com/googleapis/librarian/commit/3086d632d01845d9e16f4701300d738406590a40))
* **java:** append versions.txt on add ([#6653](https://github.com/googleapis/librarian/issues/6653)) ([9e9e645](https://github.com/googleapis/librarian/commit/9e9e645c66706119ac7f89dacc7dc62a5ef9de92))
* **librarian/internal/config:** add php config ([#6701](https://github.com/googleapis/librarian/issues/6701)) ([939ae6f](https://github.com/googleapis/librarian/commit/939ae6f16e82cadcdd09aa111d7f71a0e81062da))
* **migrate:** discover and list PHP libraries during migration ([#6728](https://github.com/googleapis/librarian/issues/6728)) ([e552b89](https://github.com/googleapis/librarian/commit/e552b8998ead1cc36413abd660d4f4510c1b4ae7))
* **sidekick/parser:** correct LRO poller service ([#6704](https://github.com/googleapis/librarian/issues/6704)) ([1d4b2d1](https://github.com/googleapis/librarian/commit/1d4b2d14fedeeccfa3dd0f310c63cc249d5c1d7c))
* **sidekick/rust:** remove unstable gate for LRO tracing ([#6459](https://github.com/googleapis/librarian/issues/6459)) ([8266ce3](https://github.com/googleapis/librarian/commit/8266ce39cdfc9505a161b75110a6dd086d3739cb))
* **sidekick/swift:** discovery LROs ([#6738](https://github.com/googleapis/librarian/issues/6738)) ([c294d15](https://github.com/googleapis/librarian/commit/c294d15ed1d188375857f901c5f5d1dafdc6caea))
* **sidekick/swift:** generate deprecation attributes ([#6750](https://github.com/googleapis/librarian/issues/6750)) ([145e8ae](https://github.com/googleapis/librarian/commit/145e8aec839d6e728a50e1eb1b9c0b152f9ba138))
* **sidekick/swift:** traits with dependencies ([#6709](https://github.com/googleapis/librarian/issues/6709)) ([e8389f2](https://github.com/googleapis/librarian/commit/e8389f2a0461940be716856b720c215e9693c566))
* **swift:** add protobuf generation support ([#6697](https://github.com/googleapis/librarian/issues/6697)) ([3bebf26](https://github.com/googleapis/librarian/commit/3bebf26b420aa0b565d48164c24270b3b6d684d6))
* **tool/cmd/migrate/php:** scaffold composer tools for php ([#6736](https://github.com/googleapis/librarian/issues/6736)) ([f23b451](https://github.com/googleapis/librarian/commit/f23b451f39f022b3a8322d1577a0b04a289295ec))
* **tool/cmd/migrate:** add support to php ([#6726](https://github.com/googleapis/librarian/issues/6726)) ([586bac0](https://github.com/googleapis/librarian/commit/586bac0d5e5b4d7205e391ee4fbf9681144ac100)), closes [#6723](https://github.com/googleapis/librarian/issues/6723)
* **tool/cmd/migrate:** support union versions in PHP OwlBot configs ([#6782](https://github.com/googleapis/librarian/issues/6782)) ([7690206](https://github.com/googleapis/librarian/commit/76902068190a4e0566142b1e6fb03a35457aeae0)), closes [#6779](https://github.com/googleapis/librarian/issues/6779)


### Bug Fixes

* **internal/librarian/java:** remove excluded_poms from repometadata ([#6676](https://github.com/googleapis/librarian/issues/6676)) ([5e0f7f2](https://github.com/googleapis/librarian/commit/5e0f7f2e441ad1f913ffe037aad12ea0fa5e48a9))
* **internal/librarian/php:** enforce explicit API paths and add default output path ([#6740](https://github.com/googleapis/librarian/issues/6740)) ([347bbd6](https://github.com/googleapis/librarian/commit/347bbd6ba352ad4a29d75d591e2f26d060e88dcc))
* **internal/librarian:** preserve gem tools during tidy ([#6783](https://github.com/googleapis/librarian/issues/6783)) ([0150007](https://github.com/googleapis/librarian/commit/015000745c768d86290c04994d08416efc0521d1))
* **internal/librarian:** preserve maven and protoc configuration during tidy ([#6702](https://github.com/googleapis/librarian/issues/6702)) ([b439528](https://github.com/googleapis/librarian/commit/b4395280963cbd381125a8843cc94b75ed437e48)), closes [#6558](https://github.com/googleapis/librarian/issues/6558)
* **internal/snippetmetadata:** disable HTML escaping in JSON output ([#6777](https://github.com/googleapis/librarian/issues/6777)) ([4da5e28](https://github.com/googleapis/librarian/commit/4da5e283a04a91f64b993a65d0fb0155a063752a)), closes [#6776](https://github.com/googleapis/librarian/issues/6776)
* **librarian/rust:** detect inconsistent repos ([#6766](https://github.com/googleapis/librarian/issues/6766)) ([82ce5a9](https://github.com/googleapis/librarian/commit/82ce5a93457f1b47d8725f824e0af71d38dcd908))
* **sidekick/swift:** missing enum value docs ([#6727](https://github.com/googleapis/librarian/issues/6727)) ([e9020d2](https://github.com/googleapis/librarian/commit/e9020d2bf19886493aa74fa3618699072a1eaeb4))
* **tool/cmd/migrate:** populate API paths from .OwlBot.yaml during migrate for php ([#6739](https://github.com/googleapis/librarian/issues/6739)) ([6a15260](https://github.com/googleapis/librarian/commit/6a1526065a6739d6417bf97d429e9038d7c77757))

## [0.25.0](https://github.com/googleapis/librarian/compare/v0.24.0...v0.25.0) (2026-07-07)


### Features

* **internal/config:** add declarative postprocessing config schema ([#6651](https://github.com/googleapis/librarian/issues/6651)) ([12ecef3](https://github.com/googleapis/librarian/commit/12ecef3cc5ecf710f41b3af5b1c68bc15c1ddce0)), closes [#6516](https://github.com/googleapis/librarian/issues/6516)
* **internal/filesystem:** add MoveAndMergeWithKeep and MoveAndMerge deprecation TODO ([#6644](https://github.com/googleapis/librarian/issues/6644)) ([fe91dda](https://github.com/googleapis/librarian/commit/fe91ddabce012d514ad171ae530ec7673a7fc06c)), closes [#6516](https://github.com/googleapis/librarian/issues/6516)
* **internal/librarian/java:** add comment to fully generated POM templates ([#6648](https://github.com/googleapis/librarian/issues/6648)) ([54f881b](https://github.com/googleapis/librarian/commit/54f881be2f540f0d48fafde876eb544bc901f9c4))
* **internal/librarian/java:** add Java README rendering without snippets ([#6636](https://github.com/googleapis/librarian/issues/6636)) ([96e890a](https://github.com/googleapis/librarian/commit/96e890a94817aaa004ea0eb1abed7afdcd4041a6)), closes [#6515](https://github.com/googleapis/librarian/issues/6515)
* **internal/librarian/java:** add logging-logback to legacy BOMs ([#6669](https://github.com/googleapis/librarian/issues/6669)) ([258d1de](https://github.com/googleapis/librarian/commit/258d1de0147d3d3d874015895dab778f96640e9e))
* **internal/librarian/java:** add README metadata parsing helpers ([#6595](https://github.com/googleapis/librarian/issues/6595)) ([c402d4a](https://github.com/googleapis/librarian/commit/c402d4a96213cdc8519924aecd4cb025eb5e268a)), closes [#6515](https://github.com/googleapis/librarian/issues/6515)
* **internal/librarian/java:** add README partials loader ([#6596](https://github.com/googleapis/librarian/issues/6596)) ([4babb38](https://github.com/googleapis/librarian/commit/4babb38e4e68913c0a2fdc872f477e4faf56f14c)), closes [#6515](https://github.com/googleapis/librarian/issues/6515)
* **internal/librarian/java:** pre-validate java libraries bom version in config ([#6613](https://github.com/googleapis/librarian/issues/6613)) ([6fe1ee3](https://github.com/googleapis/librarian/commit/6fe1ee3235dc4ad4ee39ed52c9fcdc85acf1417c))
* **internal/librarian/java:** source google-cloud-pom-parent in pom.xml templates ([#6607](https://github.com/googleapis/librarian/issues/6607)) ([3c46b73](https://github.com/googleapis/librarian/commit/3c46b735a8022b8272b0c6d7e73edb3ca2884b95))
* **internal/librarian/php:** add skeleton code for PHP client library generation ([#6641](https://github.com/googleapis/librarian/issues/6641)) ([dba27ec](https://github.com/googleapis/librarian/commit/dba27ecf21729abee39aca325f6310884dabe613))
* **internal/librarian:** add `protoc` installation support ([#6583](https://github.com/googleapis/librarian/issues/6583)) ([6037497](https://github.com/googleapis/librarian/commit/6037497ba994e88193d8d99458eb7ee3322893fa)), closes [#6558](https://github.com/googleapis/librarian/issues/6558)
* **internal/librarian:** track Go snippet metadata in release-please ([#6525](https://github.com/googleapis/librarian/issues/6525)) ([22c3b33](https://github.com/googleapis/librarian/commit/22c3b3371c30ac9b2bfd584ea4b02b7a19251bb6))
* **nodejs:** read nodejs tools from librarian.yaml config ([#6649](https://github.com/googleapis/librarian/issues/6649)) ([0bebff2](https://github.com/googleapis/librarian/commit/0bebff2b209bdbadca48216df52e91550430cce4))


### Bug Fixes

* **internal/postprocessing:** add input validation and error handling in Replace and ReplaceRegex ([#6661](https://github.com/googleapis/librarian/issues/6661)) ([1a32aab](https://github.com/googleapis/librarian/commit/1a32aabc20c0127e4a1f57a2f0d4554c7f68466b)), closes [#6516](https://github.com/googleapis/librarian/issues/6516)
* **rust:** do not add empty rust config ([#6609](https://github.com/googleapis/librarian/issues/6609)) ([c563304](https://github.com/googleapis/librarian/commit/c563304001e75ec6ebf7c9740c97afd012a7ea97))
* **rust:** tidy empty rust blocks ([#6618](https://github.com/googleapis/librarian/issues/6618)) ([dfa0f2d](https://github.com/googleapis/librarian/commit/dfa0f2da0dc61be993051444b7fafee6589a825e))

## [0.24.0](https://github.com/googleapis/librarian/compare/v0.23.0...v0.24.0) (2026-07-01)


### Features

* **add:** handle Release Please config for google-cloud-node ([#6569](https://github.com/googleapis/librarian/issues/6569)) ([1f8ee00](https://github.com/googleapis/librarian/commit/1f8ee00cfecad14cfb77b8b93d4e3b73b00100d5))
* **internal/librarian/java:** add code snippet extraction helpers for README rendering ([#6593](https://github.com/googleapis/librarian/issues/6593)) ([96f6925](https://github.com/googleapis/librarian/commit/96f6925fb95a81bdaa95e3405d4a09701a70178b)), closes [#6515](https://github.com/googleapis/librarian/issues/6515)
* **internal/librarian/java:** add extractSamples for README generation ([#6578](https://github.com/googleapis/librarian/issues/6578)) ([b5e3d45](https://github.com/googleapis/librarian/commit/b5e3d4519d4a747fa8f09fdababb3bf77e78611c)), closes [#6515](https://github.com/googleapis/librarian/issues/6515)
* **internal/librarian/nodejs:** add metadata_name_override and name_pretty_override support ([#6603](https://github.com/googleapis/librarian/issues/6603)) ([3f6cfed](https://github.com/googleapis/librarian/commit/3f6cfed0b7d4c24c2d5aaa4750b4cc32db34cc51)), closes [#6453](https://github.com/googleapis/librarian/issues/6453)
* **internal/librarian:** add debug command with env subcommand ([#6576](https://github.com/googleapis/librarian/issues/6576)) ([027103b](https://github.com/googleapis/librarian/commit/027103b817777f101d72ad7df3af2bf7255e7b6a)), closes [#6374](https://github.com/googleapis/librarian/issues/6374)
* **internal/librarian:** populate Java Maven coordinates from defaults ([#6554](https://github.com/googleapis/librarian/issues/6554)) ([accb8ad](https://github.com/googleapis/librarian/commit/accb8adb99c8905d91489d59e6ed112159630874)), closes [#6513](https://github.com/googleapis/librarian/issues/6513)
* **librarian/swift:** use discovery config ([#6604](https://github.com/googleapis/librarian/issues/6604)) ([5a44ed7](https://github.com/googleapis/librarian/commit/5a44ed7b04f06fefcb1cf78c2e46b0f8bedeb035))
* **sidekick/discovery:** signatures without path params ([#6588](https://github.com/googleapis/librarian/issues/6588)) ([bb40e83](https://github.com/googleapis/librarian/commit/bb40e83a4e605ac0cc9b1719f8d965b4a68bb908))


### Bug Fixes

* **internal/librarian/java:** exclude google-cloud-bom and libraries-bom when generating gapic-libraries-bom/pom.xml ([#6601](https://github.com/googleapis/librarian/issues/6601)) ([b8e50a5](https://github.com/googleapis/librarian/commit/b8e50a51a11cb07192f209c0e7fadeb5f3ce77c7))
* **internal/serviceconfig:** normalize transport name for Java repo-metadata ([#6582](https://github.com/googleapis/librarian/issues/6582)) ([e20f77a](https://github.com/googleapis/librarian/commit/e20f77a70df502836fedda0f302fda66b09f1452))
* **sdk.yaml:** allow rust for many non-cloud apis ([#6598](https://github.com/googleapis/librarian/issues/6598)) ([0efb6e7](https://github.com/googleapis/librarian/commit/0efb6e71ddbdb5fd6d121a02ecbf02138235e102))

## [0.23.0](https://github.com/googleapis/librarian/compare/v0.22.0...v0.23.0) (2026-06-29)


### Features

* **internal/librarian/java:** add decamelize utility for README generation ([#6538](https://github.com/googleapis/librarian/issues/6538)) ([a6d950a](https://github.com/googleapis/librarian/commit/a6d950a157338083086d2b3d8c03150179628b10)), closes [#6515](https://github.com/googleapis/librarian/issues/6515)
* **internal/librarian/java:** Add JSpecify dep to proto module template ([#6564](https://github.com/googleapis/librarian/issues/6564)) ([660ab2b](https://github.com/googleapis/librarian/commit/660ab2bcbb654ad546945b4a107fd77923ee57a9))
* **internal/librarian/java:** add production sample filter ([#6545](https://github.com/googleapis/librarian/issues/6545)) ([df213ec](https://github.com/googleapis/librarian/commit/df213ecb97834adb13c62b902fe090955845ba19)), closes [#6515](https://github.com/googleapis/librarian/issues/6515)
* **internal/librarian/java:** add README sample extraction helpers ([#6574](https://github.com/googleapis/librarian/issues/6574)) ([500ba22](https://github.com/googleapis/librarian/commit/500ba22a7de65f5ab0e84112daa7d16ff76ff841)), closes [#6515](https://github.com/googleapis/librarian/issues/6515)
* **internal/librarian/java:** add title override extractor ([#6546](https://github.com/googleapis/librarian/issues/6546)) ([0986d6a](https://github.com/googleapis/librarian/commit/0986d6a2cd5d3e4736b9e336a47dd85c9240e14b)), closes [#6515](https://github.com/googleapis/librarian/issues/6515)
* **internal/librarian/python:** update gapic-generator to 1.36.0 ([#6548](https://github.com/googleapis/librarian/issues/6548)) ([a0930f4](https://github.com/googleapis/librarian/commit/a0930f4b0f52383ee4b19f23ae666ae4017f40f6))
* **nodejs:** bump pnpm version to 11.7.0 and support v11+ global bin layout ([#6494](https://github.com/googleapis/librarian/issues/6494)) ([1373628](https://github.com/googleapis/librarian/commit/1373628c9c8c639a666fe17813a4f313fe0f8c40)), closes [#6480](https://github.com/googleapis/librarian/issues/6480)
* **sidekick/rust:** track recording error info for discovery LROs ([#6304](https://github.com/googleapis/librarian/issues/6304)) ([feb2ef2](https://github.com/googleapis/librarian/commit/feb2ef22fa2b45f2bf216a7da95c106eeaacbad8)), closes [#6286](https://github.com/googleapis/librarian/issues/6286)
* **sidekick/swift:** generate synthetic messages ([#6530](https://github.com/googleapis/librarian/issues/6530)) ([7303648](https://github.com/googleapis/librarian/commit/730364823f86ac636ddea676bb439fce8f8e5a6c))
* **sidekick/swift:** handle clashing names ([#6543](https://github.com/googleapis/librarian/issues/6543)) ([56bf365](https://github.com/googleapis/librarian/commit/56bf365d10860f00bc9059a6d78f5f554c59406c))
* **sidekick/swift:** swap client vs. protocol ([#6566](https://github.com/googleapis/librarian/issues/6566)) ([14e186c](https://github.com/googleapis/librarian/commit/14e186cb2cdc1d8c545d022aba24bbd864e13ea0))


### Bug Fixes

* **internal/librarian:** gracefully handle nil defaults in applyDefaults ([#6571](https://github.com/googleapis/librarian/issues/6571)) ([3ee938a](https://github.com/googleapis/librarian/commit/3ee938a275e1f34480d3119331c8c97790f70aab))

## [0.22.0](https://github.com/googleapis/librarian/compare/v0.21.0...v0.22.0) (2026-06-22)


### Features

* **internal/librarian/java:** remove redundant keep items in librarian.yaml ([#6291](https://github.com/googleapis/librarian/issues/6291)) ([2965478](https://github.com/googleapis/librarian/commit/2965478f6348bdcdb53dc8ee9a142a1a0dfceac9))
* **internal/librarian/java:** support alternate_headers for monolithc libraries ([#6481](https://github.com/googleapis/librarian/issues/6481)) ([4165a09](https://github.com/googleapis/librarian/commit/4165a0982afee3c8ee28170b9c476eeeff2f2d17))
* **internal/librarian/nodejs:** add release level markdown generation ([#6476](https://github.com/googleapis/librarian/issues/6476)) ([1d1281f](https://github.com/googleapis/librarian/commit/1d1281f939b2b97df259c605fa70a7395626345e))
* **internal/librarian/nodejs:** add support for readme partials ([#6505](https://github.com/googleapis/librarian/issues/6505)) ([eca8e3d](https://github.com/googleapis/librarian/commit/eca8e3d26641893deea785e2d5850ace165ffee3)), closes [#6442](https://github.com/googleapis/librarian/issues/6442)
* **internal/librarian/nodejs:** extract sample metadata for node readme ([#6454](https://github.com/googleapis/librarian/issues/6454)) ([00e5e0d](https://github.com/googleapis/librarian/commit/00e5e0d8d0ff8307a861a8f5e08f8b896a1b8c50)), closes [#6442](https://github.com/googleapis/librarian/issues/6442)
* **internal/librarian/nodejs:** generate README in Node library ([#6520](https://github.com/googleapis/librarian/issues/6520)) ([68c0a20](https://github.com/googleapis/librarian/commit/68c0a2089d53f9f8604f23d86762afe26b66c884))
* **internal/librarian/nodejs:** implement README generation without partials ([#6488](https://github.com/googleapis/librarian/issues/6488)) ([44e6954](https://github.com/googleapis/librarian/commit/44e69540b74ad4f8b8dd212e0d97952d1af6814d))
* **internal/postprocessing:** implement Java method deprecation ([#6497](https://github.com/googleapis/librarian/issues/6497)) ([289a385](https://github.com/googleapis/librarian/commit/289a385ffb83092022fa8c98ec36bd90f4883dd7)), closes [#6298](https://github.com/googleapis/librarian/issues/6298)
* **internal/postprocessing:** implement Java method duplication ([#6484](https://github.com/googleapis/librarian/issues/6484)) ([0c5959c](https://github.com/googleapis/librarian/commit/0c5959c38e5c50805a7bd463c29a0351eb2e134c)), closes [#6298](https://github.com/googleapis/librarian/issues/6298)
* **nodejs:** support per-API version mixin configuration([#6462](https://github.com/googleapis/librarian/issues/6462)) ([71cd24e](https://github.com/googleapis/librarian/commit/71cd24eed5cc7bd8ac35493c597a493b3081e36d))
* **postprocessing:** implement Java method deletion ([#6436](https://github.com/googleapis/librarian/issues/6436)) ([820646f](https://github.com/googleapis/librarian/commit/820646f3db936c15e4efb8a7998fdc20201d70a2)), closes [#6298](https://github.com/googleapis/librarian/issues/6298)
* **sidekick/rust:** add condition to include `google-cloud-lro` as dependency ([#6503](https://github.com/googleapis/librarian/issues/6503)) ([7a89172](https://github.com/googleapis/librarian/commit/7a891726ea1062afa3641a40732948ca3800d199))
* **sidekick/rust:** bigquery query metadata ([#6407](https://github.com/googleapis/librarian/issues/6407)) ([6989ebc](https://github.com/googleapis/librarian/commit/6989ebcebf4cd2a04c36db7fcd544e8c464105b1))
* **sidekick/swift:** `bytes` for discovery docs ([#6433](https://github.com/googleapis/librarian/issues/6433)) ([d20f64c](https://github.com/googleapis/librarian/commit/d20f64c48ee852854344361eccaa60e5c76e9c58))
* **sidekick/swift:** generate method signature overloads ([#6473](https://github.com/googleapis/librarian/issues/6473)) ([27a72be](https://github.com/googleapis/librarian/commit/27a72beb520feb5d7c04701e967a3454f1367b39))
* **sidekick/swift:** qualified names for requests ([#6506](https://github.com/googleapis/librarian/issues/6506)) ([9489715](https://github.com/googleapis/librarian/commit/9489715246601f6f39268afbd4e4ad68240997b4))
* **sidekick:** parse method signatures ([#6451](https://github.com/googleapis/librarian/issues/6451)) ([7a433e7](https://github.com/googleapis/librarian/commit/7a433e71b701feda02bcf63e78624dcd08c5eb27))
* **sidekick:** parse method signatures ([#6461](https://github.com/googleapis/librarian/issues/6461)) ([16aa2e6](https://github.com/googleapis/librarian/commit/16aa2e6b1d00b63374d8571a0ba3e613b3768b28))


### Bug Fixes

* **internal/librarian/nodejs:** correct product doc link in readme template ([#6519](https://github.com/googleapis/librarian/issues/6519)) ([9cd8ee9](https://github.com/googleapis/librarian/commit/9cd8ee95b5be29f702dad03801c006e438448aa4)), closes [#6442](https://github.com/googleapis/librarian/issues/6442)
* **internal/librarian/nodejs:** path leak during generate_readme ([#6470](https://github.com/googleapis/librarian/issues/6470)) ([d3e7c16](https://github.com/googleapis/librarian/commit/d3e7c169c3e028720cd8d3c1369972bc376d2ede))
* **internal/postprocessing:** support deleting multiple methods and extract boundary finder ([#6471](https://github.com/googleapis/librarian/issues/6471)) ([20442d8](https://github.com/googleapis/librarian/commit/20442d805274eec9e1ab3362ad4586f3afe0957c)), closes [#6298](https://github.com/googleapis/librarian/issues/6298)
* **librarian:** print errors on failure ([#6458](https://github.com/googleapis/librarian/issues/6458)) ([37e4f91](https://github.com/googleapis/librarian/commit/37e4f915221045cba9e26f78c4e036d8d08076ed))
* **sidekick/rust:** disable docs/clippy warning for BQ generated files ([#6498](https://github.com/googleapis/librarian/issues/6498)) ([0a6a4d8](https://github.com/googleapis/librarian/commit/0a6a4d8f95b552a52d2d637d6db5f95499e5a9d8))
* **sidekick/rust:** use struct initializer for QueryMetadata ([#6504](https://github.com/googleapis/librarian/issues/6504)) ([2bdb3b5](https://github.com/googleapis/librarian/commit/2bdb3b5f262bad05ce2a569828f06b9445ab78bd))
* **sidekick/swift:** UrlSafe requires custom serialization ([#6522](https://github.com/googleapis/librarian/issues/6522)) ([09c74f6](https://github.com/googleapis/librarian/commit/09c74f696003106ccdfc104e8436b297a657b7bb))
* **surfer:** print errors on failure ([#6465](https://github.com/googleapis/librarian/issues/6465)) ([d91bf4c](https://github.com/googleapis/librarian/commit/d91bf4c4c6895fe7401cdea02fe0f2c64fb286d8))

## [0.21.0](https://github.com/googleapis/librarian/compare/v0.20.0...v0.21.0) (2026-06-16)


### Features

* **internal/librarian/java:** source google-cloud-pom-parent in pom.xml templates ([#6432](https://github.com/googleapis/librarian/issues/6432)) ([c5718f4](https://github.com/googleapis/librarian/commit/c5718f4cba6bc602a4e2a35eca12e36083ba160c))
* **internal/librarian/java:** support alternate license header files ([#6311](https://github.com/googleapis/librarian/issues/6311)) ([e7222b1](https://github.com/googleapis/librarian/commit/e7222b17a11166851d0024227a93338623398014))
* **internal/librarian/nodejs:** add client_documentation_override to migrate ([#6310](https://github.com/googleapis/librarian/issues/6310)) ([cb8b040](https://github.com/googleapis/librarian/commit/cb8b040feda1f558b7c8284d679d2961aeaea814))
* **internal/librarian/python:** update gapic-generator to 1.35.0 ([#6427](https://github.com/googleapis/librarian/issues/6427)) ([c3a780e](https://github.com/googleapis/librarian/commit/c3a780e6f2c56b92f5882e43562e477608c071c8))
* **internal/librarian:** enable structured logging with slog ([#6363](https://github.com/googleapis/librarian/issues/6363)) ([458a738](https://github.com/googleapis/librarian/commit/458a738d51be0d1b85af70b8b2539d7c690f15c6)), closes [#6338](https://github.com/googleapis/librarian/issues/6338)
* **internal/postprocessing:** add copyFile function ([#6364](https://github.com/googleapis/librarian/issues/6364)) ([8aa57f0](https://github.com/googleapis/librarian/commit/8aa57f091c7b0952256f3679b34fab96d810b5c2)), closes [#6295](https://github.com/googleapis/librarian/issues/6295)
* **internal/postprocessing:** add removeFile function ([#6371](https://github.com/googleapis/librarian/issues/6371)) ([9e471eb](https://github.com/googleapis/librarian/commit/9e471eb6cfe6a60b1bd29e828d02bc2420b25b52)), closes [#6296](https://github.com/googleapis/librarian/issues/6296)
* **internal/postprocessing:** add replace and replaceRegex functions ([#6412](https://github.com/googleapis/librarian/issues/6412)) ([ece3aff](https://github.com/googleapis/librarian/commit/ece3aff3c68db01838314682e50d044ae1bb5329)), closes [#6297](https://github.com/googleapis/librarian/issues/6297)
* **librarian:** sync to release-please in add command ([#6346](https://github.com/googleapis/librarian/issues/6346)) ([f1103ae](https://github.com/googleapis/librarian/commit/f1103aea8d3b31a3de8e85d3f2e639ecf9acc9c8))
* **sidekick/rust:** add `gcp.resource.destination.id` and fix incorrect `gcp.longrunning.done` status in lro traces ([#6275](https://github.com/googleapis/librarian/issues/6275)) ([0648f55](https://github.com/googleapis/librarian/commit/0648f55b408e17c1c9daa19155d10ffd74222837))
* **sidekick/swift:** improve snippet body ([#6434](https://github.com/googleapis/librarian/issues/6434)) ([dcb6e6c](https://github.com/googleapis/librarian/commit/dcb6e6c0f73765cff8092cf41186ba0078ea413b))
* **sidekick/swift:** LRO snippets ([#6431](https://github.com/googleapis/librarian/issues/6431)) ([be95a09](https://github.com/googleapis/librarian/commit/be95a098262f83db28fa21ff0ec4ddf002afc649))


### Bug Fixes

* **.github/workflows:** fix outdated Java tools path in integration job ([#6372](https://github.com/googleapis/librarian/issues/6372)) ([72a5447](https://github.com/googleapis/librarian/commit/72a54479bae11e516ff0e5646f4a9ae3058bcb61))
* **golang:** fix onboarding versionless paths ([#6435](https://github.com/googleapis/librarian/issues/6435)) ([acd1c2b](https://github.com/googleapis/librarian/commit/acd1c2b6abbbac6e589acf2470927469a933b7e9))
* **internal/postprocessing:** return error for missing files in RemoveFile ([#6408](https://github.com/googleapis/librarian/issues/6408)) ([4a0e81b](https://github.com/googleapis/librarian/commit/4a0e81b040e598cb34896284ed016a6514335e2f))
* **librarian/internal/java:** preserve released_version for non-snapshot versions during tidy ([#6426](https://github.com/googleapis/librarian/issues/6426)) ([034374c](https://github.com/googleapis/librarian/commit/034374c2d0a37a62ee7c01e541ab8d555b3c9dcc))
* **sdk.yaml:** enable java sql v1beta4 dual transport ([#6437](https://github.com/googleapis/librarian/issues/6437)) ([ac320d3](https://github.com/googleapis/librarian/commit/ac320d388211ebc3c7387cad2b0fae590765e4c9))
* **sidekick/rust:** add clippy allow for BigQuery request methods ([#6373](https://github.com/googleapis/librarian/issues/6373)) ([cc804c9](https://github.com/googleapis/librarian/commit/cc804c95a750189ce065d745a379009f2de06c1a))

## [0.20.0](https://github.com/googleapis/librarian/compare/v0.19.0...v0.20.0) (2026-06-10)


### Features

* **nodejs:** add a DefaultVersion field to NodeJSPackage ([#6358](https://github.com/googleapis/librarian/issues/6358)) ([af3218f](https://github.com/googleapis/librarian/commit/af3218f8324be8bfaa0cff33afeea1c45d45a006))
* **sidekick/rust:** add bigquery code gen ([#6322](https://github.com/googleapis/librarian/issues/6322)) ([a7846f5](https://github.com/googleapis/librarian/commit/a7846f501eb2cece5813a13d600f69ae4d6e9897))
* **sidekick/swift:** non-string maps ([#6361](https://github.com/googleapis/librarian/issues/6361)) ([2b6d7e4](https://github.com/googleapis/librarian/commit/2b6d7e41f3db63a4be55f6a31e201c07edfc0b0b))
* **sidekick/swift:** support discovery-based modules ([#6351](https://github.com/googleapis/librarian/issues/6351)) ([09ef5cf](https://github.com/googleapis/librarian/commit/09ef5cf830158866b83c2eedcd2204dd6cdbe230))

## [0.19.0](https://github.com/googleapis/librarian/compare/v0.18.0...v0.19.0) (2026-06-09)


### Features

* **nodejs:** update tools for nodejs ([#6348](https://github.com/googleapis/librarian/issues/6348)) ([fdc4f18](https://github.com/googleapis/librarian/commit/fdc4f185c3a681c77128b5223403c9187e81036c))

## [0.18.0](https://github.com/googleapis/librarian/compare/v0.17.0...v0.18.0) (2026-06-09)


### Features

* **nodejs:** support client_documentation and client_documentation_override ([#6293](https://github.com/googleapis/librarian/issues/6293)) ([13919cc](https://github.com/googleapis/librarian/commit/13919ccd69ee04178476fe8c956e0de6c7dcc4d7))

## [0.17.0](https://github.com/googleapis/librarian/compare/v0.16.0...v0.17.0) (2026-06-09)


### Features

* **internal/cache:** add `BinDirectory` and `LIBRARIAN_BIN` override ([#6315](https://github.com/googleapis/librarian/issues/6315)) ([ac43e52](https://github.com/googleapis/librarian/commit/ac43e52b3a539e9ad574680fcc9ce88ab51d1728)), closes [#5850](https://github.com/googleapis/librarian/issues/5850) [#6199](https://github.com/googleapis/librarian/issues/6199)
* **librarian:** add `Discovery` field to Swift config ([#6320](https://github.com/googleapis/librarian/issues/6320)) ([2ee0a36](https://github.com/googleapis/librarian/commit/2ee0a363dbffd1c4d85ff70ac319577c0d45d0bf))
* **nodejs:** update gapic generator to v4.12.0 ([#6341](https://github.com/googleapis/librarian/issues/6341)) ([fae4158](https://github.com/googleapis/librarian/commit/fae4158f416fc2e6439aeb8b034199949942c9f5))
* **sidekick/rust:** use consolidated `LroRecorder` in tracing decorator ([#6259](https://github.com/googleapis/librarian/issues/6259)) ([0d318a9](https://github.com/googleapis/librarian/commit/0d318a96a131beb3f207654ff3dbb2de35cd95fb))
* **sidekick/swift:** generate `with` helper ([#6309](https://github.com/googleapis/librarian/issues/6309)) ([36d2aa1](https://github.com/googleapis/librarian/commit/36d2aa1217775c6d1a1df037c6e5cac9152a0831))
* **sidekick/swift:** map-based pagination ([#6268](https://github.com/googleapis/librarian/issues/6268)) ([082e996](https://github.com/googleapis/librarian/commit/082e996d1704bf9e4700441286d4834c83f97de7))


### Bug Fixes

* **internal/command:** look up executables in custom path environments ([#6273](https://github.com/googleapis/librarian/issues/6273)) ([7278ace](https://github.com/googleapis/librarian/commit/7278ace00162537372103588249295bde052c0e3)), closes [#6271](https://github.com/googleapis/librarian/issues/6271)
* **internal/fetch:** add support for symlink extraction ([#6321](https://github.com/googleapis/librarian/issues/6321)) ([7fa61e4](https://github.com/googleapis/librarian/commit/7fa61e4fad59c2833b0ae59b44f10240dd991ddf)), closes [#6313](https://github.com/googleapis/librarian/issues/6313)
* **internal/librarian/java:** allow omitting ReleasedVersion with fill and tidy ([#6274](https://github.com/googleapis/librarian/issues/6274)) ([9552dcd](https://github.com/googleapis/librarian/commit/9552dcdce156e4b4f24ab638eff01bcf69ce17d2)), closes [#6244](https://github.com/googleapis/librarian/issues/6244)
* **internal/librarian:** disable API path derive for Java ([#6287](https://github.com/googleapis/librarian/issues/6287)) ([bb3119f](https://github.com/googleapis/librarian/commit/bb3119f5a38464f912767222b188f829df4e8380))
* **librarian/internal/java:** explicitly list released_version as config ([5917f20](https://github.com/googleapis/librarian/commit/5917f20190fa9b3b8fd1af4ee5fc14eacd71c326))
* **librarian/swift:** configuration fields ([#6316](https://github.com/googleapis/librarian/issues/6316)) ([a1bd1c2](https://github.com/googleapis/librarian/commit/a1bd1c24eba7b3c073c9722d8041bf56b341d163))
* **nodejs:** manually create symlinks during librarian install ([#6314](https://github.com/googleapis/librarian/issues/6314)) ([bbdc773](https://github.com/googleapis/librarian/commit/bbdc773fa3eac516063c7ef72c2f5815275d6364)), closes [#6312](https://github.com/googleapis/librarian/issues/6312)
* **nodejs:** remove google/cloud/common_resources.proto after generation ([#6333](https://github.com/googleapis/librarian/issues/6333)) ([6a9e325](https://github.com/googleapis/librarian/commit/6a9e32542bdde60b27072977eb1a1d043d06fedf)), closes [#6024](https://github.com/googleapis/librarian/issues/6024)
* **python:** avoid adding to existing core lib ([#6324](https://github.com/googleapis/librarian/issues/6324)) ([9ebe312](https://github.com/googleapis/librarian/commit/9ebe31201f8d56fc1d916b6783306e6920f38d85))
* **sidekick/rust:** fix tracing template generation for discovery-based LROs ([#6258](https://github.com/googleapis/librarian/issues/6258)) ([33ef923](https://github.com/googleapis/librarian/commit/33ef923912bbf016b85eb32f00e7e09a852ddf59))
* **sidekick/swift:** warnings in snippets ([#6284](https://github.com/googleapis/librarian/issues/6284)) ([23bfa8d](https://github.com/googleapis/librarian/commit/23bfa8d0e9d6f5224527003ab9a1dbdadb37b25b))
