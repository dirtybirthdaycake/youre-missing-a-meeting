# Changelog

## [0.2.4](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.2.3...v0.2.4) (2026-12-08)


### Bug Fixes

* **desktop:** .env parsing and save hardening ([#209](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/209)) ([4c03a78](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/4c03a7836ff8410b1a9be51f9582f14398666fa9))
* **desktop:** a long Retry-After from one webhook no longer stalls the alerts behind it ([#198](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/198)) ([d5a2bfe](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d5a2bfea180f488adcb7e1bcb8acabbda81267d6))
* **desktop:** a long Retry-After from one webhook no longer stalls the alerts behind it ([#198](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/198)) ([06f546a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/06f546a2cb35736584941167c66d58199ebccfb2))
* **desktop:** agenda survives suspend, ymmd embeds the tz database ([#191](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/191), [#197](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/197)) ([052a818](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/052a818cc79e23a0c71f7839b377adcbb1588707))
* **desktop:** all-day series with an end date keep their last occurrence ([#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196)) ([0bd6b47](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/0bd6b474eb9b7619bbcb29a1e67ea3519c358ee9))
* **desktop:** all-day series with an end date keep their last occurrence ([#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196)) ([e0a38bc](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e0a38bc5c7b49f04ef9c9bd6e6cb1afc19ee8c02))
* **desktop:** daily agenda survives suspend and bound the check interval ([#191](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/191)) ([9928633](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9928633fa939aedaf6981cc0999607e0d9376463))
* **desktop:** due reminders before fetch, conditional requests ([#194](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/194)) ([9da4916](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9da49167ee1e014eb287e19b720d026adde9423a))
* **desktop:** embed the time zone database in ymmd ([#197](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/197)) ([ef166bc](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ef166bc9620ee10c5740cda81ba65a54afe99103))
* **desktop:** iCalendar gaps: RDATE, all-day events without DTEND, all-day length on DST days ([#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206)) ([3c8a00c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3c8a00c02adbcfa9ada12b77748283172026ef46))
* **desktop:** iCalendar gaps: RDATE, all-day events without DTEND, all-day length on DST days ([#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206)) ([196d343](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/196d34366367cdda1cac8e9b5927e41f3f2b6f74))
* **desktop:** mask apprise userinfo credentials in previews ([#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([3edf225](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3edf2259a2c6bd4951f43e31b3d8fa53ebf2d512))
* **desktop:** only a literal @ in the authority is a userinfo ([#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([7ecdd6a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/7ecdd6a9ecd60df84bf93b4d32d892882553d5e8))
* **desktop:** placement keeps an anchor and can put a window back against it ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([7a73ab3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/7a73ab330f4fb011484ebcb3a1b4e9e3b78d6bf3))
* **desktop:** project .env is not the settings file; .env hardening ([#190](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/190), [#209](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/209)) ([e3baaba](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e3baabafe036bf7756ae9767f8fc6e5270d14e2a))
* **desktop:** queued webhook alerts are delivered when the engine stops ([#193](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/193)) ([f538d3e](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f538d3e7cbda15877c4697adb8157491fe65e03f))
* **desktop:** queued webhook alerts are delivered when the engine stops ([#193](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/193)) ([1c3b94c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1c3b94cd4a4727958f594bb70fd54f52af9d3ef0))
* **desktop:** redact webhook URLs from send errors ([#189](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/189)) ([01baaa4](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/01baaa41e00ffda34d730d1b03c72ca015937393))
* **desktop:** redact webhook URLs from send errors and mask apprise userinfo ([#189](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/189), [#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([f26d8c0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f26d8c0852cbc7c923c99f8d9f01664168e14fa3))
* **desktop:** redirects cannot carry feed or webhook credentials elsewhere ([#208](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/208)) ([e4cb2c2](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e4cb2c2e18f2b4e1b861a013221b16123b386a09))
* **desktop:** redirects cannot carry feed or webhook credentials elsewhere ([#208](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/208)) ([9276b0b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9276b0b405627ab3de08724e2cfe0153866a8d8f))
* **desktop:** reminders set more than 48 hours ahead fire twice ([#195](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/195)) ([e46e9eb](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e46e9eb245c66db55330b3d6055b31ec51f68e7e))
* **desktop:** reminders set more than 48 hours ahead fire twice ([#195](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/195)) ([80b4bb0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/80b4bb0c522d698ee38bf960a851b56eb6e46395))
* **desktop:** repair expandMaster after the [#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196) and [#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206) merges ([9f03c7f](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9f03c7f5abf0803b7ed5f33c12398ad2cb281c99))
* **desktop:** send due reminders before fetching and use conditional requests ([#194](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/194)) ([9033c7d](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9033c7d350603ab9a073cb48e589a945086d515b))
* **desktop:** settings and popover small faults ([#205](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/205)) ([a6e12d1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/a6e12d1b11b9bad6074a2263323e87a14a0d9f46))
* **desktop:** settings and popover small faults ([#205](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/205)) ([d83bca4](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d83bca4eb162291cae141545fb016a1649d1cd5b))
* **desktop:** settings save and popover mute write the settings file under one lock ([#201](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/201)) ([87b840d](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/87b840d36640e45db42d958a997f39f87a75c674))
* **desktop:** settings save and popover mute write the settings file under one lock ([#201](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/201)) ([eaad5f1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/eaad5f116ddc3c84ae1f04ab1499956a35f2a2d8))
* **desktop:** state file hardening ([#207](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/207)) ([3f26ac8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3f26ac8786dc0bf01dcf8efb6f1e3a1657623b6c))
* **desktop:** state files are written atomically and survive null, corrupt and unreachable cases ([#207](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/207)) ([1e194e8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1e194e8f646d8197832660465d4ccd791ee2f47b))
* **desktop:** state.json is no longer rewritten on every check ([#199](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/199)) ([4067146](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/40671467537f250f4611d995b9c9d11e1f77292b))
* **desktop:** state.json is no longer rewritten on every check ([#199](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/199)) ([9091a42](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9091a42503da552d5fb49074077081aaca5cd67c))
* **desktop:** stop adopting a project .env as the settings file ([#190](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/190)) ([5c9e933](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5c9e9339c9913499e2a530fd1a4f1f0ab2d1353f))
* **desktop:** the new version runs after a Windows in-app update ([#188](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/188)) ([5246123](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5246123f6265e2a355ac129b152187285026fdd0))
* **desktop:** the new version runs after a Windows in-app update ([#188](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/188)) ([82a8545](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/82a854517cf64cb2b72414f990b8572969e67d7f))
* **desktop:** the tray popover is put back against its edge after it resizes ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([3c41c6c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3c41c6cf8220489bafe26567087c96f466c5c106))
* **desktop:** the updater refuses archive entries that are links or special files ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([ee8f7f3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ee8f7f3c8c2414a8e587bdeb48d51e4473a91e80))
* **desktop:** tray popover grows under the taskbar when its content gets taller ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([1e88abe](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1e88abea62eb4ac9f2438b223b5f262140115658))
* **desktop:** updater cleanups: stale ready downloads, read-only paths, stalled downloads ([#210](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/210)) ([5739a90](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5739a9076ffab7299ed90ffc84186437a9531b51))
* **desktop:** updater cleanups: stale ready downloads, read-only paths, stalled downloads ([#210](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/210)) ([2aff612](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/2aff612ba406e5dbbb3e4b642fc8eb75e86b6004))
* **desktop:** updater re-hashes the download before installing and requires signed certificate timestamps ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([d1a3662](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d1a3662a0ad54fdef5feda0fdc8547d3b7d0dcf4))
* **desktop:** updater re-hashes the download before installing and requires signed certificate timestamps ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([88bc049](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/88bc0498024a605bf27e31a892556dc776113e4c))
* **desktop:** updater refuses archive links and special files ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([9965f16](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9965f164d18714300751c563f7dd76fb23e78e29))
* **infra:** build the glibc-floor check binary with -buildvcs=false ([9c7dcbd](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9c7dcbd09d7f483610093e7d4fe6513a57823955))
* **infra:** draft releases until signed and build Linux for old glibc ([#186](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/186), [#187](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/187)) ([bad23a8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/bad23a8796dde5ed78dc35fd502542fdd6a797a8))
* **infra:** draft-until-signed releases and an old-glibc Linux build ([#186](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/186), [#187](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/187)) ([f292847](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f29284725199b328f85780b7423cb655adac39aa))
* **infra:** run the glibc symbol check under bash, not dash ([3fb471d](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3fb471de211e21f4967e20103f99dab0fe9c22fd))
* **infra:** the container jobs need a native C compiler, pkg-config and glib development files ([3f8a98b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3f8a98b4d8642f4eaf352bdac4fb293f8fb664b5))
* **release:** ad hoc sign the macOS bundle, add its icon, correct the README ([#204](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/204)) ([92a74bb](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/92a74bb34ae0af3b6a8b5ddce37b2e689db44af3))
* **release:** packaging and CI cleanups from the seventh review ([#210](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/210)) ([10cae33](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/10cae3397f1c09ace80ce9c4616bda401616cba5))
* **release:** sign the macOS bundle ad hoc, add icon, fix README ([#204](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/204)) ([76e1fc3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/76e1fc3a8b9a1dee27e627810f5e22e30dc5306e))


### Performance Improvements

* **desktop:** settings relayouts and raw Apprise typing avoid whole-pane refreshes ([#202](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/202)) ([bff7876](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/bff78762238559b55c38add486456bb94f62dc9d))
* **desktop:** settings window relayouts and raw Apprise typing no longer refresh whole panes ([#202](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/202)) ([d580297](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d580297b19778e5d2fd6205e691d350af768f5c2))

## [0.2.3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.2.2...v0.2.3) (2026-12-08)


### Bug Fixes

* **desktop:** .env parsing and save hardening ([#209](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/209)) ([4c03a78](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/4c03a7836ff8410b1a9be51f9582f14398666fa9))
* **desktop:** a long Retry-After from one webhook no longer stalls the alerts behind it ([#198](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/198)) ([d5a2bfe](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d5a2bfea180f488adcb7e1bcb8acabbda81267d6))
* **desktop:** a long Retry-After from one webhook no longer stalls the alerts behind it ([#198](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/198)) ([06f546a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/06f546a2cb35736584941167c66d58199ebccfb2))
* **desktop:** agenda survives suspend, ymmd embeds the tz database ([#191](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/191), [#197](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/197)) ([052a818](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/052a818cc79e23a0c71f7839b377adcbb1588707))
* **desktop:** all-day series with an end date keep their last occurrence ([#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196)) ([0bd6b47](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/0bd6b474eb9b7619bbcb29a1e67ea3519c358ee9))
* **desktop:** all-day series with an end date keep their last occurrence ([#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196)) ([e0a38bc](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e0a38bc5c7b49f04ef9c9bd6e6cb1afc19ee8c02))
* **desktop:** daily agenda survives suspend and bound the check interval ([#191](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/191)) ([9928633](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9928633fa939aedaf6981cc0999607e0d9376463))
* **desktop:** embed the time zone database in ymmd ([#197](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/197)) ([ef166bc](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ef166bc9620ee10c5740cda81ba65a54afe99103))
* **desktop:** iCalendar gaps: RDATE, all-day events without DTEND, all-day length on DST days ([#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206)) ([3c8a00c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3c8a00c02adbcfa9ada12b77748283172026ef46))
* **desktop:** iCalendar gaps: RDATE, all-day events without DTEND, all-day length on DST days ([#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206)) ([196d343](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/196d34366367cdda1cac8e9b5927e41f3f2b6f74))
* **desktop:** mask apprise userinfo credentials in previews ([#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([3edf225](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3edf2259a2c6bd4951f43e31b3d8fa53ebf2d512))
* **desktop:** neutralise feed text for Windows toasts and clear a rem… ([49e3ff6](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/49e3ff6e9bbf200f7944cba77c9cef56ba5a931f))
* **desktop:** neutralise feed text for Windows toasts and clear a removed only webhook ([#184](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/184), [#185](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/185)) ([3f9f583](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3f9f583c76d6d73a2d8b3b8c0835b0ebe7fdd9fa))
* **desktop:** only a literal @ in the authority is a userinfo ([#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([7ecdd6a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/7ecdd6a9ecd60df84bf93b4d32d892882553d5e8))
* **desktop:** placement keeps an anchor and can put a window back against it ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([7a73ab3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/7a73ab330f4fb011484ebcb3a1b4e9e3b78d6bf3))
* **desktop:** project .env is not the settings file; .env hardening ([#190](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/190), [#209](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/209)) ([e3baaba](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e3baabafe036bf7756ae9767f8fc6e5270d14e2a))
* **desktop:** queued webhook alerts are delivered when the engine stops ([#193](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/193)) ([f538d3e](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f538d3e7cbda15877c4697adb8157491fe65e03f))
* **desktop:** queued webhook alerts are delivered when the engine stops ([#193](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/193)) ([1c3b94c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1c3b94cd4a4727958f594bb70fd54f52af9d3ef0))
* **desktop:** redact webhook URLs from send errors ([#189](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/189)) ([01baaa4](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/01baaa41e00ffda34d730d1b03c72ca015937393))
* **desktop:** redact webhook URLs from send errors and mask apprise userinfo ([#189](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/189), [#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([f26d8c0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f26d8c0852cbc7c923c99f8d9f01664168e14fa3))
* **desktop:** redirects cannot carry feed or webhook credentials elsewhere ([#208](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/208)) ([e4cb2c2](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e4cb2c2e18f2b4e1b861a013221b16123b386a09))
* **desktop:** redirects cannot carry feed or webhook credentials elsewhere ([#208](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/208)) ([9276b0b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9276b0b405627ab3de08724e2cfe0153866a8d8f))
* **desktop:** reminders set more than 48 hours ahead fire twice ([#195](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/195)) ([e46e9eb](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e46e9eb245c66db55330b3d6055b31ec51f68e7e))
* **desktop:** reminders set more than 48 hours ahead fire twice ([#195](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/195)) ([80b4bb0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/80b4bb0c522d698ee38bf960a851b56eb6e46395))
* **desktop:** repair expandMaster after the [#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196) and [#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206) merges ([9f03c7f](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9f03c7f5abf0803b7ed5f33c12398ad2cb281c99))
* **desktop:** settings save and popover mute write the settings file under one lock ([#201](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/201)) ([87b840d](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/87b840d36640e45db42d958a997f39f87a75c674))
* **desktop:** settings save and popover mute write the settings file under one lock ([#201](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/201)) ([eaad5f1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/eaad5f116ddc3c84ae1f04ab1499956a35f2a2d8))
* **desktop:** state.json is no longer rewritten on every check ([#199](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/199)) ([4067146](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/40671467537f250f4611d995b9c9d11e1f77292b))
* **desktop:** state.json is no longer rewritten on every check ([#199](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/199)) ([9091a42](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9091a42503da552d5fb49074077081aaca5cd67c))
* **desktop:** stop adopting a project .env as the settings file ([#190](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/190)) ([5c9e933](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5c9e9339c9913499e2a530fd1a4f1f0ab2d1353f))
* **desktop:** the new version runs after a Windows in-app update ([#188](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/188)) ([5246123](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5246123f6265e2a355ac129b152187285026fdd0))
* **desktop:** the new version runs after a Windows in-app update ([#188](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/188)) ([82a8545](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/82a854517cf64cb2b72414f990b8572969e67d7f))
* **desktop:** the tray popover is put back against its edge after it resizes ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([3c41c6c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3c41c6cf8220489bafe26567087c96f466c5c106))
* **desktop:** the updater refuses archive entries that are links or special files ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([ee8f7f3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ee8f7f3c8c2414a8e587bdeb48d51e4473a91e80))
* **desktop:** tray popover grows under the taskbar when its content gets taller ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([1e88abe](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1e88abea62eb4ac9f2438b223b5f262140115658))
* **desktop:** updater cleanups: stale ready downloads, read-only paths, stalled downloads ([#210](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/210)) ([5739a90](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5739a9076ffab7299ed90ffc84186437a9531b51))
* **desktop:** updater cleanups: stale ready downloads, read-only paths, stalled downloads ([#210](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/210)) ([2aff612](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/2aff612ba406e5dbbb3e4b642fc8eb75e86b6004))
* **desktop:** updater re-hashes the download before installing and requires signed certificate timestamps ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([d1a3662](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d1a3662a0ad54fdef5feda0fdc8547d3b7d0dcf4))
* **desktop:** updater re-hashes the download before installing and requires signed certificate timestamps ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([88bc049](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/88bc0498024a605bf27e31a892556dc776113e4c))
* **desktop:** updater refuses archive links and special files ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([9965f16](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9965f164d18714300751c563f7dd76fb23e78e29))
* **infra:** build the glibc-floor check binary with -buildvcs=false ([9c7dcbd](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9c7dcbd09d7f483610093e7d4fe6513a57823955))
* **infra:** draft releases until signed and build Linux for old glibc ([#186](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/186), [#187](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/187)) ([bad23a8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/bad23a8796dde5ed78dc35fd502542fdd6a797a8))
* **infra:** draft-until-signed releases and an old-glibc Linux build ([#186](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/186), [#187](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/187)) ([f292847](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f29284725199b328f85780b7423cb655adac39aa))
* **infra:** run the glibc symbol check under bash, not dash ([3fb471d](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3fb471de211e21f4967e20103f99dab0fe9c22fd))
* **infra:** the container jobs need a native C compiler, pkg-config and glib development files ([3f8a98b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3f8a98b4d8642f4eaf352bdac4fb293f8fb664b5))

## [0.2.2](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.2.1...v0.2.2) (2026-12-08)


### Features

* **desktop:** add apprise_catalog, a provider-agnostic service model ([6d27137](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/6d2713759b612ce51cc685611735a6416f14b427))
* **desktop:** generate the Apprise webhook form from the catalog ([9b795a7](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9b795a71b0dc4174701a57b8a5fd0e4551f4247f))
* **desktop:** send webhooks through apprise-go ([6520669](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/6520669a913cc50c467f9accc87e8ce2d2e9064b))
* **desktop:** send webhooks through apprise-go with a dynamic service picker ([9cd28b9](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9cd28b9430c196b378df4d5dfb01cbb72348d0d9))


### Bug Fixes

* **desktop:** .env parsing and save hardening ([#209](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/209)) ([4c03a78](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/4c03a7836ff8410b1a9be51f9582f14398666fa9))
* **desktop:** a long Retry-After from one webhook no longer stalls the alerts behind it ([#198](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/198)) ([d5a2bfe](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d5a2bfea180f488adcb7e1bcb8acabbda81267d6))
* **desktop:** a long Retry-After from one webhook no longer stalls the alerts behind it ([#198](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/198)) ([06f546a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/06f546a2cb35736584941167c66d58199ebccfb2))
* **desktop:** agenda survives suspend, ymmd embeds the tz database ([#191](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/191), [#197](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/197)) ([052a818](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/052a818cc79e23a0c71f7839b377adcbb1588707))
* **desktop:** all-day series with an end date keep their last occurrence ([#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196)) ([0bd6b47](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/0bd6b474eb9b7619bbcb29a1e67ea3519c358ee9))
* **desktop:** all-day series with an end date keep their last occurrence ([#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196)) ([e0a38bc](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e0a38bc5c7b49f04ef9c9bd6e6cb1afc19ee8c02))
* **desktop:** daily agenda survives suspend and bound the check interval ([#191](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/191)) ([9928633](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9928633fa939aedaf6981cc0999607e0d9376463))
* **desktop:** embed the time zone database in ymmd ([#197](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/197)) ([ef166bc](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ef166bc9620ee10c5740cda81ba65a54afe99103))
* **desktop:** iCalendar gaps: RDATE, all-day events without DTEND, all-day length on DST days ([#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206)) ([3c8a00c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3c8a00c02adbcfa9ada12b77748283172026ef46))
* **desktop:** iCalendar gaps: RDATE, all-day events without DTEND, all-day length on DST days ([#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206)) ([196d343](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/196d34366367cdda1cac8e9b5927e41f3f2b6f74))
* **desktop:** mask apprise userinfo credentials in previews ([#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([3edf225](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3edf2259a2c6bd4951f43e31b3d8fa53ebf2d512))
* **desktop:** neutralise feed text for Windows toasts and clear a rem… ([49e3ff6](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/49e3ff6e9bbf200f7944cba77c9cef56ba5a931f))
* **desktop:** neutralise feed text for Windows toasts and clear a removed only webhook ([#184](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/184), [#185](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/185)) ([3f9f583](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3f9f583c76d6d73a2d8b3b8c0835b0ebe7fdd9fa))
* **desktop:** only a literal @ in the authority is a userinfo ([#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([7ecdd6a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/7ecdd6a9ecd60df84bf93b4d32d892882553d5e8))
* **desktop:** placement keeps an anchor and can put a window back against it ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([7a73ab3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/7a73ab330f4fb011484ebcb3a1b4e9e3b78d6bf3))
* **desktop:** project .env is not the settings file; .env hardening ([#190](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/190), [#209](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/209)) ([e3baaba](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e3baabafe036bf7756ae9767f8fc6e5270d14e2a))
* **desktop:** queued webhook alerts are delivered when the engine stops ([#193](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/193)) ([f538d3e](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f538d3e7cbda15877c4697adb8157491fe65e03f))
* **desktop:** queued webhook alerts are delivered when the engine stops ([#193](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/193)) ([1c3b94c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1c3b94cd4a4727958f594bb70fd54f52af9d3ef0))
* **desktop:** redact webhook URLs from send errors ([#189](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/189)) ([01baaa4](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/01baaa41e00ffda34d730d1b03c72ca015937393))
* **desktop:** redact webhook URLs from send errors and mask apprise userinfo ([#189](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/189), [#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([f26d8c0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f26d8c0852cbc7c923c99f8d9f01664168e14fa3))
* **desktop:** redirects cannot carry feed or webhook credentials elsewhere ([#208](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/208)) ([e4cb2c2](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e4cb2c2e18f2b4e1b861a013221b16123b386a09))
* **desktop:** redirects cannot carry feed or webhook credentials elsewhere ([#208](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/208)) ([9276b0b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9276b0b405627ab3de08724e2cfe0153866a8d8f))
* **desktop:** reminders set more than 48 hours ahead fire twice ([#195](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/195)) ([e46e9eb](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e46e9eb245c66db55330b3d6055b31ec51f68e7e))
* **desktop:** reminders set more than 48 hours ahead fire twice ([#195](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/195)) ([80b4bb0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/80b4bb0c522d698ee38bf960a851b56eb6e46395))
* **desktop:** repair expandMaster after the [#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196) and [#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206) merges ([9f03c7f](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9f03c7f5abf0803b7ed5f33c12398ad2cb281c99))
* **desktop:** satisfy lint and tolerate CRLF in the snapshot layout test ([c5f2cad](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/c5f2cad21d55508a0360a71e9252931339c3f1f8))
* **desktop:** settings save and popover mute write the settings file under one lock ([#201](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/201)) ([87b840d](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/87b840d36640e45db42d958a997f39f87a75c674))
* **desktop:** settings save and popover mute write the settings file under one lock ([#201](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/201)) ([eaad5f1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/eaad5f116ddc3c84ae1f04ab1499956a35f2a2d8))
* **desktop:** state.json is no longer rewritten on every check ([#199](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/199)) ([4067146](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/40671467537f250f4611d995b9c9d11e1f77292b))
* **desktop:** state.json is no longer rewritten on every check ([#199](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/199)) ([9091a42](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9091a42503da552d5fb49074077081aaca5cd67c))
* **desktop:** stop adopting a project .env as the settings file ([#190](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/190)) ([5c9e933](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5c9e9339c9913499e2a530fd1a4f1f0ab2d1353f))
* **desktop:** the new version runs after a Windows in-app update ([#188](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/188)) ([5246123](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5246123f6265e2a355ac129b152187285026fdd0))
* **desktop:** the new version runs after a Windows in-app update ([#188](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/188)) ([82a8545](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/82a854517cf64cb2b72414f990b8572969e67d7f))
* **desktop:** the tray popover is put back against its edge after it resizes ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([3c41c6c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3c41c6cf8220489bafe26567087c96f466c5c106))
* **desktop:** the updater refuses archive entries that are links or special files ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([ee8f7f3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ee8f7f3c8c2414a8e587bdeb48d51e4473a91e80))
* **desktop:** tray popover grows under the taskbar when its content gets taller ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([1e88abe](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1e88abea62eb4ac9f2438b223b5f262140115658))
* **desktop:** updater cleanups: stale ready downloads, read-only paths, stalled downloads ([#210](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/210)) ([5739a90](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5739a9076ffab7299ed90ffc84186437a9531b51))
* **desktop:** updater cleanups: stale ready downloads, read-only paths, stalled downloads ([#210](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/210)) ([2aff612](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/2aff612ba406e5dbbb3e4b642fc8eb75e86b6004))
* **desktop:** updater re-hashes the download before installing and requires signed certificate timestamps ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([d1a3662](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d1a3662a0ad54fdef5feda0fdc8547d3b7d0dcf4))
* **desktop:** updater re-hashes the download before installing and requires signed certificate timestamps ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([88bc049](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/88bc0498024a605bf27e31a892556dc776113e4c))
* **desktop:** updater refuses archive links and special files ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([9965f16](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9965f164d18714300751c563f7dd76fb23e78e29))
* **infra:** build the glibc-floor check binary with -buildvcs=false ([9c7dcbd](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9c7dcbd09d7f483610093e7d4fe6513a57823955))
* **infra:** draft releases until signed and build Linux for old glibc ([#186](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/186), [#187](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/187)) ([bad23a8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/bad23a8796dde5ed78dc35fd502542fdd6a797a8))
* **infra:** draft-until-signed releases and an old-glibc Linux build ([#186](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/186), [#187](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/187)) ([f292847](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f29284725199b328f85780b7423cb655adac39aa))
* **infra:** run the glibc symbol check under bash, not dash ([3fb471d](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3fb471de211e21f4967e20103f99dab0fe9c22fd))
* **infra:** the container jobs need a native C compiler, pkg-config and glib development files ([3f8a98b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3f8a98b4d8642f4eaf352bdac4fb293f8fb664b5))

## [0.2.1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.2.4...v0.2.1) (2026-12-08)


### Features

* **calendar:** free/busy-only feed support ([#56](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/56)) ([d93348a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d93348a12fdb37639c3833a33c3cae085b21bc92)), closes [#46](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/46)
* description URL extraction, conflict detection, snooze, daily agenda, autostart, auto-update ([6ae75c1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/6ae75c1ea48f11487dd33b79e302616e58548b61))
* **desktop:** add apprise_catalog, a provider-agnostic service model ([6d27137](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/6d2713759b612ce51cc685611735a6416f14b427))
* **desktop:** generate the Apprise webhook form from the catalog ([9b795a7](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9b795a71b0dc4174701a57b8a5fd0e4551f4247f))
* **desktop:** send webhooks through apprise-go ([6520669](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/6520669a913cc50c467f9accc87e8ce2d2e9064b))
* **desktop:** send webhooks through apprise-go with a dynamic service picker ([9cd28b9](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9cd28b9430c196b378df4d5dfb01cbb72348d0d9))
* **desktop:** warn when feed credentials would be sent over plain http ([#90](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/90)) ([#153](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/153)) ([70766fb](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/70766fbdf59e6eef216561e1ebfc4bfa724708af))
* **engine:** change alerts for added, moved and cancelled meetings ([#59](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/59)) ([dfd536a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/dfd536a1cd9ac45731dab0b1e88576b03ff567d9)), closes [#47](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/47)
* **engine:** per-calendar mute ([5730a78](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5730a78e8aa81f4fc5022770d6512f28a8d8d7d4))
* **engine:** per-calendar mute ([ce92495](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ce92495b5e4e72bc2546979882a42a37a743db6a)), closes [#42](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/42)
* **engine:** public refresh and conflict partner for the UI ([#64](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/64)) ([5e8a416](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5e8a41654610e2a3a37c188b926ec9d260432a31))
* **engine:** timed pause with persisted pause-until ([dca5290](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/dca5290b6cf7e3ccc109259e777b49184c3cfa6a))
* **engine:** timed pause with persisted pause-until ([d9a6b28](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d9a6b28c670e5b0597752dc7128904f186530d9b)), closes [#41](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/41)
* Epics 5+6 — Fyne tray app and settings window ([60882dd](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/60882dda1133376acdd8dc6a7f85ce0bf8f3a39a))
* flat-UI calendar icon, alerted tray state, OS-native toast wiring ([93e7494](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/93e7494dbdb86b4c868f7736fa8f8cc5b9c22e79))
* **headless:** ymmd headless service with Docker image and health endpoint ([#72](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/72)) ([a5d4600](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/a5d46005b220e6a3387bde8e65843cfe81139bc9)), closes [#48](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/48)
* **hosted:** Cloudflare Worker that sends reminders with no install ([#69](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/69)) ([00b3ac1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/00b3ac1cc7e37a23e34784068746811294aec9c3)), closes [#49](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/49)
* iCal auth ([#8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/8)) + comprehensive test suite (90%+ coverage) ([1740440](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1740440954bd31eebf66a3c50e5e08063047d273))
* initial Go desktop app foundation (Epics 1-4, P0) ([0e618d1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/0e618d1c6e9fe706a4d0c60fcc058f241ea0fbaf))
* package releases as .deb/.rpm, macOS .app, and Windows installer ([#3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/3) [#9](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/9) [#11](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/11)) ([0040e8e](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/0040e8e929cb98f35213bf8759701c336a47aff6))
* persist snooze, next-meeting header, quick-join click, fix goreleaser deprecation ([c3d53d9](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/c3d53d9fac5f907b804b57612e64fa6a0531b1eb))
* **reminders:** announce clashing meetings together and skip decline… ([16834d5](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/16834d5f6c3f8cfa1699140189f50635646a18eb))
* **reminders:** announce clashing meetings together and skip declined ones ([81ae426](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/81ae4262d745a9976ea366b730dacdbc1ddd385b))
* semver releases with GoReleaser and GHCR Docker publish ([f76a1a9](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f76a1a9776c1392cd99bfa01183d6a8e3d7c07e8))
* **settings:** About pane with in-app update download and install ([dbb2e5f](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/dbb2e5fa34d955781a707d63a6e51e6cb282c692))
* **settings:** About pane with in-app update download and install ([66f1e57](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/66f1e5750f04fa55e13f0159e50f1b8c46646dfa))
* **settings:** sidebar settings window with autosave and inline undo ([#68](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/68)) ([e1b0a82](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e1b0a8281793fc0ace70e39fe3c06937c5a59d71))
* **tray:** popover with next meeting, agenda, pause and mute ([#66](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/66)) ([76bf869](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/76bf869ba1d28edfdde69e9792e826f17890b0e2))
* **ui:** design system foundation (theme, fonts, icons, widgets) ([#62](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/62)) ([7141158](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/714115805e0552e51d7146c03fdd8d96c6c0099c))
* **ui:** simplify settings with progressive disclosure and named calendar scopes ([980af86](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/980af8684ee440904e40f4cd36dad020f4cd7be4))
* **webhook:** add ntfy.sh format support ([f47a961](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f47a961b9c91f0ec423e6b352d1dc367d569bbe0))


### Bug Fixes

* **calendar:** emit overrides moved into the expansion window ([#98](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/98)) ([#137](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/137)) ([9b4b419](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9b4b4191a9ddceb438f717db599d738bcf346714))
* **calendar:** stop reminders firing early and out of order ([0f8cd5b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/0f8cd5be5b0a71689eae38469161124e6e7413ce))
* **config:** accept the ntfy webhook format ([481f57e](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/481f57efe1362fb280bb37b96518373be5889ba0))
* **config:** copy a .env in a read-only folder to the settings dir ([#112](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/112)) ([#142](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/142)) ([3538f6c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3538f6c15496002e64cf6217f8b46681c47c7fc0))
* declare tray_mgr before notify_fn closure to resolve undefined reference ([41c5da8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/41c5da8efdeceba80078ea928992be745eb788c6))
* **desktop:** .env parsing and save hardening ([#209](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/209)) ([4c03a78](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/4c03a7836ff8410b1a9be51f9582f14398666fa9))
* **desktop:** a long Retry-After from one webhook no longer stalls the alerts behind it ([#198](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/198)) ([d5a2bfe](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d5a2bfea180f488adcb7e1bcb8acabbda81267d6))
* **desktop:** a long Retry-After from one webhook no longer stalls the alerts behind it ([#198](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/198)) ([06f546a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/06f546a2cb35736584941167c66d58199ebccfb2))
* **desktop:** agenda survives suspend, ymmd embeds the tz database ([#191](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/191), [#197](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/197)) ([052a818](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/052a818cc79e23a0c71f7839b377adcbb1588707))
* **desktop:** all-day series with an end date keep their last occurrence ([#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196)) ([0bd6b47](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/0bd6b474eb9b7619bbcb29a1e67ea3519c358ee9))
* **desktop:** all-day series with an end date keep their last occurrence ([#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196)) ([e0a38bc](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e0a38bc5c7b49f04ef9c9bd6e6cb1afc19ee8c02))
* **desktop:** allow commas in webhook header values ([#92](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/92)) ([#134](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/134)) ([ae7255f](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ae7255f5879df2a8c3518b9e8ed46ff82ac6fdb3))
* **desktop:** ask before closing Settings with unsaved invalid edits ([#115](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/115)) ([#146](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/146)) ([ba06b7a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ba06b7ac012bfe5bb88eb1eff4af0b2f40580a40))
* **desktop:** carry the Timezone setting explicitly instead of reassigning time.Local ([#84](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/84)) ([#127](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/127)) ([fb8e355](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/fb8e35541561f1f49c9d0d2220c35ae3c302d987))
* **desktop:** daily agenda survives suspend and bound the check interval ([#191](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/191)) ([9928633](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9928633fa939aedaf6981cc0999607e0d9376463))
* **desktop:** drop autosaves older than the one already written ([#114](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/114)) ([#145](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/145)) ([a398a43](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/a398a4304ae6ea8dc2c906d2ddf43117a7a9da6f))
* **desktop:** embed the time zone database in ymmd ([#197](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/197)) ([ef166bc](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ef166bc9620ee10c5740cda81ba65a54afe99103))
* **desktop:** escape LaunchAgent plist and check close errors ([#96](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/96)) ([#135](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/135)) ([3effa75](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3effa750830ee90dfa631d1a0c7f6ce1f7ac6465))
* **desktop:** iCalendar gaps: RDATE, all-day events without DTEND, all-day length on DST days ([#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206)) ([3c8a00c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3c8a00c02adbcfa9ada12b77748283172026ef46))
* **desktop:** iCalendar gaps: RDATE, all-day events without DTEND, all-day length on DST days ([#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206)) ([196d343](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/196d34366367cdda1cac8e9b5927e41f3f2b6f74))
* **desktop:** mask apprise userinfo credentials in previews ([#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([3edf225](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3edf2259a2c6bd4951f43e31b3d8fa53ebf2d512))
* **desktop:** migrate legacy .env via the app, not the installer's %APPDATA% ([#143](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/143)) ([#149](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/149)) ([d1086e0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d1086e0212491a6217db517b76f215afa3ec19a4))
* **desktop:** neutralise feed text for Windows toasts and clear a rem… ([49e3ff6](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/49e3ff6e9bbf200f7944cba77c9cef56ba5a931f))
* **desktop:** neutralise feed text for Windows toasts and clear a removed only webhook ([#184](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/184), [#185](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/185)) ([3f9f583](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3f9f583c76d6d73a2d8b3b8c0835b0ebe7fdd9fa))
* **desktop:** only a literal @ in the authority is a userinfo ([#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([7ecdd6a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/7ecdd6a9ecd60df84bf93b4d32d892882553d5e8))
* **desktop:** placement keeps an anchor and can put a window back against it ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([7a73ab3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/7a73ab330f4fb011484ebcb3a1b4e9e3b78d6bf3))
* **desktop:** project .env is not the settings file; .env hardening ([#190](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/190), [#209](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/209)) ([e3baaba](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e3baabafe036bf7756ae9767f8fc6e5270d14e2a))
* **desktop:** queued webhook alerts are delivered when the engine stops ([#193](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/193)) ([f538d3e](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f538d3e7cbda15877c4697adb8157491fe65e03f))
* **desktop:** queued webhook alerts are delivered when the engine stops ([#193](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/193)) ([1c3b94c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1c3b94cd4a4727958f594bb70fd54f52af9d3ef0))
* **desktop:** redact webhook URLs from send errors ([#189](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/189)) ([01baaa4](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/01baaa41e00ffda34d730d1b03c72ca015937393))
* **desktop:** redact webhook URLs from send errors and mask apprise userinfo ([#189](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/189), [#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([f26d8c0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f26d8c0852cbc7c923c99f8d9f01664168e14fa3))
* **desktop:** redirects cannot carry feed or webhook credentials elsewhere ([#208](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/208)) ([e4cb2c2](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e4cb2c2e18f2b4e1b861a013221b16123b386a09))
* **desktop:** redirects cannot carry feed or webhook credentials elsewhere ([#208](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/208)) ([9276b0b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9276b0b405627ab3de08724e2cfe0153866a8d8f))
* **desktop:** refuse non-settings imports and make import undoable ([#94](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/94)) ([#125](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/125)) ([1197054](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1197054f5a27b75bff4d308c466bf36812c5f1e3))
* **desktop:** reminders set more than 48 hours ahead fire twice ([#195](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/195)) ([e46e9eb](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e46e9eb245c66db55330b3d6055b31ec51f68e7e))
* **desktop:** reminders set more than 48 hours ahead fire twice ([#195](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/195)) ([80b4bb0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/80b4bb0c522d698ee38bf960a851b56eb6e46395))
* **desktop:** remove install-folder .env on Windows uninstall ([#150](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/150)) ([#152](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/152)) ([dbda9cd](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/dbda9cda733faf8e818466ec267edd5199111cab))
* **desktop:** repair expandMaster after the [#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196) and [#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206) merges ([9f03c7f](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9f03c7f5abf0803b7ed5f33c12398ad2cb281c99))
* **desktop:** repoint the start-at-login entry when the app moves ([#97](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/97)) ([#136](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/136)) ([299cb47](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/299cb4798f58c551a35116444b11b568d5832d03))
* **desktop:** require a host in webhook URLs ([#107](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/107)) ([#140](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/140)) ([cfbbc41](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/cfbbc41e3e96d34afd29d7c6fef7d198b269e261))
* **desktop:** retry webhook sends on network errors ([#85](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/85)) ([#128](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/128)) ([c8c9d94](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/c8c9d94d390eeca7161978adcb639965ad1d0f29))
* **desktop:** rotate ymm.log while the app is running ([#87](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/87)) ([#133](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/133)) ([21608a5](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/21608a5d2736b0eb6de2a145dd727251d45bf56e))
* **desktop:** satisfy lint and tolerate CRLF in the snapshot layout test ([c5f2cad](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/c5f2cad21d55508a0360a71e9252931339c3f1f8))
* **desktop:** settings save and popover mute write the settings file under one lock ([#201](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/201)) ([87b840d](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/87b840d36640e45db42d958a997f39f87a75c674))
* **desktop:** settings save and popover mute write the settings file under one lock ([#201](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/201)) ([eaad5f1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/eaad5f116ddc3c84ae1f04ab1499956a35f2a2d8))
* **desktop:** show start-up failures in a window instead of exiting silently ([#116](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/116)) ([#147](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/147)) ([59903e6](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/59903e6e101db0b171d2317f6403ab60e2e7417a))
* **desktop:** state.json is no longer rewritten on every check ([#199](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/199)) ([4067146](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/40671467537f250f4611d995b9c9d11e1f77292b))
* **desktop:** state.json is no longer rewritten on every check ([#199](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/199)) ([9091a42](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9091a42503da552d5fb49074077081aaca5cd67c))
* **desktop:** stop adopting a project .env as the settings file ([#190](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/190)) ([5c9e933](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5c9e9339c9913499e2a530fd1a4f1f0ab2d1353f))
* **desktop:** the new version runs after a Windows in-app update ([#188](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/188)) ([5246123](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5246123f6265e2a355ac129b152187285026fdd0))
* **desktop:** the new version runs after a Windows in-app update ([#188](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/188)) ([82a8545](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/82a854517cf64cb2b72414f990b8572969e67d7f))
* **desktop:** the tray popover is put back against its edge after it resizes ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([3c41c6c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3c41c6cf8220489bafe26567087c96f466c5c106))
* **desktop:** the updater refuses archive entries that are links or special files ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([ee8f7f3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ee8f7f3c8c2414a8e587bdeb48d51e4473a91e80))
* **desktop:** tray popover grows under the taskbar when its content gets taller ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([1e88abe](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1e88abea62eb4ac9f2438b223b5f262140115658))
* **desktop:** updater cleanups: stale ready downloads, read-only paths, stalled downloads ([#210](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/210)) ([5739a90](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5739a9076ffab7299ed90ffc84186437a9531b51))
* **desktop:** updater cleanups: stale ready downloads, read-only paths, stalled downloads ([#210](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/210)) ([2aff612](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/2aff612ba406e5dbbb3e4b642fc8eb75e86b6004))
* **desktop:** updater re-hashes the download before installing and requires signed certificate timestamps ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([d1a3662](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d1a3662a0ad54fdef5feda0fdc8547d3b7d0dcf4))
* **desktop:** updater re-hashes the download before installing and requires signed certificate timestamps ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([88bc049](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/88bc0498024a605bf27e31a892556dc776113e4c))
* **desktop:** updater refuses archive links and special files ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([9965f16](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9965f164d18714300751c563f7dd76fb23e78e29))
* **engine:** keep reminding when one calendar feed fails ([9f34efa](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9f34efad714eb994ec4c8b0547a827404bf44bde))
* **engine:** make Stop a no-op on a never-started engine ([8be936f](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/8be936fc6228ccfc5236e262499f8d1423f6c424))
* guard reminder notifications against SendNotification panics ([cc1b6f6](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/cc1b6f631113c527ce62be12a2096a5c7aa0accd))
* **headless:** load ymmd settings via systemd EnvironmentFile ([#95](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/95)) ([#126](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/126)) ([40f7b70](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/40f7b702e0f37c50176d2caf59e2e1f8df2097c3))
* **infra:** build the glibc-floor check binary with -buildvcs=false ([9c7dcbd](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9c7dcbd09d7f483610093e7d4fe6513a57823955))
* **infra:** draft releases until signed and build Linux for old glibc ([#186](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/186), [#187](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/187)) ([bad23a8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/bad23a8796dde5ed78dc35fd502542fdd6a797a8))
* **infra:** draft-until-signed releases and an old-glibc Linux build ([#186](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/186), [#187](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/187)) ([f292847](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f29284725199b328f85780b7423cb655adac39aa))
* **infra:** run the glibc symbol check under bash, not dash ([3fb471d](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3fb471de211e21f4967e20103f99dab0fe9c22fd))
* **infra:** the container jobs need a native C compiler, pkg-config and glib development files ([3f8a98b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3f8a98b4d8642f4eaf352bdac4fb293f8fb664b5))
* **installer:** ask to quit a running ymm before replacing it ([#113](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/113)) ([#144](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/144)) ([64fad32](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/64fad32e0e02faaa783ce5db567abc42b1a40e06))
* open the running instance's settings on a second launch ([783310b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/783310b4263bc95a4c6c458acb3fdf4f42f44936))
* reminders, settings-save hang, Windows startup, and CI ([a09e362](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/a09e3627bb40c5376d6c79c5c6053f41f08f4750))
* remove zero-width space from macOS app and Windows install names ([#78](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/78)) ([a0ec0d4](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/a0ec0d44e2303d1a0eb9ec686106ddb393ca30b5))
* replace undefined theme.EditIcon with theme.DocumentCreateIcon ([3618e91](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3618e918237329435c4081001ac195981da36272))
* resolve cross-platform test failures and lint errors ([e525d06](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e525d0608e4df1dc41729eb9f8e2108f5a308bc6))
* **settings:** explain rejected custom reminder minutes ([#86](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/86)) ([#151](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/151)) ([aa4b0fe](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/aa4b0fe84413d7aec92eba55108347efabf219d0))
* **settings:** make exported settings files owner-only ([#100](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/100)) ([#155](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/155)) ([ffe5e6e](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ffe5e6e7dbe902123968296075d6dd219e9be668))
* **singleinstance:** keep the Unix lock file out of shared temp dirs ([15ba9db](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/15ba9dbd6802ca370fcba0f67fcaebfc519b8c7d))
* state the real time remaining in reminder messages ([c9e3f2a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/c9e3f2a00226748afab5562fb06afb5387081b4e))
* suppress errcheck lint on fmt.Sscanf and add mingw for Windows cross-build ([1baa993](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1baa9935af33a3574a5bfb40cd9e9dc59729bbd0))
* suppress Windows console window and guard notification crash ([5be8a36](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5be8a3672bb46921e328cfc8ffdb3885d39a0cc2))
* **tray:** make Pause alerts work and follow the engine across saves ([5f5396b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5f5396b3fc862dc10e69f77c15cdbeb8f5cc453d))
* **tray:** match reminder countdowns and show a paused icon ([8e63571](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/8e63571a6edd630f263bac65955d546a165e571b))
* **tray:** truncate meeting names without splitting characters ([c89fd66](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/c89fd66ada61eb0823cc55cda176496b0512e60d))
* **ui:** update dialogs and tray from the UI thread ([45577eb](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/45577eb537f0598e6823d07da27dabf1c9291c1f))
* **ui:** validate settings before saving ([43a7cb2](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/43a7cb2050e3318ac7fb1296fadcbd835a5f6002))
* **updater:** only offer strictly newer versions ([f7076b8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f7076b8b35d64477718ba20572fed077143ae2b6))
* **updater:** refuse rooted symlinks on Windows and fix Windows tests ([d7a58d5](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d7a58d5338f02dc9fbcfcf089b4e594fb7ceec31))
* **updater:** remove the downloaded update after it is installed ([#101](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/101)) ([#139](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/139)) ([3005f31](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3005f310b801b91d80cb112255ef6ae049b09288))
* **worker:** cap calendar feeds at 10 MB ([#99](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/99)) ([#138](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/138)) ([ac5e0a7](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ac5e0a7c335e09ab6f94bae4c2a6986c8dfebb28))
* **worker:** fetch webcal:// and webcals:// feeds over https ([#106](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/106)) ([#123](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/123)) ([762393e](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/762393e0a175e2803a0fb9a781452f773621864c))


### Performance Improvements

* **desktop:** expand recurrences only within the engine's window ([#91](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/91)) ([#154](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/154)) ([7837a8b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/7837a8bf984741e0e7e3da3d96208a1108c75f34))


### Documentation

* **release:** note that v0.2.0 was never published ([#176](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/176)) ([d035b04](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d035b0400dcbada2af69da1a10b9a8c3deb6fb93))

## [0.2.4](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.2.3...v0.2.4) (2026-12-08)


### Bug Fixes

* **desktop:** .env parsing and save hardening ([#209](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/209)) ([4c03a78](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/4c03a7836ff8410b1a9be51f9582f14398666fa9))
* **desktop:** agenda survives suspend, ymmd embeds the tz database ([#191](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/191), [#197](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/197)) ([052a818](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/052a818cc79e23a0c71f7839b377adcbb1588707))
* **desktop:** all-day series with an end date keep their last occurrence ([#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196)) ([0bd6b47](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/0bd6b474eb9b7619bbcb29a1e67ea3519c358ee9))
* **desktop:** all-day series with an end date keep their last occurrence ([#196](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/196)) ([e0a38bc](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e0a38bc5c7b49f04ef9c9bd6e6cb1afc19ee8c02))
* **desktop:** daily agenda survives suspend and bound the check interval ([#191](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/191)) ([9928633](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9928633fa939aedaf6981cc0999607e0d9376463))
* **desktop:** embed the time zone database in ymmd ([#197](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/197)) ([ef166bc](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ef166bc9620ee10c5740cda81ba65a54afe99103))
* **desktop:** iCalendar gaps: RDATE, all-day events without DTEND, all-day length on DST days ([#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206)) ([3c8a00c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3c8a00c02adbcfa9ada12b77748283172026ef46))
* **desktop:** iCalendar gaps: RDATE, all-day events without DTEND, all-day length on DST days ([#206](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/206)) ([196d343](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/196d34366367cdda1cac8e9b5927e41f3f2b6f74))
* **desktop:** mask apprise userinfo credentials in previews ([#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([3edf225](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3edf2259a2c6bd4951f43e31b3d8fa53ebf2d512))
* **desktop:** only a literal @ in the authority is a userinfo ([#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([7ecdd6a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/7ecdd6a9ecd60df84bf93b4d32d892882553d5e8))
* **desktop:** placement keeps an anchor and can put a window back against it ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([7a73ab3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/7a73ab330f4fb011484ebcb3a1b4e9e3b78d6bf3))
* **desktop:** project .env is not the settings file; .env hardening ([#190](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/190), [#209](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/209)) ([e3baaba](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e3baabafe036bf7756ae9767f8fc6e5270d14e2a))
* **desktop:** redact webhook URLs from send errors ([#189](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/189)) ([01baaa4](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/01baaa41e00ffda34d730d1b03c72ca015937393))
* **desktop:** redact webhook URLs from send errors and mask apprise userinfo ([#189](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/189), [#192](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/192)) ([f26d8c0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f26d8c0852cbc7c923c99f8d9f01664168e14fa3))
* **desktop:** reminders set more than 48 hours ahead fire twice ([#195](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/195)) ([e46e9eb](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e46e9eb245c66db55330b3d6055b31ec51f68e7e))
* **desktop:** reminders set more than 48 hours ahead fire twice ([#195](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/195)) ([80b4bb0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/80b4bb0c522d698ee38bf960a851b56eb6e46395))
* **desktop:** settings save and popover mute write the settings file under one lock ([#201](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/201)) ([87b840d](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/87b840d36640e45db42d958a997f39f87a75c674))
* **desktop:** settings save and popover mute write the settings file under one lock ([#201](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/201)) ([eaad5f1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/eaad5f116ddc3c84ae1f04ab1499956a35f2a2d8))
* **desktop:** state.json is no longer rewritten on every check ([#199](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/199)) ([4067146](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/40671467537f250f4611d995b9c9d11e1f77292b))
* **desktop:** state.json is no longer rewritten on every check ([#199](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/199)) ([9091a42](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9091a42503da552d5fb49074077081aaca5cd67c))
* **desktop:** stop adopting a project .env as the settings file ([#190](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/190)) ([5c9e933](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5c9e9339c9913499e2a530fd1a4f1f0ab2d1353f))
* **desktop:** the new version runs after a Windows in-app update ([#188](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/188)) ([5246123](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5246123f6265e2a355ac129b152187285026fdd0))
* **desktop:** the new version runs after a Windows in-app update ([#188](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/188)) ([82a8545](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/82a854517cf64cb2b72414f990b8572969e67d7f))
* **desktop:** the tray popover is put back against its edge after it resizes ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([3c41c6c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3c41c6cf8220489bafe26567087c96f466c5c106))
* **desktop:** the updater refuses archive entries that are links or special files ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([ee8f7f3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ee8f7f3c8c2414a8e587bdeb48d51e4473a91e80))
* **desktop:** tray popover grows under the taskbar when its content gets taller ([#200](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/200)) ([1e88abe](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1e88abea62eb4ac9f2438b223b5f262140115658))
* **desktop:** updater re-hashes the download before installing and requires signed certificate timestamps ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([d1a3662](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d1a3662a0ad54fdef5feda0fdc8547d3b7d0dcf4))
* **desktop:** updater re-hashes the download before installing and requires signed certificate timestamps ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([88bc049](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/88bc0498024a605bf27e31a892556dc776113e4c))
* **desktop:** updater refuses archive links and special files ([#203](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/203)) ([9965f16](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9965f164d18714300751c563f7dd76fb23e78e29))
* **infra:** build the glibc-floor check binary with -buildvcs=false ([9c7dcbd](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9c7dcbd09d7f483610093e7d4fe6513a57823955))
* **infra:** draft releases until signed and build Linux for old glibc ([#186](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/186), [#187](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/187)) ([bad23a8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/bad23a8796dde5ed78dc35fd502542fdd6a797a8))
* **infra:** draft-until-signed releases and an old-glibc Linux build ([#186](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/186), [#187](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/187)) ([f292847](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f29284725199b328f85780b7423cb655adac39aa))
* **infra:** run the glibc symbol check under bash, not dash ([3fb471d](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3fb471de211e21f4967e20103f99dab0fe9c22fd))
* **infra:** the container jobs need a native C compiler, pkg-config and glib development files ([3f8a98b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3f8a98b4d8642f4eaf352bdac4fb293f8fb664b5))

## [0.2.3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.2.2...v0.2.3) (2026-12-05)


### Bug Fixes

* **desktop:** neutralise feed text for Windows toasts and clear a rem… ([49e3ff6](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/49e3ff6e9bbf200f7944cba77c9cef56ba5a931f))
* **desktop:** neutralise feed text for Windows toasts and clear a removed only webhook ([#184](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/184), [#185](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/185)) ([3f9f583](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3f9f583c76d6d73a2d8b3b8c0835b0ebe7fdd9fa))

## [0.2.2](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.2.1...v0.2.2) (2026-12-04)


### Features

* **desktop:** add apprise_catalog, a provider-agnostic service model ([6d27137](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/6d2713759b612ce51cc685611735a6416f14b427))
* **desktop:** generate the Apprise webhook form from the catalog ([9b795a7](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9b795a71b0dc4174701a57b8a5fd0e4551f4247f))
* **desktop:** send webhooks through apprise-go ([6520669](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/6520669a913cc50c467f9accc87e8ce2d2e9064b))
* **desktop:** send webhooks through apprise-go with a dynamic service picker ([9cd28b9](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9cd28b9430c196b378df4d5dfb01cbb72348d0d9))


### Bug Fixes

* **desktop:** satisfy lint and tolerate CRLF in the snapshot layout test ([c5f2cad](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/c5f2cad21d55508a0360a71e9252931339c3f1f8))

## [0.2.1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.2.0...v0.2.1) (2026-12-04)


### Documentation

* **release:** note that v0.2.0 was never published ([#176](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/176)) ([d035b04](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d035b0400dcbada2af69da1a10b9a8c3deb6fb93))

## [0.2.0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.1.11...v0.2.0) (2026-12-04)


### Features

* **desktop:** warn when feed credentials would be sent over plain http ([#90](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/90)) ([#153](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/153)) ([70766fb](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/70766fbdf59e6eef216561e1ebfc4bfa724708af))


### Bug Fixes

* **calendar:** emit overrides moved into the expansion window ([#98](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/98)) ([#137](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/137)) ([9b4b419](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9b4b4191a9ddceb438f717db599d738bcf346714))
* **config:** copy a .env in a read-only folder to the settings dir ([#112](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/112)) ([#142](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/142)) ([3538f6c](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3538f6c15496002e64cf6217f8b46681c47c7fc0))
* **desktop:** allow commas in webhook header values ([#92](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/92)) ([#134](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/134)) ([ae7255f](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ae7255f5879df2a8c3518b9e8ed46ff82ac6fdb3))
* **desktop:** ask before closing Settings with unsaved invalid edits ([#115](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/115)) ([#146](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/146)) ([ba06b7a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ba06b7ac012bfe5bb88eb1eff4af0b2f40580a40))
* **desktop:** carry the Timezone setting explicitly instead of reassigning time.Local ([#84](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/84)) ([#127](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/127)) ([fb8e355](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/fb8e35541561f1f49c9d0d2220c35ae3c302d987))
* **desktop:** drop autosaves older than the one already written ([#114](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/114)) ([#145](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/145)) ([a398a43](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/a398a4304ae6ea8dc2c906d2ddf43117a7a9da6f))
* **desktop:** escape LaunchAgent plist and check close errors ([#96](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/96)) ([#135](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/135)) ([3effa75](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3effa750830ee90dfa631d1a0c7f6ce1f7ac6465))
* **desktop:** migrate legacy .env via the app, not the installer's %APPDATA% ([#143](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/143)) ([#149](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/149)) ([d1086e0](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d1086e0212491a6217db517b76f215afa3ec19a4))
* **desktop:** refuse non-settings imports and make import undoable ([#94](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/94)) ([#125](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/125)) ([1197054](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1197054f5a27b75bff4d308c466bf36812c5f1e3))
* **desktop:** remove install-folder .env on Windows uninstall ([#150](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/150)) ([#152](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/152)) ([dbda9cd](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/dbda9cda733faf8e818466ec267edd5199111cab))
* **desktop:** repoint the start-at-login entry when the app moves ([#97](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/97)) ([#136](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/136)) ([299cb47](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/299cb4798f58c551a35116444b11b568d5832d03))
* **desktop:** require a host in webhook URLs ([#107](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/107)) ([#140](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/140)) ([cfbbc41](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/cfbbc41e3e96d34afd29d7c6fef7d198b269e261))
* **desktop:** retry webhook sends on network errors ([#85](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/85)) ([#128](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/128)) ([c8c9d94](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/c8c9d94d390eeca7161978adcb639965ad1d0f29))
* **desktop:** rotate ymm.log while the app is running ([#87](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/87)) ([#133](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/133)) ([21608a5](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/21608a5d2736b0eb6de2a145dd727251d45bf56e))
* **desktop:** show start-up failures in a window instead of exiting silently ([#116](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/116)) ([#147](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/147)) ([59903e6](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/59903e6e101db0b171d2317f6403ab60e2e7417a))
* **headless:** load ymmd settings via systemd EnvironmentFile ([#95](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/95)) ([#126](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/126)) ([40f7b70](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/40f7b702e0f37c50176d2caf59e2e1f8df2097c3))
* **installer:** ask to quit a running ymm before replacing it ([#113](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/113)) ([#144](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/144)) ([64fad32](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/64fad32e0e02faaa783ce5db567abc42b1a40e06))
* **settings:** explain rejected custom reminder minutes ([#86](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/86)) ([#151](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/151)) ([aa4b0fe](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/aa4b0fe84413d7aec92eba55108347efabf219d0))
* **settings:** make exported settings files owner-only ([#100](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/100)) ([#155](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/155)) ([ffe5e6e](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ffe5e6e7dbe902123968296075d6dd219e9be668))
* **updater:** remove the downloaded update after it is installed ([#101](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/101)) ([#139](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/139)) ([3005f31](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3005f310b801b91d80cb112255ef6ae049b09288))
* **worker:** cap calendar feeds at 10 MB ([#99](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/99)) ([#138](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/138)) ([ac5e0a7](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ac5e0a7c335e09ab6f94bae4c2a6986c8dfebb28))
* **worker:** fetch webcal:// and webcals:// feeds over https ([#106](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/106)) ([#123](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/123)) ([762393e](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/762393e0a175e2803a0fb9a781452f773621864c))


### Performance Improvements

* **desktop:** expand recurrences only within the engine's window ([#91](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/91)) ([#154](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/154)) ([7837a8b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/7837a8bf984741e0e7e3da3d96208a1108c75f34))

## [0.1.11](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.1.10...v0.1.11) (2026-12-03)


### Features

* **reminders:** announce clashing meetings together and skip declined ones ([#81](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/81)) ([16834d5](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/16834d5f6c3f8cfa1699140189f50635646a18eb))
* **reminders:** remind about invitations you have not accepted, with an option to remind only for accepted meetings ([#76](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/76)) ([8ce406b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/8ce406b437e9fa6917d66c4ea9b1c2a98fdd0922))
* **settings:** About pane with in-app update download and install ([#80](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/80)) ([dbb2e5f](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/dbb2e5fa34d955781a707d63a6e51e6cb282c692))


### Bug Fixes

* **ui:** fix UI lag on Windows ([#76](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/76)) ([8ce406b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/8ce406b437e9fa6917d66c4ea9b1c2a98fdd0922))
* remove zero-width space from macOS app and Windows install names ([#78](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/78)) ([a0ec0d4](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/a0ec0d44e2303d1a0eb9ec686106ddb393ca30b5))
* **updater:** refuse rooted symlinks on Windows and fix Windows tests ([d7a58d5](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d7a58d5338f02dc9fbcfcf089b4e594fb7ceec31))

## [0.1.10](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.1.9...v0.1.10) (2026-12-03)


### Features

* **headless:** ymmd headless service with Docker image and health endpoint ([#72](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/72)) ([a5d4600](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/a5d46005b220e6a3387bde8e65843cfe81139bc9)), closes [#48](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/48)

## [0.1.9](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.1.8...v0.1.9) (2026-12-03)


### Features

* **settings:** sidebar settings window with autosave and inline undo ([#68](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/68)) ([e1b0a82](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e1b0a8281793fc0ace70e39fe3c06937c5a59d71))

## [0.1.8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.1.7...v0.1.8) (2026-12-03)


### Features

* **hosted:** Cloudflare Worker that sends reminders with no install ([#69](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/69)) ([00b3ac1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/00b3ac1cc7e37a23e34784068746811294aec9c3)), closes [#49](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/49)

## [0.1.7](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.1.6...v0.1.7) (2026-12-03)


### Features

* **tray:** popover with next meeting, agenda, pause and mute ([#66](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/66)) ([76bf869](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/76bf869ba1d28edfdde69e9792e826f17890b0e2))

## [0.1.6](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.1.5...v0.1.6) (2026-12-03)


### Features

* **engine:** public refresh and conflict partner for the UI ([#64](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/64)) ([5e8a416](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5e8a41654610e2a3a37c188b926ec9d260432a31))

## [0.1.5](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.1.4...v0.1.5) (2026-12-03)


### Features

* **ui:** design system foundation (theme, fonts, icons, widgets) ([#62](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/62)) ([7141158](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/714115805e0552e51d7146c03fdd8d96c6c0099c))

## [0.1.4](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.1.3...v0.1.4) (2026-12-03)


### Features

* **engine:** change alerts for added, moved and cancelled meetings ([#59](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/59)) ([dfd536a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/dfd536a1cd9ac45731dab0b1e88576b03ff567d9)), closes [#47](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/47)

## [0.1.3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.1.2...v0.1.3) (2026-12-03)


### Features

* **calendar:** free/busy-only feed support ([#56](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/56)) ([d93348a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d93348a12fdb37639c3833a33c3cae085b21bc92)), closes [#46](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/46)

## [0.1.2](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.1.1...v0.1.2) (2026-12-03)


### Features

* **engine:** per-calendar mute ([ce92495](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/ce92495b5e4e72bc2546979882a42a37a743db6a)), closes [#42](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/42)
* **engine:** timed pause with persisted pause-until ([d9a6b28](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/d9a6b28c670e5b0597752dc7128904f186530d9b)), closes [#41](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/41)

## [0.1.1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/compare/v0.1.0-rc1...v0.1.1) (2026-12-02)


### Features

* description URL extraction, conflict detection, snooze, daily agenda, autostart, auto-update ([6ae75c1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/6ae75c1ea48f11487dd33b79e302616e58548b61))
* Epics 5+6 — Fyne tray app and settings window ([60882dd](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/60882dda1133376acdd8dc6a7f85ce0bf8f3a39a))
* flat-UI calendar icon, alerted tray state, OS-native toast wiring ([93e7494](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/93e7494dbdb86b4c868f7736fa8f8cc5b9c22e79))
* iCal auth ([#8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/8)) + comprehensive test suite (90%+ coverage) ([1740440](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1740440954bd31eebf66a3c50e5e08063047d273))
* initial Go desktop app foundation (Epics 1-4, P0) ([0e618d1](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/0e618d1c6e9fe706a4d0c60fcc058f241ea0fbaf))
* package releases as .deb/.rpm, macOS .app, and Windows installer ([#3](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/3) [#9](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/9) [#11](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/issues/11)) ([0040e8e](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/0040e8e929cb98f35213bf8759701c336a47aff6))
* persist snooze, next-meeting header, quick-join click, fix goreleaser deprecation ([c3d53d9](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/c3d53d9fac5f907b804b57612e64fa6a0531b1eb))
* semver releases with GoReleaser and GHCR Docker publish ([f76a1a9](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f76a1a9776c1392cd99bfa01183d6a8e3d7c07e8))
* **ui:** simplify settings with progressive disclosure and named calendar scopes ([980af86](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/980af8684ee440904e40f4cd36dad020f4cd7be4))
* **webhook:** add ntfy.sh format support ([f47a961](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f47a961b9c91f0ec423e6b352d1dc367d569bbe0))


### Bug Fixes

* **calendar:** stop reminders firing early and out of order ([0f8cd5b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/0f8cd5be5b0a71689eae38469161124e6e7413ce))
* **config:** accept the ntfy webhook format ([481f57e](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/481f57efe1362fb280bb37b96518373be5889ba0))
* declare tray_mgr before notify_fn closure to resolve undefined reference ([41c5da8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/41c5da8efdeceba80078ea928992be745eb788c6))
* **engine:** keep reminding when one calendar feed fails ([9f34efa](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/9f34efad714eb994ec4c8b0547a827404bf44bde))
* **engine:** make Stop a no-op on a never-started engine ([8be936f](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/8be936fc6228ccfc5236e262499f8d1423f6c424))
* guard reminder notifications against SendNotification panics ([cc1b6f6](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/cc1b6f631113c527ce62be12a2096a5c7aa0accd))
* reminders, settings-save hang, Windows startup, and CI ([a09e362](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/a09e3627bb40c5376d6c79c5c6053f41f08f4750))
* replace undefined theme.EditIcon with theme.DocumentCreateIcon ([3618e91](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/3618e918237329435c4081001ac195981da36272))
* resolve cross-platform test failures and lint errors ([e525d06](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/e525d0608e4df1dc41729eb9f8e2108f5a308bc6))
* **singleinstance:** keep the Unix lock file out of shared temp dirs ([15ba9db](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/15ba9dbd6802ca370fcba0f67fcaebfc519b8c7d))
* state the real time remaining in reminder messages ([c9e3f2a](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/c9e3f2a00226748afab5562fb06afb5387081b4e))
* suppress errcheck lint on fmt.Sscanf and add mingw for Windows cross-build ([1baa993](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/1baa9935af33a3574a5bfb40cd9e9dc59729bbd0))
* suppress Windows console window and guard notification crash ([5be8a36](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5be8a3672bb46921e328cfc8ffdb3885d39a0cc2))
* **tray:** make Pause alerts work and follow the engine across saves ([5f5396b](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/5f5396b3fc862dc10e69f77c15cdbeb8f5cc453d))
* **tray:** match reminder countdowns and show a paused icon ([8e63571](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/8e63571a6edd630f263bac65955d546a165e571b))
* **tray:** truncate meeting names without splitting characters ([c89fd66](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/c89fd66ada61eb0823cc55cda176496b0512e60d))
* **ui:** update dialogs and tray from the UI thread ([45577eb](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/45577eb537f0598e6823d07da27dabf1c9291c1f))
* **ui:** validate settings before saving ([43a7cb2](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/43a7cb2050e3318ac7fb1296fadcbd835a5f6002))
* **updater:** only offer strictly newer versions ([f7076b8](https://github.com/dirtybirthdaycake/youre-missing-a-meeting/commit/f7076b8b35d64477718ba20572fed077143ae2b6))
