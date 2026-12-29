# Changelog

All notable changes to the Classroom 50 **web app** (classroom50.org) are
documented here. The CLI extensions (`gh-teacher`, `gh-student`) have their own
release track and are not covered by this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Releases are automated with
[release-please](https://github.com/googleapis/release-please): feature PRs
merge into `main` and release-please maintains a release PR that bumps
`web/package.json` and this file from [Conventional Commits](https://www.conventionalcommits.org/)
(`feat:` -> minor, `fix:` -> patch, `feat!:`/`fix!:` -> major). Merging that
release PR tags `web-vX.Y.Z`, publishes the GitHub Release, and deploys to
classroom50.org (see `.github/workflows/web-release-please.yaml`). You no longer
edit this file or tag by hand; write Conventional Commit messages and
release-please compiles the notes.

## [1.60.3](https://github.com/foundation50/classroom50/compare/web-v1.60.2...web-v1.60.3) (2026-12-29)


### Bug Fixes

* **web:** stop accept links from dropping number-like access keys ([#1186](https://github.com/foundation50/classroom50/issues/1186)) ([73f92eb](https://github.com/foundation50/classroom50/commit/73f92ebca34363b90b6286d4abb724b371dcbc82))

## [1.60.2](https://github.com/foundation50/classroom50/compare/web-v1.60.1...web-v1.60.2) (2026-12-28)


### Bug Fixes

* **deps:** update dependencies, with libsodium 0.9 and Mona Sans 6 ([#1184](https://github.com/foundation50/classroom50/issues/1184)) ([f048e6e](https://github.com/foundation50/classroom50/commit/f048e6eb527b253d070fc918ec27a05b36bc18d6))

## [1.60.1](https://github.com/foundation50/classroom50/compare/web-v1.60.0...web-v1.60.1) (2026-12-10)


### Bug Fixes

* **deps:** update dependencies and move to GitHub REST API 2026-03-10 ([#1178](https://github.com/foundation50/classroom50/issues/1178)) ([d81c8ba](https://github.com/foundation50/classroom50/commit/d81c8ba28a66f68f844c4b7ba2f52c857a087406))

## [1.60.0](https://github.com/foundation50/classroom50/compare/web-v1.59.1...web-v1.60.0) (2026-11-16)


### Features

* **web:** let a stuck discovered run be dismissed from the activity banner ([#1162](https://github.com/foundation50/classroom50/issues/1162)) ([c010c3e](https://github.com/foundation50/classroom50/commit/c010c3e43cd2b81c89e2efbf60a2a9a247ea3e6f))


### Bug Fixes

* **web:** close submission on group, team, and bare-repo assignments ([#1160](https://github.com/foundation50/classroom50/issues/1160)) ([8a07e16](https://github.com/foundation50/classroom50/commit/8a07e16c340f953c7f5e2d5ed14764e2d86062c1))
* **web:** sort team submissions by group name, not repo counter ([#1163](https://github.com/foundation50/classroom50/issues/1163)) ([33f9ad7](https://github.com/foundation50/classroom50/commit/33f9ad75b608346a6cd9652023ce33aac8abe20b))

## [1.59.1](https://github.com/foundation50/classroom50/compare/web-v1.59.0...web-v1.59.1) (2026-11-11)


### Bug Fixes

* **deps:** override minimatch to 11 for the globparts DoS alert ([#1156](https://github.com/foundation50/classroom50/issues/1156)) ([0dbf975](https://github.com/foundation50/classroom50/commit/0dbf975cb50a168861f5066ac7225a373fce886d))
* **deps:** resolve katex alert and update npm, Go, and Python deps ([#1155](https://github.com/foundation50/classroom50/issues/1155)) ([65f3258](https://github.com/foundation50/classroom50/commit/65f32587057ba1dfa22fe2ad5235f4be4bc2ef58))
* **web:** stop "Finish closing" from reopening every repo ([#1153](https://github.com/foundation50/classroom50/issues/1153)) ([5fab940](https://github.com/foundation50/classroom50/commit/5fab940f0f4d2c20866dbe227b22535da5fa9a5e))

## [1.59.0](https://github.com/foundation50/classroom50/compare/web-v1.58.5...web-v1.59.0) (2026-11-01)


### Features

* **web:** render LaTeX math and GitHub Flavored Markdown in descriptions ([#1143](https://github.com/foundation50/classroom50/issues/1143)) ([b3e1538](https://github.com/foundation50/classroom50/commit/b3e1538a731db7b255151171fed91f5d23c4c190))

## [1.58.5](https://github.com/foundation50/classroom50/compare/web-v1.58.4...web-v1.58.5) (2026-10-28)


### Bug Fixes

* **web:** match group assignment search against the team name ([#1139](https://github.com/foundation50/classroom50/issues/1139)) ([e3f6be8](https://github.com/foundation50/classroom50/commit/e3f6be82ed641480b3e588a61ebe2a7d350ab913)), closes [#1138](https://github.com/foundation50/classroom50/issues/1138)

## [1.58.4](https://github.com/foundation50/classroom50/compare/web-v1.58.3...web-v1.58.4) (2026-10-24)


### Bug Fixes

* **cli:** skip empty release assets so the submission release still publishes ([#1131](https://github.com/foundation50/classroom50/issues/1131)) ([88b369e](https://github.com/foundation50/classroom50/commit/88b369e6112fb473a0197f64f4e9ef2aba445f22)), closes [#1130](https://github.com/foundation50/classroom50/issues/1130)

## [1.58.3](https://github.com/foundation50/classroom50/compare/web-v1.58.2...web-v1.58.3) (2026-10-21)


### Bug Fixes

* **web:** keep teaching staff out of the unassigned students list ([#1125](https://github.com/foundation50/classroom50/issues/1125)) ([a07f64c](https://github.com/foundation50/classroom50/commit/a07f64c7b6565d86a88a57b78ff63fb0f8e9bc78))

## [1.58.2](https://github.com/foundation50/classroom50/compare/web-v1.58.1...web-v1.58.2) (2026-10-19)


### Bug Fixes

* **web:** warn that students can read every template branch ([#1121](https://github.com/foundation50/classroom50/issues/1121)) ([33286f7](https://github.com/foundation50/classroom50/commit/33286f72d2754cf8859d6a59bfac9477894a5a4f))

## [1.58.1](https://github.com/foundation50/classroom50/compare/web-v1.58.0...web-v1.58.1) (2026-10-14)


### Bug Fixes

* stop disabling discussions for read-only members ([#1117](https://github.com/foundation50/classroom50/issues/1117)) ([e268b5c](https://github.com/foundation50/classroom50/commit/e268b5c475686f10e5e0f1269de6cfa5c20e59ef))

## [1.58.0](https://github.com/foundation50/classroom50/compare/web-v1.57.1...web-v1.58.0) (2026-10-12)


### Features

* export group membership as CSV from the web and the CLI ([#1076](https://github.com/foundation50/classroom50/issues/1076)) ([c8b7197](https://github.com/foundation50/classroom50/commit/c8b7197c2c52ccab2403ae761b3cf5fa66ff264b))


### Bug Fixes

* address the 1.58.0 release review findings ([#1115](https://github.com/foundation50/classroom50/issues/1115)) ([6bec887](https://github.com/foundation50/classroom50/commit/6bec8877c329deb3b430c1c2a6d340200e623297))
* **deps:** update web dependencies and CI tool pins ([#1113](https://github.com/foundation50/classroom50/issues/1113)) ([9ba3230](https://github.com/foundation50/classroom50/commit/9ba32304efbe4c5629be29f7cdc761e4a993a860))

## [1.57.1](https://github.com/foundation50/classroom50/compare/web-v1.57.0...web-v1.57.1) (2026-10-08)


### Bug Fixes

* warn when a private template has forks that inherit the team read ([#1088](https://github.com/foundation50/classroom50/issues/1088)) ([0ccd6ca](https://github.com/foundation50/classroom50/commit/0ccd6caed9c3d243467e69c2e2203a8859fadb03))

## [1.57.0](https://github.com/foundation50/classroom50/compare/web-v1.56.1...web-v1.57.0) (2026-10-01)


### Bug Fixes

* **web:** update client dependencies and unblock the browser CI lane ([#1092](https://github.com/foundation50/classroom50/issues/1092)) ([35813e8](https://github.com/foundation50/classroom50/commit/35813e84822f7458f4e5ccbda0595c425d5b868e))

## [1.56.1](https://github.com/foundation50/classroom50/compare/web-v1.56.0...web-v1.56.1) (2026-09-28)


### Bug Fixes

* match roster.csv columns by header name across CLI and web ([#1074](https://github.com/foundation50/classroom50/issues/1074)) ([43ec144](https://github.com/foundation50/classroom50/commit/43ec1444f87674cd3276e66eadb6439dc0c97668))
* **web:** offer manual grade entry on group assignment rows ([#1085](https://github.com/foundation50/classroom50/issues/1085)) ([6d329a0](https://github.com/foundation50/classroom50/commit/6d329a0280aec818bf4d92ae188671e6c098d936))

## [1.56.0](https://github.com/foundation50/classroom50/compare/web-v1.55.0...web-v1.56.0) (2026-09-24)


### Features

* skip .classroom50.yaml for no_autograder assignments ([#1049](https://github.com/foundation50/classroom50/issues/1049)) ([0c49903](https://github.com/foundation50/classroom50/commit/0c499034f24703425496698992fedc41fbc1162f))


### Bug Fixes

* **cli:** show the stdin an io test fed in its failure details ([#1068](https://github.com/foundation50/classroom50/issues/1068)) ([2357926](https://github.com/foundation50/classroom50/commit/2357926102056552dba6dc41343f6b52fd51fe05)), closes [#1044](https://github.com/foundation50/classroom50/issues/1044)
* fail regrade red on a permission 403 and say which commit it grades ([#1054](https://github.com/foundation50/classroom50/issues/1054)) ([9f6a770](https://github.com/foundation50/classroom50/commit/9f6a77018805ff084d9b86a8c7fd2e5d8faa8585))
* keep root baseline for backfill-introduced markers in all readers ([#1057](https://github.com/foundation50/classroom50/issues/1057)) ([98758ee](https://github.com/foundation50/classroom50/commit/98758ee7f9552613a3618be7ad7dd0db088e3c20))
* let org owners accept a teacher-assigned group assignment ([#1066](https://github.com/foundation50/classroom50/issues/1066)) ([9bfbaf8](https://github.com/foundation50/classroom50/commit/9bfbaf8c66a0e7861fdd6291fd641179b50e2caa))
* **web:** explain when TAs gain access to student repositories ([#1067](https://github.com/foundation50/classroom50/issues/1067)) ([28ddc84](https://github.com/foundation50/classroom50/commit/28ddc848ea10e33e53e884552f674c9d70c594f3))

## [1.55.0](https://github.com/foundation50/classroom50/compare/web-v1.54.0...web-v1.55.0) (2026-09-22)


### Features

* **web:** ask visitors' consent before analytics, add Google Tag Manager ([#1046](https://github.com/foundation50/classroom50/issues/1046)) ([a96f6df](https://github.com/foundation50/classroom50/commit/a96f6df4b7bc3d86618df6bddb9d90d5599a54e4))

## [1.54.0](https://github.com/foundation50/classroom50/compare/web-v1.53.0...web-v1.54.0) (2026-09-21)


### Features

* **web:** add a name order preference for student names ([#1039](https://github.com/foundation50/classroom50/issues/1039)) ([30efcb7](https://github.com/foundation50/classroom50/commit/30efcb7fde41566575eb6e61734d3b0ffe4d1bd2))
* **web:** add privacy-first Cloudflare Web Analytics ([#1042](https://github.com/foundation50/classroom50/issues/1042)) ([84c7d0e](https://github.com/foundation50/classroom50/commit/84c7d0e848e7a779d9287288f376248663eee2cb))

## [1.53.0](https://github.com/foundation50/classroom50/compare/web-v1.52.2...web-v1.53.0) (2026-09-21)


### Features

* backfill the autograde workflow into already-accepted repos ([#1032](https://github.com/foundation50/classroom50/issues/1032)) ([12bef31](https://github.com/foundation50/classroom50/commit/12bef317db9a592766889e4ad7478ada53d54fa7))


### Bug Fixes

* mark submission releases the autograde workflow did not publish ([#1037](https://github.com/foundation50/classroom50/issues/1037)) ([8a68393](https://github.com/foundation50/classroom50/commit/8a6839341b1a6990afeb4d38be4d0fcae6fdd1cf))
* **web:** let a bare repo switch to the built-in autograder on edit ([#1034](https://github.com/foundation50/classroom50/issues/1034)) ([5e1f6ad](https://github.com/foundation50/classroom50/commit/5e1f6ada17be9c4c3eb3af466d0239e9f2040502))
* **web:** link to billing summary when the org budgets page doesn't exist ([#1036](https://github.com/foundation50/classroom50/issues/1036)) ([0b7b8cc](https://github.com/foundation50/classroom50/commit/0b7b8cca4bcf1c25718e54865c6e256b92d48b64))

## [1.52.2](https://github.com/foundation50/classroom50/compare/web-v1.52.1...web-v1.52.2) (2026-09-18)


### Bug Fixes

* **web:** render menus and popovers in the top layer so they are never clipped ([#1029](https://github.com/foundation50/classroom50/issues/1029)) ([38aeec3](https://github.com/foundation50/classroom50/commit/38aeec3370796dde9c0cf59d2fc449f1c17faa6d))
* **web:** render tooltips in the top layer so they are never clipped ([#1027](https://github.com/foundation50/classroom50/issues/1027)) ([7dd4614](https://github.com/foundation50/classroom50/commit/7dd46146557c68f97b3eb59795fcbb5cb585146b))

## [1.52.1](https://github.com/foundation50/classroom50/compare/web-v1.52.0...web-v1.52.1) (2026-09-17)


### Bug Fixes

* **web:** section-filter unsubmitted group and team rows ([#1021](https://github.com/foundation50/classroom50/issues/1021)) ([3d7164d](https://github.com/foundation50/classroom50/commit/3d7164df7edfd9be38b24775748c98734541d580))

## [1.52.0](https://github.com/foundation50/classroom50/compare/web-v1.51.3...web-v1.52.0) (2026-09-16)


### Features

* **web:** add a not-found page and drop the shell-less orphan routes ([#1007](https://github.com/foundation50/classroom50/issues/1007)) ([66b850c](https://github.com/foundation50/classroom50/commit/66b850cb6b505e84f71ec700f51c5affd70aef78))


### Bug Fixes

* **web:** count team assignments by group, not against the roster ([#1013](https://github.com/foundation50/classroom50/issues/1013)) ([1417420](https://github.com/foundation50/classroom50/commit/1417420156dd168da9cc67523606e190d68035b9))
* **web:** harden form inputs for empty numbers, IME composition, and vetoed dialog close ([#1008](https://github.com/foundation50/classroom50/issues/1008)) ([4c21d95](https://github.com/foundation50/classroom50/commit/4c21d95313b254a92042e18617b1a30f858c2f15))
* **web:** label team feedback PRs as Group, matching the runner ([#1015](https://github.com/foundation50/classroom50/issues/1015)) ([88a45c0](https://github.com/foundation50/classroom50/commit/88a45c0e67b8d17adf9eb258a8a2c224afbefb29))
* **web:** preserve extra roster.csv columns the CLI keeps ([#1009](https://github.com/foundation50/classroom50/issues/1009)) ([e4128f2](https://github.com/foundation50/classroom50/commit/e4128f2369a89977b1f8811dbf7416d5aa2a797b))

## [1.51.3](https://github.com/foundation50/classroom50/compare/web-v1.51.2...web-v1.51.3) (2026-09-15)


### Bug Fixes

* **web:** seed date pickers on toggle and fix audited browser edge cases ([#1000](https://github.com/foundation50/classroom50/issues/1000)) ([51ffc47](https://github.com/foundation50/classroom50/commit/51ffc47d23d3226131886b8cf3568209ea12efdf))

## [1.51.2](https://github.com/foundation50/classroom50/compare/web-v1.51.1...web-v1.51.2) (2026-09-14)


### Miscellaneous Chores

* **web:** Synchronize classroom50 versions

## [1.51.1](https://github.com/foundation50/classroom50/compare/web-v1.51.0...web-v1.51.1) (2026-09-14)


### Bug Fixes

* **web:** warn that public student repos can't run the autograder ([#996](https://github.com/foundation50/classroom50/issues/996)) ([ef5c2c5](https://github.com/foundation50/classroom50/commit/ef5c2c5e3487490ac90a8d9423db00f2aa19eb27))

## [1.51.0](https://github.com/foundation50/classroom50/compare/web-v1.50.0...web-v1.51.0) (2026-09-14)


### Features

* add apt-recommends, show-command, and setup output on failures ([#984](https://github.com/foundation50/classroom50/issues/984)) ([b5a9ce9](https://github.com/foundation50/classroom50/commit/b5a9ce9e33f17349ae9194088137937704974766))


### Bug Fixes

* **review:** close v1.51.0 review follow-ups for show-command and autograder ([#993](https://github.com/foundation50/classroom50/issues/993)) ([31628f4](https://github.com/foundation50/classroom50/commit/31628f475e5e727d935fb1ee6765dd8ab8f9792b))
* **web:** open dropdown triggers in Safari ([#988](https://github.com/foundation50/classroom50/issues/988)) ([3aff6bd](https://github.com/foundation50/classroom50/commit/3aff6bd95f1ebe502e7ef60209de6cbc004b8aac))
* **web:** preserve a custom autograder when saving assignment settings ([#989](https://github.com/foundation50/classroom50/issues/989)) ([9bd98d2](https://github.com/foundation50/classroom50/commit/9bd98d20da9b196aa6e69a3ca847b7c5df486cac))

## [1.50.0](https://github.com/foundation50/classroom50/compare/web-v1.49.0...web-v1.50.0) (2026-09-14)


### Features

* let staff merge the feedback PR without a bypass prompt ([#977](https://github.com/foundation50/classroom50/issues/977)) ([952fe19](https://github.com/foundation50/classroom50/commit/952fe19ff28344e9a6cdc37a8efdcf244e4591da))


### Bug Fixes

* close the remaining staff-team ownership gaps from 1.50.0 ([#983](https://github.com/foundation50/classroom50/issues/983)) ([c026f6d](https://github.com/foundation50/classroom50/commit/c026f6d65e1428a92d4f32d54c671116617fc794))
* make regrade grade after a submission-mode change ([#976](https://github.com/foundation50/classroom50/issues/976)) ([e49708c](https://github.com/foundation50/classroom50/commit/e49708c3a3dbe50612de565ee4a85067aa6ddb2c))
* stop autograding students who turned the built-in autograder off ([#972](https://github.com/foundation50/classroom50/issues/972)) ([2b9c272](https://github.com/foundation50/classroom50/commit/2b9c272004c10c0221ca35f5a2cd158beed1bf07))
* stop treating any team at a classroom's staff slug as staff ([#979](https://github.com/foundation50/classroom50/issues/979)) ([bc3c4ba](https://github.com/foundation50/classroom50/commit/bc3c4bae57ade9d700eff23e07e5b700986bb1e7))
* **web:** load a group submission in a protected classroom ([#975](https://github.com/foundation50/classroom50/issues/975)) ([afbf291](https://github.com/foundation50/classroom50/commit/afbf291d95c8b2d6d1c3f87f3cdfcf662606352f))

## [1.49.0](https://github.com/foundation50/classroom50/compare/web-v1.48.2...web-v1.49.0) (2026-09-11)


### Features

* **web:** offer HTTPS, SSH, and GitHub CLI clone commands to students ([#968](https://github.com/foundation50/classroom50/issues/968)) ([04da84c](https://github.com/foundation50/classroom50/commit/04da84c4035049d1254012ceddf828897fd3f4d8))


### Bug Fixes

* **web:** credit collected push-mode submitters in the not-submitted filter ([#967](https://github.com/foundation50/classroom50/issues/967)) ([39143f0](https://github.com/foundation50/classroom50/commit/39143f02e2835032f8b7d3085a0a5c9e2ba61e6e))
* **web:** explain failed publishes and recover a stuck student site ([#959](https://github.com/foundation50/classroom50/issues/959)) ([00c7f36](https://github.com/foundation50/classroom50/commit/00c7f367bb5c67c048d6f7c7d2b27f89ddab3556))

## [1.48.2](https://github.com/foundation50/classroom50/compare/web-v1.48.1...web-v1.48.2) (2026-09-10)


### Bug Fixes

* show pushed submissions for empty_repo assignments ([#952](https://github.com/foundation50/classroom50/issues/952)) ([1d37a40](https://github.com/foundation50/classroom50/commit/1d37a40d132e7c2dd9320d6d0288316dac5f4068))

## [1.48.1](https://github.com/foundation50/classroom50/compare/web-v1.48.0...web-v1.48.1) (2026-09-10)


### Bug Fixes

* complete a roster row that already names the account instead of refusing it ([#946](https://github.com/foundation50/classroom50/issues/946)) ([ab045ab](https://github.com/foundation50/classroom50/commit/ab045ab552e7466bfabf6d435343f2fbcf538216))
* **deps:** update dependencies and fix vulnerabilities ([#944](https://github.com/foundation50/classroom50/issues/944)) ([64e291b](https://github.com/foundation50/classroom50/commit/64e291b5d09c3a94da871e5291a1a0cef2c0ec06))

## [1.48.0](https://github.com/foundation50/classroom50/compare/web-v1.47.0...web-v1.48.0) (2026-09-10)


### Features

* **web:** add per-assignment GitHub Pages for student repos ([#934](https://github.com/foundation50/classroom50/issues/934)) ([36e5631](https://github.com/foundation50/classroom50/commit/36e56313455423b5c57e51f0ed5fee55cd66b4c3))
* **web:** re-send expired invitations and link matched accounts on roster upload ([#938](https://github.com/foundation50/classroom50/issues/938)) ([7917cb2](https://github.com/foundation50/classroom50/commit/7917cb20a7b6cb1e44a9ed441f58f58e750a565b))
* **web:** recover expired and unlinked invitations from the Roster and Members pages ([#931](https://github.com/foundation50/classroom50/issues/931)) ([a84982c](https://github.com/foundation50/classroom50/commit/a84982c96d55dcacc653624c8786ef4635c0d4af))


### Bug Fixes

* **web:** restore two visuals and eight tests the dedup PRs changed ([#923](https://github.com/foundation50/classroom50/issues/923)) ([8a66ab0](https://github.com/foundation50/classroom50/commit/8a66ab0b37ec9928c243cc302ca99ffb33ceb8e3))
* **web:** show submission status in the student assignments list ([#939](https://github.com/foundation50/classroom50/issues/939)) ([f8cd00b](https://github.com/foundation50/classroom50/commit/f8cd00be0c64ea9e282109ea27a61c43d5e60316))

## [1.47.0](https://github.com/foundation50/classroom50/compare/web-v1.46.1...web-v1.47.0) (2026-09-08)


### Features

* **web:** select assignments and act on them in bulk ([#769](https://github.com/foundation50/classroom50/issues/769)) ([a441663](https://github.com/foundation50/classroom50/commit/a441663ea9594562327a9efa93e1e2e51d0519cd))


### Bug Fixes

* **web:** keep an assignment's row in place on write ([#755](https://github.com/foundation50/classroom50/issues/755)) ([b50b7e0](https://github.com/foundation50/classroom50/commit/b50b7e008e2cc666e0971358c5b95b7a759c7135))

## [1.46.1](https://github.com/foundation50/classroom50/compare/web-v1.46.0...web-v1.46.1) (2026-09-07)


### Bug Fixes

* **web:** flag groups whose membership exceeds max_group_size ([#897](https://github.com/foundation50/classroom50/issues/897)) ([c1ff46f](https://github.com/foundation50/classroom50/commit/c1ff46f43416cf878e76e162d356f2d22a580e80))

## [1.46.0](https://github.com/foundation50/classroom50/compare/web-v1.45.0...web-v1.46.0) (2026-09-06)


### Features

* **web:** complete the WCAG A/AA conformance report (VPAT) ([#888](https://github.com/foundation50/classroom50/issues/888)) ([bd51677](https://github.com/foundation50/classroom50/commit/bd51677ec214fc7f42e5d2d3d6429307703f6911))
* **web:** keep the tab open during long GitHub writes and reads ([#891](https://github.com/foundation50/classroom50/issues/891)) ([d1f3572](https://github.com/foundation50/classroom50/commit/d1f3572fba4c83c7c30694ada23f58c589f4f532))


### Bug Fixes

* **web:** announce spinners through one persistent live region ([#893](https://github.com/foundation50/classroom50/issues/893)) ([0cd418b](https://github.com/foundation50/classroom50/commit/0cd418b9ae3f9ba818ba4e2389074658db6cd15d))
* **web:** unblock locale translation and stabilize a flaky invite test ([#894](https://github.com/foundation50/classroom50/issues/894)) ([b91904c](https://github.com/foundation50/classroom50/commit/b91904ca7ae45c41e21edba116e53eb0e6293b48))

## [1.45.0](https://github.com/foundation50/classroom50/compare/web-v1.44.0...web-v1.45.0) (2026-09-04)


### Bug Fixes

* surface and repair accept runs that stopped before the setup commit ([#885](https://github.com/foundation50/classroom50/issues/885)) ([cad2e01](https://github.com/foundation50/classroom50/commit/cad2e01738717fc666d368e47a67cade59a1ac59))
* **web:** replace the generic undo warning in confirm dialogs with tailored copy ([#886](https://github.com/foundation50/classroom50/issues/886)) ([3905257](https://github.com/foundation50/classroom50/commit/39052570a75953ec472ee2b455ca72570338d593))
* **web:** show roster names and fit long repo names in the submissions modal ([#880](https://github.com/foundation50/classroom50/issues/880)) ([9f23e2e](https://github.com/foundation50/classroom50/commit/9f23e2e7d413bc81e2e356a3bdc530d0ee756c63))
* **web:** warn when a release date leaves a private template readable ([#887](https://github.com/foundation50/classroom50/issues/887)) ([669bdd7](https://github.com/foundation50/classroom50/commit/669bdd7fef4ac87231a998c6a4b0a69aaeba671d))

## [1.44.0](https://github.com/foundation50/classroom50/compare/web-v1.43.0...web-v1.44.0) (2026-09-03)


### Features

* **web:** show who made each commit in a team's submissions ([#875](https://github.com/foundation50/classroom50/issues/875)) ([8a8daed](https://github.com/foundation50/classroom50/commit/8a8daed53d7a51c64c57f8ee504551677b01801b))
* **web:** toggle to count teaching staff in the assignments funnel ([#871](https://github.com/foundation50/classroom50/issues/871)) ([dccef9e](https://github.com/foundation50/classroom50/commit/dccef9e7d56017f654c2ba2ef96c56eebae4a0d2))


### Bug Fixes

* **web:** add a refresh control to the language pickers ([ff47389](https://github.com/foundation50/classroom50/commit/ff473890fac438edf50d21950aaf2ccf43814e41))

## [1.43.0](https://github.com/foundation50/classroom50/compare/web-v1.42.0...web-v1.43.0) (2026-09-03)


### Features

* **web:** add Catalan (ca) language pack ([#858](https://github.com/foundation50/classroom50/issues/858)) ([c2105e7](https://github.com/foundation50/classroom50/commit/c2105e76ac33f6b6139e9cdefca1c5dfd928ca5a)), closes [#857](https://github.com/foundation50/classroom50/issues/857)

## [1.42.0](https://github.com/foundation50/classroom50/compare/web-v1.41.0...web-v1.42.0) (2026-09-02)


### Features

* expose the assignment bundle to declarative test commands ([#833](https://github.com/foundation50/classroom50/issues/833)) ([aeb154d](https://github.com/foundation50/classroom50/commit/aeb154dbed806b1a8311a2de66db72417ecaa47c))
* label each collect by scope and make its button show progress ([#832](https://github.com/foundation50/classroom50/issues/832)) ([3765cf3](https://github.com/foundation50/classroom50/commit/3765cf3a363158d2c75dd37698c57cb0eedb2f91))
* lock an assignment from the assignment form ([#839](https://github.com/foundation50/classroom50/issues/839)) ([7787456](https://github.com/foundation50/classroom50/commit/7787456251acb20ffd08687121e9fab0fa99264d))
* **web:** add a Test token button to the service token settings ([#836](https://github.com/foundation50/classroom50/issues/836)) ([89bc87d](https://github.com/foundation50/classroom50/commit/89bc87d37ed9268cd627a1adc794ffcacb1a0aa3))


### Bug Fixes

* **cli:** name every required permission when the config repo read is refused ([#855](https://github.com/foundation50/classroom50/issues/855)) ([7acdcef](https://github.com/foundation50/classroom50/commit/7acdcefe5b7ad4513b99ce74d7b1cea4f967b18a))
* count pushes without a graded release in the assignments list ([#838](https://github.com/foundation50/classroom50/issues/838)) ([b5853e7](https://github.com/foundation50/classroom50/commit/b5853e7931e2df3de4704ff3a8615e6e36000de0))
* fetch the org repo listing in parallel and probe known repo names ([#829](https://github.com/foundation50/classroom50/issues/829)) ([45f95e4](https://github.com/foundation50/classroom50/commit/45f95e40e0754393e6b8889c9eb3e258def11f03))
* make staff access grants visible and catch repo-scoped service tokens ([#835](https://github.com/foundation50/classroom50/issues/835)) ([f27b4dc](https://github.com/foundation50/classroom50/commit/f27b4dc20f509b568f82014e4c024768be196eb0))
* **web:** free read slots during probe retries and stop retrying definitive pages ([5f6a902](https://github.com/foundation50/classroom50/commit/5f6a9024fa0dc60fdae8e01c5c2c7ba0ca59a1b9))
* **web:** keep a concurrent lock when saving unrelated assignment edits ([a68f7f8](https://github.com/foundation50/classroom50/commit/a68f7f8bf1f0fc8f695ca6a0856dc1793352b16c))
* **web:** list a student's repos newest first again ([a5dc835](https://github.com/foundation50/classroom50/commit/a5dc835ea6975f66ba196976b0473d55e173ba23))
* **web:** read the full org listing on a roster error and re-read repos on Refresh ([4293f35](https://github.com/foundation50/classroom50/commit/4293f35e36cf703826c6fb9d45820707e666e6f5))
* **web:** show collected submissions and live status to TAs and HTAs ([#831](https://github.com/foundation50/classroom50/issues/831)) ([6751b36](https://github.com/foundation50/classroom50/commit/6751b36cd5bf5a15fa223b5cd74a1ca68cf5a9b9))
* **web:** small follow-ups on the submissions and settings pages ([6763aa6](https://github.com/foundation50/classroom50/commit/6763aa6525e20ccfc0461eccddabd3c5db7e57ea))

## [1.41.0](https://github.com/foundation50/classroom50/compare/web-v1.40.0...web-v1.41.0) (2026-09-02)


### Features

* add team-based group assignments backed by GitHub Teams ([#827](https://github.com/foundation50/classroom50/issues/827)) ([63cb10f](https://github.com/foundation50/classroom50/commit/63cb10f6ab06ed76c7cbd69b366f61a65b3df5eb))


### Bug Fixes

* **web:** redesign published resources as a repo-style file browser ([#823](https://github.com/foundation50/classroom50/issues/823)) ([b681d37](https://github.com/foundation50/classroom50/commit/b681d37ba53c28a28bf5b9a9c28b4d5a0833ca1b))
* **web:** remove duplicate navbar from the accept assignment page ([#828](https://github.com/foundation50/classroom50/issues/828)) ([6f1b779](https://github.com/foundation50/classroom50/commit/6f1b779400b22e60b85c6f555e8e52e72a2ce8c7))

## [1.40.0](https://github.com/foundation50/classroom50/compare/web-v1.39.1...web-v1.40.0) (2026-08-31)


### Features

* **web:** let roster link pickers search all organization members ([#820](https://github.com/foundation50/classroom50/issues/820)) ([81109e7](https://github.com/foundation50/classroom50/commit/81109e7e4405d15e3b44876dbd1ef24f687f9be1))

## [1.39.1](https://github.com/foundation50/classroom50/compare/web-v1.39.0...web-v1.39.1) (2026-08-31)


### Miscellaneous Chores

* **web:** Synchronize classroom50 versions

## [1.39.0](https://github.com/foundation50/classroom50/compare/web-v1.38.0...web-v1.39.0) (2026-08-30)


### ⚠ BREAKING CHANGES

* remove GitHub Classroom migration (product retired) ([#811](https://github.com/foundation50/classroom50/issues/811))

### Features

* remove GitHub Classroom migration (product retired) ([#811](https://github.com/foundation50/classroom50/issues/811)) ([319b7f6](https://github.com/foundation50/classroom50/commit/319b7f613db0f260ba619001eb4e93f345fdbc14))


### Bug Fixes

* **web:** a11y mechanics sweep — focus, announcements, and error copy ([#808](https://github.com/foundation50/classroom50/issues/808)) ([56cb0bc](https://github.com/foundation50/classroom50/commit/56cb0bcec9f16132197165a76e1d7f7b3b277ad4))
* **web:** adopt Primer conventions — carets, save placement, banners, URL pagination ([#810](https://github.com/foundation50/classroom50/issues/810)) ([d0ae13f](https://github.com/foundation50/classroom50/commit/d0ae13f7ac21d8cc30d3fe18a5b01c9ed454deb0))
* **web:** align user-facing copy with GitHub voice and Primer conventions ([#813](https://github.com/foundation50/classroom50/issues/813)) ([6f7216b](https://github.com/foundation50/classroom50/commit/6f7216b95f0533346c7d49a003b6bf0c12dacf18))


### Miscellaneous Chores

* pin next release to 1.39.0 ([640736b](https://github.com/foundation50/classroom50/commit/640736b70c3ee865aef7a99eb78a212833391eb4))

## [1.38.0](https://github.com/foundation50/classroom50/compare/web-v1.37.0...web-v1.38.0) (2026-08-30)


### Features

* non-blocking roster sync, kept unlinked rows, and batch editing ([#806](https://github.com/foundation50/classroom50/issues/806)) ([5a5bb25](https://github.com/foundation50/classroom50/commit/5a5bb25554ed3f75b7abd5395467701c717f33e5))
* **web:** add breadcrumb switchers, land new classroom on roster ([#807](https://github.com/foundation50/classroom50/issues/807)) ([e9dbca0](https://github.com/foundation50/classroom50/commit/e9dbca0c7b3de6ca07d1489ee01f21f578a266fd))


### Bug Fixes

* **web:** align form validation and saving with Primer guidance ([#803](https://github.com/foundation50/classroom50/issues/803)) ([2f3a3d4](https://github.com/foundation50/classroom50/commit/2f3a3d41f8665d3aebbf61a75c999a38ef381ab2))
* **web:** show load errors instead of first-use empty states ([#801](https://github.com/foundation50/classroom50/issues/801)) ([babaf88](https://github.com/foundation50/classroom50/commit/babaf88994c48a94e92894546e403d9fbba76822))
* **web:** standardize feedback notifications on Primer messaging patterns ([#804](https://github.com/foundation50/classroom50/issues/804)) ([02d36e8](https://github.com/foundation50/classroom50/commit/02d36e875d9d6b4d1550737de37ba0a129f776a3))

## [1.37.0](https://github.com/foundation50/classroom50/compare/web-v1.36.0...web-v1.37.0) (2026-08-28)


### Features

* **web:** restyle sidebar highlight per Primer and animate collapse ([#796](https://github.com/foundation50/classroom50/issues/796)) ([b2344cb](https://github.com/foundation50/classroom50/commit/b2344cb7a357d473686e3f690f86c5b9fc9b84ce))
* **web:** use assignment name in breadcrumb and add hover slug reveal ([#799](https://github.com/foundation50/classroom50/issues/799)) ([8d020da](https://github.com/foundation50/classroom50/commit/8d020da7a16c41edc05c26c31a444602a58645c9))

## [1.36.0](https://github.com/foundation50/classroom50/compare/web-v1.35.0...web-v1.36.0) (2026-08-28)


### Features

* **web:** revamp the org members page and add bulk org removal ([#787](https://github.com/foundation50/classroom50/issues/787)) ([d35ffa1](https://github.com/foundation50/classroom50/commit/d35ffa135641f87f2244839e8e3d018ef114cc18))

## [1.35.0](https://github.com/foundation50/classroom50/compare/web-v1.34.1...web-v1.35.0) (2026-08-28)


### Features

* add autograder failure-details and show-output options ([#767](https://github.com/foundation50/classroom50/issues/767)) ([d1713bd](https://github.com/foundation50/classroom50/commit/d1713bd63be070a5321622a6b7f3d855a4c7e74a))
* add repo_visibility control for generated assignment repos ([#771](https://github.com/foundation50/classroom50/issues/771)) ([d6ff58e](https://github.com/foundation50/classroom50/commit/d6ff58e53221a8193a8ed14808f2240337da39b6))
* **web:** add delete assignment to the submissions actions menu ([#760](https://github.com/foundation50/classroom50/issues/760)) ([efaf7da](https://github.com/foundation50/classroom50/commit/efaf7da5e3c8518620fe18d85118c6a1bc861d5c))
* **web:** revamp the roster view and surface sync progress ([#779](https://github.com/foundation50/classroom50/issues/779)) ([19133b5](https://github.com/foundation50/classroom50/commit/19133b56c36f394dc0be9a27cc3236d1057659c3))
* **web:** support a custom Pages domain for published classroom resources ([#782](https://github.com/foundation50/classroom50/issues/782)) ([807265c](https://github.com/foundation50/classroom50/commit/807265ce28de174f70f6fb51a197c209ca75c77f))


### Bug Fixes

* stop concurrent invite acceptance from corrupting roster.csv ([#773](https://github.com/foundation50/classroom50/issues/773)) ([14eae9c](https://github.com/foundation50/classroom50/commit/14eae9c8b12f8f76b9c44025f08855eeba4543b0))
* **web:** stop showing stale classroom names to students after rename ([#781](https://github.com/foundation50/classroom50/issues/781)) ([f08010e](https://github.com/foundation50/classroom50/commit/f08010e7f71472d76d95d588c33d005afdf57d22))

## [1.34.1](https://github.com/foundation50/classroom50/compare/web-v1.34.0...web-v1.34.1) (2026-08-26)


### Bug Fixes

* **web:** standardize modals on Primer dialog anatomy ([#752](https://github.com/foundation50/classroom50/issues/752)) ([cc85110](https://github.com/foundation50/classroom50/commit/cc851102b0f242146f4d6f3a6d6652097d3f7f8f))

## [1.34.0](https://github.com/foundation50/classroom50/compare/web-v1.33.0...web-v1.34.0) (2026-08-25)


### Features

* **web:** add clone-submissions CLI command dialog to gradebook ([#740](https://github.com/foundation50/classroom50/issues/740)) ([f973681](https://github.com/foundation50/classroom50/commit/f9736813078f38e55dc8696257aa6edf88ed89d0))
* **web:** adopt Primer typography with Mona Sans and title scale ([#725](https://github.com/foundation50/classroom50/issues/725)) ([656dd5f](https://github.com/foundation50/classroom50/commit/656dd5fd6e24e2bca7f49fe206ebb8cb2b7d58d3))
* **web:** align empty states with Primer's Blankslate pattern ([#727](https://github.com/foundation50/classroom50/issues/727)) ([c0e42cd](https://github.com/foundation50/classroom50/commit/c0e42cdcca37b527ebe0ce3032c4f67b8a99a987))
* **web:** align forms with Primer's form pattern ([#730](https://github.com/foundation50/classroom50/issues/730)) ([565c301](https://github.com/foundation50/classroom50/commit/565c3016027aab8878c21cb369aff3adc969a6bb))
* **web:** align loading states with Primer's loading pattern ([#729](https://github.com/foundation50/classroom50/issues/729)) ([30b3d5a](https://github.com/foundation50/classroom50/commit/30b3d5a2cc68a0078cebcb748215f50530102706))
* **web:** align notification messaging with Primer's pattern ([#728](https://github.com/foundation50/classroom50/issues/728)) ([afa53d8](https://github.com/foundation50/classroom50/commit/afa53d87d19db1e7cfed44ac65409404c27cee3d))
* **web:** align radii and focus ring with Primer size primitives ([#726](https://github.com/foundation50/classroom50/issues/726)) ([3103973](https://github.com/foundation50/classroom50/commit/31039733e967d902966b6e63187f5d111a86ce80))
* **web:** collect scores for a whole classroom ([#720](https://github.com/foundation50/classroom50/issues/720)) ([c1012a2](https://github.com/foundation50/classroom50/commit/c1012a2258a789441321a9558dc43d78ad376a3b))
* **web:** consolidate assignment row actions into a manage modal ([#745](https://github.com/foundation50/classroom50/issues/745)) ([5e19ac6](https://github.com/foundation50/classroom50/commit/5e19ac6f35bd021a98abffe96ffde7e9284c086a))
* **web:** copy an assignment's accept link from the list ([#732](https://github.com/foundation50/classroom50/issues/732)) ([8a93e5c](https://github.com/foundation50/classroom50/commit/8a93e5cbcb18baafb712dc749bbba05c455fbf82))
* **web:** finish Primer alignment follow-ups ([#739](https://github.com/foundation50/classroom50/issues/739)) ([3cca81c](https://github.com/foundation50/classroom50/commit/3cca81c4463b40cd0881b87bb9567b2839c94ead))
* **web:** flag an out-of-date classroom on the assignments page ([#738](https://github.com/foundation50/classroom50/issues/738)) ([2705489](https://github.com/foundation50/classroom50/commit/27054890dac429b3e1f3efcde8cf0142c0aac1f8))
* **web:** link the feedback PR directly from submission rows ([#743](https://github.com/foundation50/classroom50/issues/743)) ([1d1e32b](https://github.com/foundation50/classroom50/commit/1d1e32b20b5189c2f1f85df6e0d896fb113733cd))
* **web:** migrate icons from lucide to Primer Octicons ([#723](https://github.com/foundation50/classroom50/issues/723)) ([cc607db](https://github.com/foundation50/classroom50/commit/cc607db3930b31d59ca91ae49a3dac748e85ff0a))
* **web:** unify the collect label and drop its danger variant ([#734](https://github.com/foundation50/classroom50/issues/734)) ([584f4f7](https://github.com/foundation50/classroom50/commit/584f4f75a292774f24661e30f44ad8236cbdf0cd))


### Bug Fixes

* stop corrupting non-ASCII names in uploaded roster CSVs ([#746](https://github.com/foundation50/classroom50/issues/746)) ([c85ed9c](https://github.com/foundation50/classroom50/commit/c85ed9cfdb9cfccf0346471284f1ba5fbc29aea1))
* **web:** align members and roster rows with the shared table style ([#750](https://github.com/foundation50/classroom50/issues/750)) ([b24b18f](https://github.com/foundation50/classroom50/commit/b24b18fe31d7ab3767e1629caae8f03255143021))
* **web:** carry the accept link through first-time sign-in ([#749](https://github.com/foundation50/classroom50/issues/749)) ([bef3419](https://github.com/foundation50/classroom50/commit/bef34199e12e5f479e80b271fec67f5a609c1076))
* **web:** move clone submissions button left of the actions menu ([#744](https://github.com/foundation50/classroom50/issues/744)) ([b4e6ac9](https://github.com/foundation50/classroom50/commit/b4e6ac93c6231d9c55d8f18cf4e9732a7ff805f4))
* **web:** stop the assignments action column from stretching ([#736](https://github.com/foundation50/classroom50/issues/736)) ([997ddd4](https://github.com/foundation50/classroom50/commit/997ddd4b05ce01d3662d181245af7ecd670cf641))

## [1.33.0](https://github.com/foundation50/classroom50/compare/web-v1.32.0...web-v1.33.0) (2026-08-24)


### Features

* **cli:** record one-shot slug renames with renamed_from ([#713](https://github.com/foundation50/classroom50/issues/713)) ([1ad7959](https://github.com/foundation50/classroom50/commit/1ad7959064d33195d0d0accfd2d60402ec0570f0))
* **web:** align the color palette with GitHub Primer ([#717](https://github.com/foundation50/classroom50/issues/717)) ([02de575](https://github.com/foundation50/classroom50/commit/02de5756b5c9f5994e3607fd2c400504d74a0467))
* **web:** overhaul assignment list and submission dashboards ([#696](https://github.com/foundation50/classroom50/issues/696)) ([b41c2d0](https://github.com/foundation50/classroom50/commit/b41c2d0f6b5877087110c91c4fccbc4776478e7d))
* **web:** redesign UI with Primer-neutral palette and softer radii ([#698](https://github.com/foundation50/classroom50/issues/698)) ([36c596d](https://github.com/foundation50/classroom50/commit/36c596db65157805dd71eb9d5e6ec95b07e5ea6f))
* **web:** rename an over-budget assignment slug from the GUI ([#716](https://github.com/foundation50/classroom50/issues/716)) ([e982d11](https://github.com/foundation50/classroom50/commit/e982d1180b22a34c5275ee54327b90382081ee5b))
* **web:** search org templates when creating an assignment ([#685](https://github.com/foundation50/classroom50/issues/685)) ([7593797](https://github.com/foundation50/classroom50/commit/7593797d0a9a87a22b6e100ae716a2fb9d850ea6))


### Bug Fixes

* ignore a custom template branch, warning it won't take effect ([#673](https://github.com/foundation50/classroom50/issues/673)) ([#686](https://github.com/foundation50/classroom50/issues/686)) ([e2a7949](https://github.com/foundation50/classroom50/commit/e2a794977bc009ec2a2912a00cc715473d1a3227))
* point no-room slug budgets at a shorter classroom, not negative counts ([#710](https://github.com/foundation50/classroom50/issues/710)) ([dd4894a](https://github.com/foundation50/classroom50/commit/dd4894a8e7aa25927b642c6ee20bb052e40fec01))
* raise the classroom and assignment slug cap to 100 characters ([#693](https://github.com/foundation50/classroom50/issues/693)) ([37f0a19](https://github.com/foundation50/classroom50/commit/37f0a1915c8f68db0383513d1d851ab3f8512b12))
* show submissions for assignments that skip autograding ([#694](https://github.com/foundation50/classroom50/issues/694)) ([7e444e8](https://github.com/foundation50/classroom50/commit/7e444e8606dca591aa4edd72435a77f7c6b9342e))
* **web:** auto-trim over-budget migrated slugs and allow per-item overrides ([#712](https://github.com/foundation50/classroom50/issues/712)) ([f3b445f](https://github.com/foundation50/classroom50/commit/f3b445f5e4060ebc24c2965cd40d32ca3939cff7))
* **web:** block classroom/assignment names that overflow GitHub's repo-name limit ([#706](https://github.com/foundation50/classroom50/issues/706)) ([cce751d](https://github.com/foundation50/classroom50/commit/cce751da95bfb1458021fe2a6c1d4b835e936476))
* **web:** eliminate loading flashes and redundant entrance animations ([#697](https://github.com/foundation50/classroom50/issues/697)) ([3287b85](https://github.com/foundation50/classroom50/commit/3287b8520067e0400e50907af15a9fade42f3534))
* **web:** keep custom template branch in the edit form ([#673](https://github.com/foundation50/classroom50/issues/673)) ([#679](https://github.com/foundation50/classroom50/issues/679)) ([9489db8](https://github.com/foundation50/classroom50/commit/9489db85e0c9dcbc6aa6f74085bdb0bc8f786bc7))
* **web:** keep repo actions for no_autograder assignments in manage hub ([#699](https://github.com/foundation50/classroom50/issues/699)) ([7a558f2](https://github.com/foundation50/classroom50/commit/7a558f22a9740303016c1c4b9f06fc5cf4333159))
* **web:** make import skip reasons visible and selection reversible ([#700](https://github.com/foundation50/classroom50/issues/700)) ([d049856](https://github.com/foundation50/classroom50/commit/d049856709788b3a0e72356d4731e934e602886c))
* **web:** stop counting the tool's own commits as submissions ([#688](https://github.com/foundation50/classroom50/issues/688)) ([7c8725e](https://github.com/foundation50/classroom50/commit/7c8725e29a997efc0905b0fcb95226dd875ad5e7))
* **web:** stop treating an absent submission_mode as an unmigrated file ([#683](https://github.com/foundation50/classroom50/issues/683)) ([00f0779](https://github.com/foundation50/classroom50/commit/00f0779ea44b3867c03fdd80e3f7a1b38f01c066))
* **web:** transliterate diacritics in generated slugs ([#703](https://github.com/foundation50/classroom50/issues/703)) ([7f50034](https://github.com/foundation50/classroom50/commit/7f50034153ddb101ad5ab61d029b922f6da99240))
* **web:** warn live when a manual slug collides with an existing one ([#709](https://github.com/foundation50/classroom50/issues/709)) ([d0c524d](https://github.com/foundation50/classroom50/commit/d0c524d9f47d5c5475327d1d1f72e2fcea8b61a2))
* **web:** warn live when a manual slug exceeds the repo-name budget ([#708](https://github.com/foundation50/classroom50/issues/708)) ([3d2d83e](https://github.com/foundation50/classroom50/commit/3d2d83ecdebad92101e8f1451de62be2bcae4791))

## [1.32.0](https://github.com/foundation50/classroom50/compare/web-v1.31.0...web-v1.32.0) (2026-08-20)


### Features

* **cli:** drop nightly score collection as the default ([#670](https://github.com/foundation50/classroom50/issues/670)) ([604f7f0](https://github.com/foundation50/classroom50/commit/604f7f097a53594d61564f59b58298eab0eb3adb))
* **web:** animate the submissions table on sort/filter with a settling state ([#663](https://github.com/foundation50/classroom50/issues/663)) ([d5107b8](https://github.com/foundation50/classroom50/commit/d5107b8668af2bb260466be4e93b338ea812e6ac))
* **web:** improve the submissions and dashboard toolbars ([#660](https://github.com/foundation50/classroom50/issues/660)) ([870ea8a](https://github.com/foundation50/classroom50/commit/870ea8ab4916f1d93fb1748925b1b5e4a7a82638))
* **web:** request delete_repo on demand instead of at every sign-in ([#667](https://github.com/foundation50/classroom50/issues/667)) ([a9ddca8](https://github.com/foundation50/classroom50/commit/a9ddca812006145f37a2f656520bf4cd052f9846))

## [1.31.0](https://github.com/foundation50/classroom50/compare/web-v1.30.0...web-v1.31.0) (2026-08-18)


### Features

* **cli:** give the teacher CLI the full email-invite lifecycle ([#651](https://github.com/foundation50/classroom50/issues/651)) ([a6809bd](https://github.com/foundation50/classroom50/commit/a6809bdc77fef08788a0982efb292b191dea8577))
* **web:** accept github_id and email-only rows in a roster CSV import ([#639](https://github.com/foundation50/classroom50/issues/639)) ([54810cd](https://github.com/foundation50/classroom50/commit/54810cd66702313dd2f1acf9008db73c8282ce31))
* **web:** retain invited emails and recover them on acceptance ([#631](https://github.com/foundation50/classroom50/issues/631)) ([12bc7fc](https://github.com/foundation50/classroom50/commit/12bc7fcc03e578b41fb310e6c8e43f632599e48a))


### Bug Fixes

* align copy with behavior and drop the init_shim auto_init README ([#628](https://github.com/foundation50/classroom50/issues/628)) ([17f28b5](https://github.com/foundation50/classroom50/commit/17f28b5476b417fe2c3a8ae99121c051d19a1e24))
* **cli:** read the roster's email-only invite rows and sweep invite teams ([#632](https://github.com/foundation50/classroom50/issues/632)) ([9772e6c](https://github.com/foundation50/classroom50/commit/9772e6cd734c1ad838f05b35d7a81255e53b90f9))
* correct email-invite docs, comments, and two contract defects ([#658](https://github.com/foundation50/classroom50/issues/658)) ([7076432](https://github.com/foundation50/classroom50/commit/7076432e805ac6f399e5af52fc57b76d1482ea3d))
* **web:** align user-facing terms with classroom vocabulary ([#615](https://github.com/foundation50/classroom50/issues/615)) ([7fab9fa](https://github.com/foundation50/classroom50/commit/7fab9faa48bf505074214e2735638bb0affba124))
* **web:** block a roster import that carries an unusable row ([#643](https://github.com/foundation50/classroom50/issues/643)) ([d67191e](https://github.com/foundation50/classroom50/commit/d67191e4ac587eb3c8c27a1681c4177343579986))
* **web:** clarify the onboarding link needs an existing invite ([#637](https://github.com/foundation50/classroom50/issues/637)) ([852690c](https://github.com/foundation50/classroom50/commit/852690c240f81be70e9abb06a52cd57b1f992369))
* **web:** let a pending email invite's name and section be corrected ([#648](https://github.com/foundation50/classroom50/issues/648)) ([e786991](https://github.com/foundation50/classroom50/commit/e786991e3ddd47d74ccd5591d293db124bbd7aad))
* **web:** make a pending email invite's row and bulk actions work ([#646](https://github.com/foundation50/classroom50/issues/646)) ([52114da](https://github.com/foundation50/classroom50/commit/52114daa8e87feba48493a0519d93e640e9437b2))
* **web:** purge invite teams on classroom delete and retire a dead action ([#634](https://github.com/foundation50/classroom50/issues/634)) ([aac95f0](https://github.com/foundation50/classroom50/commit/aac95f0f6ed1b40bf8037247dcd8c3d75faef21c))
* **web:** recover an invited email even when an org owner accepts it ([#636](https://github.com/foundation50/classroom50/issues/636)) ([425cb59](https://github.com/foundation50/classroom50/commit/425cb59d9fc986a3bccbd1945431ad0a92858d25))
* **web:** report what a roster sync did and align the invite copy ([#638](https://github.com/foundation50/classroom50/issues/638)) ([37bd3d0](https://github.com/foundation50/classroom50/commit/37bd3d014d4665b1a58919728d26396ded1a542b))
* **web:** retire a pending roster row when its invitation is cancelled ([#640](https://github.com/foundation50/classroom50/issues/640)) ([1ebc560](https://github.com/foundation50/classroom50/commit/1ebc5600a4290d5483fe2f6ff784d4b272012c19))
* **web:** stop reporting a pending email invite as an org discrepancy ([#645](https://github.com/foundation50/classroom50/issues/645)) ([e1af48e](https://github.com/foundation50/classroom50/commit/e1af48e1ebc9e2edc9b09107b59f1ae36d10eed7))
* **web:** sweep engineering jargon from user-facing copy ([#624](https://github.com/foundation50/classroom50/issues/624)) ([858272e](https://github.com/foundation50/classroom50/commit/858272ed1d5392d2825fc1a7589be5ea744e7158))

## [1.30.0](https://github.com/foundation50/classroom50/compare/web-v1.29.0...web-v1.30.0) (2026-08-14)


### Features

* **web:** simplify the assignment create/edit form for the common case ([#607](https://github.com/foundation50/classroom50/issues/607)) ([8692c7c](https://github.com/foundation50/classroom50/commit/8692c7c2eea5d5289c0e027b9c2795cfb9f0ba18))

## [1.29.0](https://github.com/foundation50/classroom50/compare/web-v1.28.2...web-v1.29.0) (2026-08-14)


### Features

* add opt-in teacher pull_request_template.md as the Feedback PR body ([#602](https://github.com/foundation50/classroom50/issues/602)) ([fdb910d](https://github.com/foundation50/classroom50/commit/fdb910d9681cd8e7fbc5ec3f6d4d8ca1e277bda4))
* **web:** sort rosters by last name and add student names to grade CSV ([#603](https://github.com/foundation50/classroom50/issues/603)) ([91f3e19](https://github.com/foundation50/classroom50/commit/91f3e192762d743ffc3adf38a6c0259f32a60705))
* **web:** teacher score override for autograded and manual grading ([#599](https://github.com/foundation50/classroom50/issues/599)) ([44f659c](https://github.com/foundation50/classroom50/commit/44f659c5a89b37fef9a5b7700ecf0ccab6992355))


### Bug Fixes

* **web:** distinguish student view-submissions icon from autograder details ([#604](https://github.com/foundation50/classroom50/issues/604)) ([ff37c37](https://github.com/foundation50/classroom50/commit/ff37c3784c17467a72b675e69e267a1898e34390))
* **web:** stop long help text overflowing in the assignment form ([#605](https://github.com/foundation50/classroom50/issues/605)) ([a5e3f6f](https://github.com/foundation50/classroom50/commit/a5e3f6f2c356b4dccc853b2eae938b5499fb8b24))

## [1.28.2](https://github.com/foundation50/classroom50/compare/web-v1.28.1...web-v1.28.2) (2026-08-14)


### Features

* allow editing provisioning settings after assignment creation ([#597](https://github.com/foundation50/classroom50/issues/597)) ([f77c8f7](https://github.com/foundation50/classroom50/commit/f77c8f7b5c37908f41791c7aff311b15ccbee798))
* assignment-scoped score collection and accurate submission status ([#593](https://github.com/foundation50/classroom50/issues/593)) ([08e32f7](https://github.com/foundation50/classroom50/commit/08e32f7cce807e82e72861231c1738bc05d6e418))
* **web:** reset controls, inline field errors, and auto-unique slug in assignment form ([#588](https://github.com/foundation50/classroom50/issues/588)) ([fe96aaa](https://github.com/foundation50/classroom50/commit/fe96aaa91a5932c3a780c99b826accb1221bb2eb))
* **web:** show tagged submissions with jump-to-tag links ([#585](https://github.com/foundation50/classroom50/issues/585)) ([e2f800f](https://github.com/foundation50/classroom50/commit/e2f800fd0972b5b90cb3736a84684eb3e92e1860))
* **web:** split submission badge into type and grading badges ([#591](https://github.com/foundation50/classroom50/issues/591)) ([7d42d4e](https://github.com/foundation50/classroom50/commit/7d42d4e1510aae590fcdd86997a3de9a5bad41c3))


### Miscellaneous Chores

* pin next release to 1.28.2 ([fb74e64](https://github.com/foundation50/classroom50/commit/fb74e6495d6005df1adc17b76497c5beb9b066f7))

## [1.28.1](https://github.com/foundation50/classroom50/compare/web-v1.28.0...web-v1.28.1) (2026-08-12)


### Features

* **web:** copy template About and topics to student repos ([#580](https://github.com/foundation50/classroom50/issues/580)) ([5231d85](https://github.com/foundation50/classroom50/commit/5231d85703e4e4b40791537bb087f6357675033d))
* **web:** rename autograding trigger field to Submission type ([#581](https://github.com/foundation50/classroom50/issues/581)) ([1e07dca](https://github.com/foundation50/classroom50/commit/1e07dcafac515cdc5d4600a32ff21c2814b5b1cd))
* **web:** show explicit "Copied" feedback in the share link modal ([#578](https://github.com/foundation50/classroom50/issues/578)) ([4c7c8d0](https://github.com/foundation50/classroom50/commit/4c7c8d0e38164e9c8e9ad3dbf7499e647ee71b57))

## [1.28.0](https://github.com/foundation50/classroom50/compare/web-v1.27.2...web-v1.28.0) (2026-08-12)


### Features

* add autograding tri-state selector to the assignment form ([#558](https://github.com/foundation50/classroom50/issues/558)) ([d1c8888](https://github.com/foundation50/classroom50/commit/d1c888801d608cc45a597820299da645cd8aab69))
* add include_all_branches for template assignments ([#562](https://github.com/foundation50/classroom50/issues/562)) ([60c00e8](https://github.com/foundation50/classroom50/commit/60c00e8c9bd2e7616378ab2971627da01c990e08))
* add no_autograder assignment state for teacher-supplied CI ([#554](https://github.com/foundation50/classroom50/issues/554)) ([bd58fce](https://github.com/foundation50/classroom50/commit/bd58fce09ed8553f041338e9d0aa333ce91ff374))
* per-assignment submission triggers — modes and milestone tags ([#477](https://github.com/foundation50/classroom50/issues/477)) ([#531](https://github.com/foundation50/classroom50/issues/531)) ([90c45a7](https://github.com/foundation50/classroom50/commit/90c45a749d047e4087543b04d417ad3cd0112626))
* **web:** add Close submission bulk action ([#571](https://github.com/foundation50/classroom50/issues/571)) ([7897d9a](https://github.com/foundation50/classroom50/commit/7897d9a100d9c24a2fe0bb18ccee51d8fc5b9349))
* **web:** add pause/resume autograding on the submissions page ([#563](https://github.com/foundation50/classroom50/issues/563)) ([37aed48](https://github.com/foundation50/classroom50/commit/37aed48c6d7e4012ab3672c88bb47a846a5a5688))
* **web:** add per-row autograder-details shortcut and unify 1.28 terminology ([#575](https://github.com/foundation50/classroom50/issues/575)) ([53b3eeb](https://github.com/foundation50/classroom50/commit/53b3eeb63df485032cb7f498c984dfca5c4cd2a2))
* **web:** opt-in assignments.json schema migration with legacy gate ([#574](https://github.com/foundation50/classroom50/issues/574)) ([3f0b525](https://github.com/foundation50/classroom50/commit/3f0b5250a65e9b10e0e6e07fc8eaa291d47d0272))
* **web:** overhaul the assignment form and add empty-repo autograding ([#561](https://github.com/foundation50/classroom50/issues/561)) ([8fe3af3](https://github.com/foundation50/classroom50/commit/8fe3af374b02a210e84b07563f59733d96f7dea5))
* **web:** remove inert per-student extensions affordance ([#573](https://github.com/foundation50/classroom50/issues/573)) ([547fced](https://github.com/foundation50/classroom50/commit/547fced534023459b56a60cf2d4efd17ba4f28b0))
* **web:** submission configuration, grading modes, and manual scoring ([#565](https://github.com/foundation50/classroom50/issues/565)) ([812cc0c](https://github.com/foundation50/classroom50/commit/812cc0c2078e33ea7af8cc981ade72a7d33faaad))

## [1.27.2](https://github.com/foundation50/classroom50/compare/web-v1.27.1...web-v1.27.2) (2026-08-09)


### Bug Fixes

* **web:** bump nanoid to 3.3.18 to fix zero-size infinite loop (GHSA-2v37-7h3g-55p8) ([#549](https://github.com/foundation50/classroom50/issues/549)) ([a5c2850](https://github.com/foundation50/classroom50/commit/a5c28506b3a126ba8a97364b67e072bb6ffd616a))

## [1.27.1](https://github.com/foundation50/classroom50/compare/web-v1.27.0...web-v1.27.1) (2026-08-09)


### Bug Fixes

* **web:** use branches probe, not repo size, to detect empty templates ([#545](https://github.com/foundation50/classroom50/issues/545)) ([4ed82f5](https://github.com/foundation50/classroom50/commit/4ed82f54d606736433bca081fbc18c7a53b0c425))

## [1.27.0](https://github.com/foundation50/classroom50/compare/web-v1.26.1...web-v1.27.0) (2026-08-07)


### Features

* **web:** support fine-grained token sign-in with pre-filled creation URL ([#532](https://github.com/foundation50/classroom50/issues/532)) ([b73380f](https://github.com/foundation50/classroom50/commit/b73380fbc659c713b0df8acf4ea6679900f33890))


### Bug Fixes

* exempt forks from the empty-template size-0 guard ([#536](https://github.com/foundation50/classroom50/issues/536)) ([6be63f1](https://github.com/foundation50/classroom50/commit/6be63f1838124645da20f3a4ffa6e62a769b6080))

## [1.26.1](https://github.com/foundation50/classroom50/compare/web-v1.26.0...web-v1.26.1) (2026-08-07)


### Bug Fixes

* reject an empty (commitless) template before accept ([#528](https://github.com/foundation50/classroom50/issues/528)) ([5ca964f](https://github.com/foundation50/classroom50/commit/5ca964f4d50656d2bfa0c9f77ac995f2f79e9003))
* silence staff-team removal email by granting config-repo access after owner drop ([#529](https://github.com/foundation50/classroom50/issues/529)) ([34c4014](https://github.com/foundation50/classroom50/commit/34c401403eb3178040551763fd2fef575685233f))
* **web:** stop a GitHub outage from showing as "You're offline" ([#524](https://github.com/foundation50/classroom50/issues/524)) ([7df06e3](https://github.com/foundation50/classroom50/commit/7df06e3af800bd3a5c6fee122599f83abc306b10))

## [1.26.0](https://github.com/foundation50/classroom50/compare/web-v1.25.1...web-v1.26.0) (2026-08-06)


### Features

* **web:** add a motion preference and consolidate browser settings ([#491](https://github.com/foundation50/classroom50/issues/491)) ([f330e52](https://github.com/foundation50/classroom50/commit/f330e52cb89210b6922e46ef13ead27f8cbbf77b))
* **web:** add axe-in-render a11y harness and back VPAT 3.1.1 automatically ([#497](https://github.com/foundation50/classroom50/issues/497)) ([5d65509](https://github.com/foundation50/classroom50/commit/5d65509ed636f842357b54e9dbe6b98a7fba6b4f))
* **web:** add full-report and PDF downloads to the accessibility page ([#518](https://github.com/foundation50/classroom50/issues/518)) ([494b72c](https://github.com/foundation50/classroom50/commit/494b72c3d4612cf8c0aa113a9a512901e35ad43d))
* **web:** automate the WCAG 2.2 VPAT report and surface it at /accessibility ([#496](https://github.com/foundation50/classroom50/issues/496)) ([9f47865](https://github.com/foundation50/classroom50/commit/9f478657d1783de81c992eedb8190c83d8a61f62))
* **web:** dev-only auto-login from VITE_GITHUB_PAT ([#514](https://github.com/foundation50/classroom50/issues/514)) ([1b4e759](https://github.com/foundation50/classroom50/commit/1b4e75979c3ad8e778e4cb18e7c8f565b97d4779))
* **web:** interactive dev-only WCAG assessment tool ([#513](https://github.com/foundation50/classroom50/issues/513)) ([33a0915](https://github.com/foundation50/classroom50/commit/33a09159839654146d09678dff6a5cf8ced553ed))
* **web:** public accessibility report with WCAG 2.2 AA conformance ([#515](https://github.com/foundation50/classroom50/issues/515)) ([5e62b9f](https://github.com/foundation50/classroom50/commit/5e62b9f77a09da793bfc0a5ff8df9d6ee81b4e29))
* **web:** ratchet the jsx-a11y label rules to blocking ([#499](https://github.com/foundation50/classroom50/issues/499)) ([9347b04](https://github.com/foundation50/classroom50/commit/9347b04e297018093af235cc206b7685a1ad97b8))
* **web:** remediate keyboard/focus a11y and ratchet those rules ([#500](https://github.com/foundation50/classroom50/issues/500)) ([8ac2f74](https://github.com/foundation50/classroom50/commit/8ac2f74eefa08576d96ec13d556a97abf23ecb8c))
* **web:** report resize text and text spacing as automated Supports (1.4.4/1.4.12) ([#505](https://github.com/foundation50/classroom50/issues/505)) ([cfeadca](https://github.com/foundation50/classroom50/commit/cfeadcae6bc32f20c5a606cc12f63c9e4ed4fe16))
* **web:** report status-message and form-field a11y as automated Supports ([#501](https://github.com/foundation50/classroom50/issues/501)) ([7eac44f](https://github.com/foundation50/classroom50/commit/7eac44fc82a2a2aac73f5553bc7881a1f82cd43e))
* **web:** report target size and reflow as automated Supports (2.5.8/1.4.10) ([#504](https://github.com/foundation50/classroom50/issues/504)) ([d654107](https://github.com/foundation50/classroom50/commit/d654107da27e6b3cbbfc455e026389960f725e5c))


### Bug Fixes

* **web:** hide decorative loading skeletons from AT and name the org-notice link ([#498](https://github.com/foundation50/classroom50/issues/498)) ([526f028](https://github.com/foundation50/classroom50/commit/526f028f11df2b1a0f24ae35056c5de120703237))
* **web:** polish profile menu and About dialog ([#516](https://github.com/foundation50/classroom50/issues/516)) ([82d594c](https://github.com/foundation50/classroom50/commit/82d594c1152e166c6e9f52303ac12c77ffb24c4c))
* **web:** raise theme color contrast to WCAG 2.2 AAA and guard it in CI ([#494](https://github.com/foundation50/classroom50/issues/494)) ([5482089](https://github.com/foundation50/classroom50/commit/54820890561798f1c9fca6f42fbbf69ac8381cf4))
* **web:** tighten a11y conformance guards and split oversized modules ([#519](https://github.com/foundation50/classroom50/issues/519)) ([054d307](https://github.com/foundation50/classroom50/commit/054d3071a6d842a3fe9f57d36d16c3ade5ce4caa))
* **web:** translate login session-expired notice and polish sign-in card ([#517](https://github.com/foundation50/classroom50/issues/517)) ([e83b506](https://github.com/foundation50/classroom50/commit/e83b5064b67a1040fc312c368a43e8d72314240c))

## [1.25.1](https://github.com/foundation50/classroom50/compare/web-v1.25.0...web-v1.25.1) (2026-08-04)


### Bug Fixes

* **web:** refresh assignment settings and re-disable Save after a save ([#489](https://github.com/foundation50/classroom50/issues/489)) ([d3087bb](https://github.com/foundation50/classroom50/commit/d3087bbdaffc769230a34585ba2c8f974500c150))

## [1.25.0](https://github.com/foundation50/classroom50/compare/web-v1.24.1...web-v1.25.0) (2026-08-04)


### Features

* **web:** mark dev/preview builds in the account footer ([#488](https://github.com/foundation50/classroom50/issues/488)) ([26b842f](https://github.com/foundation50/classroom50/commit/26b842fb41bcffe564023c4c7418643cc8cc2ce9))
* **web:** persistent app shell with animated navigation and smoother loading ([#486](https://github.com/foundation50/classroom50/issues/486)) ([2c6d8ff](https://github.com/foundation50/classroom50/commit/2c6d8ff7f1846139f2449180cfb659c3e067f050))

## [1.24.1](https://github.com/foundation50/classroom50/compare/web-v1.24.0...web-v1.24.1) (2026-08-02)


### Bug Fixes

* **web:** stop force-disabling repo features on template-less assignments ([#482](https://github.com/foundation50/classroom50/issues/482)) ([da7825d](https://github.com/foundation50/classroom50/commit/da7825dd3e46d4c82f5bce544704f06406352f3c))

## [1.24.0](https://github.com/foundation50/classroom50/compare/web-v1.23.0...web-v1.24.0) (2026-08-02)


### Features

* **web:** per-assignment repository features (issues/wiki/projects/pull requests) ([#479](https://github.com/foundation50/classroom50/issues/479)) ([bd9725d](https://github.com/foundation50/classroom50/commit/bd9725de6c3fbc249dcaa2a4dded10908a9e97e7))

## [1.23.0](https://github.com/foundation50/classroom50/compare/web-v1.22.0...web-v1.23.0) (2026-08-02)


### ⚠ BREAKING CHANGES

* remove students.csv legacy roster support ([#474](https://github.com/foundation50/classroom50/issues/474))
* a classroom still on a -instructor team or with a teams.instructor ref is no longer accepted rather than silently normalized; a role=instructor CSV row imports as an unknown role (degrades to student).

### Features

* remove legacy "instructor" staff-role alias ([#473](https://github.com/foundation50/classroom50/issues/473)) ([85164b9](https://github.com/foundation50/classroom50/commit/85164b9a7bb3791c72f652c3bbf42196928d7255))
* remove students.csv legacy roster support ([#474](https://github.com/foundation50/classroom50/issues/474)) ([b00ce2c](https://github.com/foundation50/classroom50/commit/b00ce2ce0df7f9e72fdb964646082461d28b17bc))
* **web:** consolidate per-submission actions into a manage modal ([#471](https://github.com/foundation50/classroom50/issues/471)) ([df68bd1](https://github.com/foundation50/classroom50/commit/df68bd14bb229eb89bb8c95c6fbe5eca20c2dee7))


### Miscellaneous Chores

* release 1.23.0 ([#476](https://github.com/foundation50/classroom50/issues/476)) ([4a50632](https://github.com/foundation50/classroom50/commit/4a50632a2832fdfa5a5e3bc385712620a0d9e797))

## [1.22.0](https://github.com/foundation50/classroom50/compare/web-v1.21.0...web-v1.22.0) (2026-08-01)


### Features

* configurable student assignment-repo access with per-repo and bulk controls ([#466](https://github.com/foundation50/classroom50/issues/466)) ([efb69f8](https://github.com/foundation50/classroom50/commit/efb69f8294512eadb7956bfff69e8e912bbd7ae5))
* **web:** show all per-repo submission actions, disabling inapplicable ones ([#469](https://github.com/foundation50/classroom50/issues/469)) ([1d9e42b](https://github.com/foundation50/classroom50/commit/1d9e42b23cb15608c5dc3f3f6fb3d5952fe2ef07))


### Bug Fixes

* make assignment setup timeout configurable ([#455](https://github.com/foundation50/classroom50/issues/455)) ([0d2105e](https://github.com/foundation50/classroom50/commit/0d2105e1c474723c566def44c906502a06410fb6))
* name the fork's upstream org for cross-org fork templates ([#468](https://github.com/foundation50/classroom50/issues/468)) ([#470](https://github.com/foundation50/classroom50/issues/470)) ([53785b8](https://github.com/foundation50/classroom50/commit/53785b807133023c418580f5b02fcd95a90b3c1f))

## [1.21.0](https://github.com/foundation50/classroom50/compare/web-v1.20.0...web-v1.21.0) (2026-07-29)


### Features

* **web:** import a class from GitHub Classroom ([#449](https://github.com/foundation50/classroom50/issues/449)) ([ec19175](https://github.com/foundation50/classroom50/commit/ec19175a5d1e70619ce9d3dc7b4b285ae7a84456))

## [1.20.0](https://github.com/foundation50/classroom50/compare/web-v1.19.0...web-v1.20.0) (2026-07-29)


### Features

* **web:** add teacher download of student submissions (single + bulk) ([#446](https://github.com/foundation50/classroom50/issues/446)) ([b83e04e](https://github.com/foundation50/classroom50/commit/b83e04ec3f3b5ad3eb38fd434f9725792c06eeb8))
* **web:** drop collectFailing badge and warn on untracked token expiry ([#448](https://github.com/foundation50/classroom50/issues/448)) ([b6137fc](https://github.com/foundation50/classroom50/commit/b6137fc12b4f2965f0d2daec13caf280327eb728))
* **web:** make settings section headings linkable via URL hash ([#445](https://github.com/foundation50/classroom50/issues/445)) ([f5c2cfb](https://github.com/foundation50/classroom50/commit/f5c2cfb513333b86bebbd50811e0501c49da9672))
* **web:** manage service tokens across organizations ([#443](https://github.com/foundation50/classroom50/issues/443)) ([549d34a](https://github.com/foundation50/classroom50/commit/549d34aab497dc1a3050111f4bfbd8cbf974479d))

## [1.19.0](https://github.com/foundation50/classroom50/compare/web-v1.18.1...web-v1.19.0) (2026-07-28)


### Features

* add lockable assignments that block student access and revoke private-template read ([#441](https://github.com/foundation50/classroom50/issues/441)) ([127982b](https://github.com/foundation50/classroom50/commit/127982b9a518ee6b8a3c91fc4a6e1143f0f793c6))
* add per-assignment release date (available_from) and hide unreleased assignments from students ([#439](https://github.com/foundation50/classroom50/issues/439)) ([6cc15f0](https://github.com/foundation50/classroom50/commit/6cc15f07852545e0f50988ffa7386339a87dc99e))
* restrict assignment accept to enrolled classroom members ([#442](https://github.com/foundation50/classroom50/issues/442)) ([0e06012](https://github.com/foundation50/classroom50/commit/0e0601219e6006083da6a6767f8e6a520b85845c))

## [1.18.1](https://github.com/foundation50/classroom50/compare/web-v1.18.0...web-v1.18.1) (2026-07-28)


### Bug Fixes

* **web:** remediate brace-expansion DoS and refresh dependencies ([#436](https://github.com/foundation50/classroom50/issues/436)) ([9e1d355](https://github.com/foundation50/classroom50/commit/9e1d355940fac44589d3bf8361f77c75b3f57d29))

## [1.18.0](https://github.com/foundation50/classroom50/compare/web-v1.17.0...web-v1.18.0) (2026-07-28)


### Features

* **web:** teacher tools to open and repair Feedback PRs ([#434](https://github.com/foundation50/classroom50/issues/434)) ([91ce244](https://github.com/foundation50/classroom50/commit/91ce244303cf63e99aac4f183442124babd8c97e))


### Bug Fixes

* **web:** adopt platform built-ins, fixing astral initials and locale-aware lists ([#431](https://github.com/foundation50/classroom50/issues/431)) ([a8130e2](https://github.com/foundation50/classroom50/commit/a8130e2d1973f96591b3d344db7466ace65edff6))

## [1.17.0](https://github.com/foundation50/classroom50/compare/web-v1.16.1...web-v1.17.0) (2026-07-28)


### Features

* open the Feedback PR at accept time via the GitHub API ([#409](https://github.com/foundation50/classroom50/issues/409)) ([5ce01b7](https://github.com/foundation50/classroom50/commit/5ce01b749db789192f613040715657ff09b38358))
* **web:** hide the student upload submission button ([#430](https://github.com/foundation50/classroom50/issues/430)) ([7e31f9d](https://github.com/foundation50/classroom50/commit/7e31f9dd088e90abee48d64d36901e53321ce806)), closes [#428](https://github.com/foundation50/classroom50/issues/428)
* **web:** reclassify roster preview locally and flag invalid email rows ([#429](https://github.com/foundation50/classroom50/issues/429)) ([4fd27ea](https://github.com/foundation50/classroom50/commit/4fd27eae8bf2f4306512d8f56e032b7745021684))
* **web:** update roster.csv student details on CSV import ([#427](https://github.com/foundation50/classroom50/issues/427)) ([b84363e](https://github.com/foundation50/classroom50/commit/b84363e8a24cfce4435c0a6d98077e1ef7c530e2))


### Bug Fixes

* **web:** correct pause and review copy for accept-time Feedback PRs ([#426](https://github.com/foundation50/classroom50/issues/426)) ([bc5d464](https://github.com/foundation50/classroom50/commit/bc5d4642a0825df42548b241c4967c1bf6101464))

## [1.16.1](https://github.com/foundation50/classroom50/compare/web-v1.16.0...web-v1.16.1) (2026-07-27)


### Bug Fixes

* close the roster.csv formula-guard, padded-id, and i18n gaps ([#417](https://github.com/foundation50/classroom50/issues/417)) ([3aa8e22](https://github.com/foundation50/classroom50/commit/3aa8e22996cdab1fd2e1dd4256f432af45ba897c))
* name the real cause when an org blocks student repo creation ([#418](https://github.com/foundation50/classroom50/issues/418)) ([789b65c](https://github.com/foundation50/classroom50/commit/789b65c4ebdb65539d6f69d7389aaf75bbe4db5c))
* reject a malformed github_id in both the web app and the CLI ([#411](https://github.com/foundation50/classroom50/issues/411)) ([f2576d8](https://github.com/foundation50/classroom50/commit/f2576d89b9c1da97f845238b6f929ab76b434f5e))
* **web:** name the feedback PR consequence when pausing autograding ([#420](https://github.com/foundation50/classroom50/issues/420)) ([dee5c53](https://github.com/foundation50/classroom50/commit/dee5c539e5a813433b2b8de7dd412b1b074c3806))
* **web:** stop the org audit failing on a deliberate autograding pause ([#422](https://github.com/foundation50/classroom50/issues/422)) ([5b980fb](https://github.com/foundation50/classroom50/commit/5b980fb7939d8b11c4df21df063a8d279318bdcd))

## [1.16.0](https://github.com/foundation50/classroom50/compare/web-v1.15.0...web-v1.16.0) (2026-07-25)


### Features

* **web:** add Open Graph social preview tags and image ([#405](https://github.com/foundation50/classroom50/issues/405)) ([6439925](https://github.com/foundation50/classroom50/commit/6439925188aa11a36ee9b66a0ceff8b98573f4f1))


### Bug Fixes

* **web:** clear Sync-now stale state after a completed collect ([#408](https://github.com/foundation50/classroom50/issues/408)) ([d12cba3](https://github.com/foundation50/classroom50/commit/d12cba3c77decfe696c089416a53e265dbd1092f))
* **web:** deep-link the OAuth org grant when an organization is missing ([#410](https://github.com/foundation50/classroom50/issues/410)) ([400fabb](https://github.com/foundation50/classroom50/commit/400fabb63de37ffd39ceecff807680ab8ac7f247))

## [1.15.0](https://github.com/foundation50/classroom50/compare/web-v1.14.0...web-v1.15.0) (2026-07-24)


### Features

* collect and show accepted staff submissions ([#393](https://github.com/foundation50/classroom50/issues/393)) ([675e117](https://github.com/foundation50/classroom50/commit/675e117a6ce0ee8692edc21e0963ff1a7d29a8d5))
* **web:** fix teardown re-add wizard bug and polish the setup finish screen ([#392](https://github.com/foundation50/classroom50/issues/392)) ([949b80d](https://github.com/foundation50/classroom50/commit/949b80d8cf5f285727048ef3ad542cf1df7b2240))
* **web:** hide organizations from home and manage the org profile ([#387](https://github.com/foundation50/classroom50/issues/387)) ([a1eb14c](https://github.com/foundation50/classroom50/commit/a1eb14c429f61cd5ef13a401c735a38d025d15cb))


### Bug Fixes

* **web:** only create an autograding test when the editor is confirmed ([#391](https://github.com/foundation50/classroom50/issues/391)) ([10e51c1](https://github.com/foundation50/classroom50/commit/10e51c15b14ede154db4d5beabbfc2ed8e2c066d))

## [1.14.0](https://github.com/foundation50/classroom50/compare/web-v1.13.0...web-v1.14.0) (2026-07-23)


### Features

* **web:** guide teachers and students through assignment enrollment (accept-link UX) ([#382](https://github.com/foundation50/classroom50/issues/382)) ([e66f76b](https://github.com/foundation50/classroom50/commit/e66f76ba67938630863f502342ab0c1e73e89eb0))


### Bug Fixes

* **cli:** skip managed toolchain setup on self-hosted autograde runners ([#370](https://github.com/foundation50/classroom50/issues/370)) ([d1cf8b0](https://github.com/foundation50/classroom50/commit/d1cf8b05e6b4cf95fdffb050fa0c78b413f808c8))
* **web:** bump js-yaml to 4.3.0 for GHSA-52cp-r559-cp3m ([#367](https://github.com/foundation50/classroom50/issues/367)) ([52e1b48](https://github.com/foundation50/classroom50/commit/52e1b4800bab4189ae001777945d26dfd24882a5))
* **web:** don't fail org preflight when the Actions budget is unreadable ([#385](https://github.com/foundation50/classroom50/issues/385)) ([559aaf1](https://github.com/foundation50/classroom50/commit/559aaf1a47a25e12e63b725b9b680b28000684be))
* **web:** recover accept secret from team description for bare links ([#380](https://github.com/foundation50/classroom50/issues/380)) ([7c4231e](https://github.com/foundation50/classroom50/commit/7c4231e01001e4dc9a3995251b394b9f68983ce1))
* **web:** stop infinite accept spinner for non-org-members ([#377](https://github.com/foundation50/classroom50/issues/377)) ([b89dfc9](https://github.com/foundation50/classroom50/commit/b89dfc9ac8082f6d274514fa347c5e7585219fd1))

## [1.13.0](https://github.com/foundation50/classroom50/compare/web-v1.12.0...web-v1.13.0) (2026-07-22)


### Features

* add submission release assets ([#363](https://github.com/foundation50/classroom50/issues/363)) ([3a69695](https://github.com/foundation50/classroom50/commit/3a69695ab407cb204ff6e7170aa943b272ae7838))
* **web:** add GitHub Actions autograding kill switch to org settings ([#365](https://github.com/foundation50/classroom50/issues/365)) ([ce033a5](https://github.com/foundation50/classroom50/commit/ce033a560495210e73fd26b2493ae25ece132b7a))
* **web:** show live submission count on the teacher dashboard ([#359](https://github.com/foundation50/classroom50/issues/359)) ([172257a](https://github.com/foundation50/classroom50/commit/172257a009f4713bd704f111dc3e46b2048334a5))
* **web:** submission freshness sync button + lazy per-page live overlay ([#364](https://github.com/foundation50/classroom50/issues/364)) ([d15d880](https://github.com/foundation50/classroom50/commit/d15d88030b0bfc565e99dd50ac2547937047cb33))


### Bug Fixes

* **web:** harden Actions usage panel — refresh on toggle, resilient billing reads, fail-closed pause verify ([#366](https://github.com/foundation50/classroom50/issues/366)) ([1a544b2](https://github.com/foundation50/classroom50/commit/1a544b2ebf486f7860b7dc0085f0883c0d30fc10))

## [1.12.0](https://github.com/foundation50/classroom50/compare/web-v1.11.0...web-v1.12.0) (2026-07-21)


### Features

* add Head TA (HTA) role ([#344](https://github.com/foundation50/classroom50/issues/344)) ([b6a7deb](https://github.com/foundation50/classroom50/commit/b6a7debaba1f829759f546690fc0600ff50e47f1))
* enforce a $0 Actions budget cap as org policy ([#356](https://github.com/foundation50/classroom50/issues/356)) ([3cb60e4](https://github.com/foundation50/classroom50/commit/3cb60e4653cf14b80cd3c46961b9f271a4562235))
* **web:** add RTL language support (Arabic, Hebrew, Farsi, Urdu) ([#340](https://github.com/foundation50/classroom50/issues/340)) ([5e36401](https://github.com/foundation50/classroom50/commit/5e36401705b709a8c595825c756e658d203d1034))
* **web:** capability-gate RBAC so TAs/Head TAs can't invoke owner-only or write ops ([#346](https://github.com/foundation50/classroom50/issues/346)) ([4335378](https://github.com/foundation50/classroom50/commit/433537843d3f78f441b74e7eedbf9fdd8df6fcca))
* **web:** centralize classroom resource reconcile on owner open ([#349](https://github.com/foundation50/classroom50/issues/349)) ([c795216](https://github.com/foundation50/classroom50/commit/c7952160e7b7d425f445f6c6fd4ef3e0f1ee2a4b))
* **web:** show live submission presence in teacher gradebook ([#354](https://github.com/foundation50/classroom50/issues/354)) ([a7a8465](https://github.com/foundation50/classroom50/commit/a7a8465def2a835147b2395e35dcf1571007c48f))


### Bug Fixes

* **web:** guide teachers past missing and Free-plan orgs in setup modal ([#355](https://github.com/foundation50/classroom50/issues/355)) ([4018f4b](https://github.com/foundation50/classroom50/commit/4018f4bc4767751cf4b8b67f0b0de2903a8b0ca0))
* **web:** let CLDR fixed-count plural forms drop the count placeholder in verify_locale ([#345](https://github.com/foundation50/classroom50/issues/345)) ([99d8c76](https://github.com/foundation50/classroom50/commit/99d8c76dd6009a27b84c987c16535299b7ae96cc))
* **web:** patch brace-expansion DoS (GHSA-3jxr-9vmj-r5cp) ([#357](https://github.com/foundation50/classroom50/issues/357)) ([ab4c306](https://github.com/foundation50/classroom50/commit/ab4c3060dc217904ea87ccbff485a959840fc212))
* **web:** refresh staff list after add and guard teacher self-removal ([#350](https://github.com/foundation50/classroom50/issues/350)) ([e3a7b9a](https://github.com/foundation50/classroom50/commit/e3a7b9aed7bf9d201831937c740e6c0a8053f18e))

## [1.11.0](https://github.com/foundation50/classroom50/compare/web-v1.10.0...web-v1.11.0) (2026-07-20)


### Features

* **web:** surface web upload as the primary submission action ([#338](https://github.com/foundation50/classroom50/issues/338)) ([2ea8b05](https://github.com/foundation50/classroom50/commit/2ea8b050feb170065c5b7cc548bfdca44c0b3a28))

## [1.10.0](https://github.com/foundation50/classroom50/compare/web-v1.9.0...web-v1.10.0) (2026-07-20)


### Features

* **web:** align user-facing copy and standardize button icons ([#167](https://github.com/foundation50/classroom50/issues/167)) ([#324](https://github.com/foundation50/classroom50/issues/324)) ([f459e81](https://github.com/foundation50/classroom50/commit/f459e8107ca3529587850acc3cf27583313c53c1))
* **web:** let students upload submissions from the browser ([#329](https://github.com/foundation50/classroom50/issues/329)) ([f462e68](https://github.com/foundation50/classroom50/commit/f462e683a0a535e0aa483c1c70c855cc43d8a1a6))
* **web:** student classrooms view, assignment discovery, and submit guidance ([#328](https://github.com/foundation50/classroom50/issues/328)) ([4bff93b](https://github.com/foundation50/classroom50/commit/4bff93b748528d35618718bf2ca6a31ad8de127b))


### Bug Fixes

* enable notifications on staff teams (teacher/ta) ([#337](https://github.com/foundation50/classroom50/issues/337)) ([28c6e10](https://github.com/foundation50/classroom50/commit/28c6e106c005bab2aabc84b41290a97bcb0bb7d5))
* **web:** update daisyUI to fix non-expanding details ([#333](https://github.com/foundation50/classroom50/issues/333)) ([95cd252](https://github.com/foundation50/classroom50/commit/95cd2528f6cc40464a9e18b04e187810563ab010))

## [1.9.0](https://github.com/foundation50/classroom50/compare/web-v1.8.0...web-v1.9.0) (2026-07-17)


### Features

* **assignments:** add opt-in empty-repo option ([#311](https://github.com/foundation50/classroom50/issues/311)) ([f06ee63](https://github.com/foundation50/classroom50/commit/f06ee632d0005a3db499178f57c0504a6be01052))
* standardize on "teacher" terminology (backward-compatible role/team migration) ([#321](https://github.com/foundation50/classroom50/issues/321)) ([0b6d5a0](https://github.com/foundation50/classroom50/commit/0b6d5a0a24d8d874724cca549d20dd9e618c8d05))
* **web:** harden setup + auth flow against stuck GitHub reads (derive wizard stage, add recovery affordances, warn on outages) ([#310](https://github.com/foundation50/classroom50/issues/310)) ([1967f67](https://github.com/foundation50/classroom50/commit/1967f67f55b563eec608da8422ea4c13282ad9ae))
* **web:** hint at GitHub outages on transient template-verify and save failures ([#319](https://github.com/foundation50/classroom50/issues/319)) ([8253ae0](https://github.com/foundation50/classroom50/commit/8253ae0dee918e0384f97b32c58cd0eea4407b8d))


### Bug Fixes

* **web:** recover classroom team read access to assignment templates ([#305](https://github.com/foundation50/classroom50/issues/305)) ([#308](https://github.com/foundation50/classroom50/issues/308)) ([02e52ea](https://github.com/foundation50/classroom50/commit/02e52ea8239f02b8199a6d77459e3c0458f470e6))

## [1.8.0](https://github.com/foundation50/classroom50/compare/web-v1.7.0...web-v1.8.0) (2026-07-16)


### Features

* grant TA staff team read on templates at setup, not only at collect-scores ([#288](https://github.com/foundation50/classroom50/issues/288)) ([9e4e5a3](https://github.com/foundation50/classroom50/commit/9e4e5a3bb71c6c3ec2247851c9abe66d828e5e0f))
* **web:** show assignment description to students ([#299](https://github.com/foundation50/classroom50/issues/299)) ([572953c](https://github.com/foundation50/classroom50/commit/572953c5cd305494a972ae758ff64157741006c3))

## [1.7.0](https://github.com/foundation50/classroom50/compare/web-v1.6.0...web-v1.7.0) (2026-07-15)


### Features

* **web:** enforce the i18n dead-key + hardcoded-string gate in CI ([#281](https://github.com/foundation50/classroom50/issues/281)) ([79d5e57](https://github.com/foundation50/classroom50/commit/79d5e57bf1e9143a85b00fe1df57e7a27410e589))


### Bug Fixes

* **web:** let org owners accept assignments despite residual admin ([#286](https://github.com/foundation50/classroom50/issues/286)) ([23c8515](https://github.com/foundation50/classroom50/commit/23c8515f3515fdb13bc7a2f087d565a609953aea))
* **web:** set safe QueryClient defaultOptions for queries ([#278](https://github.com/foundation50/classroom50/issues/278)) ([bbd1cb8](https://github.com/foundation50/classroom50/commit/bbd1cb8f97210eaba8338c9fb62f0e8bc1471e3a))
* **web:** treat an org owner as org-staff so a fresh org isn't stranded ([#285](https://github.com/foundation50/classroom50/issues/285)) ([3a826e1](https://github.com/foundation50/classroom50/commit/3a826e126cc163bc172b6cb097626c5011d69d19)), closes [#280](https://github.com/foundation50/classroom50/issues/280)

## [1.6.0](https://github.com/foundation50/classroom50/compare/web-v1.5.0...web-v1.6.0) (2026-07-15)


### Features

* grant TA (staff) teams repo access during score collection ([#244](https://github.com/foundation50/classroom50/issues/244)) ([3c5b369](https://github.com/foundation50/classroom50/commit/3c5b369d790da97dc25b890767a1127234426e7f))
* **web:** list created repos on the submissions dashboard ([#249](https://github.com/foundation50/classroom50/issues/249)) ([3d26e31](https://github.com/foundation50/classroom50/commit/3d26e316d1d1855cfaf06c999f0217e68c6741bb))
* **web:** team-based org-staff signal, replacing the config-repo heuristic (P5d) ([#265](https://github.com/foundation50/classroom50/issues/265)) ([539907f](https://github.com/foundation50/classroom50/commit/539907fa09096c5399d400159ef4aa751f38ce1b))


### Bug Fixes

* **web:** show write-access assignment repositories ([#263](https://github.com/foundation50/classroom50/issues/263)) ([3d4fc52](https://github.com/foundation50/classroom50/commit/3d4fc5222d132de7e986f8be7b34d3679c7fd993))
* **web:** stop no-cycle guard test timing out in CI ([#256](https://github.com/foundation50/classroom50/issues/256)) ([3a8b678](https://github.com/foundation50/classroom50/commit/3a8b678684a48d9a89aaf7c21981ece45c3adb1e))

## [1.5.0](https://github.com/foundation50/classroom50/compare/web-v1.4.0...web-v1.5.0) (2026-07-14)


### Features

* grant students push (not admin) on individual assignment repos ([#231](https://github.com/foundation50/classroom50/issues/231)) ([052ce36](https://github.com/foundation50/classroom50/commit/052ce360eca39f4e90dcc981abc000d3ae9df627))
* **web:** surface pending org invitations on the home page ([#239](https://github.com/foundation50/classroom50/issues/239)) ([02ef9cb](https://github.com/foundation50/classroom50/commit/02ef9cb7e3de1f4966020be2fd28843ccbb30668))


### Bug Fixes

* keep classroom creator on the instructor team only ([#243](https://github.com/foundation50/classroom50/issues/243)) ([511d3f0](https://github.com/foundation50/classroom50/commit/511d3f0fcc5f6b85a41db1ce5b11f199c475de6d))
* support non-main default branches in org setup and submit ([#235](https://github.com/foundation50/classroom50/issues/235)) ([1b31591](https://github.com/foundation50/classroom50/commit/1b31591ae51e8f81cce71f0720caeafaa33ce430))
* **web:** count only role=student in classroom student stats ([#241](https://github.com/foundation50/classroom50/issues/241)) ([c17f59e](https://github.com/foundation50/classroom50/commit/c17f59eb1446355cd0a08caa60a8c333baf4c2bb))
* **web:** isolate classroom invitations per team (reads + unenroll) ([#237](https://github.com/foundation50/classroom50/issues/237)) ([3351eb5](https://github.com/foundation50/classroom50/commit/3351eb5c6939202f89f43fc8beb95971df584ebf))

## [1.4.0](https://github.com/foundation50/classroom50/compare/web-v1.3.0...web-v1.4.0) (2026-07-13)


### Features

* migrate students.csv to roster.csv on write ([#219](https://github.com/foundation50/classroom50/issues/219)) ([86fd1d9](https://github.com/foundation50/classroom50/commit/86fd1d9dd5c7b97e7bc3c3f03e29236512115e68))
* rename students.csv to roster.csv with read-fallback and migrator ([#215](https://github.com/foundation50/classroom50/issues/215)) ([aca0711](https://github.com/foundation50/classroom50/commit/aca071166068c1fd89359630c16eac463f6516dd))
* sync instructors/TAs into roster.csv and add a best-effort role column ([#216](https://github.com/foundation50/classroom50/issues/216)) ([af17992](https://github.com/foundation50/classroom50/commit/af17992da0fbc21063050c45da707aab9bf370e2))
* team-driven roster with role-aware upload and self-healing roster.csv ([#217](https://github.com/foundation50/classroom50/issues/217)) ([30d8c89](https://github.com/foundation50/classroom50/commit/30d8c891bcb48c2be1526bfd6f2ce9c296eb8dc0))
* **web:** add search/sort/filter toolbar to assignments view ([#202](https://github.com/foundation50/classroom50/issues/202)) ([cfa58b2](https://github.com/foundation50/classroom50/commit/cfa58b2a5aabf47ca1a3d5ba2fc6cb0cc36eccd7))
* **web:** animate inline alerts in/out ([#189](https://github.com/foundation50/classroom50/issues/189)) ([cd4e90f](https://github.com/foundation50/classroom50/commit/cd4e90f1dd69eda378c19de5a9671023a15ed1b2))
* **web:** complete invite & membership lifecycle across all roles ([#223](https://github.com/foundation50/classroom50/issues/223)) ([afdd337](https://github.com/foundation50/classroom50/commit/afdd337f62f3d5f59ee954cc9740b8d57c807bf8))
* **web:** make activity banner reflect state and surface poll errors ([#193](https://github.com/foundation50/classroom50/issues/193)) ([aeeb70c](https://github.com/foundation50/classroom50/commit/aeeb70cab3051fc3dc41f2d9919a3f9d96b93f11))
* **web:** resolve effective role once at route boundaries ([#227](https://github.com/foundation50/classroom50/issues/227)) ([b284a7f](https://github.com/foundation50/classroom50/commit/b284a7fdaba7b8c576366f123bdd0caee27aeac0))
* **web:** unified roster upload with auto-detect and bulk email invites ([#222](https://github.com/foundation50/classroom50/issues/222)) ([23a5faf](https://github.com/foundation50/classroom50/commit/23a5faf3ec9bebc4aacbc57466fe57fe198bcd41))
* **web:** unify Students nav into a Roster of all classroom members with pending invites ([#208](https://github.com/foundation50/classroom50/issues/208)) ([63f81d8](https://github.com/foundation50/classroom50/commit/63f81d8cde5f4b6b8e26a14455b971cd4083d128))


### Bug Fixes

* **cli:** auto-install pytest + pytest-json-report for python autograding ([#229](https://github.com/foundation50/classroom50/issues/229)) ([15f936d](https://github.com/foundation50/classroom50/commit/15f936d1463381b8635a0f8c41b46cbd1610df3d))
* patch dependabot security alerts in x/crypto and happy-dom ([#224](https://github.com/foundation50/classroom50/issues/224)) ([5f51ba0](https://github.com/foundation50/classroom50/commit/5f51ba0a8033717d35ef1758c95c0cec72dc1d5e))
* **web:** fix roster profile edit modal getting stuck and Save not disabling ([#221](https://github.com/foundation50/classroom50/issues/221)) ([64d28c0](https://github.com/foundation50/classroom50/commit/64d28c0718f448c5331b88c14ed952c8de2aad9f))
* **web:** harden Modal close lock and Button form-submit type ([#197](https://github.com/foundation50/classroom50/issues/197)) ([9346c1d](https://github.com/foundation50/classroom50/commit/9346c1da0cbdf3c3a2661ea9a3f37b4b91f5a78d))
* **web:** make assignment due date optional and rework the form layout ([#201](https://github.com/foundation50/classroom50/issues/201)) ([bfbeb80](https://github.com/foundation50/classroom50/commit/bfbeb8083ce0e179ff732000c6b3d9af13f7d87b))
* **web:** stop unenrolled students and non-students from reappearing ([#209](https://github.com/foundation50/classroom50/issues/209)) ([#214](https://github.com/foundation50/classroom50/issues/214)) ([c4bdbbf](https://github.com/foundation50/classroom50/commit/c4bdbbf3f2c56f6d5738c3b269ad8ede15a0e62c))

## [1.3.0](https://github.com/foundation50/classroom50/compare/web-v1.2.0...web-v1.3.0) (2026-07-09)


### Features

* **web:** add personal access token sign-in ([#161](https://github.com/foundation50/classroom50/issues/161)) ([d289762](https://github.com/foundation50/classroom50/commit/d2897625af5fc647ba371202c4bb6fef8f7ad595))
* **web:** client-side diagnostics and a unified org activity view ([#182](https://github.com/foundation50/classroom50/issues/182)) ([6d3f4df](https://github.com/foundation50/classroom50/commit/6d3f4df8b54150d5679778b84939e534a888d107))
* **web:** detect offline and stop bouncing a valid session to /login ([#187](https://github.com/foundation50/classroom50/issues/187)) ([a80329a](https://github.com/foundation50/classroom50/commit/a80329a4c012b30988ebcd0aded985afa48d7bf0))
* **web:** link assignment to its source repository ([#148](https://github.com/foundation50/classroom50/issues/148)) ([1040514](https://github.com/foundation50/classroom50/commit/104051451878aaaa57681a618b13f45d606fcb41))
* **web:** list registry languages in the language dropdown ([#151](https://github.com/foundation50/classroom50/issues/151)) ([d47ddd8](https://github.com/foundation50/classroom50/commit/d47ddd803abfa1355a7e1cb3bbd2603e568f19b1))
* **web:** list the specific settings needing a manual fix at setup ([#152](https://github.com/foundation50/classroom50/issues/152)) ([bb86196](https://github.com/foundation50/classroom50/commit/bb86196ea247fe1dfb69e67598463bc1e17bea59))
* **web:** make the sidebar account button more compact ([#188](https://github.com/foundation50/classroom50/issues/188)) ([467d954](https://github.com/foundation50/classroom50/commit/467d95474f6b2bbf84b6e4cfedc51350bc3c8c34))
* **web:** prompt users to reload when a new version is deployed ([#168](https://github.com/foundation50/classroom50/issues/168)) ([d46354b](https://github.com/foundation50/classroom50/commit/d46354b17a59b741fa99a17b4de983955ac25607))
* **web:** redesign the assignment submissions page ([#176](https://github.com/foundation50/classroom50/issues/176)) ([1b1a3ed](https://github.com/foundation50/classroom50/commit/1b1a3ed0b4292183e60d62105472ff03afe79483))
* **web:** redesign the My Classrooms page (unified toolbar, richer cards, card actions) ([#157](https://github.com/foundation50/classroom50/issues/157)) ([559af45](https://github.com/foundation50/classroom50/commit/559af45d18752840ba4d046c1f648ac986e877c6))
* **web:** redesign the organization homepage (search, views, sort, setup modal) ([#154](https://github.com/foundation50/classroom50/issues/154)) ([15dfaae](https://github.com/foundation50/classroom50/commit/15dfaaef4b20f03dedcf90ddff318f6cd368735c))
* **web:** standardized client-side logger, dev rate-limit overlay, and app-wide logging coverage ([#184](https://github.com/foundation50/classroom50/issues/184)) ([6e1183e](https://github.com/foundation50/classroom50/commit/6e1183e08bcbaf1c455b5714c89892f58aa340bc))
* **web:** sumi theme redesign and shared UI component standardization ([#169](https://github.com/foundation50/classroom50/issues/169)) ([3c4be5d](https://github.com/foundation50/classroom50/commit/3c4be5dbca690ece7e067ddd37a08b16d7a01178))


### Bug Fixes

* stop enforcing private-repo forking org policy ([#179](https://github.com/foundation50/classroom50/issues/179)) ([898156a](https://github.com/foundation50/classroom50/commit/898156a12b0b86bd90825fb0017f5ff83ddc120a)), closes [#109](https://github.com/foundation50/classroom50/issues/109)
* **web:** flag and persist audit fixes that couldn't complete automatically ([#180](https://github.com/foundation50/classroom50/issues/180)) ([78c6fdf](https://github.com/foundation50/classroom50/commit/78c6fdf11e1182fad7610b610e458615562d48bf))
* **web:** split assignment due badge into date and countdown ([#186](https://github.com/foundation50/classroom50/issues/186)) ([484f58d](https://github.com/foundation50/classroom50/commit/484f58d27d6ee327e55636f91ffa33461cd183ff))
* **web:** verify classroom50 config repo before listing an org ([#171](https://github.com/foundation50/classroom50/issues/171)) ([9f832bd](https://github.com/foundation50/classroom50/commit/9f832bd24cb03d99a823e6e66a9a9f71d230ec76))

## [1.2.0](https://github.com/foundation50/classroom50/compare/web-v1.1.0...web-v1.2.0) (2026-07-06)


### Features

* add Rust runtime toolchain support to the autograder ([#132](https://github.com/foundation50/classroom50/issues/132)) ([4db3da2](https://github.com/foundation50/classroom50/commit/4db3da2679ba9f5faf735073c04d49d7dc5ea783))
* decouple classroom from students.csv — team as source of truth ([#108](https://github.com/foundation50/classroom50/issues/108)) ([#112](https://github.com/foundation50/classroom50/issues/112)) ([be1c1c1](https://github.com/foundation50/classroom50/commit/be1c1c138b263f19d973767cad3dc6c5f6d512b3))
* **web:** add shift-click range selection to roster and member tables ([#138](https://github.com/foundation50/classroom50/issues/138)) ([20fd606](https://github.com/foundation50/classroom50/commit/20fd60648983288ca5b6525f3749a4340cce2da2))
* **web:** edit assignment language runtimes and prevent runtime conflicts ([#128](https://github.com/foundation50/classroom50/issues/128)) ([6a3899e](https://github.com/foundation50/classroom50/commit/6a3899e98a9c70ba93d311f03660490d0a81119b))
* **web:** improve teacher assignment and submissions views ([#123](https://github.com/foundation50/classroom50/issues/123)) ([f7221d7](https://github.com/foundation50/classroom50/commit/f7221d7f2e8fcae61709e6201d690a73659a8ef7))
* **web:** link org name in page headings to github.com ([#142](https://github.com/foundation50/classroom50/issues/142)) ([62b25ca](https://github.com/foundation50/classroom50/commit/62b25cac90928d16f74a010f81c937089ef0838e))
* **web:** make classroom enrollment team-authoritative ([#125](https://github.com/foundation50/classroom50/issues/125)) ([a677ccf](https://github.com/foundation50/classroom50/commit/a677ccf25a19bedcd5280dba6d52db42fc2a8ea2))
* **web:** make skeleton-drift banner self-service ([#136](https://github.com/foundation50/classroom50/issues/136)) ([c0477c7](https://github.com/foundation50/classroom50/commit/c0477c73eff54c96ffc395eddca38e84be1eba19))
* **web:** org-level bulk membership management ([#70](https://github.com/foundation50/classroom50/issues/70) Phase 1) ([#117](https://github.com/foundation50/classroom50/issues/117)) ([28b7c99](https://github.com/foundation50/classroom50/commit/28b7c9934263eee6015075384ee1abd162c608c5))
* **web:** overhaul the classroom roster to reuse the org-members model ([#126](https://github.com/foundation50/classroom50/issues/126)) ([7f7610c](https://github.com/foundation50/classroom50/commit/7f7610c3f5c6ad260d21ce9693bdb88ccc5091c7))
* **web:** polish the student assignment-acceptance view ([#122](https://github.com/foundation50/classroom50/issues/122)) ([d845204](https://github.com/foundation50/classroom50/commit/d84520435254ba339c16d7747e6dce1c5d0941d2))


### Bug Fixes

* **web:** bound GitHub client requests with a default timeout ([#119](https://github.com/foundation50/classroom50/issues/119)) ([cdd7f95](https://github.com/foundation50/classroom50/commit/cdd7f95d504aaa8366162d2db13e18190c0d104f))
* **web:** stop stranding users across the auth flow ([#124](https://github.com/foundation50/classroom50/issues/124)) ([19df339](https://github.com/foundation50/classroom50/commit/19df3392eea144fc833a52a9ed8e80a595150615))
* **web:** surface a warning when re-adding an already-enrolled student ([#137](https://github.com/foundation50/classroom50/issues/137)) ([afea0f3](https://github.com/foundation50/classroom50/commit/afea0f35d36048772bdac7f74ef7f19409e9760d))
* **web:** surface real GitHub 403 cause for template access; block cross-org private forks ([#79](https://github.com/foundation50/classroom50/issues/79)) ([#118](https://github.com/foundation50/classroom50/issues/118)) ([26d4e28](https://github.com/foundation50/classroom50/commit/26d4e2833cb980424c82dcc40be9174bbfce80d8))
* **web:** trigger preview Pages deploy after publish ([#121](https://github.com/foundation50/classroom50/issues/121)) ([e0d4ec8](https://github.com/foundation50/classroom50/commit/e0d4ec876aa85bf55faae1c300c1df09332cbe98))
* **web:** write students.csv header on an empty roster; make regrade team-driven ([#133](https://github.com/foundation50/classroom50/issues/133)) ([19f9dc9](https://github.com/foundation50/classroom50/commit/19f9dc9b3fee79d566854744ff5267e890071d11))

## [1.1.0](https://github.com/foundation50/classroom50/compare/web-v1.0.0...web-v1.1.0) (2026-07-04)


### Features

* **web:** add docs link to logged-in account menu ([#91](https://github.com/foundation50/classroom50/issues/91)) ([#94](https://github.com/foundation50/classroom50/issues/94)) ([ae967f4](https://github.com/foundation50/classroom50/commit/ae967f4cb7ecc7cf3e3ca0540c020572fbc10b60))
* **web:** global GitHub Actions activity banner ([#98](https://github.com/foundation50/classroom50/issues/98)) ([2362f8e](https://github.com/foundation50/classroom50/commit/2362f8e7edb4a7b2ddc2dcdcff34691df6e309fd))
* **web:** localize relative timestamps to the active language ([#100](https://github.com/foundation50/classroom50/issues/100)) ([b78a768](https://github.com/foundation50/classroom50/commit/b78a76866bd104b6ba68b0204e16b8806eafeb01))
* **web:** silently auto-update installed language packs on startup ([#104](https://github.com/foundation50/classroom50/issues/104)) ([1f31521](https://github.com/foundation50/classroom50/commit/1f3152124f404107d2eb8813dabce4cce6d9b2cf))
* **web:** surface skeleton drift and bump skeleton action pins ([#90](https://github.com/foundation50/classroom50/issues/90)) ([2e6314f](https://github.com/foundation50/classroom50/commit/2e6314fc85ee05ee870d276f30efc7b515050af2)), closes [#88](https://github.com/foundation50/classroom50/issues/88)


### Bug Fixes

* **web:** match ConfirmModal cancel button to its description copy ([#93](https://github.com/foundation50/classroom50/issues/93)) ([240484b](https://github.com/foundation50/classroom50/commit/240484b3229d606cfa9a4bdff274e4dda6596f92))

## [1.0.0](https://github.com/foundation50/classroom50/releases/tag/web-v1.0.0) (2026-07-03)

First versioned release of the web app.

### Features

- Runtime internationalization (i18n) with sideloadable language packs, letting the UI be localized and extended without a rebuild.
- Bedrock-backed translation pipeline plus built-in localization UX for generating and maintaining language packs (#61).
- Locale translation prompt and integrity checker to keep translations consistent (#59).
- Language-pack patching from the `en.json` diff instead of full regeneration, so updates only touch changed strings (#69).
- Build version stamp: the running app reports its version, commit, and build date, shows a version badge in the sign-in card footer, and adds an **About** item to the profile menu (version linked to its GitHub release, commit to the source commit).

### Bug Fixes

- Return to the originally requested deep link after a forced sign-in, instead of dropping the user on a default page (#71).
- SSO-aware, fail-open org-membership gate on assignment accept, so SAML SSO orgs no longer incorrectly block valid members (#66).
- Sign out and redirect cleanly when a GitHub token is revoked or expired, rather than leaving the app in a broken authenticated state (#45).
- Pin the OAuth `redirect_uri` to the registered `/login` callback to avoid redirect-URI mismatches (#58).

### Security

- Added `SECURITY.md` with a private vulnerability reporting process (#50).
