# Changelog

## [2.5.0](https://github.com/rudderlabs/rudder-iac/compare/v2.4.0...v2.5.0) (2026-12-25)


### Features

* **cli:** add experimental graph command (DEX-1165) ([#1132](https://github.com/rudderlabs/rudder-iac/issues/1132)) ([0447c85](https://github.com/rudderlabs/rudder-iac/commit/0447c85f71fafd9e862438d3cbc31f6e68d44c16))
* **telemetry:** report interface, failure class and rule ids ([#1131](https://github.com/rudderlabs/rudder-iac/issues/1131)) ([83ec80d](https://github.com/rudderlabs/rudder-iac/commit/83ec80d717d6e5372175591fd8f0b16a76cec751))


### Bug Fixes

* **telemetry:** keep validation errors comparable and rule ids private ([#1134](https://github.com/rudderlabs/rudder-iac/issues/1134)) ([7713234](https://github.com/rudderlabs/rudder-iac/commit/7713234a7a09f25418afd47973ca6a170dfb167b))

## [2.4.0](https://github.com/rudderlabs/rudder-iac/compare/v2.3.0...v2.4.0) (2026-12-23)


### Features

* **cli:** list and view rETL connection sync runs (DEX-922) ([#896](https://github.com/rudderlabs/rudder-iac/issues/896)) ([3ea7ffc](https://github.com/rudderlabs/rudder-iac/commit/3ea7ffc96ea603a0b18c5585191680e60e6e4eab))
* **cli:** list rETL connections and every rETL source kind (DEX-920) ([#892](https://github.com/rudderlabs/rudder-iac/issues/892)) ([37eb767](https://github.com/rudderlabs/rudder-iac/commit/37eb7676004c8faf02b9be2071651fc59f581ab6))
* **cli:** start and stop a rETL connection sync (DEX-921) ([#895](https://github.com/rudderlabs/rudder-iac/issues/895)) ([c165a4b](https://github.com/rudderlabs/rudder-iac/commit/c165a4b7a08d1f8b466e70e997531506e7f93fff))
* **cli:** view one rETL source, account or connection (DEX-924) ([#897](https://github.com/rudderlabs/rudder-iac/issues/897)) ([5b207cc](https://github.com/rudderlabs/rudder-iac/commit/5b207ccc109cc5ab1e3669bc35935aef6233b224))
* **destination:** mark customerio_audience as verified ([#1129](https://github.com/rudderlabs/rudder-iac/issues/1129)) ([2904cd2](https://github.com/rudderlabs/rudder-iac/commit/2904cd2aadb4035295d9573657c4d0737acf40c9))


### Bug Fixes

* **ci:** disable Go cache on e2e job (SEC-1507) ([#1128](https://github.com/rudderlabs/rudder-iac/issues/1128)) ([02a4fdc](https://github.com/rudderlabs/rudder-iac/commit/02a4fdca07a04b46551642c1cd5fed0ee18d4fbb))
* **retl:** reject preview --limit outside 1 to 100 (DEX-929) ([#902](https://github.com/rudderlabs/rudder-iac/issues/902)) ([1a1afb9](https://github.com/rudderlabs/rudder-iac/commit/1a1afb9e102da4f53058399fee5b1fa144ec9222))
* **retl:** stop re-planning a default membership_history after an import ([#1130](https://github.com/rudderlabs/rudder-iac/issues/1130)) ([595e862](https://github.com/rudderlabs/rudder-iac/commit/595e862cc008390a47d7ec49dfbe39efcd125289))

## [2.3.0](https://github.com/rudderlabs/rudder-iac/compare/v2.2.0...v2.3.0) (2026-12-22)


### Features

* **telemetry:** send the session id to the API and enforce the never-send list (CFD-180, DEX-907) ([#1115](https://github.com/rudderlabs/rudder-iac/issues/1115)) ([60bdc64](https://github.com/rudderlabs/rudder-iac/commit/60bdc6450ae1f03dec618a8967a3c0fa4a4ab0c4))


### Bug Fixes

* **tests:** use a zone ID for the Qualtrics e2e project ID (DEX-1335) ([#1118](https://github.com/rudderlabs/rudder-iac/issues/1118)) ([116c711](https://github.com/rudderlabs/rudder-iac/commit/116c71128c0362e65296cd983d1997a7f964e13a))
* **typer:** escape plan text in generated comments, names and literals (DAW-4115) ([#1120](https://github.com/rudderlabs/rudder-iac/issues/1120)) ([57a604a](https://github.com/rudderlabs/rudder-iac/commit/57a604a71ea53ac7c6ae8e7bdb81dab60fc846a6))

## [2.2.0](https://github.com/rudderlabs/rudder-iac/compare/v2.1.0...v2.2.0) (2026-12-19)


### Features

* **destination:** customerio_audience version 2 with a linked account (DEX-1329) ([#1117](https://github.com/rudderlabs/rudder-iac/issues/1117)) ([4d4ea3a](https://github.com/rudderlabs/rudder-iac/commit/4d4ea3a4fa390c7bdf1c276782bfc00176f1be8c))
* **retl:** manage Customer.io rETL connections (DEX-1316) ([#1111](https://github.com/rudderlabs/rudder-iac/issues/1111)) ([8f15bd8](https://github.com/rudderlabs/rudder-iac/commit/8f15bd81d0a8c993fda520a3f554b246f90a2d3f))


### Miscellaneous

* **ci:** align Dependabot config and PR workflow gates ([#1097](https://github.com/rudderlabs/rudder-iac/issues/1097)) ([b5c4031](https://github.com/rudderlabs/rudder-iac/commit/b5c4031e71aa1c3abbcc26a203e17ca49ca69f68))
* **deps:** bump golang.org/x/crypto from 0.46.0 to 0.52.0 ([#1078](https://github.com/rudderlabs/rudder-iac/issues/1078)) ([b3d8a37](https://github.com/rudderlabs/rudder-iac/commit/b3d8a37bf8c03429f8153d70d3c0c6d6ae13a28b))
* **deps:** bump the npm_and_yarn group across 1 directory with 2 updates ([#1080](https://github.com/rudderlabs/rudder-iac/issues/1080)) ([09b0450](https://github.com/rudderlabs/rudder-iac/commit/09b045062393c593e2c1092e872152dc6a2254a7))
* **deps:** bump the pip-deps group in /cli/tests/e2e-sdk with 5 updates ([#1102](https://github.com/rudderlabs/rudder-iac/issues/1102)) ([ccb05cf](https://github.com/rudderlabs/rudder-iac/commit/ccb05cffa7401fa3f11ede01dbaf930ba99975f4))

## [2.1.0](https://github.com/rudderlabs/rudder-iac/compare/v2.0.0...v2.1.0) (2026-12-15)


### Features

* **apply:** render the plan and results as JSON ([#880](https://github.com/rudderlabs/rudder-iac/issues/880)) ([729758d](https://github.com/rudderlabs/rudder-iac/commit/729758d78fd84b288d446a72ed8f632eba3b6cc0))
* **cli:** classify failures with distinct exit codes ([#881](https://github.com/rudderlabs/rudder-iac/issues/881)) ([3ac55df](https://github.com/rudderlabs/rudder-iac/commit/3ac55df99625ca2adcfb03574d4ade32fc9afea2))
* **cli:** include writeKey in event-stream-sources list ([#1087](https://github.com/rudderlabs/rudder-iac/issues/1087)) ([603203a](https://github.com/rudderlabs/rudder-iac/commit/603203a742e5db8c99bb4bcf7ece2e1a15b17d1f))
* **cli:** make sources listen generally available ([#1092](https://github.com/rudderlabs/rudder-iac/issues/1092)) ([adc0149](https://github.com/rudderlabs/rudder-iac/commit/adc0149c0826deb1cff73a2b30753068399f88c0))
* **datacatalog:** reject variant properties that conflict with base properties ([#1082](https://github.com/rudderlabs/rudder-iac/issues/1082)) ([e8d2fac](https://github.com/rudderlabs/rudder-iac/commit/e8d2faced2d11d4d31a5faa0c4db452b83cbfdf1))
* **devlisten:** add --out FILE and stop on a failed event write ([#984](https://github.com/rudderlabs/rudder-iac/issues/984)) ([46e0883](https://github.com/rudderlabs/rudder-iac/commit/46e0883f34877411310c8dc051e0a3dd6ad844e0))
* **telemetry:** add session_id and project_id to command events ([#1055](https://github.com/rudderlabs/rudder-iac/issues/1055)) ([66e203f](https://github.com/rudderlabs/rudder-iac/commit/66e203f951228f4d224ae134051cf696c80344cb))


### Bug Fixes

* **cli:** name auth login --with-token in the logged-out error ([#1088](https://github.com/rudderlabs/rudder-iac/issues/1088)) ([0722451](https://github.com/rudderlabs/rudder-iac/commit/0722451cdb9c674ec5bb309b3e62ffd9d0593d33))
* **datacatalog:** warn instead of failing on an optional variant discriminator ([#1082](https://github.com/rudderlabs/rudder-iac/issues/1082)) ([e8d2fac](https://github.com/rudderlabs/rudder-iac/commit/e8d2faced2d11d4d31a5faa0c4db452b83cbfdf1))
* **destination:** model Google Pub/Sub auth_method and workload identity keys ([#1086](https://github.com/rudderlabs/rudder-iac/issues/1086)) ([9e1962a](https://github.com/rudderlabs/rudder-iac/commit/9e1962a9a4d1c4ebde68ac276c78e032098092b5))
* **devlisten:** fail a read that lost requests ([#980](https://github.com/rudderlabs/rudder-iac/issues/980)) ([17689e8](https://github.com/rudderlabs/rudder-iac/commit/17689e8f8482ba24f7896f7322cab967ffc088b0))
* **devlisten:** show nested and duplicate fields as filters read them, and list every event type ([#986](https://github.com/rudderlabs/rudder-iac/issues/986)) ([66e842b](https://github.com/rudderlabs/rudder-iac/commit/66e842b831f8e66871771611bdf264a61ace530b))
* **lister:** print the table instead of failing without a terminal ([#1057](https://github.com/rudderlabs/rudder-iac/issues/1057)) ([e48afcf](https://github.com/rudderlabs/rudder-iac/commit/e48afcf3359de1b030054955e593cd26910ef542))
* **typer:** say an event naming a missing tracking plan version is validated against the latest version ([#1070](https://github.com/rudderlabs/rudder-iac/issues/1070)) ([8ac8fb4](https://github.com/rudderlabs/rudder-iac/commit/8ac8fb41c61c52b756d0edced5a512b9d87ab8f9))


### Miscellaneous

* **ci:** skip the image build and live e2e on Dependabot PRs ([#1075](https://github.com/rudderlabs/rudder-iac/issues/1075)) ([dff3796](https://github.com/rudderlabs/rudder-iac/commit/dff379670973bf41854793e2fa3ef7fca319b6b8))
* **e2e:** pin the import preview's HTTP seed to version 1 ([#1081](https://github.com/rudderlabs/rudder-iac/issues/1081)) ([218d913](https://github.com/rudderlabs/rudder-iac/commit/218d913ffcffa82a353f7f36d92b8de25a6c7289))
* **e2e:** refuse to run the live suite against a production workspace ([#1083](https://github.com/rudderlabs/rudder-iac/issues/1083)) ([112b22b](https://github.com/rudderlabs/rudder-iac/commit/112b22b0c8e524927265d1bbaea84eec24f63098))
* report one sources listen e2e check on every PR (DEX-1265) ([#1090](https://github.com/rudderlabs/rudder-iac/issues/1090)) ([9a96c1b](https://github.com/rudderlabs/rudder-iac/commit/9a96c1ba5a90b5b08c621da55e77b29bd3320618))

## [2.0.0](https://github.com/rudderlabs/rudder-iac/compare/v1.4.0...v2.0.0) (2026-12-04)


### ⚠ BREAKING CHANGES

* **datacatalog:** validate and apply fail on any variant whose discriminator is not marked required: true. Set required: true on the discriminator property in the event rule or custom type. See BREAKING_CHANGES.md.

### Features

* **auth:** make browser login the default for auth login ([#1074](https://github.com/rudderlabs/rudder-iac/issues/1074)) ([9c65197](https://github.com/rudderlabs/rudder-iac/commit/9c65197aefbdea1c50270fe2b093ab7b8069a0c9))
* **auth:** sign in through the browser with PKCE ([#1069](https://github.com/rudderlabs/rudder-iac/issues/1069)) ([88e49ad](https://github.com/rudderlabs/rudder-iac/commit/88e49ad9a1a6a4067c4a65814676df85747e5933))
* **cli:** discover regional API URL from workspace ([#1031](https://github.com/rudderlabs/rudder-iac/issues/1031)) ([2c25e23](https://github.com/rudderlabs/rudder-iac/commit/2c25e230a5f3fb5ce4dc41d322a38e85dc81a347))
* **cli:** record and show the browser login token's expiry ([#1073](https://github.com/rudderlabs/rudder-iac/issues/1073)) ([318ac5a](https://github.com/rudderlabs/rudder-iac/commit/318ac5aa8b787b48b5141e4bbab6025005a6e00b))
* **datacatalog:** accept multiple variants per event rule and custom type [DEX-1185] ([#1065](https://github.com/rudderlabs/rudder-iac/issues/1065)) ([fc91e9e](https://github.com/rudderlabs/rudder-iac/commit/fc91e9e0e8c428ad5436f2946e746e183dde2612))
* **typer:** accept tracking plan ID and version as Swift RudderTyperAnalytics init arguments ([#1062](https://github.com/rudderlabs/rudder-iac/issues/1062)) ([816a3ce](https://github.com/rudderlabs/rudder-iac/commit/816a3cea733b6c851d5ab9b169bda160b49ca0cd))
* **typer:** add --strict to typer generate so skipped events fail the run ([#1063](https://github.com/rudderlabs/rudder-iac/issues/1063)) ([80d5093](https://github.com/rudderlabs/rudder-iac/commit/80d5093905fb51ecec3cc4e3d15d62d85afa1bbe))


### Bug Fixes

* **cli:** harden the browser login against the STRIDE findings ([#1071](https://github.com/rudderlabs/rudder-iac/issues/1071)) ([21a1846](https://github.com/rudderlabs/rudder-iac/commit/21a18469e8f14ec1f178b46f0da1ecd4a3c784ab))
* **datacatalog:** reject a variant discriminator that is not required [DEX-1187] ([#1064](https://github.com/rudderlabs/rudder-iac/issues/1064)) ([572901e](https://github.com/rudderlabs/rudder-iac/commit/572901ec622c136288de227fd71ea7b5e4a8da40))
* **telemetry:** honour DO_NOT_TRACK, send nothing without a write key, state what is collected ([#1059](https://github.com/rudderlabs/rudder-iac/issues/1059)) ([23d95ad](https://github.com/rudderlabs/rudder-iac/commit/23d95ad65a209a1cd2cfdbc8599488ee145d389b))


### Miscellaneous

* **ci:** bump step-security/harden-runner to 2.23.0 ([#1068](https://github.com/rudderlabs/rudder-iac/issues/1068)) ([ef2d128](https://github.com/rudderlabs/rudder-iac/commit/ef2d1284bdee7fbc64bd060b08dbb7e410b36a7a))
* **cli:** redeem the sign-in code at the configured API host ([#1072](https://github.com/rudderlabs/rudder-iac/issues/1072)) ([b1782c8](https://github.com/rudderlabs/rudder-iac/commit/b1782c8796819147b49de28496d470efdc975fba))

## [1.4.0](https://github.com/rudderlabs/rudder-iac/compare/v1.3.0...v1.4.0) (2026-11-23)


### Features

* **accounts:** adopt OAuth integration accounts and reference them from destinations ([#1042](https://github.com/rudderlabs/rudder-iac/issues/1042)) ([331a643](https://github.com/rudderlabs/rudder-iac/commit/331a64300753cd5d88a275b620f4e1562fb6c85f))
* **accounts:** create and re-authorize OAuth accounts through a browser handoff ([#1043](https://github.com/rudderlabs/rudder-iac/issues/1043)) ([1feb9d1](https://github.com/rudderlabs/rudder-iac/commit/1feb9d11c57046c3e851e949bd6b3cc4e4133362))
* **retl:** accept maxcompute in SQL model and table source specs ([#1048](https://github.com/rudderlabs/rudder-iac/issues/1048)) ([5c71996](https://github.com/rudderlabs/rudder-iac/commit/5c7199657983cc324012e596a896be2463c8745f))
* **telemetry:** name the coding agent and tie command events to a workspace ([#1054](https://github.com/rudderlabs/rudder-iac/issues/1054)) ([eb563e3](https://github.com/rudderlabs/rudder-iac/commit/eb563e33d5c2b0155aa42df42a5e1084473855a9))
* **typer:** add Go generator skeleton with track events ([#945](https://github.com/rudderlabs/rudder-iac/issues/945)) ([cbc4f13](https://github.com/rudderlabs/rudder-iac/commit/cbc4f134da98c4e26838ec38f1a6106fc868d55d))
* **typer:** add Go serialization runtime with deep-copy snapshots, nil rules and synchronous errors ([#946](https://github.com/rudderlabs/rudder-iac/issues/946)) ([0563f55](https://github.com/rudderlabs/rudder-iac/commit/0563f5516d12e4eac88d8a64318465fae7ee338b))
* **typer:** generate Go custom types and hoisted nested objects ([#965](https://github.com/rudderlabs/rudder-iac/issues/965)) ([5330726](https://github.com/rudderlabs/rudder-iac/commit/533072668565799f43bdaf1e9ef85306005e71af))
* **typer:** generate Go enums as defined types with constants, Values and IsValid ([#964](https://github.com/rudderlabs/rudder-iac/issues/964)) ([785f702](https://github.com/rudderlabs/rudder-iac/commit/785f7026e3f222556b5af16520faff3a09994ee7))
* **typer:** generate Go identify, group, page and screen events with WithCategory ([#969](https://github.com/rudderlabs/rudder-iac/issues/969)) ([8f29c9b](https://github.com/rudderlabs/rudder-iac/commit/8f29c9bb10500e175a3fa5ae5f83af07e981e5a9))
* **typer:** generate Go multi-type unions, Nullable, Null and typed arrays ([#957](https://github.com/rudderlabs/rudder-iac/issues/957)) ([4c03659](https://github.com/rudderlabs/rudder-iac/commit/4c03659a4700ab5a244f48184e0a26d25595f96c))
* **typer:** generate Go variants as sealed interfaces with case, Absent and Default structs ([#967](https://github.com/rudderlabs/rudder-iac/issues/967)) ([1ad8eb2](https://github.com/rudderlabs/rudder-iac/commit/1ad8eb2455d3ac577d99674001dba65e5ac9eb6e))


### Bug Fixes

* **ci:** stop reporting an evicted e2e job as a test failure ([#873](https://github.com/rudderlabs/rudder-iac/issues/873)) ([ce8ea09](https://github.com/rudderlabs/rudder-iac/commit/ce8ea093b6e65643feabedcb6e0abc712b2af9e5))
* **devlisten:** start the summary wait clock before the timeout ([#992](https://github.com/rudderlabs/rudder-iac/issues/992)) ([3a92c14](https://github.com/rudderlabs/rudder-iac/commit/3a92c14a595ab11c10ca30ad6ad39e9ca827981e))
* **telemetry:** name the CI service when the workflow does not set it ([#996](https://github.com/rudderlabs/rudder-iac/issues/996)) ([77838e0](https://github.com/rudderlabs/rudder-iac/commit/77838e0c7feabb93642031928efa05abf55d5ea7))


### Miscellaneous

* **accounts:** run TestAccountsImportWorkspace in the e2e lane ([#923](https://github.com/rudderlabs/rudder-iac/issues/923)) ([b676c43](https://github.com/rudderlabs/rudder-iac/commit/b676c437fb449b5f751db7f8582efb96261c7aae))
* **typer:** add core track and serialization validator coverage ([#956](https://github.com/rudderlabs/rudder-iac/issues/956)) ([d4f004f](https://github.com/rudderlabs/rudder-iac/commit/d4f004f582b34cae19a5e52d11869b5802ca3f8c))
* **typer:** add Go type-system validator coverage for unions, nullables, enums, custom types and nested objects ([#966](https://github.com/rudderlabs/rudder-iac/issues/966)) ([9ac72ef](https://github.com/rudderlabs/rudder-iac/commit/9ac72efc04d003e3a82f1cb7d6c68b3fdeb8ba7a))
* **typer:** add Go validator module with a track smoke test ([#947](https://github.com/rudderlabs/rudder-iac/issues/947)) ([81f2666](https://github.com/rudderlabs/rudder-iac/commit/81f2666e2a32a7e583447e215254b3b71b23a8b5))
* **typer:** add Go validator workflow ([#948](https://github.com/rudderlabs/rudder-iac/issues/948)) ([e9adf20](https://github.com/rudderlabs/rudder-iac/commit/e9adf2082305ed0ee703bca3d25e27ef9112826d))
* **typer:** cover Go identify, group, page and screen on the wire ([#970](https://github.com/rudderlabs/rudder-iac/issues/970)) ([fa0861b](https://github.com/rudderlabs/rudder-iac/commit/fa0861bbbf99155e61d8cd56c22a64a275f4a5ec))
* **typer:** pin Go variant cases, Defaults, nil shapes and open branches on the wire ([#968](https://github.com/rudderlabs/rudder-iac/issues/968)) ([dfd34de](https://github.com/rudderlabs/rudder-iac/commit/dfd34dec926b113c4e919d7651209056d20b9102))
* **typer:** walk the Go Validation Checklist and Parity Matrix and add the rows it found missing ([#972](https://github.com/rudderlabs/rudder-iac/issues/972)) ([65aa8ea](https://github.com/rudderlabs/rudder-iac/commit/65aa8eaa0bc290b5798d8d8d9d61fc76122242d9))

## [1.3.0](https://github.com/rudderlabs/rudder-iac/compare/v1.2.0...v1.3.0) (2026-11-19)


### Features

* **destination:** onboard the three customer-requested vdm-next audiences ([#1026](https://github.com/rudderlabs/rudder-iac/issues/1026)) ([903bee8](https://github.com/rudderlabs/rudder-iac/commit/903bee816e22c8b280690dee9f63294a0796e56f))
* **destination:** preview import changes, reference required secrets, imply cloud warehouse mode ([#1041](https://github.com/rudderlabs/rudder-iac/issues/1041)) ([19afcdc](https://github.com/rudderlabs/rudder-iac/commit/19afcdc50ee407af8417da30a78468e5f5d6cebf))


### Bug Fixes

* **retl:** keep constants off a PUT that must not carry them ([#1029](https://github.com/rudderlabs/rudder-iac/issues/1029)) ([827b846](https://github.com/rudderlabs/rudder-iac/commit/827b8463896668f4b2f40dac5a7595e42bd9c8fa))

## [1.2.0](https://github.com/rudderlabs/rudder-iac/compare/v1.1.0...v1.2.0) (2026-11-17)


### Features

* **typer:** add emit=common for SDK-free Kotlin multiplatform output ([#1035](https://github.com/rudderlabs/rudder-iac/issues/1035)) ([92b4ae2](https://github.com/rudderlabs/rudder-iac/commit/92b4ae2ae4633dfb36ecede6e7dac2b097d989d1))

## [1.1.0](https://github.com/rudderlabs/rudder-iac/compare/v1.0.0...v1.1.0) (2026-11-13)


### Features

* **typer:** generate from a snapshot file or a pinned tracking plan version ([#1032](https://github.com/rudderlabs/rudder-iac/issues/1032)) ([6a3436c](https://github.com/rudderlabs/rudder-iac/commit/6a3436c226dfa893a858c7e5215eab37895f4db3))


### Bug Fixes

* **client:** retry rate-limited requests and honour Retry-After ([#1033](https://github.com/rudderlabs/rudder-iac/issues/1033)) ([2b60ef5](https://github.com/rudderlabs/rudder-iac/commit/2b60ef5f0893ac1d394a8f4ff30bf6934c644d6d))
* **retl:** allow mirror sync on the visual mapper v2 flow ([#1022](https://github.com/rudderlabs/rudder-iac/issues/1022)) ([b80e73f](https://github.com/rudderlabs/rudder-iac/commit/b80e73ff936515916dcfd331a17a0fd8f4fa5bac))
* **retl:** refuse a remote sync_behaviour import cannot express ([#1027](https://github.com/rudderlabs/rudder-iac/issues/1027)) ([f02bb59](https://github.com/rudderlabs/rudder-iac/commit/f02bb59d8d9cfc782ede3dbbe460a24cdb42a4e1))


### Miscellaneous

* **ci:** move codecov-action to v7.1.1 ([#985](https://github.com/rudderlabs/rudder-iac/issues/985)) ([a5ff4ae](https://github.com/rudderlabs/rudder-iac/commit/a5ff4aee56b567b4ec2f28f1d33122f7c61ae1f1))
* **ci:** move the PR title check to check-pr-title v2.0.3 ([#1020](https://github.com/rudderlabs/rudder-iac/issues/1020)) ([de5f96c](https://github.com/rudderlabs/rudder-iac/commit/de5f96cd3466efa41e9f7c78a975d9b3903065d8))
* remove release-as now that 1.0.0 is released ([#1018](https://github.com/rudderlabs/rudder-iac/issues/1018)) ([d9f87ed](https://github.com/rudderlabs/rudder-iac/commit/d9f87edd29ebee39328016a03f3ddd6d611da46e))

## [1.0.0](https://github.com/rudderlabs/rudder-iac/compare/v0.29.1...v1.0.0) (2026-10-30)


### Features

* release 1.0.0 ([#1014](https://github.com/rudderlabs/rudder-iac/issues/1014)) ([0d5c3b2](https://github.com/rudderlabs/rudder-iac/commit/0d5c3b218e0d88f2a7f7ad3092f846ccbf1fed52))


### Miscellaneous

* release 1.0.0 and document semantic versioning ([#1015](https://github.com/rudderlabs/rudder-iac/issues/1015)) ([c0f2d3f](https://github.com/rudderlabs/rudder-iac/commit/c0f2d3f4fe0aa24fc6eee0042f5113d431bbe91a))

## [0.29.1](https://github.com/rudderlabs/rudder-iac/compare/v0.29.0...v0.29.1) (2026-10-30)


### Bug Fixes

* **destination:** refuse linking a transformation created in the same apply ([#1013](https://github.com/rudderlabs/rudder-iac/issues/1013)) ([a41fc94](https://github.com/rudderlabs/rudder-iac/commit/a41fc9498672553c664d8e040fdfe0a110b06028))
* reject enabled: false on event-stream connections ([#1010](https://github.com/rudderlabs/rudder-iac/issues/1010)) ([de7fce9](https://github.com/rudderlabs/rudder-iac/commit/de7fce9d72d9c528116db27c57c2eff13818b896))

## [0.29.0](https://github.com/rudderlabs/rudder-iac/compare/v0.28.0...v0.29.0) (2026-10-28)


### Features

* **cli:** add docs destination and docs source commands ([#989](https://github.com/rudderlabs/rudder-iac/issues/989)) ([fc40d92](https://github.com/rudderlabs/rudder-iac/commit/fc40d92387f31a9127ed907e9fe581f4b7418c28))
* **cli:** add install.sh for one-line installs from GitHub releases ([#978](https://github.com/rudderlabs/rudder-iac/issues/978)) ([bad985c](https://github.com/rudderlabs/rudder-iac/commit/bad985c4086007caa0c24efdc161a8bc4dcf38a0))
* **cli:** add rudder-cli dev listen, a local event capture server ([#936](https://github.com/rudderlabs/rudder-iac/issues/936)) ([1b927c2](https://github.com/rudderlabs/rudder-iac/commit/1b927c232d0a9aaace338a83aa560d22e254e7c1))
* **cli:** warn when a destination secret key holds a value, and mask secrets in validate output ([#990](https://github.com/rudderlabs/rudder-iac/issues/990)) ([59ea6c5](https://github.com/rudderlabs/rudder-iac/commit/59ea6c501e22e4bf64c3438e758f27a63340a6e3))
* **destination:** mark 22 destinations as verified ([#1003](https://github.com/rudderlabs/rudder-iac/issues/1003)) ([2e29584](https://github.com/rudderlabs/rudder-iac/commit/2e29584c4d67d66d1048662d4d4d32d3f1695a86))
* **devlisten:** rename to sources listen, print events on stdout, store behind --store ([#981](https://github.com/rudderlabs/rudder-iac/issues/981)) ([d8abd91](https://github.com/rudderlabs/rudder-iac/commit/d8abd910047a5cc82cd55c74fe91c43fe2394717))
* **retl:** make retl-source-table and retl-connections generally available ([#1008](https://github.com/rudderlabs/rudder-iac/issues/1008)) ([5816715](https://github.com/rudderlabs/rudder-iac/commit/58167156ad6349e6a8e81ba83225050871f9c78e))
* **validate:** render diagnostics as JSON ([#877](https://github.com/rudderlabs/rudder-iac/issues/877)) ([b55d6f5](https://github.com/rudderlabs/rudder-iac/commit/b55d6f5573341c35a4e8758c8dbacd7db0da89e8))


### Bug Fixes

* **accounts:** refuse BigQuery credentials that are not a service account key ([#951](https://github.com/rudderlabs/rudder-iac/issues/951)) ([26a5cb5](https://github.com/rudderlabs/rudder-iac/commit/26a5cb590986c97c21539b64698ab32edf0a3e09))
* **ci:** skip the test jobs, not the workflow, on docs-only pull requests ([#958](https://github.com/rudderlabs/rudder-iac/issues/958)) ([dc8a4f0](https://github.com/rudderlabs/rudder-iac/commit/dc8a4f030e95adcfc2ee874e68d51db38444cc7f))
* **cli:** preserve multiline PEM values during substitution ([#998](https://github.com/rudderlabs/rudder-iac/issues/998)) ([6dff079](https://github.com/rudderlabs/rudder-iac/commit/6dff07907d9e4e59a6529555dcd60ed05c4b123a))
* **cli:** run validate offline without credentials ([#905](https://github.com/rudderlabs/rudder-iac/issues/905)) ([b8abcd8](https://github.com/rudderlabs/rudder-iac/commit/b8abcd8607f9ec737aa0cdbe942cbb0074c15ac3))
* **destination:** apply revision-2 secret keys to the 26 unverified destinations ([#1006](https://github.com/rudderlabs/rudder-iac/issues/1006)) ([846539e](https://github.com/rudderlabs/rudder-iac/commit/846539e360876c9b39fd2b5add6ad00784272188))
* **destination:** reject empty enum values and kafka enum templates ([#995](https://github.com/rudderlabs/rudder-iac/issues/995)) ([6cf87a1](https://github.com/rudderlabs/rudder-iac/commit/6cf87a102a047934b23b50b3d8d942c4a6b7bab2))
* **destination:** reject null config values at validate ([#997](https://github.com/rudderlabs/rudder-iac/issues/997)) ([d0327cd](https://github.com/rudderlabs/rudder-iac/commit/d0327cd9c3c341ca47e385573188f29902d34c66))
* **destination:** report wrong value types as readable per-field errors ([#1001](https://github.com/rudderlabs/rudder-iac/issues/1001)) ([fe706b0](https://github.com/rudderlabs/rudder-iac/commit/fe706b035534326cb565798931da192ae14c5d8e))
* **destination:** treat definition_version 0 as invalid, not missing ([#1000](https://github.com/rudderlabs/rudder-iac/issues/1000)) ([77a52b9](https://github.com/rudderlabs/rudder-iac/commit/77a52b96163883ea69a2d5fb85bdde56d84776eb))
* **import:** run import --merge matchers in a fixed provider dependency order ([#950](https://github.com/rudderlabs/rudder-iac/issues/950)) ([173ae9f](https://github.com/rudderlabs/rudder-iac/commit/173ae9fcf879f8a24c9f63fcdc4d885b429016fe))
* **import:** single-quote generated secret template slots ([#955](https://github.com/rudderlabs/rudder-iac/issues/955)) ([7d274ce](https://github.com/rudderlabs/rudder-iac/commit/7d274cefff5c508892dc28ca322b56b6d56aec87))
* **kafka:** reject templates for static pattern fields ([#993](https://github.com/rudderlabs/rudder-iac/issues/993)) ([5a68c99](https://github.com/rudderlabs/rudder-iac/commit/5a68c9921423d0fe58c29486afc0a39aa8e49f39))
* **retl:** close validation gaps found in QA (DEX-960, 994, 995, 1020, 959) ([#937](https://github.com/rudderlabs/rudder-iac/issues/937)) ([dabdf75](https://github.com/rudderlabs/rudder-iac/commit/dabdf752ca73ca5a415d8e581277f35c11549472))
* **retl:** reject mirror sync_behaviour on rETL connections ([#1009](https://github.com/rudderlabs/rudder-iac/issues/1009)) ([c727bf2](https://github.com/rudderlabs/rudder-iac/commit/c727bf225a846f2841687391a5fec86b36c760d9))
* **telemetry:** report command failures accurately and track pre-run errors ([#858](https://github.com/rudderlabs/rudder-iac/issues/858)) ([fa072c9](https://github.com/rudderlabs/rudder-iac/commit/fa072c9689aceed4f58acbf980696ac1f7191ccc))


### Miscellaneous

* **destination:** add backend update-time defaults to e2e update snapshots ([#1005](https://github.com/rudderlabs/rudder-iac/issues/1005)) ([63b13ed](https://github.com/rudderlabs/rudder-iac/commit/63b13ed4ffcd9b392ed23e0f7accc557fbeadd60))
* **destination:** backfill warehouse rETL metadata on 17 destinations ([#1007](https://github.com/rudderlabs/rudder-iac/issues/1007)) ([e468ac8](https://github.com/rudderlabs/rudder-iac/commit/e468ac836c5459f7669c2d43873830e04cdf94e7))
* **devlisten:** e2e hardening tests, hostile-event page test and nightly job ([#941](https://github.com/rudderlabs/rudder-iac/issues/941)) ([ee407cd](https://github.com/rudderlabs/rudder-iac/commit/ee407cdf4fa542a3f0f197a5d5f62015c82c5684))

## [0.28.0](https://github.com/rudderlabs/rudder-iac/compare/v0.27.0...v0.28.0) (2026-10-08)


### Features

* **cli:** loading feedback for long-running operations ([#918](https://github.com/rudderlabs/rudder-iac/issues/918)) ([07faf77](https://github.com/rudderlabs/rudder-iac/commit/07faf772f50f8134560ef94823dd286a8244c2a0))
* **cli:** print the target workspace before apply output ([#908](https://github.com/rudderlabs/rudder-iac/issues/908)) ([addf3b6](https://github.com/rudderlabs/rudder-iac/commit/addf3b66b92471c973b906f3479c8f871d7556e5))
* **destination:** add Customer.io device-mode v2 SDK fields ([#935](https://github.com/rudderlabs/rudder-iac/issues/935)) ([5e17947](https://github.com/rudderlabs/rudder-iac/commit/5e179478a355f633e46c21cc3a69ae71c55ffccf))
* **destination:** backfill warehouse rETL metadata on verified destinations ([#922](https://github.com/rudderlabs/rudder-iac/issues/922)) ([dbd80ad](https://github.com/rudderlabs/rudder-iac/commit/dbd80ad08499eb27a4f04420be4d663be47c45f3))
* **retl:** preview and validate table sources ([#850](https://github.com/rudderlabs/rudder-iac/issues/850)) ([25ed039](https://github.com/rudderlabs/rudder-iac/commit/25ed039dc00db23d3006c1adc65bb9f7ecf42d6d))
* **retl:** stop running a preview as part of validate ([#906](https://github.com/rudderlabs/rudder-iac/issues/906)) ([5fd279f](https://github.com/rudderlabs/rudder-iac/commit/5fd279fefdaaa06538b164741a11ed06925d4169))


### Bug Fixes

* **accounts:** export only the secrets the account's auth mode uses ([#910](https://github.com/rudderlabs/rudder-iac/issues/910)) ([4492ab7](https://github.com/rudderlabs/rudder-iac/commit/4492ab7f6989b5a49a2e092a914ae239bc96ae76))
* **api:** name the fix for permission and feature-flag 403s ([#920](https://github.com/rudderlabs/rudder-iac/issues/920)) ([7187e16](https://github.com/rudderlabs/rudder-iac/commit/7187e1676639ec1ca7898c8209aa79c046157da2))
* **cli:** support var files in project-loading commands ([#938](https://github.com/rudderlabs/rudder-iac/issues/938)) ([0996011](https://github.com/rudderlabs/rudder-iac/commit/0996011c1dc6bfd8c212ff664886f720e2b37bcc))
* **destination:** say why a delete is blocked by connections ([#894](https://github.com/rudderlabs/rudder-iac/issues/894)) ([672e86d](https://github.com/rudderlabs/rudder-iac/commit/672e86d4c0ac6aa821b26b0ca5c07de5376c3af1))
* **differ:** compare PropertyRefs by URN only ([#909](https://github.com/rudderlabs/rudder-iac/issues/909)) ([956121e](https://github.com/rudderlabs/rudder-iac/commit/956121e1d082479e076d84010b1c6b7e06bde6f7))
* **transformations:** reference already-managed transformations on import ([#857](https://github.com/rudderlabs/rudder-iac/issues/857)) ([4c82fd9](https://github.com/rudderlabs/rudder-iac/commit/4c82fd9c255b0f68b33063e74f1b12ac0b2a8a88))


### Miscellaneous

* **ci:** alert slack when the nightly destination e2e fails ([#942](https://github.com/rudderlabs/rudder-iac/issues/942)) ([f947029](https://github.com/rudderlabs/rudder-iac/commit/f9470291f4dd00e010ab4a2178a59dc3f6d98414))
* **destination:** add backend-derived useNativeSDK and bq authMethod to e2e snapshots ([#943](https://github.com/rudderlabs/rudder-iac/issues/943)) ([b76da97](https://github.com/rudderlabs/rudder-iac/commit/b76da97c30b0d6811984e3f482f6c9c502065993))
* **destination:** use the hasExternalId API filter instead of filtering in Go ([#915](https://github.com/rudderlabs/rudder-iac/issues/915)) ([4014e1c](https://github.com/rudderlabs/rudder-iac/commit/4014e1c5768265b5877783196859de5cfdf788e9))
* **event-stream:** use the hasExternalId API filter instead of filtering in Go ([#917](https://github.com/rudderlabs/rudder-iac/issues/917)) ([98df55f](https://github.com/rudderlabs/rudder-iac/commit/98df55fbdfd5478218ef9fe13aa4c32f1738d4b6))
* **import:** skip already linked resources in the merge import manifest ([#949](https://github.com/rudderlabs/rudder-iac/issues/949)) ([92d10c9](https://github.com/rudderlabs/rudder-iac/commit/92d10c9cc236622132c1cab15da162ce955a25fb))
* **retl:** cover replacement, refusals, pruning, import claim and validation end to end ([#903](https://github.com/rudderlabs/rudder-iac/issues/903)) ([f3d860f](https://github.com/rudderlabs/rudder-iac/commit/f3d860f35b45716bacd466e8e05ac4456838200f))
* **retl:** cover schedules, track events, constants, cursor, sync settings, full sync and connection import end to end ([#904](https://github.com/rudderlabs/rudder-iac/issues/904)) ([4672f72](https://github.com/rudderlabs/rudder-iac/commit/4672f72255b713348e32690a1b31ec2e9b9c0474))
* **typer:** move typer to a top-level package decoupled from cli/internal ([#921](https://github.com/rudderlabs/rudder-iac/issues/921)) ([51f20e4](https://github.com/rudderlabs/rudder-iac/commit/51f20e4d1b6c6b7574bd1aa3b4c60e72dc1f0434))

## [0.27.0](https://github.com/rudderlabs/rudder-iac/compare/v0.26.0...v0.27.0) (2026-09-22)


### Features

* **retl:** add connection validation rules and shared topology checks ([#871](https://github.com/rudderlabs/rudder-iac/issues/871)) ([83ab5cc](https://github.com/rudderlabs/rudder-iac/commit/83ab5cc3376e44c4fbd385ef4ba4e78467af3307))
* **retl:** add retl-source-table spec kind behind an experimental flag ([#849](https://github.com/rudderlabs/rudder-iac/issues/849)) ([50f3424](https://github.com/rudderlabs/rudder-iac/commit/50f34248ecd8fcfb9d59e3e59de57ad1bdebe407))
* **retl:** classify cron expressions and enforce the five-minute sync floor ([#869](https://github.com/rudderlabs/rudder-iac/issues/869)) ([c2cec76](https://github.com/rudderlabs/rudder-iac/commit/c2cec767cafdd62f521241552be7591a1172d54c))
* **retl:** complete connection remote state, lossless import/export and matcher ([#866](https://github.com/rudderlabs/rudder-iac/issues/866)) ([e83c1a6](https://github.com/rudderlabs/rudder-iac/commit/e83c1a6eb8905b6e71f999c51c3ce6a92343ca36))
* **retl:** reference accounts by URN from RETL source specs ([#851](https://github.com/rudderlabs/rudder-iac/issues/851)) ([acee859](https://github.com/rudderlabs/rudder-iac/commit/acee859675c9c38e97a86c600cb64797db490096))
* **retl:** register retl-source-table in connection SourceKinds ([#886](https://github.com/rudderlabs/rudder-iac/issues/886)) ([a8c2f1f](https://github.com/rudderlabs/rudder-iac/commit/a8c2f1f85c5d7873cf546f548552c3be9dd45d85))
* **retl:** register the connection handler behind retlConnectionSupport ([#868](https://github.com/rudderlabs/rudder-iac/issues/868)) ([214e975](https://github.com/rudderlabs/rudder-iac/commit/214e975f4e0af30999d554d2142123a4e24c9c0b))
* **validation:** compare source names case-insensitively ([#856](https://github.com/rudderlabs/rudder-iac/issues/856)) ([d28d047](https://github.com/rudderlabs/rudder-iac/commit/d28d047f52b87b8053c50e4efa240b8d43d93c2f))


### Bug Fixes

* **destination:** apply config defaults before validation and default customerio api_version to v2 ([#901](https://github.com/rudderlabs/rudder-iac/issues/901)) ([dd39382](https://github.com/rudderlabs/rudder-iac/commit/dd39382c239d43811d0512608ce2297912b9be71))
* **retl:** refuse a connection create the read path cannot map back ([#893](https://github.com/rudderlabs/rudder-iac/issues/893)) ([1e4e582](https://github.com/rudderlabs/rudder-iac/commit/1e4e5820ef009321d06462fe400411b8a664bff0))
* **retl:** skip unknown RETL source types when decoding lists ([#847](https://github.com/rudderlabs/rudder-iac/issues/847)) ([32598d7](https://github.com/rudderlabs/rudder-iac/commit/32598d78707886793cc7e0e6aec4c6f6a8306226))
* **tests:** send the Postgres account port as a number, not a string ([#827](https://github.com/rudderlabs/rudder-iac/issues/827)) ([ce79745](https://github.com/rudderlabs/rudder-iac/commit/ce79745b2fdcb2a3167c3fda4f80e8e86488918a))


### Miscellaneous

* ignore .DS_Store ([#890](https://github.com/rudderlabs/rudder-iac/issues/890)) ([7a1be5a](https://github.com/rudderlabs/rudder-iac/commit/7a1be5ab7a63d6e0afafb26e3b4bd35ef2e014ac))
* **retl:** cover RETL sources and connections end to end ([#883](https://github.com/rudderlabs/rudder-iac/issues/883)) ([a09edf4](https://github.com/rudderlabs/rudder-iac/commit/a09edf499f11ab829fbad6621897d2195cd2cbb1))
* **retl:** give each rETL connection in the e2e fixture its own destination ([#900](https://github.com/rudderlabs/rudder-iac/issues/900)) ([0aed30f](https://github.com/rudderlabs/rudder-iac/commit/0aed30f39a3f4e8047c08a84b56917303801482d))
* **retl:** runnable connection rule documentation and validation examples ([#872](https://github.com/rudderlabs/rudder-iac/issues/872)) ([4f86be1](https://github.com/rudderlabs/rudder-iac/commit/4f86be123d528b1453f7ec8c99b368aae53ee850))

## [0.26.0](https://github.com/rudderlabs/rudder-iac/compare/v0.25.1...v0.26.0) (2026-09-17)


### Features

* **destination:** complete initial rETL metadata in the destination registry ([#836](https://github.com/rudderlabs/rudder-iac/issues/836)) ([3eedc1c](https://github.com/rudderlabs/rudder-iac/commit/3eedc1c0f839a44213394985805c26f5d5612cb5))
* **destination:** group postgres storage config blocks ([#854](https://github.com/rudderlabs/rudder-iac/issues/854)) ([5da012a](https://github.com/rudderlabs/rudder-iac/commit/5da012afcf3731dd84df07491dc7836f5f3180d7))
* **destination:** group snowflake storage config sections ([#808](https://github.com/rudderlabs/rudder-iac/issues/808)) ([5ddffb7](https://github.com/rudderlabs/rudder-iac/commit/5ddffb778da459372585448d6b1391956301fed3))
* **destination:** mark 18 destinations as verified ([#878](https://github.com/rudderlabs/rudder-iac/issues/878)) ([aab14eb](https://github.com/rudderlabs/rudder-iac/commit/aab14eb85c72796ea458b3a5b4b0d641b17cfaf9))
* **retl:** add connection handler lifecycle and immutable replacement ([#843](https://github.com/rudderlabs/rudder-iac/issues/843)) ([80cfac8](https://github.com/rudderlabs/rudder-iac/commit/80cfac800e31914876c913e6b5cc4e88c72b8688))
* **retl:** add connection model, reference contracts and source metadata ([#840](https://github.com/rudderlabs/rudder-iac/issues/840)) ([3b94c5a](https://github.com/rudderlabs/rudder-iac/commit/3b94c5a5d6a769cfe9ea4ddf5467497899227501))
* **retl:** add destination lookup to the rETL API client ([#839](https://github.com/rudderlabs/rudder-iac/issues/839)) ([7617674](https://github.com/rudderlabs/rudder-iac/commit/7617674e7f499fc146f3e01de7c2ba90f6317d99))
* **retl:** canonical connection config and lossless API conversions ([#842](https://github.com/rudderlabs/rudder-iac/issues/842)) ([db61585](https://github.com/rudderlabs/rudder-iac/commit/db61585df1d597e1aaf078e1365e1ff82a3eef8a))


### Bug Fixes

* **ci:** cut e2e write volume against the production control plane ([#828](https://github.com/rudderlabs/rudder-iac/issues/828)) ([06ce781](https://github.com/rudderlabs/rudder-iac/commit/06ce78147ac9ce28b94de26b00a7a9938247188e))
* **destination:** apply revision-2 secret keys to the 24 verified destinations ([#861](https://github.com/rudderlabs/rudder-iac/issues/861)) ([0250346](https://github.com/rudderlabs/rudder-iac/commit/0250346dc13880cb0584aea3411d97e694ccc48f))
* **destination:** drop the unselected event filter list on import ([#862](https://github.com/rudderlabs/rudder-iac/issues/862)) ([1a6f999](https://github.com/rudderlabs/rudder-iac/commit/1a6f999dae99621428b2c1b6a421c8488b39a3da))
* **destination:** remove native SDK config surface ([#846](https://github.com/rudderlabs/rudder-iac/issues/846)) ([5d9ef71](https://github.com/rudderlabs/rudder-iac/commit/5d9ef7134d50b40992509b2fd454aa43851669a4))
* **destination:** round-trip an empty selected event filter list ([#875](https://github.com/rudderlabs/rudder-iac/issues/875)) ([1e49936](https://github.com/rudderlabs/rudder-iac/commit/1e499363ac74f5b30b8aefcc8f490fee503ea2f3))
* **differ:** classify an all-secret config block as secret-only ([#848](https://github.com/rudderlabs/rudder-iac/issues/848)) ([82f9122](https://github.com/rudderlabs/rudder-iac/commit/82f91225611e791cfa4a7fe324e868e06d21ad70))
* **import:** substitute variables when loading the project for workspace import ([#833](https://github.com/rudderlabs/rudder-iac/issues/833)) ([022ca2c](https://github.com/rudderlabs/rudder-iac/commit/022ca2c7677da4d6b33a926a861ca70a9b614f22))
* **tests:** repair destination e2e fixture data ([#879](https://github.com/rudderlabs/rudder-iac/issues/879)) ([1fb6a4a](https://github.com/rudderlabs/rudder-iac/commit/1fb6a4a584547d1fb75707ed5ca52b38f856deef))
* **transformations:** dedupe code file names on import across transformations and libraries ([#859](https://github.com/rudderlabs/rudder-iac/issues/859)) ([56ff705](https://github.com/rudderlabs/rudder-iac/commit/56ff705cad092085fcf1a8b21ec92f1b46f56ce8))


### Miscellaneous

* **ci:** run destination e2e nightly instead of on every commit ([#874](https://github.com/rudderlabs/rudder-iac/issues/874)) ([a759066](https://github.com/rudderlabs/rudder-iac/commit/a759066f43eaf927c2e7185ca19c48bf66bdd1fe))
* **destination:** document the bq definition config surface ([#826](https://github.com/rudderlabs/rudder-iac/issues/826)) ([fa6ac85](https://github.com/rudderlabs/rudder-iac/commit/fa6ac853363e8412736d59814c2127d0b290acae))
* **destination:** expose connection mode for native SDK configs ([#845](https://github.com/rudderlabs/rudder-iac/issues/845)) ([13131ac](https://github.com/rudderlabs/rudder-iac/commit/13131ac1c7884bc6b879c6908266ced439745e44))
* **destination:** pin Slack create array defaults ([#844](https://github.com/rudderlabs/rudder-iac/issues/844)) ([9eef77e](https://github.com/rudderlabs/rudder-iac/commit/9eef77ed4c9003508dbb628631aa34a343c8a911))
* group ssh config under nested block ([#855](https://github.com/rudderlabs/rudder-iac/issues/855)) ([7b7e60f](https://github.com/rudderlabs/rudder-iac/commit/7b7e60faf1b9de7eed7ee6b4dae0bef236711152))

## [0.25.1](https://github.com/rudderlabs/rudder-iac/compare/v0.25.0...v0.25.1) (2026-09-08)


### Bug Fixes

* **typer:** trigger release for identity trait persistence ([#830](https://github.com/rudderlabs/rudder-iac/issues/830)) ([bee7a17](https://github.com/rudderlabs/rudder-iac/commit/bee7a179861b7a5c625aa730aec555c4f2d5d0d5))

## [0.25.0](https://github.com/rudderlabs/rudder-iac/compare/v0.24.0...v0.25.0) (2026-09-08)


### Features

* **api:** restore VersionInfo on the destination client (INT-7057) ([#784](https://github.com/rudderlabs/rudder-iac/issues/784)) ([3392998](https://github.com/rudderlabs/rudder-iac/commit/339299888cb67cd7bc1cecc3b8752b2631b5a697))
* **cli:** onboard adjust destination definition ([#692](https://github.com/rudderlabs/rudder-iac/issues/692)) ([a765da5](https://github.com/rudderlabs/rudder-iac/commit/a765da5cc0d1cc9a20311e64be2b8e9666612cf6))
* **cli:** onboard adobe_analytics destination definition ([#698](https://github.com/rudderlabs/rudder-iac/issues/698)) ([67283dd](https://github.com/rudderlabs/rudder-iac/commit/67283ddc3e6d1f8e59e6960256cb7beaf6aba2ee))
* **cli:** onboard GA4 destination definition ([#696](https://github.com/rudderlabs/rudder-iac/issues/696)) ([f2fc1d7](https://github.com/rudderlabs/rudder-iac/commit/f2fc1d795d0aade8f8c570f577fcee3bfdc58b58))
* **cli:** onboard iterable destination definition ([#702](https://github.com/rudderlabs/rudder-iac/issues/702)) ([88ef891](https://github.com/rudderlabs/rudder-iac/commit/88ef891bba4c186a9a92b6ee7f1e45be953da06f))
* **cli:** onboard posthog destination definition ([#700](https://github.com/rudderlabs/rudder-iac/issues/700)) ([02a6b27](https://github.com/rudderlabs/rudder-iac/commit/02a6b275b8341fd215abc28f5b8cded2976ec98d))
* **cli:** onboard tiktok_ads destination definition ([#707](https://github.com/rudderlabs/rudder-iac/issues/707)) ([839555e](https://github.com/rudderlabs/rudder-iac/commit/839555e8b169a678d67586a41549731d0a23539a))
* **config:** promote account support to GA ([#823](https://github.com/rudderlabs/rudder-iac/issues/823)) ([496a02d](https://github.com/rudderlabs/rudder-iac/commit/496a02da771e22ec97353e1722ca64b93b5c5d9b))
* **config:** promote destination support to GA ([#802](https://github.com/rudderlabs/rudder-iac/issues/802)) ([983e3f3](https://github.com/rudderlabs/rudder-iac/commit/983e3f39437c110a3c59a3c095a20b6878061dff))
* **destination:** add connection_mode and normalise event_filtering local shape ([#794](https://github.com/rudderlabs/rudder-iac/issues/794)) ([5471e4c](https://github.com/rudderlabs/rudder-iac/commit/5471e4c72cbac999d5cb4ff1882e46c0a815f231))
* **destination:** group kafka ssh config ([#825](https://github.com/rudderlabs/rudder-iac/issues/825)) ([f6197f0](https://github.com/rudderlabs/rudder-iac/commit/f6197f08c98405173e8b3f1e86630c8b44a9c80c))
* **destination:** model connection_mode across schema-declaring destinations ([#789](https://github.com/rudderlabs/rudder-iac/issues/789)) ([308efec](https://github.com/rudderlabs/rudder-iac/commit/308efecc2cbc96b4c98c67767f0e50cd4b965c14))
* **destination:** model connection_mode as GA4 config, pilot for the fleet ([#781](https://github.com/rudderlabs/rudder-iac/issues/781)) ([faae0b2](https://github.com/rudderlabs/rudder-iac/commit/faae0b259b460582ada8e71a0624ccbefffc5977))
* **destination:** onboard ActiveCampaign destination ([#767](https://github.com/rudderlabs/rudder-iac/issues/767)) ([7cad6f5](https://github.com/rudderlabs/rudder-iac/commit/7cad6f5263b607153199aec869ed26f3a938267a))
* **destination:** onboard Amplitude destination ([#785](https://github.com/rudderlabs/rudder-iac/issues/785)) ([7d9d58b](https://github.com/rudderlabs/rudder-iac/commit/7d9d58bbd58ff5ac92a2fe4adfef58530c62f337))
* **destination:** onboard bing ads offline conversions ([#811](https://github.com/rudderlabs/rudder-iac/issues/811)) ([752ef86](https://github.com/rudderlabs/rudder-iac/commit/752ef86a7ab718f348c29839b66dee5cd4f7e7d0))
* **destination:** onboard Braze destination ([#768](https://github.com/rudderlabs/rudder-iac/issues/768)) ([225d5b2](https://github.com/rudderlabs/rudder-iac/commit/225d5b2224c629bd526903d6ed0b53b767159f5a))
* **destination:** onboard customerio definition ([#769](https://github.com/rudderlabs/rudder-iac/issues/769)) ([4e312cc](https://github.com/rudderlabs/rudder-iac/commit/4e312cc54e1ce132f8fa0506fcd3b29211394600))
* **destination:** onboard facebook_pixel CLI definition ([#771](https://github.com/rudderlabs/rudder-iac/issues/771)) ([caeac63](https://github.com/rudderlabs/rudder-iac/commit/caeac63bb0ba9f21c5eafb150d3a6e768e782d5b))
* **destination:** onboard firebase destination ([#773](https://github.com/rudderlabs/rudder-iac/issues/773)) ([fff8c21](https://github.com/rudderlabs/rudder-iac/commit/fff8c210ed987d9766382d184a41eddd77f7e6f6))
* **destination:** onboard google adwords offline conversions ([#812](https://github.com/rudderlabs/rudder-iac/issues/812)) ([e8e7c68](https://github.com/rudderlabs/rudder-iac/commit/e8e7c68368bbf1ea5c422470816e1ee81dc4281e))
* **destination:** onboard google analytics destination ([#775](https://github.com/rudderlabs/rudder-iac/issues/775)) ([5780a50](https://github.com/rudderlabs/rudder-iac/commit/5780a503a5d3968e8e7a7328c60926fb758d2d5c))
* **destination:** onboard googleads CLI definition ([#697](https://github.com/rudderlabs/rudder-iac/issues/697)) ([19b16b4](https://github.com/rudderlabs/rudder-iac/commit/19b16b434760b53bda444fc7520e51df748af6d2))
* **destination:** onboard gtm CLI definition ([#691](https://github.com/rudderlabs/rudder-iac/issues/691)) ([949b532](https://github.com/rudderlabs/rudder-iac/commit/949b532d0726df1de8e2cf069a626bff41465347))
* **destination:** onboard hs CLI definition ([#772](https://github.com/rudderlabs/rudder-iac/issues/772)) ([c64e0a7](https://github.com/rudderlabs/rudder-iac/commit/c64e0a7efabc3c700607a4c59cfb1f5e907160b2))
* **destination:** onboard intercom definition ([#770](https://github.com/rudderlabs/rudder-iac/issues/770)) ([dfdfe26](https://github.com/rudderlabs/rudder-iac/commit/dfdfe26abc8ed4fea227a821c5f2822290227a7f))
* **destination:** onboard LinkedIn Ads definition ([#743](https://github.com/rudderlabs/rudder-iac/issues/743)) ([de92064](https://github.com/rudderlabs/rudder-iac/commit/de9206456424a3c47559fc988546d6a06d5cdb3d))
* **destination:** onboard linkedin insight tag definition ([#786](https://github.com/rudderlabs/rudder-iac/issues/786)) ([ba9e146](https://github.com/rudderlabs/rudder-iac/commit/ba9e146dde22bc7c83946ea75bbec919da519902))
* **destination:** onboard mixpanel definition ([#787](https://github.com/rudderlabs/rudder-iac/issues/787)) ([cb17746](https://github.com/rudderlabs/rudder-iac/commit/cb177460347791aa72036086830f055bdeb6bb59))
* **destination:** onboard qualtrics definition ([#788](https://github.com/rudderlabs/rudder-iac/issues/788)) ([0dc1639](https://github.com/rudderlabs/rudder-iac/commit/0dc163982ff5c5d9be32026000ef0dd659603f0c))
* **destination:** onboard sentry CLI definition ([#704](https://github.com/rudderlabs/rudder-iac/issues/704)) ([39209d9](https://github.com/rudderlabs/rudder-iac/commit/39209d92b83e891aeefffdb9f64abee54cfa25e2))
* **destination:** onboard snowpipe streaming destination ([#760](https://github.com/rudderlabs/rudder-iac/issues/760)) ([87618bf](https://github.com/rudderlabs/rudder-iac/commit/87618bf3cd7deff8a573ac96e569f719a29d159b))
* **destination:** onboard VWO destination definition ([#774](https://github.com/rudderlabs/rudder-iac/issues/774)) ([c5bb94f](https://github.com/rudderlabs/rudder-iac/commit/c5bb94f293f2906592570a78912103acacb9b1e6))
* **destination:** onboard webhook definition ([#751](https://github.com/rudderlabs/rudder-iac/issues/751)) ([3b7a825](https://github.com/rudderlabs/rudder-iac/commit/3b7a82502f10a799138b1236522c58002b83f59b))
* **destination:** populate schema-declared config defaults for http specs ([#779](https://github.com/rudderlabs/rudder-iac/issues/779)) ([7244d04](https://github.com/rudderlabs/rudder-iac/commit/7244d0451944f75938b80282c91af44fd652e91d))
* **destination:** promote active_campaign to verified ([#815](https://github.com/rudderlabs/rudder-iac/issues/815)) ([77ad7d1](https://github.com/rudderlabs/rudder-iac/commit/77ad7d1b61addc8794a4e6cc390aaaf2c8991ffb))
* **destination:** promote attentive tag to verified registry ([#816](https://github.com/rudderlabs/rudder-iac/issues/816)) ([7d27ed7](https://github.com/rudderlabs/rudder-iac/commit/7d27ed741c64aa325c2c14c79bcbde458cc7f22d))
* **destination:** promote bq to verified registry ([#814](https://github.com/rudderlabs/rudder-iac/issues/814)) ([a0b07b6](https://github.com/rudderlabs/rudder-iac/commit/a0b07b67b819ad8f838af6aff2fd7e3be0d7ab40))
* **destination:** promote bqstream to verified registry ([#817](https://github.com/rudderlabs/rudder-iac/issues/817)) ([9aec2f7](https://github.com/rudderlabs/rudder-iac/commit/9aec2f7e76b4bb0a9ff3580f339e122998cc9bf1))
* **destination:** promote http to verified registry ([#818](https://github.com/rudderlabs/rudder-iac/issues/818)) ([7a1fed1](https://github.com/rudderlabs/rudder-iac/commit/7a1fed1ce7c5276150de998ccf4a5b8e223ef2a3))
* **event-stream:** promote connection support to GA ([#803](https://github.com/rudderlabs/rudder-iac/issues/803)) ([34061f5](https://github.com/rudderlabs/rudder-iac/commit/34061f518f6ff322858c4512f5926789dac878d6))
* **typer:** promote `typer generate --local` to GA ([#821](https://github.com/rudderlabs/rudder-iac/issues/821)) ([5b8db05](https://github.com/rudderlabs/rudder-iac/commit/5b8db0529ea89b2f858bc36fe3d4450a7c3cebc5))
* **varsubst:** promote variable substitution to GA ([#807](https://github.com/rudderlabs/rudder-iac/issues/807)) ([24893e9](https://github.com/rudderlabs/rudder-iac/commit/24893e9e930b47e89d505c08659a08c4a102e2da))


### Bug Fixes

* **connection:** require destination settings for the connecting source type ([#793](https://github.com/rudderlabs/rudder-iac/issues/793)) ([ec0d5d9](https://github.com/rudderlabs/rudder-iac/commit/ec0d5d93477871c5e85370f9d144a9423785cc80))
* **destination:** correct definition metadata tags ([#799](https://github.com/rudderlabs/rudder-iac/issues/799)) ([89c57b1](https://github.com/rudderlabs/rudder-iac/commit/89c57b128e000f9a06e2497d4d47b8934d12dab3))
* **destination:** declare schema defaults and model erased config keys fleet-wide ([#790](https://github.com/rudderlabs/rudder-iac/issues/790)) ([925bb7b](https://github.com/rudderlabs/rudder-iac/commit/925bb7b764c0e1d8921cb65a8b5c02c7158059b6))
* **destination:** match schema semantics in facebook_pixel and intercom conditionals ([#791](https://github.com/rudderlabs/rudder-iac/issues/791)) ([1e1d921](https://github.com/rudderlabs/rudder-iac/commit/1e1d92183ddfc1ff189040df4e9f0da44df909c7))
* **destination:** re-onboard hubspot schema ([#780](https://github.com/rudderlabs/rudder-iac/issues/780)) ([7934640](https://github.com/rudderlabs/rudder-iac/commit/79346409236b1fe77332034b1c4a118600d82363))
* **destination:** use iterable event filtering objects ([#809](https://github.com/rudderlabs/rudder-iac/issues/809)) ([75dfcbf](https://github.com/rudderlabs/rudder-iac/commit/75dfcbf078aa9180466a40c6b211b1877da6f30f))
* **event-stream:** accept android_kotlin and ios_swift source types ([#820](https://github.com/rudderlabs/rudder-iac/issues/820)) ([14f43e1](https://github.com/rudderlabs/rudder-iac/commit/14f43e1a28dd6656298f65e5770530e640842fd3))
* **syncer:** treat equal numbers from YAML and JSON decode paths as equal ([#824](https://github.com/rudderlabs/rudder-iac/issues/824)) ([21651d6](https://github.com/rudderlabs/rudder-iac/commit/21651d649e7a272e4696068fa8fa313f8798b71c))


### Miscellaneous

* **config:** remove dead transformations experimental flag ([#797](https://github.com/rudderlabs/rudder-iac/issues/797)) ([7990027](https://github.com/rudderlabs/rudder-iac/commit/7990027b5509eec3c608f10e55e90a2bcd544759))
* **connection:** cover both settings blocks in the connection e2e fixtures ([#806](https://github.com/rudderlabs/rudder-iac/issues/806)) ([a1e4d63](https://github.com/rudderlabs/rudder-iac/commit/a1e4d635c6a07014fe1d8b86a03d8143dda430e0))
* correct the migrationDocsUrl convention and the map key count message ([#792](https://github.com/rudderlabs/rudder-iac/issues/792)) ([29d6a43](https://github.com/rudderlabs/rudder-iac/commit/29d6a435498bf617591b46a50b67058656f8d87c))
* **destination:** derive connection required keys per source-type, mode ([#796](https://github.com/rudderlabs/rudder-iac/issues/796)) ([28b3dc4](https://github.com/rudderlabs/rudder-iac/commit/28b3dc473fa6aba8975e9844c6aad9387c2c8a9e))
* **e2e:** drop rudderDeleteAccountId from legacy GA fixtures ([#805](https://github.com/rudderlabs/rudder-iac/issues/805)) ([ec781ad](https://github.com/rudderlabs/rudder-iac/commit/ec781ad0c752e7c8563e721f501b2f4e8bbe4558))
* **secret:** walk nested secret paths and keep slice diffs secret-only ([#795](https://github.com/rudderlabs/rudder-iac/issues/795)) ([17d02af](https://github.com/rudderlabs/rudder-iac/commit/17d02af3b19da10046bc7831893727b5ce2a8144))
* **skill:** derive destination connect-time required keys from schema.json ([#782](https://github.com/rudderlabs/rudder-iac/issues/782)) ([944167c](https://github.com/rudderlabs/rudder-iac/commit/944167c41af7ad8b9e0ae181c9beb6a77316fa33))
* update repository code owners ([#783](https://github.com/rudderlabs/rudder-iac/issues/783)) ([08cbdf9](https://github.com/rudderlabs/rudder-iac/commit/08cbdf9aba6ac1de1c1449665f11af185b1ec8c8))

## [0.24.0](https://github.com/rudderlabs/rudder-iac/compare/v0.23.0...v0.24.0) (2026-08-21)


### Features

* add externalId support to the connections API client ([#738](https://github.com/rudderlabs/rudder-iac/issues/738)) ([e2d7972](https://github.com/rudderlabs/rudder-iac/commit/e2d79726966fd3d5e1d8a5d6c6d045a3dd1ed9fd))
* **cli:** onboard attentive_tag destination definition ([#688](https://github.com/rudderlabs/rudder-iac/issues/688)) ([8de47e4](https://github.com/rudderlabs/rudder-iac/commit/8de47e4e0a8e77f5f2c6996e0f869057a743ff43))
* **cli:** onboard bqstream destination definition ([#689](https://github.com/rudderlabs/rudder-iac/issues/689)) ([bec3d35](https://github.com/rudderlabs/rudder-iac/commit/bec3d35c2c474b344efabc541a1a6599c43d2f5b))
* **cli:** onboard customerio_audience destination ([#694](https://github.com/rudderlabs/rudder-iac/issues/694)) ([e637453](https://github.com/rudderlabs/rudder-iac/commit/e637453ffadd72e951c91f4795428d754d926399))
* **cli:** onboard redis destination definition ([#705](https://github.com/rudderlabs/rudder-iac/issues/705)) ([935643e](https://github.com/rudderlabs/rudder-iac/commit/935643ecfdb3d00afb5be4e554bed6b5655afa00))
* **cli:** onboard snowflake destination definition ([#690](https://github.com/rudderlabs/rudder-iac/issues/690)) ([331ab67](https://github.com/rudderlabs/rudder-iac/commit/331ab67ebbdc212993b78ad9c4a7eb70ec3d9625))
* **cli:** onboard Statsig destination definition ([#693](https://github.com/rudderlabs/rudder-iac/issues/693)) ([8093d88](https://github.com/rudderlabs/rudder-iac/commit/8093d88eb508a85f2d25fd587e02b136e0fb339d))
* **cli:** onboard zendesk destination definition ([#695](https://github.com/rudderlabs/rudder-iac/issues/695)) ([d935c96](https://github.com/rudderlabs/rudder-iac/commit/d935c962509898b0840191b4d4aa0401c6c191b4))
* **connection:** import for event stream connections ([#754](https://github.com/rudderlabs/rudder-iac/issues/754)) ([8d482fb](https://github.com/rudderlabs/rudder-iac/commit/8d482fb803899d368992694f7f150136ef5d2e2d))
* **connection:** project-level semantic validation rules for event stream connections ([#753](https://github.com/rudderlabs/rudder-iac/issues/753)) ([e56d9f8](https://github.com/rudderlabs/rudder-iac/commit/e56d9f82fc09fd8246dccf5f225ac512114b887a))
* **destination:** onboard bigquery destination ([#756](https://github.com/rudderlabs/rudder-iac/issues/756)) ([fe7dbd9](https://github.com/rudderlabs/rudder-iac/commit/fe7dbd9f87feac26583d3176d3f585179a1d593f))
* **destination:** onboard confluent cloud definition ([#752](https://github.com/rudderlabs/rudder-iac/issues/752)) ([6cde2ac](https://github.com/rudderlabs/rudder-iac/commit/6cde2acb568d2dd44ca6525c5b22c7e0a30f6901))
* **destination:** onboard facebook conversions ([#734](https://github.com/rudderlabs/rudder-iac/issues/734)) ([54a0b11](https://github.com/rudderlabs/rudder-iac/commit/54a0b115b981d1e4e3876b8652732901311f86dd))
* **destination:** onboard gcs definition and add dynamic_or_pattern validation ([#735](https://github.com/rudderlabs/rudder-iac/issues/735)) ([de94c92](https://github.com/rudderlabs/rudder-iac/commit/de94c92012b493a771a6cc8321abbe544e0ef61c))
* **destination:** onboard Google Sheets destination ([#758](https://github.com/rudderlabs/rudder-iac/issues/758)) ([44a61b9](https://github.com/rudderlabs/rudder-iac/commit/44a61b900a3670723470d06695e5d3f62f9f5402))
* **destination:** onboard kafka definition ([#761](https://github.com/rudderlabs/rudder-iac/issues/761)) ([d7adbe5](https://github.com/rudderlabs/rudder-iac/commit/d7adbe51e9d6d6de1598661e5973d3cb22c4c68b))
* **destination:** onboard Marketo destination ([#745](https://github.com/rudderlabs/rudder-iac/issues/745)) ([d20c04a](https://github.com/rudderlabs/rudder-iac/commit/d20c04ae360c5533ad6712405c1f0a2d949951f9))
* **destination:** onboard postgres definition ([#755](https://github.com/rudderlabs/rudder-iac/issues/755)) ([add562a](https://github.com/rudderlabs/rudder-iac/commit/add562a4c547c3c0ef4e238e3912456226c33d2c))
* **destination:** onboard s3_datalake destination ([#757](https://github.com/rudderlabs/rudder-iac/issues/757)) ([25ad4d5](https://github.com/rudderlabs/rudder-iac/commit/25ad4d52ec4501abcd05a0bd59f0749de76e9584))
* **destination:** onboard Salesforce destination ([#744](https://github.com/rudderlabs/rudder-iac/issues/744)) ([ccd33b5](https://github.com/rudderlabs/rudder-iac/commit/ccd33b5d70fd32f8a6bfa75218d887c085345f99))
* **destination:** onboard Slack destination ([#747](https://github.com/rudderlabs/rudder-iac/issues/747)) ([9a99578](https://github.com/rudderlabs/rudder-iac/commit/9a99578b402b6ea324ab8a108f8be7106cceb3b7))
* **destination:** register s3 as verified destination ([#725](https://github.com/rudderlabs/rudder-iac/issues/725)) ([9a07f10](https://github.com/rudderlabs/rudder-iac/commit/9a07f102b47a683d6c42c784ee286d4dfbef9773))
* **event-stream:** define event-stream-connections spec kind ([#739](https://github.com/rudderlabs/rudder-iac/issues/739)) ([3826741](https://github.com/rudderlabs/rudder-iac/commit/38267416bd0a5da98c00c5f261d6b1a31380f41d))
* **event-stream:** implement connection lifecycle and remote state ([#742](https://github.com/rudderlabs/rudder-iac/issues/742)) ([0e9a510](https://github.com/rudderlabs/rudder-iac/commit/0e9a51096f298951bebbabf63e75893ba3c3ff4e))
* extend the destination registry with connection metadata ([#748](https://github.com/rudderlabs/rudder-iac/issues/748)) ([6daf03f](https://github.com/rudderlabs/rudder-iac/commit/6daf03f5e4e771bdc385a8305d1dc877108a6cb0))
* onboard google pubsub definition ([#740](https://github.com/rudderlabs/rudder-iac/issues/740)) ([399220c](https://github.com/rudderlabs/rudder-iac/commit/399220c94b6c8b10004353e47f496363d575da08))
* onboard kinesis definition ([#746](https://github.com/rudderlabs/rudder-iac/issues/746)) ([a5761e3](https://github.com/rudderlabs/rudder-iac/commit/a5761e3e09e0795591368ba534f2cc70f4c6f516))
* spec-level syntactic validation rules for event stream connections (DEX-652) ([#750](https://github.com/rudderlabs/rudder-iac/issues/750)) ([1276d15](https://github.com/rudderlabs/rudder-iac/commit/1276d1554d4e8bab3f33a8b84201dc1a3e7f6424))


### Bug Fixes

* **destination:** prune empty imported config values ([#736](https://github.com/rudderlabs/rudder-iac/issues/736)) ([d4fb4f9](https://github.com/rudderlabs/rudder-iac/commit/d4fb4f9ff4bd67c08cf2e317dda3e881e5c7dabb))
* **destination:** re-onboard Redshift config surface ([#759](https://github.com/rudderlabs/rudder-iac/issues/759)) ([92b16a6](https://github.com/rudderlabs/rudder-iac/commit/92b16a604daa7a2198445a85918623fc313860ac))
* **destination:** tighten snowflake config validation tags ([#762](https://github.com/rudderlabs/rudder-iac/issues/762)) ([e84b751](https://github.com/rudderlabs/rudder-iac/commit/e84b751a13f8a0a9726bb664ecb804faac0d443d))
* **typer:** remap camelCased TS keys to tracking-plan keys before the SDK call (DAW-3732) ([#642](https://github.com/rudderlabs/rudder-iac/issues/642)) ([7afbd71](https://github.com/rudderlabs/rudder-iac/commit/7afbd71e6fbc820a779e3f4e91f07752104d72a0))
* **varsubst:** claim only dot-prefixed {{ .VAR }} tokens ([#737](https://github.com/rudderlabs/rudder-iac/issues/737)) ([3e86d8d](https://github.com/rudderlabs/rudder-iac/commit/3e86d8d3d282aa5782873e772bf693c5333e8ed5))


### Miscellaneous

* **accounts:** run accounts e2e in normal CI flow ([#729](https://github.com/rudderlabs/rudder-iac/issues/729)) ([f6a6551](https://github.com/rudderlabs/rudder-iac/commit/f6a65518977cff11cd4c57e96ed868e423077883))
* **connections:** split event stream connection specs into their own e2e project and suite ([#764](https://github.com/rudderlabs/rudder-iac/issues/764)) ([e6e8e25](https://github.com/rudderlabs/rudder-iac/commit/e6e8e258f07523eb1156562496535560c5544d72))
* pass RUN_DESTINATION_E2E into the test job environment ([#749](https://github.com/rudderlabs/rudder-iac/issues/749)) ([6e09dde](https://github.com/rudderlabs/rudder-iac/commit/6e09dde02ac8c56534e1753da8e1daeefc680e89))
* **project:** restore TestProjectLoad env setup for shared create fixtures ([#763](https://github.com/rudderlabs/rudder-iac/issues/763)) ([f5ba437](https://github.com/rudderlabs/rudder-iac/commit/f5ba4375d8729c6c5adc35b92b2c31deed947e7f))

## [0.23.0](https://github.com/rudderlabs/rudder-iac/compare/v0.22.0...v0.23.0) (2026-08-07)


### Features

* add support for onboarding redshift destination ([#687](https://github.com/rudderlabs/rudder-iac/issues/687)) ([bfdb895](https://github.com/rudderlabs/rudder-iac/commit/bfdb895fe4c50d99e9c19b8c845efef94c3fd714))
* **cli:** add accounts provider (map-config, shared secret helpers) ([#710](https://github.com/rudderlabs/rudder-iac/issues/710)) ([6c1cb85](https://github.com/rudderlabs/rudder-iac/commit/6c1cb85a67296a429e9e99dcf3b03a5848f16116))
* **destination:** onboard HTTP destination definition ([#723](https://github.com/rudderlabs/rudder-iac/issues/723)) ([9bbf189](https://github.com/rudderlabs/rudder-iac/commit/9bbf1894136fc72fb9bdb5bab90a0d9dfafb8318))
* support Postgres and Snowflake accounts in the CLI provider ([#720](https://github.com/rudderlabs/rudder-iac/issues/720)) ([ab3f259](https://github.com/rudderlabs/rudder-iac/commit/ab3f259ae05b5f6603d9055be6c68bc26bb5d9f1))


### Miscellaneous

* add onboard-cli-destination skill aligned with merged S3 ([#709](https://github.com/rudderlabs/rudder-iac/issues/709)) ([#717](https://github.com/rudderlabs/rudder-iac/issues/717)) ([f64f786](https://github.com/rudderlabs/rudder-iac/commit/f64f786cd831503919b81aeb678638ce1724a45c))
* **cli:** add S3 destination apply e2e test ([#718](https://github.com/rudderlabs/rudder-iac/issues/718)) ([052ccaf](https://github.com/rudderlabs/rudder-iac/commit/052ccaf0ccd0c0f4cef980a12a52edd125c2ff6c))
* **destinations:** generalize apply e2e fixture layout ([#724](https://github.com/rudderlabs/rudder-iac/issues/724)) ([e459229](https://github.com/rudderlabs/rudder-iac/commit/e45922930ae3179cf088d6548ba10693a96f3003))

## [0.22.0](https://github.com/rudderlabs/rudder-iac/compare/v0.21.0...v0.22.0) (2026-07-24)


### Features

* add base support for s3 destination ([#676](https://github.com/rudderlabs/rudder-iac/issues/676)) ([ed8441f](https://github.com/rudderlabs/rudder-iac/commit/ed8441f0e1d534e8580a08b358c29c76f4d3f96b))
* add flag to control unverified destinations ([#706](https://github.com/rudderlabs/rudder-iac/issues/706)) ([92f6926](https://github.com/rudderlabs/rudder-iac/commit/92f6926de7d538d70a250299569c5eb366973921))
* addded support for source type gated path on the configproperties for a definition ([#685](https://github.com/rudderlabs/rudder-iac/issues/685)) ([69486be](https://github.com/rudderlabs/rudder-iac/commit/69486bed10733e08d011b040b302a61c4d67fe98))
* **cli:** add reject-aware pattern registry ([#701](https://github.com/rudderlabs/rudder-iac/issues/701)) ([4efaa27](https://github.com/rudderlabs/rudder-iac/commit/4efaa27965855987c78966d7789836177ef9740a))
* **datacatalog:** import-merge matchers for catalog resources ([#668](https://github.com/rudderlabs/rudder-iac/issues/668)) ([68ceb51](https://github.com/rudderlabs/rudder-iac/commit/68ceb51185d07cad0dbef598f99435c194c966be))
* **datagraph:** import-merge matchers for data graphs and composite children ([#678](https://github.com/rudderlabs/rudder-iac/issues/678)) ([94a381d](https://github.com/rudderlabs/rudder-iac/commit/94a381d3333dbff3afa6778afa5b57acac9f1267))
* **event-stream:** import-merge matcher for sources ([#669](https://github.com/rudderlabs/rudder-iac/issues/669)) ([c3fb8b2](https://github.com/rudderlabs/rudder-iac/commit/c3fb8b2a75ad40d1d7f71a749640fa6e2a36050a))
* **import:** core smart-merge machinery behind importMerge flag ([#666](https://github.com/rudderlabs/rudder-iac/issues/666)) ([950fe40](https://github.com/rudderlabs/rudder-iac/commit/950fe40a1d5be0ddc11b5ccc3a3cd32c01a68d85))
* **retl:** import-merge matcher for sql models ([#670](https://github.com/rudderlabs/rudder-iac/issues/670)) ([4e22505](https://github.com/rudderlabs/rudder-iac/commit/4e22505181242dd76148d0fd41a5da105b1bcbcb))
* **transformations:** import-merge matchers for libraries and transformations ([#667](https://github.com/rudderlabs/rudder-iac/issues/667)) ([6094094](https://github.com/rudderlabs/rudder-iac/commit/6094094f476542fa3399b08d1880b4bbce558346))


### Bug Fixes

* **cli:** destination stability fixes and presence-based secrets ([#709](https://github.com/rudderlabs/rudder-iac/issues/709)) ([8b4a90a](https://github.com/rudderlabs/rudder-iac/commit/8b4a90ab4963b4a9b992d1144fb8552b1a1d182c))
* **import-merge:** matched-entry workspace ID + custom-type property linking ([#708](https://github.com/rudderlabs/rudder-iac/issues/708)) ([508f166](https://github.com/rudderlabs/rudder-iac/commit/508f166c4bc896cc5b83916e88bcb6622b99ebf6))
* **tests:** ignore volatile upstream error message in transformations e2e ([#712](https://github.com/rudderlabs/rudder-iac/issues/712)) ([d353215](https://github.com/rudderlabs/rudder-iac/commit/d353215d6aa3857bb79b8d136bb031cb7f79ad77))
* **typer:** make local generate work off-volume and name both experimental flags ([#680](https://github.com/rudderlabs/rudder-iac/issues/680)) ([7393796](https://github.com/rudderlabs/rudder-iac/commit/7393796898db1b9f2197a8989250649a54c3ed43))

## [0.21.0](https://github.com/rudderlabs/rudder-iac/compare/v0.20.0...v0.21.0) (2026-07-14)


### Features

* **cli:** gate import-manifest behind ImportMerge flag ([#673](https://github.com/rudderlabs/rudder-iac/issues/673)) ([a733f0f](https://github.com/rudderlabs/rudder-iac/commit/a733f0f4c1ef11fa40164f9b075a0480d34342e9))


### Bug Fixes

* **typer:** make isKnownKind flag-aware to mirror import-merge gating ([#677](https://github.com/rudderlabs/rudder-iac/issues/677)) ([f2b7d8a](https://github.com/rudderlabs/rudder-iac/commit/f2b7d8ab0f2bcd268b0bd3f6c337ea6638809b62))
* **typer:** skip unregistered kinds when loading local specs ([#671](https://github.com/rudderlabs/rudder-iac/issues/671)) ([c55705d](https://github.com/rudderlabs/rudder-iac/commit/c55705d227f3ba9dc75efd30a4df02dc34637475))

## [0.20.0](https://github.com/rudderlabs/rudder-iac/compare/v0.19.0...v0.20.0) (2026-07-13)


### Features

* add import support for the destination resources ([#656](https://github.com/rudderlabs/rudder-iac/issues/656)) ([039eb57](https://github.com/rudderlabs/rudder-iac/commit/039eb57dc7df51309b026dd7fef0e52cfcd27d5e))
* add support for the destination validations ([#661](https://github.com/rudderlabs/rudder-iac/issues/661)) ([ce01336](https://github.com/rudderlabs/rudder-iac/commit/ce013363c3c9dd08835370ee50179779519560f2))
* **typer:** add --local flag to generate from local specs ([#628](https://github.com/rudderlabs/rudder-iac/issues/628)) ([f2f45ef](https://github.com/rudderlabs/rudder-iac/commit/f2f45ef937bf37f9a3c081c58df3a070e68d5bd6))


### Bug Fixes

* **api:** handle unavailable data graph feature ([#672](https://github.com/rudderlabs/rudder-iac/issues/672)) ([82ab553](https://github.com/rudderlabs/rudder-iac/commit/82ab553f219823750b36c8a50d2d9bd5a7126c21))
* **datagraph:** allow 2000-character column descriptions ([#662](https://github.com/rudderlabs/rudder-iac/issues/662)) ([c55eaa1](https://github.com/rudderlabs/rudder-iac/commit/c55eaa19de7352c2f5026ab31a863eb8540d0370))

## [0.19.0](https://github.com/rudderlabs/rudder-iac/compare/v0.18.0...v0.19.0) (2026-07-07)


### Features

* add account external-id client support ([#638](https://github.com/rudderlabs/rudder-iac/issues/638)) ([4ed7443](https://github.com/rudderlabs/rudder-iac/commit/4ed7443431b924ee0e74ff891ea0712fc0c08639))
* add destination externalId support to iac client ([#640](https://github.com/rudderlabs/rudder-iac/issues/640)) ([ee983f8](https://github.com/rudderlabs/rudder-iac/commit/ee983f8768b91d709323f68718b0fb1a7f7e4065))
* add destination version fields to client ([#625](https://github.com/rudderlabs/rudder-iac/issues/625)) ([9da6a97](https://github.com/rudderlabs/rudder-iac/commit/9da6a973d89ceb353b343805d285e3016eb55be2))
* add import-manifest semantic validation rules ([#630](https://github.com/rudderlabs/rudder-iac/issues/630)) ([8c18575](https://github.com/rudderlabs/rudder-iac/commit/8c18575f835799b2793093b86edeb7af5c5cf7c6))
* add import-manifest syntactic validation rules ([#627](https://github.com/rudderlabs/rudder-iac/issues/627)) ([6843c7d](https://github.com/rudderlabs/rudder-iac/commit/6843c7dbfff39f199f27ad3a55d044ba0ba5d473))
* add manifest-inline conflict rule ([#629](https://github.com/rudderlabs/rudder-iac/issues/629)) ([4275ecf](https://github.com/rudderlabs/rudder-iac/commit/4275ecf51bb197d3256f10cd51a9e068f2bbea86))
* **api:** add destination transformation connect/disconnect/get client ([#645](https://github.com/rudderlabs/rudder-iac/issues/645)) ([02deebe](https://github.com/rudderlabs/rudder-iac/commit/02deebecebb6da9c059d6b11ad5d89ffef6c64a0))
* **api:** add GetAll pagination helper for destinations ([#646](https://github.com/rudderlabs/rudder-iac/issues/646)) ([65882d2](https://github.com/rudderlabs/rudder-iac/commit/65882d244c62bad6fb84404e4850a417e43f4420))
* **api:** deserialize embedded destination transformation link ([#652](https://github.com/rudderlabs/rudder-iac/issues/652)) ([907b04c](https://github.com/rudderlabs/rudder-iac/commit/907b04cd5c0e0cc5b9d89086cc64184966ade6fa))
* broadcast import-manifest into resource providers via consumer interface ([#632](https://github.com/rudderlabs/rudder-iac/issues/632)) ([40c5aa4](https://github.com/rudderlabs/rudder-iac/commit/40c5aa46e940105e35d442539720afafcb78c1f8))
* **cli:** add destination definition registry framework ([#635](https://github.com/rudderlabs/rudder-iac/issues/635)) ([2df8551](https://github.com/rudderlabs/rudder-iac/commit/2df8551697684b9b8a143a7903dd8922f9335ab9))
* **cli:** add destination handler with CRUD lifecycle and state mapping ([#655](https://github.com/rudderlabs/rudder-iac/issues/655)) ([12825a4](https://github.com/rudderlabs/rudder-iac/commit/12825a4f75c095d382364e98b5333a0018cf9178))
* **cli:** make data graph generally available ([#654](https://github.com/rudderlabs/rudder-iac/issues/654)) ([70859d7](https://github.com/rudderlabs/rudder-iac/commit/70859d7d75bd3fe54a1fe1bbeff1254c43cda400))
* **import:** emit import-manifest entries from export and write import-manifest yaml ([#634](https://github.com/rudderlabs/rudder-iac/issues/634)) ([a7a97fd](https://github.com/rudderlabs/rudder-iac/commit/a7a97fd3c22d1cc7672ec35a13907938b44b347b))


### Bug Fixes

* make retl create sync behaviour optional ([#639](https://github.com/rudderlabs/rudder-iac/issues/639)) ([d0e812f](https://github.com/rudderlabs/rudder-iac/commit/d0e812f22d92f1e2b40369cbbf6a3784abdd6827))


### Miscellaneous

* make the claude.md file LLM agnostic by symlinking it with agent.md ([#584](https://github.com/rudderlabs/rudder-iac/issues/584)) ([d5bff01](https://github.com/rudderlabs/rudder-iac/commit/d5bff0122be0f500f4bc20ad0883b1cc0b1be01f))
* rename ProjectRule to MultipleResourceRule and filter specs per rule ([#621](https://github.com/rudderlabs/rudder-iac/issues/621)) ([a885297](https://github.com/rudderlabs/rudder-iac/commit/a88529719d675779d79d48e10be71a7d168d4f7f))
* scope manifest-inline-conflict to (workspace_id, urn) with remote_id check and merge manifest workspaces ([#647](https://github.com/rudderlabs/rudder-iac/issues/647)) ([3eb4ca5](https://github.com/rudderlabs/rudder-iac/commit/3eb4ca565ac0488048cf8592763e2aa9009e7c63))

## [0.18.0](https://github.com/rudderlabs/rudder-iac/compare/v0.17.0...v0.18.0) (2026-06-19)


### Features

* add accounts CUD to API client ([#617](https://github.com/rudderlabs/rudder-iac/issues/617)) ([1a80346](https://github.com/rudderlabs/rudder-iac/commit/1a803468fa33c96fd11ad582754552bbe3d7e44b))
* **datagraph:** add pii_mask to column-metadata CLI and client ([#618](https://github.com/rudderlabs/rudder-iac/issues/618)) ([396922c](https://github.com/rudderlabs/rudder-iac/commit/396922c502801da646b9427440f61c0c5597b450))
* import manifest provider and classifier ([#603](https://github.com/rudderlabs/rudder-iac/issues/603)) ([9d3608d](https://github.com/rudderlabs/rudder-iac/commit/9d3608d9e443113b056899131261a08b87a771ad))
* **import:** scaffold secrets as variable references with a companion var file (DEX-410) ([#616](https://github.com/rudderlabs/rudder-iac/issues/616)) ([0ed8e50](https://github.com/rudderlabs/rudder-iac/commit/0ed8e508eef9dfae81618fe2d386397d5521ddbb))
* **secret:** add self-redacting secret.String value type (DEX-407) ([#608](https://github.com/rudderlabs/rudder-iac/issues/608)) ([3c86797](https://github.com/rudderlabs/rudder-iac/commit/3c86797c0cfd98db1ac39b0aaaee314b63990130))
* **syncer:** make the apply-cycle diff secret-aware (DEX-408) ([#614](https://github.com/rudderlabs/rudder-iac/issues/614)) ([63d55b3](https://github.com/rudderlabs/rudder-iac/commit/63d55b366b737d708074db79f5585840b8fb145b))
* **varsubst:** require .vars.yaml or .vars.yml suffix for all var files ([#624](https://github.com/rudderlabs/rudder-iac/issues/624)) ([15e3236](https://github.com/rudderlabs/rudder-iac/commit/15e323668214b6b403a747df60cf6bfcd397326b))


### Miscellaneous

* add WithWorkspaceID project option and resolve workspace before project load ([#602](https://github.com/rudderlabs/rudder-iac/issues/602)) ([6c03ce2](https://github.com/rudderlabs/rudder-iac/commit/6c03ce24cd349a98ee0813a53c78268add64f158))

## [0.17.0](https://github.com/rudderlabs/rudder-iac/compare/v0.16.0...v0.17.0) (2026-06-05)


### Features

* add FileResolver for varsubst package ([#589](https://github.com/rudderlabs/rudder-iac/issues/589)) ([61066ab](https://github.com/rudderlabs/rudder-iac/commit/61066ab80148df203bf8605af0324f5c50d8c441))
* add Substitutor core engine for variable substitution ([#591](https://github.com/rudderlabs/rudder-iac/issues/591)) ([772a742](https://github.com/rudderlabs/rudder-iac/commit/772a742bcdff5d8647e29c5b653d49c587c0c8b3))
* add varsubst package foundation ([#585](https://github.com/rudderlabs/rudder-iac/issues/585)) ([ee7a716](https://github.com/rudderlabs/rudder-iac/commit/ee7a716564a944fb50ca7dbca25ac3d978dc2df6))
* add workspace list command for event stream sources ([#579](https://github.com/rudderlabs/rudder-iac/issues/579)) ([0033718](https://github.com/rudderlabs/rudder-iac/commit/0033718f01a493f4c8172a4908322de9d98fcd8a))
* added foundation for rule docs ([#471](https://github.com/rudderlabs/rudder-iac/issues/471)) ([8e5f37c](https://github.com/rudderlabs/rudder-iac/commit/8e5f37cfbd89cf2608116d52bfe9fe5489d9e05b))
* **cli:** wire --var-file flag and experimental gate for variable substitution (DEX-362) ([#594](https://github.com/rudderlabs/rudder-iac/issues/594)) ([da1c0fd](https://github.com/rudderlabs/rudder-iac/commit/da1c0fd8b848cb284d0fd341b745f8b5e297501c))
* **data-graph:** colum metadata description ([#606](https://github.com/rudderlabs/rudder-iac/issues/606)) ([8bf77c3](https://github.com/rudderlabs/rudder-iac/commit/8bf77c32b6bf2407ecc124cbefb8749a43ba5238))
* **datagraph:** column metadata via PATCH-with-deleteColumns ([#598](https://github.com/rudderlabs/rudder-iac/issues/598)) ([b027d0c](https://github.com/rudderlabs/rudder-iac/commit/b027d0c7decbd87fe77901d359de5f71ae7264cb))
* **project:** wire varsubst.Substitutor into project loading (DEX-361) ([#592](https://github.com/rudderlabs/rudder-iac/issues/592)) ([e3c8c40](https://github.com/rudderlabs/rudder-iac/commit/e3c8c40c27c5285e7856243dec0faa16a041d60c))


### Bug Fixes

* **cli:** later --var-file overrides earlier (DEX-384) ([#600](https://github.com/rudderlabs/rudder-iac/issues/600)) ([2e7fb98](https://github.com/rudderlabs/rudder-iac/commit/2e7fb98341c5d6bfee458076d9326e85c63fa806))
* **transformations:** resolve telemetry tracking bug and apply convention fixes ([#555](https://github.com/rudderlabs/rudder-iac/issues/555)) ([acbbbce](https://github.com/rudderlabs/rudder-iac/commit/acbbbce7a91246f1c4850ab9344777ca973c63a4))

## [0.16.0](https://github.com/rudderlabs/rudder-iac/compare/v0.15.0...v0.16.0) (2026-05-26)


### Features

* **api:** parallelize GetTrackingPlansWithIdentifiers using tasker framework ([#513](https://github.com/rudderlabs/rudder-iac/issues/513)) ([7497dc8](https://github.com/rudderlabs/rudder-iac/commit/7497dc82c2aaf9a35c23049a19e31e5bdda27457))


### Bug Fixes

* add permissions content write to the triggered release please ([#570](https://github.com/rudderlabs/rudder-iac/issues/570)) ([aa42e4d](https://github.com/rudderlabs/rudder-iac/commit/aa42e4de4e86f5a8114eca70f9cb3bb602400fc2))
* enforce tracking plan rule id uniqueness in semantic validation ([#580](https://github.com/rudderlabs/rudder-iac/issues/580)) ([ad99fda](https://github.com/rudderlabs/rudder-iac/commit/ad99fda067fa83913656fe91e4cd23b318ee8b0c))
* restore v0.1 tracking plan includes support ([#548](https://github.com/rudderlabs/rudder-iac/issues/548)) ([ee2cd80](https://github.com/rudderlabs/rudder-iac/commit/ee2cd804d728ae883168e167928435f4b0c78fff))
* **revert:** enforce tracking plan rule id uniqueness in semantic validation ([#590](https://github.com/rudderlabs/rudder-iac/issues/590)) ([a8bd0de](https://github.com/rudderlabs/rudder-iac/commit/a8bd0de550c54f7235701b9691ffe5aa750da6dd))
* use v1 item_type/item_types for tracking plan additionalProperties default ([#583](https://github.com/rudderlabs/rudder-iac/issues/583)) ([6e4807e](https://github.com/rudderlabs/rudder-iac/commit/6e4807eca58398b4155cbe3129ab8624e8825069))

## [0.15.0](https://github.com/rudderlabs/rudder-iac/compare/v0.14.0...v0.15.0) (2026-05-18)


### Features

* **api:** add GeoEnrichmentEnabled and Transient to Source struct (INT-6264) ([#543](https://github.com/rudderlabs/rudder-iac/issues/543)) ([0dbe7a7](https://github.com/rudderlabs/rudder-iac/commit/0dbe7a7b3989d6f6d4d494a6d28207e2d509177c))
* **retl:** add Go API client for RETL connections (PRO-5604) ([#531](https://github.com/rudderlabs/rudder-iac/issues/531)) ([1215210](https://github.com/rudderlabs/rudder-iac/commit/1215210d0c6b73b4e43b915aba9af5a30151e5b4))
* **retl:** enhance retl api to support sourceType table ([#520](https://github.com/rudderlabs/rudder-iac/issues/520)) ([0a1ff9a](https://github.com/rudderlabs/rudder-iac/commit/0a1ff9a32c997c088b6b7e1e27d959a0bf09a178))
* **typer-kotlin:** support custom annotation or compose stability via composeStable option ([#461](https://github.com/rudderlabs/rudder-iac/issues/461)) ([4c39af5](https://github.com/rudderlabs/rudder-iac/commit/4c39af59053ddbd8ee4a0d1bbd42ca6dbb0163e9))
* **typer/swift:** add Swift validator skeleton + identify smoke test ([#516](https://github.com/rudderlabs/rudder-iac/issues/516)) ([8631889](https://github.com/rudderlabs/rudder-iac/commit/8631889733b73df08ea1378b67ba89de058ccfdc))
* **typer/typescript:** add generator skeleton with identify event ([#545](https://github.com/rudderlabs/rudder-iac/issues/545)) ([371297d](https://github.com/rudderlabs/rudder-iac/commit/371297d890f0f8bcae68496337996d16e9bd8a66))
* **typer/typescript:** add group and page event generation (DEX-334) ([#560](https://github.com/rudderlabs/rudder-iac/issues/560)) ([3758553](https://github.com/rudderlabs/rudder-iac/commit/3758553a8eae94f4704ff7d82c3d7286372e0d1c))
* **typer/typescript:** add Node.js validator project with identify smoke test (DEX-339) ([#551](https://github.com/rudderlabs/rudder-iac/issues/551)) ([1f2efea](https://github.com/rudderlabs/rudder-iac/commit/1f2efeacce5957ddead92ea1bc7a674be2b8b93c))
* **typer/typescript:** add support for variants (DEX-335) ([#562](https://github.com/rudderlabs/rudder-iac/issues/562)) ([17b208c](https://github.com/rudderlabs/rudder-iac/commit/17b208c62a6d396c33469e13a52d0ab61ab57449))
* **typer/typescript:** add track event generation with custom types, enums, and nested objects (DEX-332) ([#557](https://github.com/rudderlabs/rudder-iac/issues/557)) ([5b583e8](https://github.com/rudderlabs/rudder-iac/commit/5b583e8c010babed598162188a1def6a0bcd4493))


### Bug Fixes

* **api:** include details in APIError.Error() for per-field validation messages ([#565](https://github.com/rudderlabs/rudder-iac/issues/565)) ([9453e9b](https://github.com/rudderlabs/rudder-iac/commit/9453e9bdd4b83b6ba3a125b4f3311ef54ec97df1))
* **typer/swift:** wrap multi-type union defaults in case constructors ([#514](https://github.com/rudderlabs/rudder-iac/issues/514)) ([475a159](https://github.com/rudderlabs/rudder-iac/commit/475a159e74afb95fc6504f28af2992519208da52))
* **typer:** redirect testutils warnings to stderr ([#515](https://github.com/rudderlabs/rudder-iac/issues/515)) ([3350f71](https://github.com/rudderlabs/rudder-iac/commit/3350f719042e80b8aeb1e3375fc5a8860db076cf))


### Miscellaneous

* add cron schedule support to RETL connection API ([#549](https://github.com/rudderlabs/rudder-iac/issues/549)) ([9db95c2](https://github.com/rudderlabs/rudder-iac/commit/9db95c2410606220f6bb99b4144db67b2361b2b8))
* add swift and kotlin to allowed source definition types ([#525](https://github.com/rudderlabs/rudder-iac/issues/525)) ([b4d3bae](https://github.com/rudderlabs/rudder-iac/commit/b4d3bae79d926a75cbdb37bd806db23c8862e380))
* **ci:** workflow cleanup (SEC-284) ([#558](https://github.com/rudderlabs/rudder-iac/issues/558)) ([8642404](https://github.com/rudderlabs/rudder-iac/commit/86424045e9c4ac827bcaeaecdbe8bf843231df45))
* **typer/swift:** add core track validator coverage ([#518](https://github.com/rudderlabs/rudder-iac/issues/518)) ([9be7484](https://github.com/rudderlabs/rudder-iac/commit/9be748437127155f271e748d57cf4581df084bfb))
* **typer/swift:** add group and screen validator coverage ([#517](https://github.com/rudderlabs/rudder-iac/issues/517)) ([6ad6867](https://github.com/rudderlabs/rudder-iac/commit/6ad6867a15cad08c1e860d199d4956613c35b9f0))
* **typer/swift:** add track edge-case validator coverage ([#519](https://github.com/rudderlabs/rudder-iac/issues/519)) ([12969ec](https://github.com/rudderlabs/rudder-iac/commit/12969ec96ed86fc61ea4d6244a575bd71edfcded))
* **typer/swift:** run swift typer e2e tests on swift typer changes ([#521](https://github.com/rudderlabs/rudder-iac/issues/521)) ([5a82038](https://github.com/rudderlabs/rudder-iac/commit/5a82038e4ffbdb93616888d5c68537cff57e5045))
* **typer/typescript:** add core track validator coverage (DEX-340) ([#559](https://github.com/rudderlabs/rudder-iac/issues/559)) ([7682be8](https://github.com/rudderlabs/rudder-iac/commit/7682be82b382907fdc01efd56b90ef37d8fdc5f7))
* **typer/typescript:** add variant discriminated union validator coverage (DEX-343) ([#563](https://github.com/rudderlabs/rudder-iac/issues/563)) ([845e3cd](https://github.com/rudderlabs/rudder-iac/commit/845e3cd0a4df9b92ca9252cce4be47e0777763d0))
* **typer/typescript:** run typescript typer e2e tests on typer changes (DEX-344) ([#564](https://github.com/rudderlabs/rudder-iac/issues/564)) ([18a7222](https://github.com/rudderlabs/rudder-iac/commit/18a722286c5383ee74741153855ad804338ada64))
* **vuln:** pin and bump action refs (SEC-171) ([#507](https://github.com/rudderlabs/rudder-iac/issues/507)) ([873bc05](https://github.com/rudderlabs/rudder-iac/commit/873bc059564e72076a8ee98d299240ac5ef974b8))
* **vuln:** remediate template-injection findings (SEC-251) ([#534](https://github.com/rudderlabs/rudder-iac/issues/534)) ([61eb6f3](https://github.com/rudderlabs/rudder-iac/commit/61eb6f36bcc83dd8b187ae4b3e2e15d2f3b23c5f))
* **vuln:** scope workflow permissions to least privilege (SEC-167) ([#532](https://github.com/rudderlabs/rudder-iac/issues/532)) ([86650b2](https://github.com/rudderlabs/rudder-iac/commit/86650b231d6eef1412bb8722b9c48fa1105af0bc))
* **vuln:** zizmor --fix=all findings (SEC-199) ([#527](https://github.com/rudderlabs/rudder-iac/issues/527)) ([c5d7004](https://github.com/rudderlabs/rudder-iac/commit/c5d7004e112f761e984d31cbbc6ba2aea563c464))

## [0.14.0](https://github.com/rudderlabs/rudder-iac/compare/v0.13.1...v0.14.0) (2026-04-14)


### Features

* add workspace info command ([#469](https://github.com/rudderlabs/rudder-iac/issues/469)) ([6ee8fa5](https://github.com/rudderlabs/rudder-iac/commit/6ee8fa59befa34fe150f2e9a2f4c84e1d9adaf24))
* **cli:** add telemetry tracking to migrate command ([#504](https://github.com/rudderlabs/rudder-iac/issues/504)) ([2fb7c8b](https://github.com/rudderlabs/rudder-iac/commit/2fb7c8bd769fc81ee2d1952a50afd71f86472910))
* **cli:** add v1 properties validation rules ([#434](https://github.com/rudderlabs/rudder-iac/issues/434)) ([41e225e](https://github.com/rudderlabs/rudder-iac/commit/41e225efa7782c7c019226bf8bde3577fb25bbf6))
* **cli:** drop V1SpecSupport experimental flag ([#503](https://github.com/rudderlabs/rudder-iac/issues/503)) ([032caec](https://github.com/rudderlabs/rudder-iac/commit/032caec1955b57660bc4be0dd42a0545443d6f46))
* **cli:** remove legacy provider graph validation ([#490](https://github.com/rudderlabs/rudder-iac/issues/490)) ([f45676d](https://github.com/rudderlabs/rudder-iac/commit/f45676d27c53bf1db1b7c123eaf6c137a0c617d1))
* **cli:** warn on legacy v0.1 specs in apply and validate ([#505](https://github.com/rudderlabs/rudder-iac/issues/505)) ([f9bbf7b](https://github.com/rudderlabs/rudder-iac/commit/f9bbf7b2282992949219403cbe097cb872e9110c))
* **datacatalog:** add tracking plan v1 validations ([#447](https://github.com/rudderlabs/rudder-iac/issues/447)) ([d34bc93](https://github.com/rudderlabs/rudder-iac/commit/d34bc9380c5d26f715e36fb086482f6d7f354ddd))
* **datacatalog:** add V1 config validation with keyword aliasing ([#449](https://github.com/rudderlabs/rudder-iac/issues/449)) ([e0d5b48](https://github.com/rudderlabs/rudder-iac/commit/e0d5b48c6d1d52fb68c678f2cf2943147f241cf3))
* **datacatalog:** add v1 custom type validation ([#446](https://github.com/rudderlabs/rudder-iac/issues/446)) ([a155a2a](https://github.com/rudderlabs/rudder-iac/commit/a155a2a816fd372daf1fec9dfb439ef4f68546a8))
* **datacatalog:** add V1 spec validation rules for categories ([#432](https://github.com/rudderlabs/rudder-iac/issues/432)) ([91833ce](https://github.com/rudderlabs/rudder-iac/commit/91833ce817a1edfdde8741fbc9066973a25b8c41))
* **datacatalog:** add V1 spec validation rules for events ([#433](https://github.com/rudderlabs/rudder-iac/issues/433)) ([e677879](https://github.com/rudderlabs/rudder-iac/commit/e6778794640effe6e5f434687ac7ff227f403540))
* **datacatalog:** support additionalProperties in object custom type config ([#410](https://github.com/rudderlabs/rudder-iac/issues/410)) ([c44e494](https://github.com/rudderlabs/rudder-iac/commit/c44e49412deda7d4d997ab28fa3a56c7d5a8ec44))
* **datagraph:** add data-graph validate command ([#459](https://github.com/rudderlabs/rudder-iac/issues/459)) ([224bf3f](https://github.com/rudderlabs/rudder-iac/commit/224bf3fd67b0ba1a5e9751b287efd94a0dd84d59))
* **datagraph:** add import support with composite FormatForExport ([#456](https://github.com/rudderlabs/rudder-iac/issues/456)) ([b7227a2](https://github.com/rudderlabs/rudder-iac/commit/b7227a2fd3efe98acb66c2b728fa2a864dd3e0b0))
* **datagraph:** add relationship-unique-pair semantic validation rule ([#479](https://github.com/rudderlabs/rudder-iac/issues/479)) ([43eea77](https://github.com/rudderlabs/rudder-iac/commit/43eea77c404b15150dc5e3f7d74c8643dc885d6a))
* **datagraph:** add semantic validation rule for duplicate display names ([#481](https://github.com/rudderlabs/rudder-iac/issues/481)) ([8e1f41b](https://github.com/rudderlabs/rudder-iac/commit/8e1f41b81e00b2e8ac29cac33824aacfa19bd69a))
* **datagraph:** enforce 3-part table reference format in model validation ([#438](https://github.com/rudderlabs/rudder-iac/issues/438)) ([28c39f3](https://github.com/rudderlabs/rudder-iac/commit/28c39f3656ad71684627c6e8399c41d97cbe0e98))
* **datagraph:** migrate inline validation to rule-based framework ([#467](https://github.com/rudderlabs/rudder-iac/issues/467)) ([2c2cd5b](https://github.com/rudderlabs/rudder-iac/commit/2c2cd5bb7c8ffc24672c354c8f8329825f7795fb))
* **event-stream:** add V1 spec validation for event-stream-source ([#445](https://github.com/rudderlabs/rudder-iac/issues/445)) ([6522fc5](https://github.com/rudderlabs/rudder-iac/commit/6522fc539b42ff092f1d62a850aab2275043d719))
* **retl:** add V1 spec validation for retl-source-sql-model ([#443](https://github.com/rudderlabs/rudder-iac/issues/443)) ([a10d0d3](https://github.com/rudderlabs/rudder-iac/commit/a10d0d33ff32ff42925a4651fc082c5e0fde97c0))
* revamp project rules using patterns ([#483](https://github.com/rudderlabs/rudder-iac/issues/483)) ([b85bacb](https://github.com/rudderlabs/rudder-iac/commit/b85bacb22d37e6e3bd13b9c2b7a574b821bcc1c6))
* **tp:** deprecate tp apply, tp validate, tp destroy subcommands ([#495](https://github.com/rudderlabs/rudder-iac/issues/495)) ([57a1ac2](https://github.com/rudderlabs/rudder-iac/commit/57a1ac213218eba0376333cef676689d40d043a2))
* transformation library v1 spec validation ([#455](https://github.com/rudderlabs/rudder-iac/issues/455)) ([5c72f6d](https://github.com/rudderlabs/rudder-iac/commit/5c72f6d529abeb015c1d8f58a936e4c159ba11a4))
* **transformations:** add v1 transformation validation ([#453](https://github.com/rudderlabs/rudder-iac/issues/453)) ([235c3fd](https://github.com/rudderlabs/rudder-iac/commit/235c3fd1b37559826149320c46b9185c6c81f3d0))
* **typer-kotlin:** support configurable output filename for generated file ([#439](https://github.com/rudderlabs/rudder-iac/issues/439)) ([9b6f36a](https://github.com/rudderlabs/rudder-iac/commit/9b6f36a637bb1ea433671970b8df29cc282dddcd))
* **typer/swift:** add Swift code generation platform ([#474](https://github.com/rudderlabs/rudder-iac/issues/474)) ([a2bec40](https://github.com/rudderlabs/rudder-iac/commit/a2bec40948493d49ae5733b82cc108ae7b9e1f42))
* updated diff reporting ([#328](https://github.com/rudderlabs/rudder-iac/issues/328)) ([c7f200d](https://github.com/rudderlabs/rudder-iac/commit/c7f200df9a9ba0fd3df56c929d61d5c403c26a26))


### Bug Fixes

* add duplicate validations for tracking plan rule ids, events, and properties ([#509](https://github.com/rudderlabs/rudder-iac/issues/509)) ([dae1cc7](https://github.com/rudderlabs/rudder-iac/commit/dae1cc72de1d1dfc45764abdc227676c10c2beb9))
* add missing semantic valid rule for checking duplicate display_name on sqlmodel spec ([#482](https://github.com/rudderlabs/rudder-iac/issues/482)) ([cab303a](https://github.com/rudderlabs/rudder-iac/commit/cab303a4fa5afa331ad60b100f649e0d70e444a8))
* **datacatalog:** convert additionalProperties to additional_properties in V1 custom type import ([#477](https://github.com/rudderlabs/rudder-iac/issues/477)) ([ad4b564](https://github.com/rudderlabs/rudder-iac/commit/ad4b564357da466680f4135bfdd12168cb694d8b))
* **datacatalog:** updated additionalProperties to snake cased additional_properties ([#457](https://github.com/rudderlabs/rudder-iac/issues/457)) ([f5a7ea4](https://github.com/rudderlabs/rudder-iac/commit/f5a7ea4d0e8288caa24e5932ef69c100b25a5258))
* **datagraph:** reject type-incompatible fields on model specs ([#480](https://github.com/rudderlabs/rudder-iac/issues/480)) ([ae117ea](https://github.com/rudderlabs/rudder-iac/commit/ae117ea694f23ba170eacb02a4adb32f49553258))
* double apply on the e2e test to check for no changes to apply ([#508](https://github.com/rudderlabs/rudder-iac/issues/508)) ([423fc8a](https://github.com/rudderlabs/rudder-iac/commit/423fc8a368005cda14f30028c1e177532584932e))
* filter Python builtin modules in import extraction ([#451](https://github.com/rudderlabs/rudder-iac/issues/451)) ([d20aabe](https://github.com/rudderlabs/rudder-iac/commit/d20aabe86c06fdae937936825c6efa89b2c15230))
* print no resources found instead of an empty table ([#470](https://github.com/rudderlabs/rudder-iac/issues/470)) ([b961bc1](https://github.com/rudderlabs/rudder-iac/commit/b961bc169c0e899dfa4dcc11d87c5a7730e4775c))
* render PropertyRef as URN in property diffs ([#430](https://github.com/rudderlabs/rudder-iac/issues/430)) ([115a994](https://github.com/rudderlabs/rudder-iac/commit/115a994b6ffa2d5c4f16c010903fd6f44674ccf3))
* skip file extension check when language is invalid ([#468](https://github.com/rudderlabs/rudder-iac/issues/468)) ([404203f](https://github.com/rudderlabs/rudder-iac/commit/404203fb3e4d848fad0d897bc0b841e94433a2ee))
* use snake_case field names in data graph diffs ([#431](https://github.com/rudderlabs/rudder-iac/issues/431)) ([bc7c025](https://github.com/rudderlabs/rudder-iac/commit/bc7c025cbc2aad6332841e12302aad85fe203614))


### Miscellaneous

* add apply/pass fixtures for E2E transformations tests ([#466](https://github.com/rudderlabs/rudder-iac/issues/466)) ([26b7754](https://github.com/rudderlabs/rudder-iac/commit/26b7754657393732d05c6f5d4e27bbd85c97783f))
* add e2e tests for v1 YAMLs ([#442](https://github.com/rudderlabs/rudder-iac/issues/442)) ([5c267bf](https://github.com/rudderlabs/rudder-iac/commit/5c267bff60f3ad40bb4438e5378bc3f12b70b1fd))
* add failure fixtures e2e sub test for transformations ([#472](https://github.com/rudderlabs/rudder-iac/issues/472)) ([f9c5564](https://github.com/rudderlabs/rudder-iac/commit/f9c55642c76a6f17a136452cf690391369b12c06))
* add GetTransformationVersion and GetLibraryVersion to TransformationStore ([#462](https://github.com/rudderlabs/rudder-iac/issues/462)) ([9389623](https://github.com/rudderlabs/rudder-iac/commit/9389623a579e667b6de69e0f10071b62b97cbb33))
* add input and output locations in test results display ([#476](https://github.com/rudderlabs/rudder-iac/issues/476)) ([1b6e683](https://github.com/rudderlabs/rudder-iac/commit/1b6e683839674ab9283752178b1c1e21a52d7ce8))
* add output flag to write transformations test results ([#464](https://github.com/rudderlabs/rudder-iac/issues/464)) ([7b91f5f](https://github.com/rudderlabs/rudder-iac/commit/7b91f5f236404cc4ba97e2352efdd8007f545c7f))
* add python transform e2e tests on apply ([#454](https://github.com/rudderlabs/rudder-iac/issues/454)) ([fcd3165](https://github.com/rudderlabs/rudder-iac/commit/fcd3165ef49b150794d46176dd5c22942cde4511))
* add resolves keyword to PR template for Linear auto-linking ([#465](https://github.com/rudderlabs/rudder-iac/issues/465)) ([54d7844](https://github.com/rudderlabs/rudder-iac/commit/54d78443bb3a0c9968a48f8122f3f8683e790d91))
* add spinner to apply flow for loading feedback ([#506](https://github.com/rudderlabs/rudder-iac/issues/506)) ([7f33fca](https://github.com/rudderlabs/rudder-iac/commit/7f33fca0a22cac6866719e95c71ecc2ea0272748))
* **api:** use request structs for DataGraphStore ListDataGraphs and SetExternalID ([#473](https://github.com/rudderlabs/rudder-iac/issues/473)) ([df0a1a6](https://github.com/rudderlabs/rudder-iac/commit/df0a1a65daf1de78344439463e21c308731ca5b9))
* centralize transformation resource type constants ([#500](https://github.com/rudderlabs/rudder-iac/issues/500)) ([dff7bf5](https://github.com/rudderlabs/rudder-iac/commit/dff7bf5d9a94006595a144d03b0e46c89eb314a0))
* consolidate TransformationStore mocks into shared MockTransformationStore ([#463](https://github.com/rudderlabs/rudder-iac/issues/463)) ([93fac89](https://github.com/rudderlabs/rudder-iac/commit/93fac89d0992dc8f4761ba8c43929b4710dcb864))
* **custom-types:** extract item_type(s) from config into dedicated fields ([#460](https://github.com/rudderlabs/rudder-iac/issues/460)) ([0e44e25](https://github.com/rudderlabs/rudder-iac/commit/0e44e2533ea3cec5f32584291241a6b8b86f8014))
* display "No resources to test" for empty results ([#452](https://github.com/rudderlabs/rudder-iac/issues/452)) ([b1f6afc](https://github.com/rudderlabs/rudder-iac/commit/b1f6afcdba094e94ab880b29f390bb6d9cf8fb12))
* make handleValidation the default, remove legacy validation and experimental flag ([#485](https://github.com/rudderlabs/rudder-iac/issues/485)) ([3d0506e](https://github.com/rudderlabs/rudder-iac/commit/3d0506e85308ac4254b2959c680d58767c440984))

## [0.13.1](https://github.com/rudderlabs/rudder-iac/compare/v0.13.0...v0.13.1) (2026-03-04)


### Miscellaneous

* add mapstructure to transformations resources ([#437](https://github.com/rudderlabs/rudder-iac/issues/437)) ([ae51f65](https://github.com/rudderlabs/rudder-iac/commit/ae51f65357b9cb530452ea3249b5b555af1f4f18))
* command to show default events ([#435](https://github.com/rudderlabs/rudder-iac/issues/435)) ([b95fd61](https://github.com/rudderlabs/rudder-iac/commit/b95fd61e7c4ed91c5884e5a3edc568f3ed69ef45))

## [0.13.0](https://github.com/rudderlabs/rudder-iac/compare/v0.12.1...v0.13.0) (2026-03-03)


### Features

* add base implementation of path indexer ([#343](https://github.com/rudderlabs/rudder-iac/issues/343)) ([badcb88](https://github.com/rudderlabs/rudder-iac/commit/badcb88207de5dcb7dfd79f7fbfe155cb0d1f68b))
* add base semantic validation rules for catalog resource types ([#393](https://github.com/rudderlabs/rudder-iac/issues/393)) ([f05ea1b](https://github.com/rudderlabs/rudder-iac/commit/f05ea1b2170225e5d3d4893d7be4b33033900300))
* add category spec syntax validation ([#377](https://github.com/rudderlabs/rudder-iac/issues/377)) ([7cf27c1](https://github.com/rudderlabs/rudder-iac/commit/7cf27c14630993c227f52a69a36124ee4a996f6a))
* add e2e tests for transformations and libraries ([#354](https://github.com/rudderlabs/rudder-iac/issues/354)) ([5f96003](https://github.com/rudderlabs/rudder-iac/commit/5f96003213308328b495ac658c375c0fd75f4933))
* add event spec syntax validation ([#376](https://github.com/rudderlabs/rudder-iac/issues/376)) ([4e9c4c1](https://github.com/rudderlabs/rudder-iac/commit/4e9c4c1aee80e2fc93b7c11361989fb6ad89a004))
* add event stream validation rules ([#404](https://github.com/rudderlabs/rudder-iac/issues/404)) ([9e3d263](https://github.com/rudderlabs/rudder-iac/commit/9e3d263feab22c525099bc45414e8c48dc1f312b))
* add go repo convention skill ([#421](https://github.com/rudderlabs/rudder-iac/issues/421)) ([bf85d9a](https://github.com/rudderlabs/rudder-iac/commit/bf85d9a192225b25fb8b87734fc0d03fda036245))
* add project rule for the duplicate local id validation ([#397](https://github.com/rudderlabs/rudder-iac/issues/397)) ([0383e65](https://github.com/rudderlabs/rudder-iac/commit/0383e65e9cfbfe251d43d2c2597a58f71747a776))
* add semantic validation rules for trackingplans and customtypes ([#395](https://github.com/rudderlabs/rudder-iac/issues/395)) ([9fd1823](https://github.com/rudderlabs/rudder-iac/commit/9fd182311e8e551ec4cff489dfbba7e970db68bb))
* add spec validation rules ([#362](https://github.com/rudderlabs/rudder-iac/issues/362)) ([a9feda6](https://github.com/rudderlabs/rudder-iac/commit/a9feda6df29b11f88e1368c038efdc504339bd9b))
* add template for pull request ([#416](https://github.com/rudderlabs/rudder-iac/issues/416)) ([8859e83](https://github.com/rudderlabs/rudder-iac/commit/8859e83f2e4951ca6c3fe0f892036abed86aba55))
* add version-aware rule contract and wire project syntax rules to supported versions ([#415](https://github.com/rudderlabs/rudder-iac/issues/415)) ([2009df3](https://github.com/rudderlabs/rudder-iac/commit/2009df30cfc68bf0f28db1a789b6f4abf002f9df))
* added relationship support to data graph provider ([#361](https://github.com/rudderlabs/rudder-iac/issues/361)) ([e7384d0](https://github.com/rudderlabs/rudder-iac/commit/e7384d06a0c589e2a1ac1553eaddb130167babd3))
* added support for rules and rules registry ([#344](https://github.com/rudderlabs/rudder-iac/issues/344)) ([613530b](https://github.com/rudderlabs/rudder-iac/commit/613530b2f525321b8da31ff4690cc06ae8200214))
* added support for spec syntax validation on custom types ([#381](https://github.com/rudderlabs/rudder-iac/issues/381)) ([f7115a5](https://github.com/rudderlabs/rudder-iac/commit/f7115a541330c2101423a151b7cbc3f1c63ade9d))
* added support for user defined validation functions ([#373](https://github.com/rudderlabs/rudder-iac/issues/373)) ([f88072f](https://github.com/rudderlabs/rudder-iac/commit/f88072f38fd675d7eaccce60a49c6cafec2a503c))
* added tracking plan spec syntax validation ([#382](https://github.com/rudderlabs/rudder-iac/issues/382)) ([5fe2cb7](https://github.com/rudderlabs/rudder-iac/commit/5fe2cb7930513c2898ddd3806bbdda557a29176b))
* added unniqueness check on the event and category resource from the graph ([#394](https://github.com/rudderlabs/rudder-iac/issues/394)) ([97d2264](https://github.com/rudderlabs/rudder-iac/commit/97d2264682200a9b263174d34f42be1595f5a1f1))
* **api:** initial data-graph API client ([#351](https://github.com/rudderlabs/rudder-iac/issues/351)) ([902356a](https://github.com/rudderlabs/rudder-iac/commit/902356ab021ad20acf21791028147dd40dd418cd))
* consolidate syncer integration to composite provider ([#353](https://github.com/rudderlabs/rudder-iac/issues/353)) ([14e698c](https://github.com/rudderlabs/rudder-iac/commit/14e698cd1e39548dd02559b37a4c745dea8af3a7))
* data graph provider foundation ([#359](https://github.com/rudderlabs/rudder-iac/issues/359)) ([0aa44ba](https://github.com/rudderlabs/rudder-iac/commit/0aa44ba710016e75f50fb412672ad39960d00565))
* implement handlers for transformation and library ([#339](https://github.com/rudderlabs/rudder-iac/issues/339)) ([e9de343](https://github.com/rudderlabs/rudder-iac/commit/e9de3430c849db83b82b219e8265d9bf48d64c7e))
* implement URN-based import metadata framework support ([#401](https://github.com/rudderlabs/rudder-iac/issues/401)) ([196c123](https://github.com/rudderlabs/rudder-iac/commit/196c12373313ac161f63ada0565d52ecacdbc6d7))
* import flow for transformations and libraries ([#358](https://github.com/rudderlabs/rudder-iac/issues/358)) ([0512f99](https://github.com/rudderlabs/rudder-iac/commit/0512f99e0625eed151ee314c0844358ed6860a29))
* initial setup for the spec migrator ([#327](https://github.com/rudderlabs/rudder-iac/issues/327)) ([6e940e4](https://github.com/rudderlabs/rudder-iac/commit/6e940e44eac0ac0491791cab047d253628c39145))
* javascript code parser for transformations ([#337](https://github.com/rudderlabs/rudder-iac/issues/337)) ([ed132e3](https://github.com/rudderlabs/rudder-iac/commit/ed132e3a3ddfe10f1b6ab7aed84140ddc238ca3c))
* migrate existing typed rules to version-aware variants ([#422](https://github.com/rudderlabs/rudder-iac/issues/422)) ([278c66e](https://github.com/rudderlabs/rudder-iac/commit/278c66e0691a849c0fda16a9d5472466eb536d2e))
* model support in data graph provider ([#360](https://github.com/rudderlabs/rudder-iac/issues/360)) ([9c2b7ea](https://github.com/rudderlabs/rudder-iac/commit/9c2b7eaa3033cb832a7cb984ca33f7cf78a0f03f))
* new generic provider and example provider to demonstrate the new framework ([#310](https://github.com/rudderlabs/rudder-iac/issues/310)) ([38f2176](https://github.com/rudderlabs/rudder-iac/commit/38f2176acec032e75c5848ee1539df1e20020fe9))
* optimise path indexer to be present on the rawspecs ([#406](https://github.com/rudderlabs/rudder-iac/issues/406)) ([c20aec5](https://github.com/rudderlabs/rudder-iac/commit/c20aec5b9efd775bb1d503080ae2a2d19d37da7a))
* provider implementation for transformations cli ([#352](https://github.com/rudderlabs/rudder-iac/issues/352)) ([49947de](https://github.com/rudderlabs/rudder-iac/commit/49947def89e03daf168e28c295c273e40ccd6e9d))
* python parser implementation ([#389](https://github.com/rudderlabs/rudder-iac/issues/389)) ([a058d93](https://github.com/rudderlabs/rudder-iac/commit/a058d93f3bce938f9f102ee0fe3b87542d7cc85f))
* test command implementation structure ([#371](https://github.com/rudderlabs/rudder-iac/issues/371)) ([f5d12ff](https://github.com/rudderlabs/rudder-iac/commit/f5d12fff38cf89afe4f52e8d8ebab5743b4b8479))
* test command orchestrator ([#372](https://github.com/rudderlabs/rudder-iac/issues/372)) ([8273e84](https://github.com/rudderlabs/rudder-iac/commit/8273e84e62612dc751b7552ac5b55dda997008d2))
* validation engine ([#357](https://github.com/rudderlabs/rudder-iac/issues/357)) ([25458a8](https://github.com/rudderlabs/rudder-iac/commit/25458a8fbfdaebf36e53da06056a2153d68ea44b))


### Bug Fixes

* added validation rules which were present in the previous validation but not in new ([#402](https://github.com/rudderlabs/rudder-iac/issues/402)) ([887ff3d](https://github.com/rudderlabs/rudder-iac/commit/887ff3dc3f494930a53ac74cc0a448105eec4d9c))
* dereference PropertyRefs in update and delete operations ([#399](https://github.com/rudderlabs/rudder-iac/issues/399)) ([764c1de](https://github.com/rudderlabs/rudder-iac/commit/764c1de07ffaaaeb0c6062112478dae120823666))
* ensure terminal state restored on all apply exit paths ([#429](https://github.com/rudderlabs/rudder-iac/issues/429)) ([ccaabc0](https://github.com/rudderlabs/rudder-iac/commit/ccaabc0b012f59f8bbe22de66962ae758d7b2760))
* fix default value for additionalProps to false for an array type property without itemTypes ([#400](https://github.com/rudderlabs/rudder-iac/issues/400)) ([1dc7dc0](https://github.com/rudderlabs/rudder-iac/commit/1dc7dc02cbf8c5a6cfe2b0e247f6ce1dcba4a403))
* fix QA issues ([#392](https://github.com/rudderlabs/rudder-iac/issues/392)) ([72d841d](https://github.com/rudderlabs/rudder-iac/commit/72d841d30d1e9786707448f7f7a64343e037f539))
* include dependencies in remote resource state ([#388](https://github.com/rudderlabs/rudder-iac/issues/388)) ([f0741e9](https://github.com/rudderlabs/rudder-iac/commit/f0741e98148dae22f2d24a68ca25eec63117d362))
* **migrate-spec:** dont add empty fields to the migrated YAMLs ([#396](https://github.com/rudderlabs/rudder-iac/issues/396)) ([82ced3d](https://github.com/rudderlabs/rudder-iac/commit/82ced3d6943dd42aeb06af821faf21d8a3d4ce64))
* new library resource creation ([#423](https://github.com/rudderlabs/rudder-iac/issues/423)) ([2289ce4](https://github.com/rudderlabs/rudder-iac/commit/2289ce49ba0c62ae09eaaa8d1d4cd7d7cc1dee5b))
* remoteID resolution for importable resources ([#414](https://github.com/rudderlabs/rudder-iac/issues/414)) ([d7ddc47](https://github.com/rudderlabs/rudder-iac/commit/d7ddc4788c7be83f62e4169bf52d94d2184ac3e7))
* revamp the config validation for custom types and property ([#386](https://github.com/rudderlabs/rudder-iac/issues/386)) ([7ff3e91](https://github.com/rudderlabs/rudder-iac/commit/7ff3e916d27afb9e16b6924d0b5eb56c6829d7da))
* transformation delete before publish using deferred deletes ([#407](https://github.com/rudderlabs/rudder-iac/issues/407)) ([c8d6783](https://github.com/rudderlabs/rudder-iac/commit/c8d67832165411c77ea2d014be92dc5836281b5a))
* validations based on QA feedback ([#409](https://github.com/rudderlabs/rudder-iac/issues/409)) ([144ad32](https://github.com/rudderlabs/rudder-iac/commit/144ad32782cc0ae9f1d30c9057f7a0f97ac2c430))


### Miscellaneous

* add batch test api to transformations client ([#368](https://github.com/rudderlabs/rudder-iac/issues/368)) ([cb4592e](https://github.com/rudderlabs/rudder-iac/commit/cb4592ea80e79effffba06492b5c4870a307c822))
* add CLAUDE.md for the repository as a starting point ([#330](https://github.com/rudderlabs/rudder-iac/issues/330)) ([723ccbb](https://github.com/rudderlabs/rudder-iac/commit/723ccbb0216335ed5725b770ea0abc5f8d01bad1))
* add models for transformation and library ([#338](https://github.com/rudderlabs/rudder-iac/issues/338)) ([b951640](https://github.com/rudderlabs/rudder-iac/commit/b95164073b5d9922b531e1713a0fa5dd5e7cbaf9))
* add specs for transformation and library ([#336](https://github.com/rudderlabs/rudder-iac/issues/336)) ([91e5bdf](https://github.com/rudderlabs/rudder-iac/commit/91e5bdf80c13200fa256fe53c92d3ffdcbbd2c1a))
* add support to apply common migrations to all specs ([#342](https://github.com/rudderlabs/rudder-iac/issues/342)) ([c9d019b](https://github.com/rudderlabs/rudder-iac/commit/c9d019b0b35faf5612beec61911e72c9721c149a))
* capture error message too from api errors ([#384](https://github.com/rudderlabs/rudder-iac/issues/384)) ([1208166](https://github.com/rudderlabs/rudder-iac/commit/1208166d3a3aaed0389d6b9d368259d522a2b337))
* change kind for tracking plans from tp to tracking-plan + include events and category specs while migrating ([#379](https://github.com/rudderlabs/rudder-iac/issues/379)) ([c2a5836](https://github.com/rudderlabs/rudder-iac/commit/c2a583633380fb54919a53b37a0e48ef0855bf6c))
* convert path based references to URN based references ([#366](https://github.com/rudderlabs/rudder-iac/issues/366)) ([f88e83f](https://github.com/rudderlabs/rudder-iac/commit/f88e83f78abd943931dcf0b4a7861d28438dcb31))
* **custom-types:** convert variant default from array of properties to object ([#370](https://github.com/rudderlabs/rudder-iac/issues/370)) ([229c31a](https://github.com/rudderlabs/rudder-iac/commit/229c31a6b6ce01d5f2c23249402d8cdf703d838b))
* **custom-types:** rename $ref field to property ([#369](https://github.com/rudderlabs/rudder-iac/issues/369)) ([320a2a1](https://github.com/rudderlabs/rudder-iac/commit/320a2a1d46cb0a4e84dd8577aa4c4a81d0dc0e6d))
* display test suite results for transformation tests ([#391](https://github.com/rudderlabs/rudder-iac/issues/391)) ([022715d](https://github.com/rudderlabs/rudder-iac/commit/022715dde690e2d9dff7520ed702c30d9578d782))
* enable gosec security linter ([#403](https://github.com/rudderlabs/rudder-iac/issues/403)) ([6c28bc9](https://github.com/rudderlabs/rudder-iac/commit/6c28bc93f7ef1b2a65459f26c677148fdbd9085f))
* experimental flag to support transformations ([#390](https://github.com/rudderlabs/rudder-iac/issues/390)) ([e7249a7](https://github.com/rudderlabs/rudder-iac/commit/e7249a7e2a524a47cb4ca9304e0f88a23f9d6ceb))
* **import:** create references in the new format ([#380](https://github.com/rudderlabs/rudder-iac/issues/380)) ([e327442](https://github.com/rudderlabs/rudder-iac/commit/e327442fb13e25b6584cbac9636392e3620514dd))
* include spec directory in model ([#367](https://github.com/rudderlabs/rudder-iac/issues/367)) ([fdf0ac1](https://github.com/rudderlabs/rudder-iac/commit/fdf0ac1e0776f755f6bdb02161f0301e6573b088))
* integrate test flow in apply cmd ([#411](https://github.com/rudderlabs/rudder-iac/issues/411)) ([e36fd16](https://github.com/rudderlabs/rudder-iac/commit/e36fd167dde172b9b45e1687fa84627cf84ba530))
* **properties:** read array itemType/itemTypes via dedicated field ([#363](https://github.com/rudderlabs/rudder-iac/issues/363)) ([6c82f1f](https://github.com/rudderlabs/rudder-iac/commit/6c82f1fabb6bcf50e4cdbf4033d882a81dcd8c0c))
* **properties:** split type field into type and types ([#348](https://github.com/rudderlabs/rudder-iac/issues/348)) ([5546c83](https://github.com/rudderlabs/rudder-iac/commit/5546c8373b8b882b926c3697798a19be0d30868d))
* **propertySpec:** rename propConfig to config and transform config fields to snakecase ([#346](https://github.com/rudderlabs/rudder-iac/issues/346)) ([2248159](https://github.com/rudderlabs/rudder-iac/commit/22481596651cdb27b4d60f39a3666781e98614db))
* refine test results display with titles and sections ([#420](https://github.com/rudderlabs/rudder-iac/issues/420)) ([a9acb60](https://github.com/rudderlabs/rudder-iac/commit/a9acb60ff8840688d93a618d524b63fe020c54f7))
* remove transfromations experimental flag and support only v1 spec ([#424](https://github.com/rudderlabs/rudder-iac/issues/424)) ([cfd0dd9](https://github.com/rudderlabs/rudder-iac/commit/cfd0dd94c0d9b763e64fb51ef92a89dcec19b282))
* test command integration to cli root ([#408](https://github.com/rudderlabs/rudder-iac/issues/408)) ([708c626](https://github.com/rudderlabs/rudder-iac/commit/708c62640af7ee5d346c2bbbc56e7f49e97e4098))
* text formatter to import transformations code ([#355](https://github.com/rudderlabs/rudder-iac/issues/355)) ([da46162](https://github.com/rudderlabs/rudder-iac/commit/da46162b4a9d4ff825b26e85988522c222d7267a))
* **tracking-plans:** migrate $ref fields to semantically named reference fields ([#378](https://github.com/rudderlabs/rudder-iac/issues/378)) ([804128d](https://github.com/rudderlabs/rudder-iac/commit/804128d343bb26a133c660674ad1f34c7cdcea15))
* **tracking-plans:** restructure rules.event to a direct reference field + add nested fields to rules ([#375](https://github.com/rudderlabs/rudder-iac/issues/375)) ([8b1bdff](https://github.com/rudderlabs/rudder-iac/commit/8b1bdff88c0e01df147ac366255b20a986ea4bbb))
* transformations cli client ([#335](https://github.com/rudderlabs/rudder-iac/issues/335)) ([a0c0850](https://github.com/rudderlabs/rudder-iac/commit/a0c0850ea731b15227c4134b94b2f94c2729bef0))

## [0.12.1](https://github.com/rudderlabs/rudder-iac/compare/v0.12.0...v0.12.1) (2025-12-18)


### Miscellaneous

* additionalProperties for custom type props should default to false ([#323](https://github.com/rudderlabs/rudder-iac/issues/323)) ([698f30d](https://github.com/rudderlabs/rudder-iac/commit/698f30dd0d78fdadb0a215cb91325f070cb81bb0))
* take additionalProps into account when diffing TPE props ([#321](https://github.com/rudderlabs/rudder-iac/issues/321)) ([9d256c2](https://github.com/rudderlabs/rudder-iac/commit/9d256c23cfbfcb77fd4d9379153dcb86c295af21))

## [0.12.0](https://github.com/rudderlabs/rudder-iac/compare/v0.11.2...v0.12.0) (2025-12-15)


### Features

* batched trackingplan event update requests ([#308](https://github.com/rudderlabs/rudder-iac/issues/308)) ([b559f7e](https://github.com/rudderlabs/rudder-iac/commit/b559f7e469f8833e0a5c67b6945b391ea7a1e934))
* **cli:** add strict validation to reject unknown fields in YAML specs ([#315](https://github.com/rudderlabs/rudder-iac/issues/315)) ([29349e1](https://github.com/rudderlabs/rudder-iac/commit/29349e138706ac1e80818c240e16fca42130b942))
* experimental public package to expose project loading ([#309](https://github.com/rudderlabs/rudder-iac/issues/309)) ([640b323](https://github.com/rudderlabs/rudder-iac/commit/640b32340b71d94e80fdae12d3ed1d5473c187f3))
* improved apply command with concurrent execution ([#298](https://github.com/rudderlabs/rudder-iac/issues/298)) ([e917a2f](https://github.com/rudderlabs/rudder-iac/commit/e917a2f742591867f4995a39dc4ea44939dc429e))
* remove the constraints on the ordering of the event states ([#292](https://github.com/rudderlabs/rudder-iac/issues/292)) ([6343b6c](https://github.com/rudderlabs/rudder-iac/commit/6343b6c135f208e69e5a827c865ff95139ee1769))
* track CI/CD vs local execution context  ([#319](https://github.com/rudderlabs/rudder-iac/issues/319)) ([024be1d](https://github.com/rudderlabs/rudder-iac/commit/024be1d0023e910310d4cb29eefecb656a99f357))
* use rebuildSchemas=false to fetch latest mappings ([#286](https://github.com/rudderlabs/rudder-iac/issues/286)) ([b493933](https://github.com/rudderlabs/rudder-iac/commit/b493933bddc690525879ece3f0044c775fe7662e))
* **validation:** detect circular dependencies between resources ([#318](https://github.com/rudderlabs/rudder-iac/issues/318)) ([df81c70](https://github.com/rudderlabs/rudder-iac/commit/df81c701cc930743f88cc2e478d09f28b24c3bc3))


### Bug Fixes

* add tests for skipping sources with no external state in load resources from remote ([#296](https://github.com/rudderlabs/rudder-iac/issues/296)) ([f902543](https://github.com/rudderlabs/rudder-iac/commit/f9025437856ea36f2879a6c94c76bd39986e3218))


### Miscellaneous

* add test for the tasker framework ([#311](https://github.com/rudderlabs/rudder-iac/issues/311)) ([8c12c68](https://github.com/rudderlabs/rudder-iac/commit/8c12c6805ef597d6ca07c6efabe9837ddfd42898))
* allow setting additonalProperties for nested properties ([#297](https://github.com/rudderlabs/rudder-iac/issues/297)) ([d3b5c97](https://github.com/rudderlabs/rudder-iac/commit/d3b5c972d452f396613523e0cc403b0ff71fa55f))
* clean up provider interfaces ([#306](https://github.com/rudderlabs/rudder-iac/issues/306)) ([a375541](https://github.com/rudderlabs/rudder-iac/commit/a3755415e53c511af52f3fe0ecc213924709afd0))
* enable concurrent syncs e2e test ([#313](https://github.com/rudderlabs/rudder-iac/issues/313)) ([6bf74c3](https://github.com/rudderlabs/rudder-iac/commit/6bf74c321691021a16893a5ba2a7279239c0dfa0))
* moved resources package outside syncer  ([#303](https://github.com/rudderlabs/rudder-iac/issues/303)) ([be4b08d](https://github.com/rudderlabs/rudder-iac/commit/be4b08d64af88fd8084d67080d86f568ef161876))
* remove deprecated read/load/put/delete State operations ([#301](https://github.com/rudderlabs/rudder-iac/issues/301)) ([3dcda73](https://github.com/rudderlabs/rudder-iac/commit/3dcda73475ea4051885a84d5cd9af2d992de08f5))
* **typer:** refactor kotlin tests to use the actual SDK for validations ([#253](https://github.com/rudderlabs/rudder-iac/issues/253)) ([332e9a2](https://github.com/rudderlabs/rudder-iac/commit/332e9a24d847299391aa8129726fe7ecfc29a431))
* unify import implementations of bulk workspace import and single resource retl import ([#307](https://github.com/rudderlabs/rudder-iac/issues/307)) ([6d5842a](https://github.com/rudderlabs/rudder-iac/commit/6d5842aa792120217c379eb6fea53bb542deba8f))

## [0.11.2](https://github.com/rudderlabs/rudder-iac/compare/v0.11.1...v0.11.2) (2025-11-18)


### Bug Fixes

* filter the list of sources which have no externalID set ([#294](https://github.com/rudderlabs/rudder-iac/issues/294)) ([da8b538](https://github.com/rudderlabs/rudder-iac/commit/da8b53891b3e7a3f49cd72c361f6cd51d84d3111))

## [0.11.1](https://github.com/rudderlabs/rudder-iac/compare/v0.11.0...v0.11.1) (2025-11-14)


### Bug Fixes

* use 1.24.0 go version when running releaser ([#289](https://github.com/rudderlabs/rudder-iac/issues/289)) ([edba33c](https://github.com/rudderlabs/rudder-iac/commit/edba33c2126205c153443db588be47c93d60194f))

## [0.11.0](https://github.com/rudderlabs/rudder-iac/compare/v0.10.0...v0.11.0) (2025-11-14)


### Features

* add ability to import custom types from upstream ([#213](https://github.com/rudderlabs/rudder-iac/issues/213)) ([2d2e4ec](https://github.com/rudderlabs/rudder-iac/commit/2d2e4ecfb04c4b72c9edcd341fe947fcd5aad0c9))
* add APIs for event stream tracking plan connections ([#182](https://github.com/rudderlabs/rudder-iac/issues/182)) ([12003ac](https://github.com/rudderlabs/rudder-iac/commit/12003acb1cac03819fc68c00da91e04ac3f385f6))
* add conconcurrency flag to apply and destroy commands ([#186](https://github.com/rudderlabs/rudder-iac/issues/186)) ([5c2258a](https://github.com/rudderlabs/rudder-iac/commit/5c2258aed9db54da3c068b0a7f6d193a19ad4768))
* add CRUD APIs for event stream sources ([#172](https://github.com/rudderlabs/rudder-iac/issues/172)) ([220267f](https://github.com/rudderlabs/rudder-iac/commit/220267fe697ea855f1042edaee38aa6ac1ef57b3))
* add Enabled field to create RETL source requests ([#175](https://github.com/rudderlabs/rudder-iac/issues/175)) ([4232437](https://github.com/rudderlabs/rudder-iac/commit/423243702dce72541c199bf83c0bd3680825f1d4))
* add support for event stream source governance validations ([#190](https://github.com/rudderlabs/rudder-iac/issues/190)) ([71ecef8](https://github.com/rudderlabs/rudder-iac/commit/71ecef8c66537f97de44373494e5dd5833af5b15))
* add support for running operations concurrently ([#167](https://github.com/rudderlabs/rudder-iac/issues/167)) ([cae599c](https://github.com/rudderlabs/rudder-iac/commit/cae599c52a751d2a6035e0a4cb96711dc1376f8a))
* add tests for the import handler for the data catalog entities ([#244](https://github.com/rudderlabs/rudder-iac/issues/244)) ([756e609](https://github.com/rudderlabs/rudder-iac/commit/756e609fae6841e00ae139ed9314bc6a841bdb7e))
* add validations for invalid tracking plan references in event stream sources ([#224](https://github.com/rudderlabs/rudder-iac/issues/224)) ([a36c0fb](https://github.com/rudderlabs/rudder-iac/commit/a36c0fb652b21dcc82afae210676532014f3608f))
* added ability to validate spec in terms of import metadata at global level ([#248](https://github.com/rudderlabs/rudder-iac/issues/248)) ([8f2cc38](https://github.com/rudderlabs/rudder-iac/commit/8f2cc38ef387c3515fb7ed041868c5776c09a77d))
* added base support for importing categories in the system ([#215](https://github.com/rudderlabs/rudder-iac/issues/215)) ([21ea8cf](https://github.com/rudderlabs/rudder-iac/commit/21ea8cf4021d6a64b8a082068d99404fc1ebe72c))
* added formatter with ability to format data of specific extension ([#206](https://github.com/rudderlabs/rudder-iac/issues/206)) ([b6ae6ca](https://github.com/rudderlabs/rudder-iac/commit/b6ae6ca815e66b0fbd80e6f73a16af8dbffb752d))
* added spinner for the import flow to have a visual feedback when importing ([#229](https://github.com/rudderlabs/rudder-iac/issues/229)) ([a87a8a7](https://github.com/rudderlabs/rudder-iac/commit/a87a8a7824e4f26e15a36996408b1e9750e37210))
* added support for listoptions to filter the entities when fetching from upstream ([#274](https://github.com/rudderlabs/rudder-iac/issues/274)) ([db7de88](https://github.com/rudderlabs/rudder-iac/commit/db7de88064c20e8b9eb5244685bc0fbcc297b403))
* error out on importing if the directory for import already exists ([#220](https://github.com/rudderlabs/rudder-iac/issues/220)) ([4b14ea3](https://github.com/rudderlabs/rudder-iac/commit/4b14ea3970a935e881bc60138be3465f43c76a2d))
* implement event-stream-source provider ([#181](https://github.com/rudderlabs/rudder-iac/issues/181)) ([58a9da9](https://github.com/rudderlabs/rudder-iac/commit/58a9da99034f63d5e426394295e160083698f27f))
* implement import operation for event stream sources ([#241](https://github.com/rudderlabs/rudder-iac/issues/241)) ([b5f5dd7](https://github.com/rudderlabs/rudder-iac/commit/b5f5dd7438c7517e0cbb1fc62205b7f461e38fe4))
* implement new import flow for sql models ([#249](https://github.com/rudderlabs/rudder-iac/issues/249)) ([d9e483a](https://github.com/rudderlabs/rudder-iac/commit/d9e483a6a7a277e09f2037fb4f436db30de05a20))
* import functionality for event stream sources ([#218](https://github.com/rudderlabs/rudder-iac/issues/218)) ([c93cbc3](https://github.com/rudderlabs/rudder-iac/commit/c93cbc3b89a0cfa8de4439372bfdb292e136645c))
* import tracking plans ([#221](https://github.com/rudderlabs/rudder-iac/issues/221)) ([e7ef563](https://github.com/rudderlabs/rudder-iac/commit/e7ef563c1a4ab5d1cda9b498343fcae974af0b31))
* parallelise the startup of the cli and import ([#278](https://github.com/rudderlabs/rudder-iac/issues/278)) ([b178a5a](https://github.com/rudderlabs/rudder-iac/commit/b178a5a655ca885b316924b18f780554d091e51e))
* prevent importing workspace when detected changes not synced ([#219](https://github.com/rudderlabs/rudder-iac/issues/219)) ([9650787](https://github.com/rudderlabs/rudder-iac/commit/96507876703258b044df4e713960c4b936405a52))
* **retl:** add external ID support to RETL sources ([#227](https://github.com/rudderlabs/rudder-iac/issues/227)) ([c787ed3](https://github.com/rudderlabs/rudder-iac/commit/c787ed362cdb697fabcdb32847230580e66dda25))
* ruddertyper orchestrating component ([#183](https://github.com/rudderlabs/rudder-iac/issues/183)) ([3000ff7](https://github.com/rudderlabs/rudder-iac/commit/3000ff744133831817b023e403423b9883d625aa))
* separate out the importable resources in the print diff ([#201](https://github.com/rudderlabs/rudder-iac/issues/201)) ([2670ca1](https://github.com/rudderlabs/rudder-iac/commit/2670ca15dba01e04aedb6210081bcec8cad0ce5c))
* show listing table for all tracking plans ([#225](https://github.com/rudderlabs/rudder-iac/issues/225)) ([f1c2b3f](https://github.com/rudderlabs/rudder-iac/commit/f1c2b3ff46e3d891176b3f2f18ae120dcb3531d3))
* turn on statelessCLI by default ([#256](https://github.com/rudderlabs/rudder-iac/issues/256)) ([83b8fad](https://github.com/rudderlabs/rudder-iac/commit/83b8fadc575d8d13b95dd81874ab5bfa874aa87b))
* **type:** improved handling of Kotlin keywords ([#232](https://github.com/rudderlabs/rudder-iac/issues/232)) ([d339bb4](https://github.com/rudderlabs/rudder-iac/commit/d339bb44b61f9eb726563a315488c5f1d5ce98a2))
* **typer:** add enum & arrays support for Kotlin generator ([#196](https://github.com/rudderlabs/rudder-iac/issues/196)) ([8e8c7d5](https://github.com/rudderlabs/rudder-iac/commit/8e8c7d5a745ec28fba50d617629b0d44819d6efe))
* **typer:** add support for properties and arrays with multiple types ([#208](https://github.com/rudderlabs/rudder-iac/issues/208)) ([caad086](https://github.com/rudderlabs/rudder-iac/commit/caad086a3ed2a1bbd5cae75f27cc0d5fe1814ed2))
* **typer:** additional check for plans with multiple variants (not supported) ([#233](https://github.com/rudderlabs/rudder-iac/issues/233)) ([f02ad6e](https://github.com/rudderlabs/rudder-iac/commit/f02ad6e71965a1ffe0e603fab696be13fda090a7))
* **typer:** discriminator default value for non string types ([#234](https://github.com/rudderlabs/rudder-iac/issues/234)) ([1a03efe](https://github.com/rudderlabs/rudder-iac/commit/1a03efec43b84fd9739d3db491cb89562539758f))
* **typer:** extended Kotlin custom types support ([#203](https://github.com/rudderlabs/rudder-iac/issues/203)) ([4d96278](https://github.com/rudderlabs/rudder-iac/commit/4d96278455249127a2ba5aa4354646585aff1a47))
* **typer:** improved kotlin docs ([#269](https://github.com/rudderlabs/rudder-iac/issues/269)) ([8890c03](https://github.com/rudderlabs/rudder-iac/commit/8890c03ac85922ffe82739455294e43dfa0d45ab))
* **typer:** improved kotlin KDocs in generated code ([#261](https://github.com/rudderlabs/rudder-iac/issues/261)) ([1d78bc4](https://github.com/rudderlabs/rudder-iac/commit/1d78bc4b555c7bae10cd9bbac13cf2cd61e7439e))
* **typer:** introduced platform options framework to support custom package names for kotlin ([#258](https://github.com/rudderlabs/rudder-iac/issues/258)) ([3fbfecf](https://github.com/rudderlabs/rudder-iac/commit/3fbfecf4524e9d72f53dc6ea42cf66dfe90f1148))
* **typer:** kotlin generated code supports user provided RudderOptions ([#257](https://github.com/rudderlabs/rudder-iac/issues/257)) ([e1dcb0c](https://github.com/rudderlabs/rudder-iac/commit/e1dcb0c3fbdb4dd9067f70aa5cc79e4d5e6be6f0))
* **typer:** kotlin generation now does not depend on org.jetbrains.kotlin.plugin.serialization for serialization ([#262](https://github.com/rudderlabs/rudder-iac/issues/262)) ([322eb6e](https://github.com/rudderlabs/rudder-iac/commit/322eb6eb31e94b13902c6b7cdea486073c1d1608))
* **typer:** kotlin generator adds ruddertyper context to events ([#202](https://github.com/rudderlabs/rudder-iac/issues/202)) ([61a80b7](https://github.com/rudderlabs/rudder-iac/commit/61a80b712232c5415223afb427db6c771ec3afad))
* **typer:** proper unicode support in Kotlin generated code ([#235](https://github.com/rudderlabs/rudder-iac/issues/235)) ([c52ac1c](https://github.com/rudderlabs/rudder-iac/commit/c52ac1cd29164414f6bedcc009cccd6ea25488bd))
* **typer:** rudder typer adds a disclaimer comment in generated code ([#254](https://github.com/rudderlabs/rudder-iac/issues/254)) ([2fca1f7](https://github.com/rudderlabs/rudder-iac/commit/2fca1f7d225cff0108f99d2db273e8a164df76b1))
* **typer:** rudder typer support for null types ([#251](https://github.com/rudderlabs/rudder-iac/issues/251)) ([75ae5ad](https://github.com/rudderlabs/rudder-iac/commit/75ae5ad3894de74754e5ceb2b7e3b5a1d7e91e93))
* **typer:** rudder typer variants sealed classes ([#205](https://github.com/rudderlabs/rudder-iac/issues/205)) ([d0a21cb](https://github.com/rudderlabs/rudder-iac/commit/d0a21cbbbfd3ec85c45bc023cbe0481da66feb46))
* **typer:** support for 'context.traits' identity section ([#266](https://github.com/rudderlabs/rudder-iac/issues/266)) ([a023bc0](https://github.com/rudderlabs/rudder-iac/commit/a023bc0981c15ae32b13cbe5a276b0610597a6c8))
* **typer:** support for json schema based plan provider ([#193](https://github.com/rudderlabs/rudder-iac/issues/193)) ([655aab8](https://github.com/rudderlabs/rudder-iac/commit/655aab857c38a263f4b6d4c39257b9150336b18b))
* **typer:** support for nested objects in Kotlin generation ([#204](https://github.com/rudderlabs/rudder-iac/issues/204)) ([b79f397](https://github.com/rudderlabs/rudder-iac/commit/b79f397969e77f61e89a86d25fb6b4604499d7ce))
* **typer:** typer command to execute rudder typer bindings generation ([#197](https://github.com/rudderlabs/rudder-iac/issues/197)) ([ad1dbbc](https://github.com/rudderlabs/rudder-iac/commit/ad1dbbc8b9b80e41d0383cad0b97e0ebfda90a9c))
* use new event stream sources APIs ([#188](https://github.com/rudderlabs/rudder-iac/issues/188)) ([86e7c65](https://github.com/rudderlabs/rudder-iac/commit/86e7c65c17c143c564778dc2623a4b116063fd68))


### Bug Fixes

* add missing variant support trackingplan ([#236](https://github.com/rudderlabs/rudder-iac/issues/236)) ([95a8007](https://github.com/rudderlabs/rudder-iac/commit/95a800775f159cbb364e486a826992f7a10c82c1))
* add the custom type as a reference instead of using its name for array of custom types ([#255](https://github.com/rudderlabs/rudder-iac/issues/255)) ([c89e49c](https://github.com/rudderlabs/rudder-iac/commit/c89e49cac7f650e9e436d097b23321a4d5b61872))
* api error to determine if feature is not enabled ([#265](https://github.com/rudderlabs/rudder-iac/issues/265)) ([b64cd05](https://github.com/rudderlabs/rudder-iac/commit/b64cd052bc37a8c2fc67fc9f896f613785e4e791))
* bug while fetching tracking plans with more than 50 pages ([#287](https://github.com/rudderlabs/rudder-iac/issues/287)) ([a4313f5](https://github.com/rudderlabs/rudder-iac/commit/a4313f5efa30bae56e41ceec49c8290e111c82a5))
* building state fails if tracking plan connected to source lacks external id ([#242](https://github.com/rudderlabs/rudder-iac/issues/242)) ([13abbeb](https://github.com/rudderlabs/rudder-iac/commit/13abbeb1ed5e832f3bc21243df06db4ff854a9c9))
* check arrayItemType in addition to property's name and type while validating a project ([#263](https://github.com/rudderlabs/rudder-iac/issues/263)) ([1cbcf91](https://github.com/rudderlabs/rudder-iac/commit/1cbcf9100bb0559f4b6dfe57fb7e828d5857a9c9))
* copy the config before attaching it to state ([#250](https://github.com/rudderlabs/rudder-iac/issues/250)) ([77451b5](https://github.com/rudderlabs/rudder-iac/commit/77451b55b55aab5194d4bee9febc10779151520d))
* enabled field of EventStreamSource is defaulting to false ([#207](https://github.com/rudderlabs/rudder-iac/issues/207)) ([1f84442](https://github.com/rudderlabs/rudder-iac/commit/1f84442fcf7e2ea5130b7bf4d20da28e53990b41))
* fixed an issue during event stream source import when connected to an already managed tracking plan ([#264](https://github.com/rudderlabs/rudder-iac/issues/264)) ([ccad83d](https://github.com/rudderlabs/rudder-iac/commit/ccad83d89babda19d793e917c6e4d4548a06ffaf))
* handle dependencies between CLI managed and non CLI managed resources ([#243](https://github.com/rudderlabs/rudder-iac/issues/243)) ([9e6c85d](https://github.com/rudderlabs/rudder-iac/commit/9e6c85d5b84f85052d0c05fc1fbbe17d4ba58885))
* incorrect field type used when configuring tracking plan connection ([#212](https://github.com/rudderlabs/rudder-iac/issues/212)) ([74cd314](https://github.com/rudderlabs/rudder-iac/commit/74cd314ba4e0c2b0ef75721a15253b37564fbbc9))
* incorrect response schema used in get event stream sources API ([#209](https://github.com/rudderlabs/rudder-iac/issues/209)) ([dfe7aca](https://github.com/rudderlabs/rudder-iac/commit/dfe7aca4d03b908c07629a498c0f861df649575e))
* make property type as optional in validation ([#223](https://github.com/rudderlabs/rudder-iac/issues/223)) ([bfc1013](https://github.com/rudderlabs/rudder-iac/commit/bfc10136429abc475125eae23f1abf2f4b88ac69))
* move the e2e tests to generic apply and destroy ([#211](https://github.com/rudderlabs/rudder-iac/issues/211)) ([6415b95](https://github.com/rudderlabs/rudder-iac/commit/6415b95d49035ccfaa05de6c9fa017cdc60e3d2a))
* ordering for the trackingplan spec test ([#247](https://github.com/rudderlabs/rudder-iac/issues/247)) ([9ce8115](https://github.com/rudderlabs/rudder-iac/commit/9ce81154158487c0af6708879bcb42c11a789fb4))
* panic when casting tracking plan version to float64 ([#210](https://github.com/rudderlabs/rudder-iac/issues/210)) ([7ed1701](https://github.com/rudderlabs/rudder-iac/commit/7ed1701f43101273e7e65ac819d5ffe8bb1deef7))
* process to load state using the stateless cli ([#245](https://github.com/rudderlabs/rudder-iac/issues/245)) ([9474428](https://github.com/rudderlabs/rudder-iac/commit/94744282d047d10b77cd87f3af3b3ee5716eb959))
* reference calculation for the trackingplans and add tests ([#228](https://github.com/rudderlabs/rudder-iac/issues/228)) ([97b0f32](https://github.com/rudderlabs/rudder-iac/commit/97b0f3275507c5f869ea1a2aa65a0cabe8ec7494))
* resolve reference for trackingplan correctly ([#230](https://github.com/rudderlabs/rudder-iac/issues/230)) ([aa984d8](https://github.com/rudderlabs/rudder-iac/commit/aa984d881030438d896a9f3f2b5d8ccc969d6da3))
* set identitySection to properties by default if it is not explicitly set in the project YAMLs ([#217](https://github.com/rudderlabs/rudder-iac/issues/217)) ([62ca1c7](https://github.com/rudderlabs/rudder-iac/commit/62ca1c787db1b27a45b65182bf3d4d30be92c390))
* tests failing in main branch ([#187](https://github.com/rudderlabs/rudder-iac/issues/187)) ([a3dca92](https://github.com/rudderlabs/rudder-iac/commit/a3dca923ed9835f6604a2c491d6e06c419b390eb))
* **typer:** correct serialization of Kotlin enums of non-string types ([#240](https://github.com/rudderlabs/rudder-iac/issues/240)) ([e7a2d1b](https://github.com/rudderlabs/rudder-iac/commit/e7a2d1b7a092562cbe044dc23715874e3bee1181))
* **typer:** fixed bug where custom types only referenced in array item types where not considered during code generation ([#277](https://github.com/rudderlabs/rudder-iac/issues/277)) ([2a22ce3](https://github.com/rudderlabs/rudder-iac/commit/2a22ce384de4f560be734faa076566b5cec52961))
* **typer:** fixed bug with Kotlin property name sanitization and collision handling ([#279](https://github.com/rudderlabs/rudder-iac/issues/279)) ([423ff29](https://github.com/rudderlabs/rudder-iac/commit/423ff29b9bebf2cdbf38188adb8f8c6740c19385))
* **typer:** fixed bug with missing serializers for Lists of Lists ([#288](https://github.com/rudderlabs/rudder-iac/issues/288)) ([347a11f](https://github.com/rudderlabs/rudder-iac/commit/347a11f633005d4effbac1c06e5230f5cd0ba3ea))
* **typer:** fixed issue with custom types nested in custom type arrays ([#283](https://github.com/rudderlabs/rudder-iac/issues/283)) ([1b2b6c8](https://github.com/rudderlabs/rudder-iac/commit/1b2b6c80d3dbe4a55a4134ea6ae69a51703a5e42))
* **typer:** issue with rudderanalytics method name collision ([#268](https://github.com/rudderlabs/rudder-iac/issues/268)) ([9e4dcbf](https://github.com/rudderlabs/rudder-iac/commit/9e4dcbfe701a46e914154ee7b58dd394f7c43a95))
* **typer:** proper escape of comments and strings in Kotlin generation ([#237](https://github.com/rudderlabs/rudder-iac/issues/237)) ([d45d23f](https://github.com/rudderlabs/rudder-iac/commit/d45d23f5b723ba51842d5e1aa5ab99eb58271b2a))
* **typer:** proper handling of $ character in kotlin literals ([#267](https://github.com/rudderlabs/rudder-iac/issues/267)) ([c84786d](https://github.com/rudderlabs/rudder-iac/commit/c84786d59d846f124520d1fc89e14d74d4da7af3))
* **typer:** proper handling of object types to avoid empty data classes ([#238](https://github.com/rudderlabs/rudder-iac/issues/238)) ([6e502b1](https://github.com/rudderlabs/rudder-iac/commit/6e502b1e353fbb504040828d0536ca50584e459c))
* **typer:** rules with unsupported identity sections are skipped instead of generating failed code ([#285](https://github.com/rudderlabs/rudder-iac/issues/285)) ([a0b22c3](https://github.com/rudderlabs/rudder-iac/commit/a0b22c3b18a7031405f31f37300b6d521c6bd693))
* **typer:** use common naming scope for all generated kotlin types ([#231](https://github.com/rudderlabs/rudder-iac/issues/231)) ([1c7ddd1](https://github.com/rudderlabs/rudder-iac/commit/1c7ddd1c22a1d60870f1ee0894d8325bc699d8ab))
* validation fixes for advanced types ([#252](https://github.com/rudderlabs/rudder-iac/issues/252)) ([af27f35](https://github.com/rudderlabs/rudder-iac/commit/af27f3537a07cf3ba89d7cb0a1c01675cc7c526d))


### Miscellaneous

* add support to reconstruct state for custom types and properties ([#185](https://github.com/rudderlabs/rudder-iac/issues/185)) ([a6c191c](https://github.com/rudderlabs/rudder-iac/commit/a6c191c0df0bb9e374675f39bd67c5a0073c7d69))
* apiClient - add projectId for events, categories, properties and custom types ([#156](https://github.com/rudderlabs/rudder-iac/issues/156)) ([c407b52](https://github.com/rudderlabs/rudder-iac/commit/c407b52050dd51a37474b3bfe10270ffc1a3986a))
* apply security best practices by step-security ([#214](https://github.com/rudderlabs/rudder-iac/issues/214)) ([822413b](https://github.com/rudderlabs/rudder-iac/commit/822413b229002c58ec21bc06c54002d3a6cdaa4f))
* apply security best practices from step security ([#271](https://github.com/rudderlabs/rudder-iac/issues/271)) ([5c5e128](https://github.com/rudderlabs/rudder-iac/commit/5c5e1286aa8d4134b00275ae052a247a3c202b96))
* **deps:** bump actions/checkout from 4 to 5 ([#141](https://github.com/rudderlabs/rudder-iac/issues/141)) ([e2a3aaa](https://github.com/rudderlabs/rudder-iac/commit/e2a3aaaf7e6d02aefb9ae59592a7a26c0163a967))
* **deps:** bump actions/setup-go from 5 to 6 ([#163](https://github.com/rudderlabs/rudder-iac/issues/163)) ([ec7d7fc](https://github.com/rudderlabs/rudder-iac/commit/ec7d7fc81bfc4a2b9f4505d46e8ac8f7b78d1710))
* **deps:** bump amannn/action-semantic-pull-request from 5 to 6 ([#143](https://github.com/rudderlabs/rudder-iac/issues/143)) ([1fa71d3](https://github.com/rudderlabs/rudder-iac/commit/1fa71d3455424c591d6d33069a18bde699df90e4))
* **deps:** bump docker/login-action from 3.4.0 to 3.6.0 ([#191](https://github.com/rudderlabs/rudder-iac/issues/191)) ([afecef2](https://github.com/rudderlabs/rudder-iac/commit/afecef226e5778974c8667e8d4b16075eecc16b0))
* **deps:** bump peter-evans/repository-dispatch from 3 to 4 ([#198](https://github.com/rudderlabs/rudder-iac/issues/198)) ([aef9da9](https://github.com/rudderlabs/rudder-iac/commit/aef9da98d52e49acd071c0ac9b0e5abd56d939ac))
* **deps:** bump the go-deps group across 1 directory with 8 updates ([#184](https://github.com/rudderlabs/rudder-iac/issues/184)) ([b5353e5](https://github.com/rudderlabs/rudder-iac/commit/b5353e520b76fae7d137291118c77e361b80d732))
* import apply changes introducing capturing of workspace information and using it in planning operations ([#195](https://github.com/rudderlabs/rudder-iac/issues/195)) ([a7e8e93](https://github.com/rudderlabs/rudder-iac/commit/a7e8e934c4792e43da34592cee9eadc2480f4fb2))
* new workspace importer interface ([#192](https://github.com/rudderlabs/rudder-iac/issues/192)) ([6263dcc](https://github.com/rudderlabs/rudder-iac/commit/6263dcc24b8cc1c51a60fcf3078fcc362cdd578d))
* reconstruct state for tracking plans ([#194](https://github.com/rudderlabs/rudder-iac/issues/194)) ([f8c64e5](https://github.com/rudderlabs/rudder-iac/commit/f8c64e535b95474dea5733363b33e984917af051))
* refactor lister with Options pattern ([#246](https://github.com/rudderlabs/rudder-iac/issues/246)) ([0b019ec](https://github.com/rudderlabs/rudder-iac/commit/0b019ece340282c723febad56af54bf309173e1b))
* syncer no longer updates/delete state during applies ([#284](https://github.com/rudderlabs/rudder-iac/issues/284)) ([be200ea](https://github.com/rudderlabs/rudder-iac/commit/be200ea81f42ec58fbaad3889b845f146200a993))
* **typer:** kotlin generated code now uses interfaces instead of abstract classes for serializers ([#259](https://github.com/rudderlabs/rudder-iac/issues/259)) ([f1400f3](https://github.com/rudderlabs/rudder-iac/commit/f1400f320999577312afd4248f3fa0ddc9de8098))
* **typer:** remove typer experimental flag ([#281](https://github.com/rudderlabs/rudder-iac/issues/281)) ([2c68ef9](https://github.com/rudderlabs/rudder-iac/commit/2c68ef94eccca10d231ac5ddf3d4f63e03f7750e))

## [0.10.0](https://github.com/rudderlabs/rudder-iac/compare/v0.9.0...v0.10.0) (2025-09-18)


### Features

* add import workspace command to the cli ([#170](https://github.com/rudderlabs/rudder-iac/issues/170)) ([35d7ba4](https://github.com/rudderlabs/rudder-iac/commit/35d7ba431cf11e715eb482be12d6807f901d9f07))
* add RETL source preview functionality ([#154](https://github.com/rudderlabs/rudder-iac/issues/154)) ([6861e00](https://github.com/rudderlabs/rudder-iac/commit/6861e009c22d31bcd93849c315ed91aed76c44b4))
* add sample file manager ([#162](https://github.com/rudderlabs/rudder-iac/issues/162)) ([6b7ce6c](https://github.com/rudderlabs/rudder-iac/commit/6b7ce6c06e678c4529e091aa363b3167ab8cbd2f))
* rudder-typer 2.0, basic infrastructure type aliases ([#132](https://github.com/rudderlabs/rudder-iac/issues/132)) ([ecd5814](https://github.com/rudderlabs/rudder-iac/commit/ecd5814996034bd54eb710458f5b253653221076))
* rudder-typer 2.0, object custom types and properties ([#133](https://github.com/rudderlabs/rudder-iac/issues/133)) ([8ee24b9](https://github.com/rudderlabs/rudder-iac/commit/8ee24b9adde0f47cae0b25abccdd7b8eca4aaf54))
* rudder-typer 2.0, phase3, adds support for event property payloads ([#134](https://github.com/rudderlabs/rudder-iac/issues/134)) ([c496c0b](https://github.com/rudderlabs/rudder-iac/commit/c496c0b97d1cbe4b9721a4cb2ab9424cd9b5bb30))
* rudder-typer 2.0, RudderAnalytics object with event methods ([#135](https://github.com/rudderlabs/rudder-iac/issues/135)) ([9d6fdb0](https://github.com/rudderlabs/rudder-iac/commit/9d6fdb062d78becb85b3415a038e004ff220b7da))


### Bug Fixes

* the API request payload to not omitempty properties when sending event_rule update requests to upstream ([#174](https://github.com/rudderlabs/rudder-iac/issues/174)) ([dad5950](https://github.com/rudderlabs/rudder-iac/commit/dad5950e572d36e75a104d91e4f5c917ab7370ce))


### Miscellaneous

* add new namer package to create a naming abstraction for externalId naming ([#171](https://github.com/rudderlabs/rudder-iac/issues/171)) ([9f40747](https://github.com/rudderlabs/rudder-iac/commit/9f40747ddfae62e731af73433f3bd3f9b3c586b8))
* framework for managing experimental flags ([#173](https://github.com/rudderlabs/rudder-iac/issues/173)) ([d4c5a61](https://github.com/rudderlabs/rudder-iac/commit/d4c5a61f893041f8d108600f71e6dfa11ca99e52))

## [0.9.0](https://github.com/rudderlabs/rudder-iac/compare/v0.8.0...v0.9.0) (2025-08-25)


### Features

* add base support for variants model within trackingplans and customtypes ([#127](https://github.com/rudderlabs/rudder-iac/issues/127)) ([de60651](https://github.com/rudderlabs/rudder-iac/commit/de606510bd825cec1ea4f70f0a4f671c2d36a487))
* add variants to catalog api ([#138](https://github.com/rudderlabs/rudder-iac/issues/138)) ([f24ac67](https://github.com/rudderlabs/rudder-iac/commit/f24ac67f0054516a13a894a9799e0a601025b278))
* **cli:** add import command for RETL SQL models ([#129](https://github.com/rudderlabs/rudder-iac/issues/129)) ([49d7ff0](https://github.com/rudderlabs/rudder-iac/commit/49d7ff0bc155bf85dedf378d961fe3a72bb55318))
* **cli:** implementing import operation for sql models ([#130](https://github.com/rudderlabs/rudder-iac/issues/130)) ([40422bc](https://github.com/rudderlabs/rudder-iac/commit/40422bc31a2b5fa3881266bd9ee2477389efe464))
* **cli:** new command to list retl sources supports only sql models ([#126](https://github.com/rudderlabs/rudder-iac/issues/126)) ([2650b13](https://github.com/rudderlabs/rudder-iac/commit/2650b13d282cd079b9bab65665606c8cec1203cd))
* implement custom differ for custom types to prevent unnecessary updates ([#150](https://github.com/rudderlabs/rudder-iac/issues/150)) ([700633c](https://github.com/rudderlabs/rudder-iac/commit/700633c51f014b1431e4b6ca80568c89f5af36bd))


### Bug Fixes

* make additionalProperties as optional to allow for backward compatible state ([#153](https://github.com/rudderlabs/rudder-iac/issues/153)) ([d110986](https://github.com/rudderlabs/rudder-iac/commit/d110986d80ff77cebe830c194c0b19c48bcb6d78))
* remove unnecessary UnmarshalJSON when handling variantcase and updated the match value validation ([#144](https://github.com/rudderlabs/rudder-iac/issues/144)) ([6fc0592](https://github.com/rudderlabs/rudder-iac/commit/6fc059221b72ab453619ab5bd65084a9c69f3c3d))
* support defining events with the same metadata.name in separate files ([#151](https://github.com/rudderlabs/rudder-iac/issues/151)) ([29a5115](https://github.com/rudderlabs/rudder-iac/commit/29a5115ee1ccf565992f92bdcdbbd673de67ea3a))


### Miscellaneous

* add e2e tests for nested properties ([#146](https://github.com/rudderlabs/rudder-iac/issues/146)) ([8d55f32](https://github.com/rudderlabs/rudder-iac/commit/8d55f325f9661413bc1c4343260bc32876206556))
* add e2e tests for variant support in trackingplan ([#145](https://github.com/rudderlabs/rudder-iac/issues/145)) ([6d9f327](https://github.com/rudderlabs/rudder-iac/commit/6d9f327023378d2f55c9f8ef76058624d11e46e8))
* add nested properties in the CLI ([#136](https://github.com/rudderlabs/rudder-iac/issues/136)) ([95220c3](https://github.com/rudderlabs/rudder-iac/commit/95220c307b654edb46bde5ce88041613b1e9dba3))
* add variants custom type provider ([#142](https://github.com/rudderlabs/rudder-iac/issues/142)) ([fff0487](https://github.com/rudderlabs/rudder-iac/commit/fff04875515d54f1702e90ae8b1dff759ad842b8))

## [0.8.0](https://github.com/rudderlabs/rudder-iac/compare/v0.7.0...v0.8.0) (2025-07-22)


### Features

* add e2e tests for the cli ([86a62a9](https://github.com/rudderlabs/rudder-iac/commit/86a62a9f8f927638a86b0a83aad4fb364a4a4f6b))
* api client for accounts api ([#106](https://github.com/rudderlabs/rudder-iac/issues/106)) ([2beb128](https://github.com/rudderlabs/rudder-iac/commit/2beb12828e210fcbfac34cdd8d96d52eb3a27f04))
* api client for retl sources ([#101](https://github.com/rudderlabs/rudder-iac/issues/101)) ([e3f7152](https://github.com/rudderlabs/rudder-iac/commit/e3f71522660229a5a97438be190bf93086ce6e58))
* categories in CLI ([#117](https://github.com/rudderlabs/rudder-iac/issues/117)) ([c3e1608](https://github.com/rudderlabs/rudder-iac/commit/c3e1608c6e1f824ba284f1f2e65714786217dc97))
* **cli:** retl provider for sql models ([#114](https://github.com/rudderlabs/rudder-iac/issues/114)) ([7730391](https://github.com/rudderlabs/rudder-iac/commit/7730391e1a3bdc5f9918d40e547424b7fde78372))
* implement list command that lists workspace accounts ([#107](https://github.com/rudderlabs/rudder-iac/issues/107)) ([f45d38f](https://github.com/rudderlabs/rudder-iac/commit/f45d38f4e2e6b6d98bf8c035d4b365ee73bfd7b5))
* improve error message for duplicate events ([#92](https://github.com/rudderlabs/rudder-iac/issues/92)) ([c4ca81d](https://github.com/rudderlabs/rudder-iac/commit/c4ca81d9801855a3e58344b6d2dde07f8d366ac3))


### Bug Fixes

* resolve panic for missing a matadata name when loading spec ([#90](https://github.com/rudderlabs/rudder-iac/issues/90)) ([8ae456b](https://github.com/rudderlabs/rudder-iac/commit/8ae456b0dedb2a4ed47d949b99a1578fd7e41857))


### Miscellaneous

* add e2e tests for categories ([#124](https://github.com/rudderlabs/rudder-iac/issues/124)) ([1e7611a](https://github.com/rudderlabs/rudder-iac/commit/1e7611a64fc8339131597c9221f4e98f2b443977))
* add README detailing the e2e tests within the README under tests folder ([#111](https://github.com/rudderlabs/rudder-iac/issues/111)) ([db00e49](https://github.com/rudderlabs/rudder-iac/commit/db00e49e217cf81dcf0fc4620ce0d1c4ac2e2270))
* auto-append /v2 to API URLs (RUD-2384) ([#96](https://github.com/rudderlabs/rudder-iac/issues/96)) ([6575755](https://github.com/rudderlabs/rudder-iac/commit/6575755d1d0eadeca4c6356380b41390518a6d56))
* **cli:** show panics in console when debug flag is enabled ([#95](https://github.com/rudderlabs/rudder-iac/issues/95)) ([62ff97e](https://github.com/rudderlabs/rudder-iac/commit/62ff97e44d33d78935f102982e3668b2ca62e4a9))
* extend the entity stores with fetching the entities ([#87](https://github.com/rudderlabs/rudder-iac/issues/87)) ([90066f4](https://github.com/rudderlabs/rudder-iac/commit/90066f46ae844a7ba3e9fb915eadfd5234de7a87))
* merge pkg/provider into internal/providers ([#102](https://github.com/rudderlabs/rudder-iac/issues/102)) ([5801753](https://github.com/rudderlabs/rudder-iac/commit/5801753f43bdc17157e8f7fd416aab8164db0e4d))
* setup e2e test infrastructure ([#94](https://github.com/rudderlabs/rudder-iac/issues/94)) ([62b0b91](https://github.com/rudderlabs/rudder-iac/commit/62b0b918f87d4bea0bc53f9c2a1be3db60d641d2))
* setup the base for e2e tests with binary building and config setup ([#85](https://github.com/rudderlabs/rudder-iac/issues/85)) ([6b36e61](https://github.com/rudderlabs/rudder-iac/commit/6b36e61523325a7f9c930d5ad866093aab2821e5))
* use PR number to build docker images for PRs ([#93](https://github.com/rudderlabs/rudder-iac/issues/93)) ([01e93a9](https://github.com/rudderlabs/rudder-iac/commit/01e93a912057b5097a1b1687b2d50f763f262e6a))

## [0.7.0](https://github.com/rudderlabs/rudder-iac/compare/v0.6.1...v0.7.0) (2025-06-13)


### Features

* add property name validation for leading/trailing whitespace (RUD-2347) ([#80](https://github.com/rudderlabs/rudder-iac/issues/80)) ([70df752](https://github.com/rudderlabs/rudder-iac/commit/70df752bd493ee73853c01324fb72d35613a4dd5))
* refactoring to support multiple providers ([#66](https://github.com/rudderlabs/rudder-iac/issues/66)) ([2ebdc03](https://github.com/rudderlabs/rudder-iac/commit/2ebdc03bf5c393f12341f2822d99a9bb8517b84d))


### Bug Fixes

* 'custom-types' kind added to Data Catalog provider supported kinds ([#81](https://github.com/rudderlabs/rudder-iac/issues/81)) ([dcc6635](https://github.com/rudderlabs/rudder-iac/commit/dcc66351643d06cc05c0f1af376d74746ae394b1))
* panic because of improper initialisation of state ([#79](https://github.com/rudderlabs/rudder-iac/issues/79)) ([c04abe7](https://github.com/rudderlabs/rudder-iac/commit/c04abe7dd167652b3563f5e8567ad1648331ec5e))


### Miscellaneous

* **deps:** bump the go-deps group across 1 directory with 2 updates ([#61](https://github.com/rudderlabs/rudder-iac/issues/61)) ([8fc7abf](https://github.com/rudderlabs/rudder-iac/commit/8fc7abf1a448581b01db2a4ce0c52cd2e9be2059))
* give issue write permission to release please ([#86](https://github.com/rudderlabs/rudder-iac/issues/86)) ([a7caac5](https://github.com/rudderlabs/rudder-iac/commit/a7caac50c3302a79188cda6b7483ad1afaeb3d2e))
* setup release please for automated releases ([#83](https://github.com/rudderlabs/rudder-iac/issues/83)) ([1663968](https://github.com/rudderlabs/rudder-iac/commit/1663968a72643457184930573f9c2ac9d6cf61f7))
