# Changelog

All notable changes to the Classroom 50 CLI extensions (`gh-teacher`,
`gh-student`) are documented here. The web app (classroom50.org) has its own
release track and is not covered by this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Releases are automated with
[release-please](https://github.com/googleapis/release-please): feature PRs
merge into `main` and release-please maintains a release PR that bumps this file
from [Conventional Commits](https://www.conventionalcommits.org/) (`feat:` ->
minor, `fix:` -> patch, `feat!:`/`fix!:` -> major). Merging that release PR tags
`cli-vX.Y.Z`, which the existing CLI release workflow consumes to build and
publish the extensions (see `.github/workflows/cli-release.yaml`). You no longer
tag by hand; write Conventional Commit messages and release-please compiles the
notes.

## [1.60.3](https://github.com/foundation50/classroom50/compare/cli-v1.60.2...cli-v1.60.3) (2026-12-29)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.60.2](https://github.com/foundation50/classroom50/compare/cli-v1.60.1...cli-v1.60.2) (2026-12-28)


### Bug Fixes

* **deps:** update dependencies, with libsodium 0.9 and Mona Sans 6 ([#1184](https://github.com/foundation50/classroom50/issues/1184)) ([f048e6e](https://github.com/foundation50/classroom50/commit/f048e6eb527b253d070fc918ec27a05b36bc18d6))

## [1.60.1](https://github.com/foundation50/classroom50/compare/cli-v1.60.0...cli-v1.60.1) (2026-12-10)


### Bug Fixes

* **deps:** update dependencies and move to GitHub REST API 2026-03-10 ([#1178](https://github.com/foundation50/classroom50/issues/1178)) ([d81c8ba](https://github.com/foundation50/classroom50/commit/d81c8ba28a66f68f844c4b7ba2f52c857a087406))

## [1.60.0](https://github.com/foundation50/classroom50/compare/cli-v1.59.1...cli-v1.60.0) (2026-11-16)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.59.1](https://github.com/foundation50/classroom50/compare/cli-v1.59.0...cli-v1.59.1) (2026-11-11)


### Bug Fixes

* **deps:** resolve katex alert and update npm, Go, and Python deps ([#1155](https://github.com/foundation50/classroom50/issues/1155)) ([65f3258](https://github.com/foundation50/classroom50/commit/65f32587057ba1dfa22fe2ad5235f4be4bc2ef58))

## [1.59.0](https://github.com/foundation50/classroom50/compare/cli-v1.58.5...cli-v1.59.0) (2026-11-01)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.58.5](https://github.com/foundation50/classroom50/compare/cli-v1.58.4...cli-v1.58.5) (2026-10-28)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.58.4](https://github.com/foundation50/classroom50/compare/cli-v1.58.3...cli-v1.58.4) (2026-10-24)


### Bug Fixes

* **cli:** skip empty release assets so the submission release still publishes ([#1131](https://github.com/foundation50/classroom50/issues/1131)) ([88b369e](https://github.com/foundation50/classroom50/commit/88b369e6112fb473a0197f64f4e9ef2aba445f22)), closes [#1130](https://github.com/foundation50/classroom50/issues/1130)

## [1.58.3](https://github.com/foundation50/classroom50/compare/cli-v1.58.2...cli-v1.58.3) (2026-10-21)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.58.2](https://github.com/foundation50/classroom50/compare/cli-v1.58.1...cli-v1.58.2) (2026-10-19)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.58.1](https://github.com/foundation50/classroom50/compare/cli-v1.58.0...cli-v1.58.1) (2026-10-14)


### Bug Fixes

* stop disabling discussions for read-only members ([#1117](https://github.com/foundation50/classroom50/issues/1117)) ([e268b5c](https://github.com/foundation50/classroom50/commit/e268b5c475686f10e5e0f1269de6cfa5c20e59ef))

## [1.58.0](https://github.com/foundation50/classroom50/compare/cli-v1.57.1...cli-v1.58.0) (2026-10-12)


### Features

* export group membership as CSV from the web and the CLI ([#1076](https://github.com/foundation50/classroom50/issues/1076)) ([c8b7197](https://github.com/foundation50/classroom50/commit/c8b7197c2c52ccab2403ae761b3cf5fa66ff264b))


### Bug Fixes

* address the 1.58.0 release review findings ([#1115](https://github.com/foundation50/classroom50/issues/1115)) ([6bec887](https://github.com/foundation50/classroom50/commit/6bec8877c329deb3b430c1c2a6d340200e623297))
* **cli:** read files over 1 MB through the git-blobs API ([#1111](https://github.com/foundation50/classroom50/issues/1111)) ([3b066c2](https://github.com/foundation50/classroom50/commit/3b066c23d4eaa4be6e10901621da9bafc0245d81))
* **cli:** show the input and partial output when a test times out ([#1114](https://github.com/foundation50/classroom50/issues/1114)) ([c165204](https://github.com/foundation50/classroom50/commit/c16520409b5f8ecf032d39e04d88adfe91dcc21e))
* **deps:** update web dependencies and CI tool pins ([#1113](https://github.com/foundation50/classroom50/issues/1113)) ([9ba3230](https://github.com/foundation50/classroom50/commit/9ba32304efbe4c5629be29f7cdc761e4a993a860))

## [1.57.1](https://github.com/foundation50/classroom50/compare/cli-v1.57.0...cli-v1.57.1) (2026-10-08)


### Bug Fixes

* warn when a private template has forks that inherit the team read ([#1088](https://github.com/foundation50/classroom50/issues/1088)) ([0ccd6ca](https://github.com/foundation50/classroom50/commit/0ccd6caed9c3d243467e69c2e2203a8859fadb03))

## [1.57.0](https://github.com/foundation50/classroom50/compare/cli-v1.56.1...cli-v1.57.0) (2026-10-01)


### Features

* **cli:** add shell completion for gh student and gh teacher ([#1086](https://github.com/foundation50/classroom50/issues/1086)) ([698f864](https://github.com/foundation50/classroom50/commit/698f864c5592d569d5af3b182717e476620af4f3))

## [1.56.1](https://github.com/foundation50/classroom50/compare/cli-v1.56.0...cli-v1.56.1) (2026-09-28)


### Bug Fixes

* **cli:** forward the clone's commit-signing config to submit's temp commit ([#1084](https://github.com/foundation50/classroom50/issues/1084)) ([1269d7e](https://github.com/foundation50/classroom50/commit/1269d7eb826e69417e807bf2613a818ee3488541)), closes [#1078](https://github.com/foundation50/classroom50/issues/1078)
* match roster.csv columns by header name across CLI and web ([#1074](https://github.com/foundation50/classroom50/issues/1074)) ([43ec144](https://github.com/foundation50/classroom50/commit/43ec1444f87674cd3276e66eadb6439dc0c97668))

## [1.56.0](https://github.com/foundation50/classroom50/compare/cli-v1.55.0...cli-v1.56.0) (2026-09-24)


### Features

* **cli:** let gh student submit work on a repo without .classroom50.yaml ([#1069](https://github.com/foundation50/classroom50/issues/1069)) ([179d9c4](https://github.com/foundation50/classroom50/commit/179d9c4d6fb6e97daf74a0c09972ece21449fc23))
* **cli:** state the release gap when a config value is unknown ([#1064](https://github.com/foundation50/classroom50/issues/1064)) ([f594f50](https://github.com/foundation50/classroom50/commit/f594f501d36eb87651c068000cc966c68743e0db))
* skip .classroom50.yaml for no_autograder assignments ([#1049](https://github.com/foundation50/classroom50/issues/1049)) ([0c49903](https://github.com/foundation50/classroom50/commit/0c499034f24703425496698992fedc41fbc1162f))


### Bug Fixes

* **cli:** name both untrusted-baseline causes in the runner's Feedback PR warning ([#1071](https://github.com/foundation50/classroom50/issues/1071)) ([c4cd997](https://github.com/foundation50/classroom50/commit/c4cd997dfad7fc2f331db304df04423c029af62c))
* **cli:** name the upgrade when assignments.json holds an unknown value ([#1063](https://github.com/foundation50/classroom50/issues/1063)) ([4fc2b6d](https://github.com/foundation50/classroom50/commit/4fc2b6dd17f26432fb32c57c3b000b8d8ad72e0f))
* **cli:** show the stdin an io test fed in its failure details ([#1068](https://github.com/foundation50/classroom50/issues/1068)) ([2357926](https://github.com/foundation50/classroom50/commit/2357926102056552dba6dc41343f6b52fd51fe05)), closes [#1044](https://github.com/foundation50/classroom50/issues/1044)
* fail regrade red on a permission 403 and say which commit it grades ([#1054](https://github.com/foundation50/classroom50/issues/1054)) ([9f6a770](https://github.com/foundation50/classroom50/commit/9f6a77018805ff084d9b86a8c7fd2e5d8faa8585))
* keep root baseline for backfill-introduced markers in all readers ([#1057](https://github.com/foundation50/classroom50/issues/1057)) ([98758ee](https://github.com/foundation50/classroom50/commit/98758ee7f9552613a3618be7ad7dd0db088e3c20))
* let org owners accept a teacher-assigned group assignment ([#1066](https://github.com/foundation50/classroom50/issues/1066)) ([9bfbaf8](https://github.com/foundation50/classroom50/commit/9bfbaf8c66a0e7861fdd6291fd641179b50e2caa))

## [1.55.0](https://github.com/foundation50/classroom50/compare/cli-v1.54.0...cli-v1.55.0) (2026-09-22)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.54.0](https://github.com/foundation50/classroom50/compare/cli-v1.53.0...cli-v1.54.0) (2026-09-21)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.53.0](https://github.com/foundation50/classroom50/compare/cli-v1.52.2...cli-v1.53.0) (2026-09-21)


### Features

* backfill the autograde workflow into already-accepted repos ([#1032](https://github.com/foundation50/classroom50/issues/1032)) ([12bef31](https://github.com/foundation50/classroom50/commit/12bef317db9a592766889e4ad7478ada53d54fa7))


### Bug Fixes

* mark submission releases the autograde workflow did not publish ([#1037](https://github.com/foundation50/classroom50/issues/1037)) ([8a68393](https://github.com/foundation50/classroom50/commit/8a6839341b1a6990afeb4d38be4d0fcae6fdd1cf))

## [1.52.2](https://github.com/foundation50/classroom50/compare/cli-v1.52.1...cli-v1.52.2) (2026-09-18)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.52.1](https://github.com/foundation50/classroom50/compare/cli-v1.52.0...cli-v1.52.1) (2026-09-17)


### Bug Fixes

* **cli:** drop the set-latest job from the autograde runner ([#1022](https://github.com/foundation50/classroom50/issues/1022)) ([a45f4e3](https://github.com/foundation50/classroom50/commit/a45f4e32172042dd1708dc15dcd571c9be1c46fd)), closes [#1019](https://github.com/foundation50/classroom50/issues/1019)

## [1.52.0](https://github.com/foundation50/classroom50/compare/cli-v1.51.3...cli-v1.52.0) (2026-09-16)


### Bug Fixes

* **web:** preserve extra roster.csv columns the CLI keeps ([#1009](https://github.com/foundation50/classroom50/issues/1009)) ([e4128f2](https://github.com/foundation50/classroom50/commit/e4128f2369a89977b1f8811dbf7416d5aa2a797b))

## [1.51.3](https://github.com/foundation50/classroom50/compare/cli-v1.51.2...cli-v1.51.3) (2026-09-15)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.51.2](https://github.com/foundation50/classroom50/compare/cli-v1.51.1...cli-v1.51.2) (2026-09-14)


### Bug Fixes

* **cli:** print concise usage errors and one-line flag help ([#961](https://github.com/foundation50/classroom50/issues/961)) ([46fa187](https://github.com/foundation50/classroom50/commit/46fa187a7e10ea016e7571e8be5aaa1ed97cd0d9))

## [1.51.1](https://github.com/foundation50/classroom50/compare/cli-v1.51.0...cli-v1.51.1) (2026-09-14)


### Bug Fixes

* **web:** warn that public student repos can't run the autograder ([#996](https://github.com/foundation50/classroom50/issues/996)) ([ef5c2c5](https://github.com/foundation50/classroom50/commit/ef5c2c5e3487490ac90a8d9423db00f2aa19eb27))

## [1.51.0](https://github.com/foundation50/classroom50/compare/cli-v1.50.0...cli-v1.51.0) (2026-09-14)


### Features

* add apt-recommends, show-command, and setup output on failures ([#984](https://github.com/foundation50/classroom50/issues/984)) ([b5a9ce9](https://github.com/foundation50/classroom50/commit/b5a9ce9e33f17349ae9194088137937704974766))


### Bug Fixes

* **gh-teacher:** show a failing run test's stdout and stderr together ([#981](https://github.com/foundation50/classroom50/issues/981)) ([49372ac](https://github.com/foundation50/classroom50/commit/49372ac46ac8b0c8a8ffddb8dbcbcb8ad1769445))
* **review:** close v1.51.0 review follow-ups for show-command and autograder ([#993](https://github.com/foundation50/classroom50/issues/993)) ([31628f4](https://github.com/foundation50/classroom50/commit/31628f475e5e727d935fb1ee6765dd8ab8f9792b))

## [1.50.0](https://github.com/foundation50/classroom50/compare/cli-v1.49.0...cli-v1.50.0) (2026-09-14)


### Features

* **gh-teacher:** re-issue an expired invitation and drop a dead pending row ([#971](https://github.com/foundation50/classroom50/issues/971)) ([9ea12f8](https://github.com/foundation50/classroom50/commit/9ea12f8fc683cd0250a378d804683ab49219aebf))
* let staff merge the feedback PR without a bypass prompt ([#977](https://github.com/foundation50/classroom50/issues/977)) ([952fe19](https://github.com/foundation50/classroom50/commit/952fe19ff28344e9a6cdc37a8efdcf244e4591da))


### Bug Fixes

* **cli:** grant staff teams access to group assignment repos ([#980](https://github.com/foundation50/classroom50/issues/980)) ([78498c0](https://github.com/foundation50/classroom50/commit/78498c089a2f9f5afa0ee2004e2f2781d861efe9))
* close the remaining staff-team ownership gaps from 1.50.0 ([#983](https://github.com/foundation50/classroom50/issues/983)) ([c026f6d](https://github.com/foundation50/classroom50/commit/c026f6d65e1428a92d4f32d54c671116617fc794))
* make regrade grade after a submission-mode change ([#976](https://github.com/foundation50/classroom50/issues/976)) ([e49708c](https://github.com/foundation50/classroom50/commit/e49708c3a3dbe50612de565ee4a85067aa6ddb2c))
* stop autograding students who turned the built-in autograder off ([#972](https://github.com/foundation50/classroom50/issues/972)) ([2b9c272](https://github.com/foundation50/classroom50/commit/2b9c272004c10c0221ca35f5a2cd158beed1bf07))
* stop treating any team at a classroom's staff slug as staff ([#979](https://github.com/foundation50/classroom50/issues/979)) ([bc3c4ba](https://github.com/foundation50/classroom50/commit/bc3c4bae57ade9d700eff23e07e5b700986bb1e7))

## [1.49.0](https://github.com/foundation50/classroom50/compare/cli-v1.48.2...cli-v1.49.0) (2026-09-11)


### Features

* **web:** offer HTTPS, SSH, and GitHub CLI clone commands to students ([#968](https://github.com/foundation50/classroom50/issues/968)) ([04da84c](https://github.com/foundation50/classroom50/commit/04da84c4035049d1254012ceddf828897fd3f4d8))


### Bug Fixes

* **web:** explain failed publishes and recover a stuck student site ([#959](https://github.com/foundation50/classroom50/issues/959)) ([00c7f36](https://github.com/foundation50/classroom50/commit/00c7f367bb5c67c048d6f7c7d2b27f89ddab3556))

## [1.48.2](https://github.com/foundation50/classroom50/compare/cli-v1.48.1...cli-v1.48.2) (2026-09-10)


### Bug Fixes

* show pushed submissions for empty_repo assignments ([#952](https://github.com/foundation50/classroom50/issues/952)) ([1d37a40](https://github.com/foundation50/classroom50/commit/1d37a40d132e7c2dd9320d6d0288316dac5f4068))

## [1.48.1](https://github.com/foundation50/classroom50/compare/cli-v1.48.0...cli-v1.48.1) (2026-09-10)


### Bug Fixes

* complete a roster row that already names the account instead of refusing it ([#946](https://github.com/foundation50/classroom50/issues/946)) ([ab045ab](https://github.com/foundation50/classroom50/commit/ab045ab552e7466bfabf6d435343f2fbcf538216))
* **deps:** update dependencies and fix vulnerabilities ([#944](https://github.com/foundation50/classroom50/issues/944)) ([64e291b](https://github.com/foundation50/classroom50/commit/64e291b5d09c3a94da871e5291a1a0cef2c0ec06))

## [1.48.0](https://github.com/foundation50/classroom50/compare/cli-v1.47.0...cli-v1.48.0) (2026-09-10)


### Features

* **web:** add per-assignment GitHub Pages for student repos ([#934](https://github.com/foundation50/classroom50/issues/934)) ([36e5631](https://github.com/foundation50/classroom50/commit/36e56313455423b5c57e51f0ed5fee55cd66b4c3))


### Bug Fixes

* **cli:** bound every GitHub API request with a client-level timeout ([#940](https://github.com/foundation50/classroom50/issues/940)) ([b1dc041](https://github.com/foundation50/classroom50/commit/b1dc041b4c8c897215a9452fba381029fa3c6569))
* **gh-student:** add timeouts to submit's network calls ([#933](https://github.com/foundation50/classroom50/issues/933)) ([033b7fa](https://github.com/foundation50/classroom50/commit/033b7fac06331a4f0b74cec70a8fd498534c4b04))
* **gh-teacher:** stop a stalled clone or pull from hanging download ([#941](https://github.com/foundation50/classroom50/issues/941)) ([f73ed27](https://github.com/foundation50/classroom50/commit/f73ed2748dabbe9b14ee3af09fe9257065c89d4c))

## [1.47.0](https://github.com/foundation50/classroom50/compare/cli-v1.46.1...cli-v1.47.0) (2026-09-08)


### Features

* **cli:** add --pull to gh teacher download to update existing clones ([#902](https://github.com/foundation50/classroom50/issues/902)) ([d318e25](https://github.com/foundation50/classroom50/commit/d318e259243a0d0751b1114ac138d9ce4c5a614a))

## [1.46.1](https://github.com/foundation50/classroom50/compare/cli-v1.46.0...cli-v1.46.1) (2026-09-07)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.46.0](https://github.com/foundation50/classroom50/compare/cli-v1.45.0...cli-v1.46.0) (2026-09-06)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.45.0](https://github.com/foundation50/classroom50/compare/cli-v1.44.0...cli-v1.45.0) (2026-09-04)


### Features

* **cli:** accept the tests.json envelope in --tests and add assignment test set ([#882](https://github.com/foundation50/classroom50/issues/882)) ([6d12e07](https://github.com/foundation50/classroom50/commit/6d12e07286cb0daee980063c3197d3aca09fb003))


### Bug Fixes

* **cli:** document and check the tools self-hosted autograde runners need ([#883](https://github.com/foundation50/classroom50/issues/883)) ([947cdb6](https://github.com/foundation50/classroom50/commit/947cdb63dbfaffb0396cbeb92ae1906022891d38))
* surface and repair accept runs that stopped before the setup commit ([#885](https://github.com/foundation50/classroom50/issues/885)) ([cad2e01](https://github.com/foundation50/classroom50/commit/cad2e01738717fc666d368e47a67cade59a1ac59))
* **web:** warn when a release date leaves a private template readable ([#887](https://github.com/foundation50/classroom50/issues/887)) ([669bdd7](https://github.com/foundation50/classroom50/commit/669bdd7fef4ac87231a998c6a4b0a69aaeba671d))

## [1.44.0](https://github.com/foundation50/classroom50/compare/cli-v1.43.0...cli-v1.44.0) (2026-09-03)


### Bug Fixes

* **cli:** stop blaming the service token when the Actions budget cap fails ([#865](https://github.com/foundation50/classroom50/issues/865)) ([eb4521f](https://github.com/foundation50/classroom50/commit/eb4521fa84275211222ab6cd7216378ca8cdb22f))
* **cli:** stop grading the accept commit of a template-less assignment ([#876](https://github.com/foundation50/classroom50/issues/876)) ([7d84698](https://github.com/foundation50/classroom50/commit/7d84698fbe706e9dfbf09c559341d6e75b1cc37d))

## [1.43.0](https://github.com/foundation50/classroom50/compare/cli-v1.42.0...cli-v1.43.0) (2026-09-03)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.42.0](https://github.com/foundation50/classroom50/compare/cli-v1.41.0...cli-v1.42.0) (2026-09-02)


### Features

* expose the assignment bundle to declarative test commands ([#833](https://github.com/foundation50/classroom50/issues/833)) ([aeb154d](https://github.com/foundation50/classroom50/commit/aeb154dbed806b1a8311a2de66db72417ecaa47c))
* label each collect by scope and make its button show progress ([#832](https://github.com/foundation50/classroom50/issues/832)) ([3765cf3](https://github.com/foundation50/classroom50/commit/3765cf3a363158d2c75dd37698c57cb0eedb2f91))
* lock an assignment from the assignment form ([#839](https://github.com/foundation50/classroom50/issues/839)) ([7787456](https://github.com/foundation50/classroom50/commit/7787456251acb20ffd08687121e9fab0fa99264d))


### Bug Fixes

* **cli:** explain hand-written tests.json errors and where tests belong ([#834](https://github.com/foundation50/classroom50/issues/834)) ([6b0b83c](https://github.com/foundation50/classroom50/commit/6b0b83cfad6048af79a9705dc114d2b73fa786d9))
* **cli:** hand the classroom default autograder the extracted bundle ([515d4b6](https://github.com/foundation50/classroom50/commit/515d4b6367b2418bd99b9666532b4df44ed9454b))
* **cli:** make collect warnings reflect what the run found ([f89fc10](https://github.com/foundation50/classroom50/commit/f89fc1050cd2a480d052464f066e7c9fac7e78f9))
* **cli:** name every required permission when the config repo read is refused ([#855](https://github.com/foundation50/classroom50/issues/855)) ([7acdcef](https://github.com/foundation50/classroom50/commit/7acdcefe5b7ad4513b99ce74d7b1cea4f967b18a))
* **cli:** reuse the org listing when detecting pushes without a release ([63f36d4](https://github.com/foundation50/classroom50/commit/63f36d43d64d0c2be2fe3d57970d251d58b68c0f))
* count pushes without a graded release in the assignments list ([#838](https://github.com/foundation50/classroom50/issues/838)) ([b5853e7](https://github.com/foundation50/classroom50/commit/b5853e7931e2df3de4704ff3a8615e6e36000de0))
* fetch the org repo listing in parallel and probe known repo names ([#829](https://github.com/foundation50/classroom50/issues/829)) ([45f95e4](https://github.com/foundation50/classroom50/commit/45f95e40e0754393e6b8889c9eb3e258def11f03))
* make staff access grants visible and catch repo-scoped service tokens ([#835](https://github.com/foundation50/classroom50/issues/835)) ([f27b4dc](https://github.com/foundation50/classroom50/commit/f27b4dc20f509b568f82014e4c024768be196eb0))

## [1.41.0](https://github.com/foundation50/classroom50/compare/cli-v1.40.0...cli-v1.41.0) (2026-09-02)


### Features

* add team-based group assignments backed by GitHub Teams ([#827](https://github.com/foundation50/classroom50/issues/827)) ([63cb10f](https://github.com/foundation50/classroom50/commit/63cb10f6ab06ed76c7cbd69b366f61a65b3df5eb))

## [1.40.0](https://github.com/foundation50/classroom50/compare/cli-v1.39.1...cli-v1.40.0) (2026-08-31)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.39.1](https://github.com/foundation50/classroom50/compare/cli-v1.39.0...cli-v1.39.1) (2026-08-31)


### Bug Fixes

* **cli:** rewrite user-facing copy in GitHub's voice ([#818](https://github.com/foundation50/classroom50/issues/818)) ([f014a90](https://github.com/foundation50/classroom50/commit/f014a902fdbd3751f498b15d52ad1fe47ecbb3a0))

## [1.39.0](https://github.com/foundation50/classroom50/compare/cli-v1.38.0...cli-v1.39.0) (2026-08-30)


### ⚠ BREAKING CHANGES

* remove GitHub Classroom migration (product retired) ([#811](https://github.com/foundation50/classroom50/issues/811))

### Features

* remove GitHub Classroom migration (product retired) ([#811](https://github.com/foundation50/classroom50/issues/811)) ([319b7f6](https://github.com/foundation50/classroom50/commit/319b7f613db0f260ba619001eb4e93f345fdbc14))


### Miscellaneous Chores

* pin next release to 1.39.0 ([640736b](https://github.com/foundation50/classroom50/commit/640736b70c3ee865aef7a99eb78a212833391eb4))

## [1.38.0](https://github.com/foundation50/classroom50/compare/cli-v1.37.0...cli-v1.38.0) (2026-08-30)


### Features

* non-blocking roster sync, kept unlinked rows, and batch editing ([#806](https://github.com/foundation50/classroom50/issues/806)) ([5a5bb25](https://github.com/foundation50/classroom50/commit/5a5bb25554ed3f75b7abd5395467701c717f33e5))

## [1.37.0](https://github.com/foundation50/classroom50/compare/cli-v1.36.0...cli-v1.37.0) (2026-08-28)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.36.0](https://github.com/foundation50/classroom50/compare/cli-v1.35.0...cli-v1.36.0) (2026-08-28)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.35.0](https://github.com/foundation50/classroom50/compare/cli-v1.34.1...cli-v1.35.0) (2026-08-28)


### Features

* add autograder failure-details and show-output options ([#767](https://github.com/foundation50/classroom50/issues/767)) ([d1713bd](https://github.com/foundation50/classroom50/commit/d1713bd63be070a5321622a6b7f3d855a4c7e74a))
* add repo_visibility control for generated assignment repos ([#771](https://github.com/foundation50/classroom50/issues/771)) ([d6ff58e](https://github.com/foundation50/classroom50/commit/d6ff58e53221a8193a8ed14808f2240337da39b6))
* **web:** support a custom Pages domain for published classroom resources ([#782](https://github.com/foundation50/classroom50/issues/782)) ([807265c](https://github.com/foundation50/classroom50/commit/807265ce28de174f70f6fb51a197c209ca75c77f))


### Bug Fixes

* **cli:** use the student's git identity for submit commits ([#780](https://github.com/foundation50/classroom50/issues/780)) ([f96a82c](https://github.com/foundation50/classroom50/commit/f96a82c78f254864df841b82fc762409740931d5)), closes [#772](https://github.com/foundation50/classroom50/issues/772)
* stop concurrent invite acceptance from corrupting roster.csv ([#773](https://github.com/foundation50/classroom50/issues/773)) ([14eae9c](https://github.com/foundation50/classroom50/commit/14eae9c8b12f8f76b9c44025f08855eeba4543b0))

## [1.34.1](https://github.com/foundation50/classroom50/compare/cli-v1.34.0...cli-v1.34.1) (2026-08-26)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.34.0](https://github.com/foundation50/classroom50/compare/cli-v1.33.0...cli-v1.34.0) (2026-08-25)


### Bug Fixes

* stop corrupting non-ASCII names in uploaded roster CSVs ([#746](https://github.com/foundation50/classroom50/issues/746)) ([c85ed9c](https://github.com/foundation50/classroom50/commit/c85ed9cfdb9cfccf0346471284f1ba5fbc29aea1))

## [1.33.0](https://github.com/foundation50/classroom50/compare/cli-v1.32.0...cli-v1.33.0) (2026-08-24)


### Features

* **cli:** record one-shot slug renames with renamed_from ([#713](https://github.com/foundation50/classroom50/issues/713)) ([1ad7959](https://github.com/foundation50/classroom50/commit/1ad7959064d33195d0d0accfd2d60402ec0570f0))
* **cli:** rename an over-budget assignment slug and its student repos ([#714](https://github.com/foundation50/classroom50/issues/714)) ([55fe3d0](https://github.com/foundation50/classroom50/commit/55fe3d00d221990fda2829f5fc36dc77552da767))


### Bug Fixes

* **cli:** auto-trim over-budget migrated slugs and add --rename ([#711](https://github.com/foundation50/classroom50/issues/711)) ([46008f4](https://github.com/foundation50/classroom50/commit/46008f4c21df4806b3979d5b3988d83c649747f6))
* **cli:** block classroom/assignment names that overflow GitHub's repo-name limit ([#705](https://github.com/foundation50/classroom50/issues/705)) ([be99bb2](https://github.com/foundation50/classroom50/commit/be99bb22db0c60a47971dd56d4d54c357d314a67))
* **cli:** scope collect-scores staff-team grant to who needs it ([#695](https://github.com/foundation50/classroom50/issues/695)) ([0e92deb](https://github.com/foundation50/classroom50/commit/0e92deb3533c73dcf0ae53ae1919d945482c5062))
* **cli:** stop collect persisting truncated submission histories ([#702](https://github.com/foundation50/classroom50/issues/702)) ([bfd4b27](https://github.com/foundation50/classroom50/commit/bfd4b279c82476d77ff4154041f2c198c536e138))
* **cli:** trim auto-derived reuse slugs to the repo-name budget ([#707](https://github.com/foundation50/classroom50/issues/707)) ([ff5234f](https://github.com/foundation50/classroom50/commit/ff5234fedabd5e30a68769ecf2b2315bef6bb43d))
* **gh-teacher:** tell GitHub throttles apart from an under-scoped token ([#665](https://github.com/foundation50/classroom50/issues/665)) ([8b13b51](https://github.com/foundation50/classroom50/commit/8b13b51a78b03e0e478815c7c60c4da3c9fe7226))
* ignore a custom template branch, warning it won't take effect ([#673](https://github.com/foundation50/classroom50/issues/673)) ([#686](https://github.com/foundation50/classroom50/issues/686)) ([e2a7949](https://github.com/foundation50/classroom50/commit/e2a794977bc009ec2a2912a00cc715473d1a3227))
* point no-room slug budgets at a shorter classroom, not negative counts ([#710](https://github.com/foundation50/classroom50/issues/710)) ([dd4894a](https://github.com/foundation50/classroom50/commit/dd4894a8e7aa25927b642c6ee20bb052e40fec01))
* raise the classroom and assignment slug cap to 100 characters ([#693](https://github.com/foundation50/classroom50/issues/693)) ([37f0a19](https://github.com/foundation50/classroom50/commit/37f0a1915c8f68db0383513d1d851ab3f8512b12))
* show submissions for assignments that skip autograding ([#694](https://github.com/foundation50/classroom50/issues/694)) ([7e444e8](https://github.com/foundation50/classroom50/commit/7e444e8606dca591aa4edd72435a77f7c6b9342e))
* **web:** stop counting the tool's own commits as submissions ([#688](https://github.com/foundation50/classroom50/issues/688)) ([7c8725e](https://github.com/foundation50/classroom50/commit/7c8725e29a997efc0905b0fcb95226dd875ad5e7))
* **web:** stop treating an absent submission_mode as an unmigrated file ([#683](https://github.com/foundation50/classroom50/issues/683)) ([00f0779](https://github.com/foundation50/classroom50/commit/00f0779ea44b3867c03fdd80e3f7a1b38f01c066))

## [1.32.0](https://github.com/foundation50/classroom50/compare/cli-v1.31.0...cli-v1.32.0) (2026-08-20)


### Features

* **cli:** drop nightly score collection as the default ([#670](https://github.com/foundation50/classroom50/issues/670)) ([604f7f0](https://github.com/foundation50/classroom50/commit/604f7f097a53594d61564f59b58298eab0eb3adb))
* **web:** request delete_repo on demand instead of at every sign-in ([#667](https://github.com/foundation50/classroom50/issues/667)) ([a9ddca8](https://github.com/foundation50/classroom50/commit/a9ddca812006145f37a2f656520bf4cd052f9846))

## [1.31.0](https://github.com/foundation50/classroom50/compare/cli-v1.30.0...cli-v1.31.0) (2026-08-18)


### Features

* **cli:** add roster invite --file for bulk email invites ([#656](https://github.com/foundation50/classroom50/issues/656)) ([f083618](https://github.com/foundation50/classroom50/commit/f08361815b84d3c0c4d909209b18779854db4134))
* **cli:** give the teacher CLI the full email-invite lifecycle ([#651](https://github.com/foundation50/classroom50/issues/651)) ([a6809bd](https://github.com/foundation50/classroom50/commit/a6809bdc77fef08788a0982efb292b191dea8577))


### Bug Fixes

* align copy with behavior and drop the init_shim auto_init README ([#628](https://github.com/foundation50/classroom50/issues/628)) ([17f28b5](https://github.com/foundation50/classroom50/commit/17f28b5476b417fe2c3a8ae99121c051d19a1e24))
* **cli:** correct scores.csv shape in download help text ([#616](https://github.com/foundation50/classroom50/issues/616)) ([bcc4022](https://github.com/foundation50/classroom50/commit/bcc402205d231f48f36f093343b3577a32664184))
* **cli:** read the roster's email-only invite rows and sweep invite teams ([#632](https://github.com/foundation50/classroom50/issues/632)) ([9772e6c](https://github.com/foundation50/classroom50/commit/9772e6cd734c1ad838f05b35d7a81255e53b90f9))
* **cli:** sweep engineering jargon from help text and output ([#625](https://github.com/foundation50/classroom50/issues/625)) ([954c423](https://github.com/foundation50/classroom50/commit/954c423328d174d6e7e27c386cb1396c8ba6f453))
* correct email-invite docs, comments, and two contract defects ([#658](https://github.com/foundation50/classroom50/issues/658)) ([7076432](https://github.com/foundation50/classroom50/commit/7076432e805ac6f399e5af52fc57b76d1482ea3d))

## [1.30.0](https://github.com/foundation50/classroom50/compare/cli-v1.29.0...cli-v1.30.0) (2026-08-14)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.29.0](https://github.com/foundation50/classroom50/compare/cli-v1.28.2...cli-v1.29.0) (2026-08-14)


### Features

* add opt-in teacher pull_request_template.md as the Feedback PR body ([#602](https://github.com/foundation50/classroom50/issues/602)) ([fdb910d](https://github.com/foundation50/classroom50/commit/fdb910d9681cd8e7fbc5ec3f6d4d8ca1e277bda4))

## [1.28.2](https://github.com/foundation50/classroom50/compare/cli-v1.28.1...cli-v1.28.2) (2026-08-14)


### Features

* allow editing provisioning settings after assignment creation ([#597](https://github.com/foundation50/classroom50/issues/597)) ([f77c8f7](https://github.com/foundation50/classroom50/commit/f77c8f7b5c37908f41791c7aff311b15ccbee798))
* assignment-scoped score collection and accurate submission status ([#593](https://github.com/foundation50/classroom50/issues/593)) ([08e32f7](https://github.com/foundation50/classroom50/commit/08e32f7cce807e82e72861231c1738bc05d6e418))


### Miscellaneous Chores

* pin next release to 1.28.2 ([fb74e64](https://github.com/foundation50/classroom50/commit/fb74e6495d6005df1adc17b76497c5beb9b066f7))

## [1.28.1](https://github.com/foundation50/classroom50/compare/cli-v1.28.0...cli-v1.28.1) (2026-08-12)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.28.0](https://github.com/foundation50/classroom50/compare/cli-v1.27.2...cli-v1.28.0) (2026-08-12)


### Features

* add include_all_branches for template assignments ([#562](https://github.com/foundation50/classroom50/issues/562)) ([60c00e8](https://github.com/foundation50/classroom50/commit/60c00e8c9bd2e7616378ab2971627da01c990e08))
* add no_autograder assignment state for teacher-supplied CI ([#554](https://github.com/foundation50/classroom50/issues/554)) ([bd58fce](https://github.com/foundation50/classroom50/commit/bd58fce09ed8553f041338e9d0aa333ce91ff374))
* per-assignment submission triggers — modes and milestone tags ([#477](https://github.com/foundation50/classroom50/issues/477)) ([#531](https://github.com/foundation50/classroom50/issues/531)) ([90c45a7](https://github.com/foundation50/classroom50/commit/90c45a749d047e4087543b04d417ad3cd0112626))
* **web:** add Close submission bulk action ([#571](https://github.com/foundation50/classroom50/issues/571)) ([7897d9a](https://github.com/foundation50/classroom50/commit/7897d9a100d9c24a2fe0bb18ccee51d8fc5b9349))
* **web:** overhaul the assignment form and add empty-repo autograding ([#561](https://github.com/foundation50/classroom50/issues/561)) ([8fe3af3](https://github.com/foundation50/classroom50/commit/8fe3af374b02a210e84b07563f59733d96f7dea5))
* **web:** submission configuration, grading modes, and manual scoring ([#565](https://github.com/foundation50/classroom50/issues/565)) ([812cc0c](https://github.com/foundation50/classroom50/commit/812cc0c2078e33ea7af8cc981ade72a7d33faaad))

## [1.27.2](https://github.com/foundation50/classroom50/compare/cli-v1.27.1...cli-v1.27.2) (2026-08-09)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.27.1](https://github.com/foundation50/classroom50/compare/cli-v1.27.0...cli-v1.27.1) (2026-08-09)


### Bug Fixes

* **web:** use branches probe, not repo size, to detect empty templates ([#545](https://github.com/foundation50/classroom50/issues/545)) ([4ed82f5](https://github.com/foundation50/classroom50/commit/4ed82f54d606736433bca081fbc18c7a53b0c425))

## [1.27.0](https://github.com/foundation50/classroom50/compare/cli-v1.26.1...cli-v1.27.0) (2026-08-07)


### Features

* **cli:** reuse/refresh gh auth instead of clobbering it on login ([#537](https://github.com/foundation50/classroom50/issues/537)) ([6fe861a](https://github.com/foundation50/classroom50/commit/6fe861a7b43bd413853d4287361518f1e8769917))


### Bug Fixes

* **cli:** record a submission when no autograder is configured ([#535](https://github.com/foundation50/classroom50/issues/535)) ([f3dd96c](https://github.com/foundation50/classroom50/commit/f3dd96c8c949cb7d763743ad942ffa22718e68fc))
* exempt forks from the empty-template size-0 guard ([#536](https://github.com/foundation50/classroom50/issues/536)) ([6be63f1](https://github.com/foundation50/classroom50/commit/6be63f1838124645da20f3a4ffa6e62a769b6080))

## [1.26.1](https://github.com/foundation50/classroom50/compare/cli-v1.26.0...cli-v1.26.1) (2026-08-07)


### Bug Fixes

* reject an empty (commitless) template before accept ([#528](https://github.com/foundation50/classroom50/issues/528)) ([5ca964f](https://github.com/foundation50/classroom50/commit/5ca964f4d50656d2bfa0c9f77ac995f2f79e9003))
* silence staff-team removal email by granting config-repo access after owner drop ([#529](https://github.com/foundation50/classroom50/issues/529)) ([34c4014](https://github.com/foundation50/classroom50/commit/34c401403eb3178040551763fd2fef575685233f))

## [1.26.0](https://github.com/foundation50/classroom50/compare/cli-v1.25.1...cli-v1.26.0) (2026-08-06)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.25.1](https://github.com/foundation50/classroom50/compare/cli-v1.25.0...cli-v1.25.1) (2026-08-04)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.25.0](https://github.com/foundation50/classroom50/compare/cli-v1.24.1...cli-v1.25.0) (2026-08-04)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.24.1](https://github.com/foundation50/classroom50/compare/cli-v1.24.0...cli-v1.24.1) (2026-08-02)


### Bug Fixes

* **web:** stop force-disabling repo features on template-less assignments ([#482](https://github.com/foundation50/classroom50/issues/482)) ([da7825d](https://github.com/foundation50/classroom50/commit/da7825dd3e46d4c82f5bce544704f06406352f3c))

## [1.24.0](https://github.com/foundation50/classroom50/compare/cli-v1.23.0...cli-v1.24.0) (2026-08-02)


### Features

* **web:** per-assignment repository features (issues/wiki/projects/pull requests) ([#479](https://github.com/foundation50/classroom50/issues/479)) ([bd9725d](https://github.com/foundation50/classroom50/commit/bd9725de6c3fbc249dcaa2a4dded10908a9e97e7))

## [1.23.0](https://github.com/foundation50/classroom50/compare/cli-v1.22.0...cli-v1.23.0) (2026-08-02)


### ⚠ BREAKING CHANGES

* remove students.csv legacy roster support ([#474](https://github.com/foundation50/classroom50/issues/474))
* a classroom still on a -instructor team or with a teams.instructor ref is no longer accepted rather than silently normalized; a role=instructor CSV row imports as an unknown role (degrades to student).

### Features

* **cli:** surface roster role column and note dual staff/student roles ([#475](https://github.com/foundation50/classroom50/issues/475)) ([634cbb4](https://github.com/foundation50/classroom50/commit/634cbb4df50aa39b47e4403ff1180a98a5e8b2cc))
* remove legacy "instructor" staff-role alias ([#473](https://github.com/foundation50/classroom50/issues/473)) ([85164b9](https://github.com/foundation50/classroom50/commit/85164b9a7bb3791c72f652c3bbf42196928d7255))
* remove students.csv legacy roster support ([#474](https://github.com/foundation50/classroom50/issues/474)) ([b00ce2c](https://github.com/foundation50/classroom50/commit/b00ce2ce0df7f9e72fdb964646082461d28b17bc))


### Miscellaneous Chores

* release 1.23.0 ([#476](https://github.com/foundation50/classroom50/issues/476)) ([4a50632](https://github.com/foundation50/classroom50/commit/4a50632a2832fdfa5a5e3bc385712620a0d9e797))

## [1.22.0](https://github.com/foundation50/classroom50/compare/cli-v1.21.0...cli-v1.22.0) (2026-08-01)


### Features

* **cli:** skip autograde grade job when no autograder is configured ([#458](https://github.com/foundation50/classroom50/issues/458)) ([aa16f0a](https://github.com/foundation50/classroom50/commit/aa16f0a2fc3452282246e8d790f0f02a01e4fd18))
* configurable student assignment-repo access with per-repo and bulk controls ([#466](https://github.com/foundation50/classroom50/issues/466)) ([efb69f8](https://github.com/foundation50/classroom50/commit/efb69f8294512eadb7956bfff69e8e912bbd7ae5))


### Bug Fixes

* name the fork's upstream org for cross-org fork templates ([#468](https://github.com/foundation50/classroom50/issues/468)) ([#470](https://github.com/foundation50/classroom50/issues/470)) ([53785b8](https://github.com/foundation50/classroom50/commit/53785b807133023c418580f5b02fcd95a90b3c1f))

## [1.21.0](https://github.com/foundation50/classroom50/compare/cli-v1.20.0...cli-v1.21.0) (2026-07-29)


### Bug Fixes

* **cli:** correct help text listing --template as required and other stale flag references ([#452](https://github.com/foundation50/classroom50/issues/452)) ([98e5551](https://github.com/foundation50/classroom50/commit/98e555164899649e1e8f1ed023c807af36684412))

## [1.20.0](https://github.com/foundation50/classroom50/compare/cli-v1.19.0...cli-v1.20.0) (2026-07-29)


### Features

* **web:** manage service tokens across organizations ([#443](https://github.com/foundation50/classroom50/issues/443)) ([549d34a](https://github.com/foundation50/classroom50/commit/549d34aab497dc1a3050111f4bfbd8cbf974479d))

## [1.19.0](https://github.com/foundation50/classroom50/compare/cli-v1.18.1...cli-v1.19.0) (2026-07-28)


### Features

* add lockable assignments that block student access and revoke private-template read ([#441](https://github.com/foundation50/classroom50/issues/441)) ([127982b](https://github.com/foundation50/classroom50/commit/127982b9a518ee6b8a3c91fc4a6e1143f0f793c6))
* add per-assignment release date (available_from) and hide unreleased assignments from students ([#439](https://github.com/foundation50/classroom50/issues/439)) ([6cc15f0](https://github.com/foundation50/classroom50/commit/6cc15f07852545e0f50988ffa7386339a87dc99e))
* restrict assignment accept to enrolled classroom members ([#442](https://github.com/foundation50/classroom50/issues/442)) ([0e06012](https://github.com/foundation50/classroom50/commit/0e0601219e6006083da6a6767f8e6a520b85845c))

## [1.18.1](https://github.com/foundation50/classroom50/compare/cli-v1.18.0...cli-v1.18.1) (2026-07-28)


### Bug Fixes

* **web:** remediate brace-expansion DoS and refresh dependencies ([#436](https://github.com/foundation50/classroom50/issues/436)) ([9e1d355](https://github.com/foundation50/classroom50/commit/9e1d355940fac44589d3bf8361f77c75b3f57d29))

## [1.18.0](https://github.com/foundation50/classroom50/compare/cli-v1.17.0...cli-v1.18.0) (2026-07-28)


### Features

* **cli:** open and repair Feedback PRs from the teacher CLI ([#435](https://github.com/foundation50/classroom50/issues/435)) ([70ff18a](https://github.com/foundation50/classroom50/commit/70ff18ae30c95f0823d85f54064dbcc4f9169600))
* **web:** teacher tools to open and repair Feedback PRs ([#434](https://github.com/foundation50/classroom50/issues/434)) ([91ce244](https://github.com/foundation50/classroom50/commit/91ce244303cf63e99aac4f183442124babd8c97e))

## [1.17.0](https://github.com/foundation50/classroom50/compare/cli-v1.16.1...cli-v1.17.0) (2026-07-28)


### Features

* open the Feedback PR at accept time via the GitHub API ([#409](https://github.com/foundation50/classroom50/issues/409)) ([5ce01b7](https://github.com/foundation50/classroom50/commit/5ce01b749db789192f613040715657ff09b38358))

## [1.16.1](https://github.com/foundation50/classroom50/compare/cli-v1.16.0...cli-v1.16.1) (2026-07-27)


### Bug Fixes

* close the roster.csv formula-guard, padded-id, and i18n gaps ([#417](https://github.com/foundation50/classroom50/issues/417)) ([3aa8e22](https://github.com/foundation50/classroom50/commit/3aa8e22996cdab1fd2e1dd4256f432af45ba897c))
* name the real cause when an org blocks student repo creation ([#418](https://github.com/foundation50/classroom50/issues/418)) ([789b65c](https://github.com/foundation50/classroom50/commit/789b65c4ebdb65539d6f69d7389aaf75bbe4db5c))
* reject a malformed github_id in both the web app and the CLI ([#411](https://github.com/foundation50/classroom50/issues/411)) ([f2576d8](https://github.com/foundation50/classroom50/commit/f2576d89b9c1da97f845238b6f929ab76b434f5e))

## [1.16.0](https://github.com/foundation50/classroom50/compare/cli-v1.15.0...cli-v1.16.0) (2026-07-25)


### Miscellaneous Chores

* **cli:** Synchronize classroom50 versions

## [1.15.0](https://github.com/foundation50/classroom50/compare/cli-v1.14.0...cli-v1.15.0) (2026-07-24)


### Features

* collect and show accepted staff submissions ([#393](https://github.com/foundation50/classroom50/issues/393)) ([675e117](https://github.com/foundation50/classroom50/commit/675e117a6ce0ee8692edc21e0963ff1a7d29a8d5))

## [1.14.0](https://github.com/foundation50/classroom50/compare/cli-v1.13.0...cli-v1.14.0) (2026-07-23)


### Features

* **gh-teacher:** add additional details to autograded logs.  ([#353](https://github.com/foundation50/classroom50/issues/353)) ([254381e](https://github.com/foundation50/classroom50/commit/254381e9fae3dcc8f63b4f0c43e6c4ad3b695aa1))


### Bug Fixes

* **cli:** skip managed toolchain setup on self-hosted autograde runners ([#370](https://github.com/foundation50/classroom50/issues/370)) ([d1cf8b0](https://github.com/foundation50/classroom50/commit/d1cf8b05e6b4cf95fdffb050fa0c78b413f808c8))

## [1.13.0](https://github.com/foundation50/classroom50/compare/cli-v1.12.0...cli-v1.13.0) (2026-07-22)


### Features

* add submission release assets ([#363](https://github.com/foundation50/classroom50/issues/363)) ([3a69695](https://github.com/foundation50/classroom50/commit/3a69695ab407cb204ff6e7170aa943b272ae7838))

## [1.12.0](https://github.com/foundation50/classroom50/compare/cli-v1.11.0...cli-v1.12.0) (2026-07-21)


### Features

* add Head TA (HTA) role ([#344](https://github.com/foundation50/classroom50/issues/344)) ([b6a7deb](https://github.com/foundation50/classroom50/commit/b6a7debaba1f829759f546690fc0600ff50e47f1))
* **ci:** add release-please automation for cli releases ([#341](https://github.com/foundation50/classroom50/issues/341)) ([b5a3b94](https://github.com/foundation50/classroom50/commit/b5a3b944da0e8746be50d95f21d77feeee11db1b)), closes [#143](https://github.com/foundation50/classroom50/issues/143)
* enforce a $0 Actions budget cap as org policy ([#356](https://github.com/foundation50/classroom50/issues/356)) ([3cb60e4](https://github.com/foundation50/classroom50/commit/3cb60e4653cf14b80cd3c46961b9f271a4562235))
* **web:** capability-gate RBAC so TAs/Head TAs can't invoke owner-only or write ops ([#346](https://github.com/foundation50/classroom50/issues/346)) ([4335378](https://github.com/foundation50/classroom50/commit/433537843d3f78f441b74e7eedbf9fdd8df6fcca))

## 1.11.0

Automated releases start here. CLI versions through `cli-v1.11.0` were cut by
hand (tags aligned to the matching web release commit) before this track
existed, so they are not itemized above; see the git history and the per-tag
Releases on the `gh-teacher` / `gh-student` repos for those. release-please
compiles every entry from this point forward.
