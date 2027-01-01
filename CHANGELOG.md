# Changelog

## [4.0.0](https://github.com/woodleighschool/woodgate/compare/v3.0.2...v4.0.0) (2027-01-01)


### ⚠ BREAKING CHANGES

* **api:** adopt Goodies auth v3, Entra sync and listing

### Bug Fixes

* **api:** keep database and server diagnostics out of error responses ([29f3028](https://github.com/woodleighschool/woodgate/commit/29f3028801e19f67990c51a7024247f8faef004c))
* **auth:** prevent duplicate sign-ins and show errors inline ([96650fb](https://github.com/woodleighschool/woodgate/commit/96650fb64357987f4a257192c05918b9d0f0d568))
* **checkin:** cancel discarded uploads and reclaim unused location images ([177187e](https://github.com/woodleighschool/woodgate/commit/177187e737e3ed0d3ddf28feb49a2e41dbc376ce))
* **go:** update module github.com/coder/websocket (v1.8.16 → v1.8.17) ([#780](https://github.com/woodleighschool/woodgate/issues/780)) ([7989fe1](https://github.com/woodleighschool/woodgate/commit/7989fe1ecc47b72a939d13660d852a49400b3d7f))
* **go:** update module github.com/gabriel-vasile/mimetype (v1.4.16 → v1.4.17) ([#783](https://github.com/woodleighschool/woodgate/issues/783)) ([ba86d71](https://github.com/woodleighschool/woodgate/commit/ba86d714a771cb6b491fca9b0c8a89972c3d2a1f))
* **go:** update module github.com/jackc/pgx/v5 (v5.13.0 → v5.14.0) ([#812](https://github.com/woodleighschool/woodgate/issues/812)) ([6d13500](https://github.com/woodleighschool/woodgate/commit/6d135008672f262ef1c18024e43493ddfa5d3231))
* **go:** update module github.com/jackc/pgx/v5 (v5.14.0 → v5.14.1) ([#817](https://github.com/woodleighschool/woodgate/issues/817)) ([1d6c55e](https://github.com/woodleighschool/woodgate/commit/1d6c55e1c50f7788e553bea52e2859736a3bd8c7))
* **go:** update module github.com/microsoftgraph/msgraph-sdk-go (v1.108.0 → v1.109.0) ([#762](https://github.com/woodleighschool/woodgate/issues/762)) ([fae516f](https://github.com/woodleighschool/woodgate/commit/fae516f14709bdb06bb7bf1c66d148b0b39f06f0))
* **go:** update module github.com/woodleighschool/goodies/auth (v1.2.0 → v1.2.1) ([#766](https://github.com/woodleighschool/woodgate/issues/766)) ([aa759c0](https://github.com/woodleighschool/woodgate/commit/aa759c06bcb8a1c389c40ea5b9990d05f553a502))
* **go:** update module github.com/woodleighschool/goodies/bloby (v1.4.2 → v1.4.3) ([#767](https://github.com/woodleighschool/woodgate/issues/767)) ([497fb9c](https://github.com/woodleighschool/woodgate/commit/497fb9c8edbf17d378ea3cfb966074bc57f5cc43))
* **go:** update module github.com/woodleighschool/goodies/bloby (v1.4.3 → v1.4.4) ([#805](https://github.com/woodleighschool/woodgate/issues/805)) ([c9c23d7](https://github.com/woodleighschool/woodgate/commit/c9c23d7bb9a947802d10bc97ed73afe42ffdad61))
* **go:** update module github.com/woodleighschool/goodies/bloby (v1.4.4 → v1.4.5) ([#813](https://github.com/woodleighschool/woodgate/issues/813)) ([4d4c543](https://github.com/woodleighschool/woodgate/commit/4d4c54308a8e5c77bd566ca96f0af1f45e4851e7))
* **go:** update module github.com/woodleighschool/goodies/pglock (v0.1.2 → v0.1.3) ([#768](https://github.com/woodleighschool/woodgate/issues/768)) ([82ccaac](https://github.com/woodleighschool/woodgate/commit/82ccaac65a8e9050b9e10f4cf37559de9c527c7b))
* **go:** update module github.com/woodleighschool/goodies/pglock (v0.1.3 → v0.1.4) ([#814](https://github.com/woodleighschool/woodgate/issues/814)) ([3404e09](https://github.com/woodleighschool/woodgate/commit/3404e09ecd90f519d1c88ac51da52a48d0058027))
* **go:** update river monorepo (v0.51.2 → v0.51.3) ([#775](https://github.com/woodleighschool/woodgate/issues/775)) ([7d37836](https://github.com/woodleighschool/woodgate/commit/7d3783623f29639b5e44793b1a1c34554627f8e7))
* **lefthook:** format top-level web files ([21c16b7](https://github.com/woodleighschool/woodgate/commit/21c16b76310ec39d9d557c645b41db1a33fc32fd))
* **npm:** update dependency @base-ui/react (1.9.0 → 1.10.0) ([#784](https://github.com/woodleighschool/woodgate/issues/784)) ([4b984ee](https://github.com/woodleighschool/woodgate/commit/4b984eeb6d35f7c6b47c01523ccee8ba6c6f412d))
* **npm:** update dependency @tanstack/react-table (9.3.1 → 9.3.3) ([#788](https://github.com/woodleighschool/woodgate/issues/788)) ([e49ccf7](https://github.com/woodleighschool/woodgate/commit/e49ccf7b87cdfe9ba4f142f8a1c584a5b13f318f))
* **npm:** update dependency @tanstack/react-table (9.3.3 → 9.3.4) ([#793](https://github.com/woodleighschool/woodgate/issues/793)) ([70ed9ce](https://github.com/woodleighschool/woodgate/commit/70ed9ced96c553d659b651c062621bf440c88b1f))
* **npm:** update dependency @tanstack/react-table (9.3.4 → 9.3.5) ([#795](https://github.com/woodleighschool/woodgate/issues/795)) ([9222fff](https://github.com/woodleighschool/woodgate/commit/9222fff4789ccd1a8cbc959854f2bc15f962e6a4))
* **npm:** update dependency @tanstack/react-table (9.3.5 → 9.3.6) ([#797](https://github.com/woodleighschool/woodgate/issues/797)) ([f3e15ab](https://github.com/woodleighschool/woodgate/commit/f3e15aba11a17a465ce448408080d2fed7d38d1d))
* **npm:** update dependency @tanstack/react-table (9.3.6 → 9.3.7) ([#800](https://github.com/woodleighschool/woodgate/issues/800)) ([cce5b6d](https://github.com/woodleighschool/woodgate/commit/cce5b6de67b708abab5ecf6cc8a7546a61b78e2a))
* **npm:** update dependency @tanstack/react-table (9.3.7 → 9.3.8) ([#806](https://github.com/woodleighschool/woodgate/issues/806)) ([b781b5c](https://github.com/woodleighschool/woodgate/commit/b781b5ce690e64d64e4d18e0d5dec7ef45beaa91))
* **npm:** update dependency @woodleighschool/bloby-client (1.3.2 → 1.3.3) ([#764](https://github.com/woodleighschool/woodgate/issues/764)) ([ae4d918](https://github.com/woodleighschool/woodgate/commit/ae4d91822b2adca517601374d590f0355ac1e2b3))
* **npm:** update dependency @woodleighschool/bloby-client (1.3.3 → 1.3.4) ([#807](https://github.com/woodleighschool/woodgate/issues/807)) ([6bc229e](https://github.com/woodleighschool/woodgate/commit/6bc229ea9ec6f7d7052a4bdcff8a17d2a20bc816))
* **npm:** update dependency @woodleighschool/bloby-client (1.3.4 → 1.3.5) ([#815](https://github.com/woodleighschool/woodgate/issues/815)) ([b9b22d6](https://github.com/woodleighschool/woodgate/commit/b9b22d6e19fc6e597c20d3e1452dfe5df7673077))
* **npm:** update dependency lucide-react (1.93.0 → 1.94.0) ([#773](https://github.com/woodleighschool/woodgate/issues/773)) ([6e78bc3](https://github.com/woodleighschool/woodgate/commit/6e78bc3965bb10bcc25ec16aa3b45c4e46f6170a))
* **npm:** update dependency lucide-react (1.94.0 → 1.95.0) ([#796](https://github.com/woodleighschool/woodgate/issues/796)) ([c0ae7ea](https://github.com/woodleighschool/woodgate/commit/c0ae7ea44f8b1e7f9f22dd1bf8e809c62eb1df9f))
* **npm:** update dependency lucide-react (1.95.0 → 1.96.0) ([#801](https://github.com/woodleighschool/woodgate/issues/801)) ([f376cf4](https://github.com/woodleighschool/woodgate/commit/f376cf45603231d66338b25874563d5cc6d3e33f))
* **npm:** update dependency lucide-react (1.96.0 → 1.97.0) ([#827](https://github.com/woodleighschool/woodgate/issues/827)) ([f69ea3a](https://github.com/woodleighschool/woodgate/commit/f69ea3a4670171473e04d5ceb7549daaf1b82af7))
* **npm:** update dependency lucide-react (1.97.0 → 1.98.0) ([#832](https://github.com/woodleighschool/woodgate/issues/832)) ([250c613](https://github.com/woodleighschool/woodgate/commit/250c613c58603c5a60a6b13eedcee49bec42ae03))
* **npm:** update tanstack-query monorepo (5.108.10 → 5.109.0) ([#820](https://github.com/woodleighschool/woodgate/issues/820)) ([262888a](https://github.com/woodleighschool/woodgate/commit/262888a6167fbe06d8cbcec89e1313c330b21b04))
* **npm:** update tanstack-query monorepo (5.108.7 → 5.108.8) ([#770](https://github.com/woodleighschool/woodgate/issues/770)) ([fcf0ef2](https://github.com/woodleighschool/woodgate/commit/fcf0ef24b0c4a03fe0971fad7f3114ab7716f5b6))
* **npm:** update tanstack-query monorepo (5.108.8 → 5.108.9) ([#786](https://github.com/woodleighschool/woodgate/issues/786)) ([afb97a2](https://github.com/woodleighschool/woodgate/commit/afb97a2bf517fa63cd8fdf209b365d40cf596621))
* **npm:** update tanstack-query monorepo (5.108.9 → 5.108.10) ([#808](https://github.com/woodleighschool/woodgate/issues/808)) ([b3b86d3](https://github.com/woodleighschool/woodgate/commit/b3b86d397251de8e5e09d02f17359c8c477865d1))
* **npm:** update tanstack-router monorepo ([#802](https://github.com/woodleighschool/woodgate/issues/802)) ([5a08ba3](https://github.com/woodleighschool/woodgate/commit/5a08ba35d243f845b691d8d8d5d7855afe539bd2))
* **npm:** update tanstack-router monorepo ([#803](https://github.com/woodleighschool/woodgate/issues/803)) ([c180a11](https://github.com/woodleighschool/woodgate/commit/c180a1124a64872745eaf15eca436cee27e53a21))
* **vscode:** resolve type-aware Oxlint from the repository root ([d3ea213](https://github.com/woodleighschool/woodgate/commit/d3ea2135cabfd04d984bd92db248d6adcc8ffcab))
* **web:** align sortable headers, compact rows and label filters ([b274286](https://github.com/woodleighschool/woodgate/commit/b274286c89b18adadc53b0e5e4a7da1465d7752d))
* **web:** escape spreadsheet formulas in check-in exports ([5e39bc5](https://github.com/woodleighschool/woodgate/commit/5e39bc53fe20ff08e56ad5756223361521e891ff))
* **web:** preserve table errors and derive pagination from row counts ([826aa8b](https://github.com/woodleighschool/woodgate/commit/826aa8bc7242e8db1e8f93607dd39b0c3f9a3df6))
* **web:** show toasts above sheets and skip Zod's eval probe ([99dca80](https://github.com/woodleighschool/woodgate/commit/99dca80634894f26eab6999b7f0e758da7f41851))


### Performance Improvements

* **directory:** reconcile group, role and location assignments in sets ([a6f1278](https://github.com/woodleighschool/woodgate/commit/a6f12783386d429dd99b5a258985908dca371e2c))
* **station:** load device identity and location settings directly ([2c76d47](https://github.com/woodleighschool/woodgate/commit/2c76d470fb3302ed41af0b248edd9f366a648422))


### Code Refactoring

* **api:** adopt Goodies auth v3, Entra sync and listing ([e106778](https://github.com/woodleighschool/woodgate/commit/e1067781cdc9673a62c74e402e35df93429007cc))

## [3.0.2](https://github.com/woodleighschool/woodgate/compare/v3.0.1...v3.0.2) (2026-12-17)


### Bug Fixes

* **directory:** preserve disabled Entra members ([8ca2787](https://github.com/woodleighschool/woodgate/commit/8ca278784851c81848cecdbca86ffa0b4c51c434))
* **go:** update golang.org/x/net to v0.65.0 for GO-2026-7051 ([299d557](https://github.com/woodleighschool/woodgate/commit/299d557aa0c6c86f408cf0f344b807b9de3db746))
* **go:** update goodies/auth to v1.2.0 ([9af02e5](https://github.com/woodleighschool/woodgate/commit/9af02e5d1eca7653ae56ac718d1ae04e0e63a272))
* **go:** update module github.com/alexedwards/scs/pgxstore (209de6e → ed2e923) ([#624](https://github.com/woodleighschool/woodgate/issues/624)) ([a01dafa](https://github.com/woodleighschool/woodgate/commit/a01dafa524f4e653388bad01821956e9e6f329b5))
* **go:** update module github.com/coder/websocket (v1.8.15 → v1.8.16) ([#718](https://github.com/woodleighschool/woodgate/issues/718)) ([6ee1384](https://github.com/woodleighschool/woodgate/commit/6ee1384475211617c26ccc614812a80e4a9773e1))
* **go:** update module github.com/danielgtaylor/huma/v2 (v2.40.0 → v2.41.0) ([#616](https://github.com/woodleighschool/woodgate/issues/616)) ([67ac058](https://github.com/woodleighschool/woodgate/commit/67ac0587a8d4b8e68d155a4207293c891eaf4449))
* **go:** update module github.com/jackc/pgx/v5 (v5.12.0 → v5.13.0) ([#586](https://github.com/woodleighschool/woodgate/issues/586)) ([74a61f4](https://github.com/woodleighschool/woodgate/commit/74a61f45c1a3a5487c434f9dbec58720accde023))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.12.1 → v1.12.2) ([#614](https://github.com/woodleighschool/woodgate/issues/614)) ([5246e97](https://github.com/woodleighschool/woodgate/commit/5246e973e80219fd76964158e165bfe772507c19))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.12.2 → v1.12.3) ([#672](https://github.com/woodleighschool/woodgate/issues/672)) ([35228db](https://github.com/woodleighschool/woodgate/commit/35228db7d13b2a092aa55abf2d337b6c968321dc))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.12.3 → v1.12.4) ([#728](https://github.com/woodleighschool/woodgate/issues/728)) ([9aff77e](https://github.com/woodleighschool/woodgate/commit/9aff77e5d11685b6a7a515374183c6ab2ff61929))
* **go:** update module github.com/microsoftgraph/msgraph-sdk-go (v1.106.0 → v1.107.0) ([#633](https://github.com/woodleighschool/woodgate/issues/633)) ([782a696](https://github.com/woodleighschool/woodgate/commit/782a696f37cd540070870bfbc045f669c5904666))
* **go:** update module github.com/microsoftgraph/msgraph-sdk-go (v1.107.0 → v1.108.0) ([#699](https://github.com/woodleighschool/woodgate/issues/699)) ([501a525](https://github.com/woodleighschool/woodgate/commit/501a5259ea30cef9aefe7da08c432a6b8ddf0d30))
* **go:** update module github.com/pressly/goose/v3 (v3.29.0 → v3.30.0) ([#576](https://github.com/woodleighschool/woodgate/issues/576)) ([3939d8c](https://github.com/woodleighschool/woodgate/commit/3939d8c0822f69ebe4f6e235563a691b52c62f5b))
* **go:** update module github.com/pressly/goose/v3 (v3.30.0 → v3.30.1) ([#590](https://github.com/woodleighschool/woodgate/issues/590)) ([783d215](https://github.com/woodleighschool/woodgate/commit/783d2158b93ea5c30a2c49ccf5075c059a7d2389))
* **go:** update module github.com/pressly/goose/v3 (v3.30.1 → v3.30.2) ([#664](https://github.com/woodleighschool/woodgate/issues/664)) ([2113d42](https://github.com/woodleighschool/woodgate/commit/2113d42651ac0fe5227406c92810d6db425cebea))
* **go:** update module github.com/woodleighschool/goodies/bloby (v1.4.1 → v1.4.2) ([#581](https://github.com/woodleighschool/woodgate/issues/581)) ([30128f1](https://github.com/woodleighschool/woodgate/commit/30128f1356c750f0b045bdac66e9cdd8cecb0df8))
* **go:** update module github.com/woodleighschool/goodies/pglock (v0.1.1 → v0.1.2) ([#582](https://github.com/woodleighschool/woodgate/issues/582)) ([8dfcab5](https://github.com/woodleighschool/woodgate/commit/8dfcab52dd3c90ef2745cf803890941e7cb868cf))
* **npm:** update dependency @tanstack/react-form (1.33.5 → 1.33.6) ([#670](https://github.com/woodleighschool/woodgate/issues/670)) ([297d378](https://github.com/woodleighschool/woodgate/commit/297d378d55580f6100dfb37d2d6b067fc4936a94))
* **npm:** update dependency @tanstack/react-store (0.11.2 → 0.11.4) ([#638](https://github.com/woodleighschool/woodgate/issues/638)) ([ac8c6b3](https://github.com/woodleighschool/woodgate/commit/ac8c6b3e61869ead70cbd7128a4b962f95719b18))
* **npm:** update dependency @woodleighschool/bloby-client (1.3.1 → 1.3.2) ([#583](https://github.com/woodleighschool/woodgate/issues/583)) ([c4e5e2e](https://github.com/woodleighschool/woodgate/commit/c4e5e2e8f9dac4824d9f5934b7cd95b70d13c203))
* **npm:** update dependency lucide-react (1.71.0 → 1.72.0) ([#579](https://github.com/woodleighschool/woodgate/issues/579)) ([322e79a](https://github.com/woodleighschool/woodgate/commit/322e79a83f12de74c9bb0c912a61c40661e0adb0))
* **npm:** update dependency lucide-react (1.72.0 → 1.73.0) ([#598](https://github.com/woodleighschool/woodgate/issues/598)) ([58b44d0](https://github.com/woodleighschool/woodgate/commit/58b44d064d1896abf2d9e678be9cc589f6faaadf))
* **npm:** update dependency lucide-react (1.73.0 → 1.74.0) ([#609](https://github.com/woodleighschool/woodgate/issues/609)) ([9013c45](https://github.com/woodleighschool/woodgate/commit/9013c453436ebdee0ff8d14ecb351c144c3a85c7))
* **npm:** update dependency lucide-react (1.74.0 → 1.75.0) ([#617](https://github.com/woodleighschool/woodgate/issues/617)) ([a054a38](https://github.com/woodleighschool/woodgate/commit/a054a384faeb910bcd96e316e846794e3cf85e70))
* **npm:** update dependency lucide-react (1.75.0 → 1.76.0) ([#623](https://github.com/woodleighschool/woodgate/issues/623)) ([c9aa479](https://github.com/woodleighschool/woodgate/commit/c9aa4796f3d37adb93a63961450af423eef4a3e5))
* **npm:** update dependency lucide-react (1.76.0 → 1.77.0) ([#628](https://github.com/woodleighschool/woodgate/issues/628)) ([e238442](https://github.com/woodleighschool/woodgate/commit/e23844237e2f285ed7342c70b710a4cd18198a33))
* **npm:** update dependency lucide-react (1.77.0 → 1.78.0) ([#643](https://github.com/woodleighschool/woodgate/issues/643)) ([5df1888](https://github.com/woodleighschool/woodgate/commit/5df188818ca6500e165b60a87dd62baaa2ba5528))
* **npm:** update dependency lucide-react (1.78.0 → 1.79.0) ([#650](https://github.com/woodleighschool/woodgate/issues/650)) ([113ffd5](https://github.com/woodleighschool/woodgate/commit/113ffd59c32ee9b548c36031746cf9c3a1245523))
* **npm:** update dependency lucide-react (1.79.0 → 1.80.0) ([#660](https://github.com/woodleighschool/woodgate/issues/660)) ([abaeac0](https://github.com/woodleighschool/woodgate/commit/abaeac06439d4a90fc781fd0cf1f182ac4c22594))
* **npm:** update dependency lucide-react (1.80.0 → 1.81.0) ([#666](https://github.com/woodleighschool/woodgate/issues/666)) ([63b4c7f](https://github.com/woodleighschool/woodgate/commit/63b4c7f131be7b6a75894539ad214c0d5fff70ba))
* **npm:** update dependency lucide-react (1.81.0 → 1.82.0) ([#674](https://github.com/woodleighschool/woodgate/issues/674)) ([2d7bc13](https://github.com/woodleighschool/woodgate/commit/2d7bc13094b53bed431b0d5386cfbac373da2edb))
* **npm:** update dependency lucide-react (1.82.0 → 1.83.0) ([#679](https://github.com/woodleighschool/woodgate/issues/679)) ([589d3ba](https://github.com/woodleighschool/woodgate/commit/589d3ba901e8fb2d6b6f4182c667d28e63b00f49))
* **npm:** update dependency lucide-react (1.83.0 → 1.84.0) ([#685](https://github.com/woodleighschool/woodgate/issues/685)) ([08506fc](https://github.com/woodleighschool/woodgate/commit/08506fcd8eec92fd7cf98c1123427fcf62616089))
* **npm:** update dependency lucide-react (1.84.0 → 1.85.0) ([#693](https://github.com/woodleighschool/woodgate/issues/693)) ([0bb1612](https://github.com/woodleighschool/woodgate/commit/0bb1612a840c3c3823051beab46a8a6e5eb768b4))
* **npm:** update dependency lucide-react (1.85.0 → 1.86.0) ([#698](https://github.com/woodleighschool/woodgate/issues/698)) ([d451e9a](https://github.com/woodleighschool/woodgate/commit/d451e9a1150f60129f90dff1616aa2197519374d))
* **npm:** update dependency lucide-react (1.86.0 → 1.87.0) ([#701](https://github.com/woodleighschool/woodgate/issues/701)) ([8085f70](https://github.com/woodleighschool/woodgate/commit/8085f7026c60ae4dcb51bca7c57e355c8b1d23ee))
* **npm:** update dependency lucide-react (1.87.0 → 1.88.0) ([#710](https://github.com/woodleighschool/woodgate/issues/710)) ([6e07339](https://github.com/woodleighschool/woodgate/commit/6e073392869a12082b895d3702710a54cb9aa1e5))
* **npm:** update dependency lucide-react (1.88.0 → 1.89.0) ([#723](https://github.com/woodleighschool/woodgate/issues/723)) ([aeee955](https://github.com/woodleighschool/woodgate/commit/aeee955ffaba77eb641f32b07ec9e56deecf5441))
* **npm:** update dependency lucide-react (1.89.0 → 1.91.0) ([#742](https://github.com/woodleighschool/woodgate/issues/742)) ([c1be97d](https://github.com/woodleighschool/woodgate/commit/c1be97d69fac78bd0daa890ac4e4c90dca5f0ad6))
* **npm:** update dependency lucide-react (1.91.0 → 1.92.0) ([#756](https://github.com/woodleighschool/woodgate/issues/756)) ([6519431](https://github.com/woodleighschool/woodgate/commit/6519431d9dce08f9b63d07e4fd7bfc298c2b0969))
* **npm:** update dependency lucide-react (1.92.0 → 1.93.0) ([#760](https://github.com/woodleighschool/woodgate/issues/760)) ([8c33605](https://github.com/woodleighschool/woodgate/commit/8c3360539c856ac5aa2bad7fbd9e6de4e12f61dd))
* **npm:** update dependency papaparse (5.7.0 → 5.7.1) ([#584](https://github.com/woodleighschool/woodgate/issues/584)) ([8357493](https://github.com/woodleighschool/woodgate/commit/8357493fe2559b09c008ea78c917859c55acfd64))
* **npm:** update dependency papaparse (5.7.1 → 5.7.2) ([#743](https://github.com/woodleighschool/woodgate/issues/743)) ([ffcff2f](https://github.com/woodleighschool/woodgate/commit/ffcff2fbaed9974d2522d30b1d8b4774ed7c4de9))
* **npm:** update dependency react-day-picker (10.0.2 → 10.0.3) ([#744](https://github.com/woodleighschool/woodgate/issues/744)) ([5de559a](https://github.com/woodleighschool/woodgate/commit/5de559abdc3a61c8362042c5c9e9b4de13700723))
* **npm:** update tanstack-query monorepo (5.107.1 → 5.108.0) ([#613](https://github.com/woodleighschool/woodgate/issues/613)) ([bbaa064](https://github.com/woodleighschool/woodgate/commit/bbaa064b2fca94dae934a189de0b557ae7124424))
* **npm:** update tanstack-query monorepo (5.108.0 → 5.108.1) ([#626](https://github.com/woodleighschool/woodgate/issues/626)) ([1e5acad](https://github.com/woodleighschool/woodgate/commit/1e5acad90d374c46d013fbad2ee57f632189385e))
* **npm:** update tanstack-query monorepo (5.108.1 → 5.108.2) ([#629](https://github.com/woodleighschool/woodgate/issues/629)) ([9bfa4f5](https://github.com/woodleighschool/woodgate/commit/9bfa4f553b21ddc8b28c23353e65f020c6d098f8))
* **npm:** update tanstack-query monorepo (5.108.2 → 5.108.3) ([#640](https://github.com/woodleighschool/woodgate/issues/640)) ([e5b33c7](https://github.com/woodleighschool/woodgate/commit/e5b33c78126d3c1a4ce36ad0f728bdfd0e8ca38e))
* **npm:** update tanstack-query monorepo (5.108.3 → 5.108.4) ([#645](https://github.com/woodleighschool/woodgate/issues/645)) ([351ac44](https://github.com/woodleighschool/woodgate/commit/351ac4495d06eae182eb00314b46db2edd8e6f61))
* **npm:** update tanstack-query monorepo (5.108.4 → 5.108.5) ([#711](https://github.com/woodleighschool/woodgate/issues/711)) ([0053ec1](https://github.com/woodleighschool/woodgate/commit/0053ec120ee6db41f641487902790b70cbb35ddb))
* **npm:** update tanstack-query monorepo (5.108.5 → 5.108.6) ([#714](https://github.com/woodleighschool/woodgate/issues/714)) ([bcf2450](https://github.com/woodleighschool/woodgate/commit/bcf2450966861b8033f8818eafeb58830380d78b))
* **npm:** update tanstack-query monorepo (5.108.6 → 5.108.7) ([#725](https://github.com/woodleighschool/woodgate/issues/725)) ([39d57ce](https://github.com/woodleighschool/woodgate/commit/39d57ce253b77ab489376c7f65ef778e0aa847b5))
* **npm:** update tanstack-router monorepo ([#713](https://github.com/woodleighschool/woodgate/issues/713)) ([a8a03cd](https://github.com/woodleighschool/woodgate/commit/a8a03cd1db9a377eb2b8a04e9ee96e35f319bd8c))
* **web:** resolve the cross-spawn security update ([a9be7be](https://github.com/woodleighschool/woodgate/commit/a9be7be4780428c6de94b91e983984c77599b2b4))

## [3.0.1](https://github.com/woodleighschool/woodgate/compare/v3.0.0...v3.0.1) (2026-11-11)


### Bug Fixes

* **go:** update module github.com/caarlos0/env/v11 (v11.4.1 → v11.4.2) ([#532](https://github.com/woodleighschool/woodgate/issues/532)) ([45cc953](https://github.com/woodleighschool/woodgate/commit/45cc953ab417286a2bd27c8543af2e51bb46dbf8))
* **go:** update module github.com/go-playground/validator/v10 (v10.30.5 → v10.30.6) ([#526](https://github.com/woodleighschool/woodgate/issues/526)) ([68d6157](https://github.com/woodleighschool/woodgate/commit/68d6157ff0185b1b696a75be2677e39c65634b61))
* **go:** update module github.com/jackc/pgx/v5 (v5.11.0 → v5.12.0) ([#510](https://github.com/woodleighschool/woodgate/issues/510)) ([26f34ba](https://github.com/woodleighschool/woodgate/commit/26f34bae0666b90657b52c94d22a99bfc9094ef8))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.12.0 → v1.12.1) ([#554](https://github.com/woodleighschool/woodgate/issues/554)) ([e7f4c21](https://github.com/woodleighschool/woodgate/commit/e7f4c21405e5f050685fab46d3cc8f558df69616))
* **go:** update module github.com/microsoftgraph/msgraph-sdk-go (v1.105.0 → v1.106.0) ([#568](https://github.com/woodleighschool/woodgate/issues/568)) ([9bb58f2](https://github.com/woodleighschool/woodgate/commit/9bb58f246faf78871fef018c73afadbfbc4422b4))
* **go:** update module golang.org/x/term (v0.47.0 → v0.48.0) ([#569](https://github.com/woodleighschool/woodgate/issues/569)) ([4d1e0d8](https://github.com/woodleighschool/woodgate/commit/4d1e0d83104addcf452aa5c2275e76be5f0cccdd))
* **go:** update river monorepo (v0.50.0 → v0.51.0) ([#516](https://github.com/woodleighschool/woodgate/issues/516)) ([8fbd345](https://github.com/woodleighschool/woodgate/commit/8fbd3458db0d0b115327b4132a21fb067c77dd83))
* **go:** update river monorepo (v0.51.0 → v0.51.1) ([#547](https://github.com/woodleighschool/woodgate/issues/547)) ([284d710](https://github.com/woodleighschool/woodgate/commit/284d710fd85b0fb1ffdb50164c0b128c010a8be7))
* **go:** update river monorepo (v0.51.1 → v0.51.2) ([#566](https://github.com/woodleighschool/woodgate/issues/566)) ([1df6a20](https://github.com/woodleighschool/woodgate/commit/1df6a20c1a6df527535fd7ca965dc49475390d6c))
* **npm:** update dependency cn (0.5.1 → 0.5.1) ([#507](https://github.com/woodleighschool/woodgate/issues/507)) ([643da30](https://github.com/woodleighschool/woodgate/commit/643da30b9f0c11d7d1a8854c022a735dc59fdae5))
* **npm:** update dependency cn (0.5.1 → 0.5.2) ([#522](https://github.com/woodleighschool/woodgate/issues/522)) ([937d36e](https://github.com/woodleighschool/woodgate/commit/937d36ec9635f64ec6614366ca22cdb3d742d814))
* **npm:** update dependency lucide-react (1.65.0 → 1.64.0) ([#501](https://github.com/woodleighschool/woodgate/issues/501)) ([fc7ecd6](https://github.com/woodleighschool/woodgate/commit/fc7ecd6e5f38e44f76af213604fab2557ca2213f))
* **npm:** update dependency lucide-react (1.65.0 → 1.65.0) ([#508](https://github.com/woodleighschool/woodgate/issues/508)) ([60fd71d](https://github.com/woodleighschool/woodgate/commit/60fd71daaea2949a05b92adb7289d6d52bfd3975))
* **npm:** update dependency lucide-react (1.65.0 → 1.66.0) ([#511](https://github.com/woodleighschool/woodgate/issues/511)) ([6293ad3](https://github.com/woodleighschool/woodgate/commit/6293ad3c7ae5399e60c59ccffd321a9b8530f5cc))
* **npm:** update dependency lucide-react (1.66.0 → 1.67.0) ([#535](https://github.com/woodleighschool/woodgate/issues/535)) ([811e9c6](https://github.com/woodleighschool/woodgate/commit/811e9c686c2e90f96614f763a412f964fb0a2844))
* **npm:** update dependency lucide-react (1.69.0 → 1.69.0) ([#538](https://github.com/woodleighschool/woodgate/issues/538)) ([d62fe47](https://github.com/woodleighschool/woodgate/commit/d62fe4747167c00efc3ceb80173df47edbfb5b42))
* **npm:** update dependency lucide-react (1.69.0 → 1.70.0) ([#551](https://github.com/woodleighschool/woodgate/issues/551)) ([b0e5f36](https://github.com/woodleighschool/woodgate/commit/b0e5f362633b1fe0d8aa27ca88574d41e34239c4))
* **npm:** update dependency lucide-react (1.70.0 → 1.71.0) ([#572](https://github.com/woodleighschool/woodgate/issues/572)) ([fbe9bb1](https://github.com/woodleighschool/woodgate/commit/fbe9bb16024cb95ea84ebb587074d3d8736ad567))
* **npm:** update tanstack-query monorepo (5.105.0 → 5.105.1) ([#517](https://github.com/woodleighschool/woodgate/issues/517)) ([5eff785](https://github.com/woodleighschool/woodgate/commit/5eff785876f36776437b742bbd20ade6b725f552))
* **npm:** update tanstack-query monorepo (5.105.3 → 5.105.2) ([#527](https://github.com/woodleighschool/woodgate/issues/527)) ([c998963](https://github.com/woodleighschool/woodgate/commit/c998963b9fdba321aeaa258478898f045d394588))
* **npm:** update tanstack-query monorepo (5.105.3 → 5.105.3) ([#530](https://github.com/woodleighschool/woodgate/issues/530)) ([681d23d](https://github.com/woodleighschool/woodgate/commit/681d23dd57abad77bfbebc5590612c997872b112))
* **npm:** update tanstack-query monorepo (5.105.3 → 5.106.1) ([#543](https://github.com/woodleighschool/woodgate/issues/543)) ([e33fdb0](https://github.com/woodleighschool/woodgate/commit/e33fdb0c32805637998417157d6313ced6683b4a))
* **npm:** update tanstack-query monorepo (5.106.1 → 5.107.1) ([#556](https://github.com/woodleighschool/woodgate/issues/556)) ([5741f44](https://github.com/woodleighschool/woodgate/commit/5741f44cee63fd9ab5a67e5297147b4bf35e7bd5))

## [3.0.0](https://github.com/woodleighschool/woodgate/compare/v2.3.4...v3.0.0) (2026-10-29)


### ⚠ BREAKING CHANGES

* adopt Station pairing and companion protocol ([#138](https://github.com/woodleighschool/woodgate/issues/138))

### Features

* adopt Station pairing and companion protocol ([#138](https://github.com/woodleighschool/woodgate/issues/138)) ([b52d8c0](https://github.com/woodleighschool/woodgate/commit/b52d8c04adb436a5d97ce9ff2e14313f6755f56b))
* create check-ins from the web interface ([be35f5b](https://github.com/woodleighschool/woodgate/commit/be35f5b837fe5b6b0e569b8f7e6a13f2405707d8))
* edit check-in records ([58e1d86](https://github.com/woodleighschool/woodgate/commit/58e1d86bb4a6f0e61fb569ef54a43261ef4b3a34))


### Bug Fixes

* align resource form save behavior ([825eae1](https://github.com/woodleighschool/woodgate/commit/825eae1a06706778a363d91466b841ff43a57a39))
* clarify check-in person search ([9d8eab5](https://github.com/woodleighschool/woodgate/commit/9d8eab5d1ad73092b8ecec8631e0c884ce876a9e))
* **npm:** update dependency lucide-react (1.62.0 → 1.63.0) ([#486](https://github.com/woodleighschool/woodgate/issues/486)) ([0b748ac](https://github.com/woodleighschool/woodgate/commit/0b748ac38688671c7d78d219ffbf9a90caa9d97f))

## [2.3.4](https://github.com/woodleighschool/woodgate/compare/v2.3.3...v2.3.4) (2026-10-28)


### Bug Fixes

* **go:** update module github.com/danielgtaylor/huma/v2 (v2.39.1 → v2.40.0) ([#468](https://github.com/woodleighschool/woodgate/issues/468)) ([dc37a95](https://github.com/woodleighschool/woodgate/commit/dc37a9567fab6edc166df1476267d32e2edc6364))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.11.4 → v1.12.0) ([#479](https://github.com/woodleighschool/woodgate/issues/479)) ([788019b](https://github.com/woodleighschool/woodgate/commit/788019ba4fbc8b1a73d256103c5951f50959ee1c))
* **go:** update module github.com/microsoftgraph/msgraph-sdk-go (v1.104.0 → v1.105.0) ([#453](https://github.com/woodleighschool/woodgate/issues/453)) ([7b173cd](https://github.com/woodleighschool/woodgate/commit/7b173cdb7287c5324f8128d033e771f574e76201))
* **go:** update module github.com/woodleighschool/goodies/bloby (v1.4.0 → v1.4.1) ([#460](https://github.com/woodleighschool/woodgate/issues/460)) ([6c9ac00](https://github.com/woodleighschool/woodgate/commit/6c9ac002ce3d24898f965f392ddf18da6b88bd4c))
* **go:** update river monorepo (v0.49.0 → v0.50.0) ([#469](https://github.com/woodleighschool/woodgate/issues/469)) ([eb1e8ff](https://github.com/woodleighschool/woodgate/commit/eb1e8ff42843d01abeeab1a07063c26f48731c20))
* **npm:** update dependency @woodleighschool/bloby-client (1.3.0 → 1.3.1) ([#463](https://github.com/woodleighschool/woodgate/issues/463)) ([f859d20](https://github.com/woodleighschool/woodgate/commit/f859d206c89e22ad9eff94772cf0d678838d6bfd))
* **npm:** update dependency lucide-react (1.61.0 → 1.62.0) ([#478](https://github.com/woodleighschool/woodgate/issues/478)) ([bb9382b](https://github.com/woodleighschool/woodgate/commit/bb9382b3ea5ea0f9ad592c43d0ab5c6747539a29))
* **npm:** update dependency shadcn (4.22.1 → 4.22.2) ([#476](https://github.com/woodleighschool/woodgate/issues/476)) ([4444885](https://github.com/woodleighschool/woodgate/commit/4444885a00a4a50d1b9661f647f015d26dcdbbf9))
* **npm:** update dependency shadcn (4.22.2 → 4.23.0) ([#480](https://github.com/woodleighschool/woodgate/issues/480)) ([18d2324](https://github.com/woodleighschool/woodgate/commit/18d2324b66142c0782f2125d8074342e30b294a7))
* **npm:** update tanstack-query monorepo (5.104.5 → 5.105.0) ([#471](https://github.com/woodleighschool/woodgate/issues/471)) ([ee748fb](https://github.com/woodleighschool/woodgate/commit/ee748fbc7743ed0ae55a751cc983bdfa082c0681))
* **npm:** update tanstack-router monorepo ([#457](https://github.com/woodleighschool/woodgate/issues/457)) ([9be15bb](https://github.com/woodleighschool/woodgate/commit/9be15bba75cca573d082461351cf41e58fc49d10))

## [2.3.3](https://github.com/woodleighschool/woodgate/compare/v2.3.2...v2.3.3) (2026-10-22)


### Bug Fixes

* **go:** update module github.com/azure/azure-sdk-for-go/sdk/azidentity (v1.14.1 → v1.15.0) ([#397](https://github.com/woodleighschool/woodgate/issues/397)) ([5e4453a](https://github.com/woodleighschool/woodgate/commit/5e4453ad742a8d0e3504d70c2934f8444200308f))
* **go:** update module github.com/gabriel-vasile/mimetype (v1.4.15 → v1.4.16) ([#420](https://github.com/woodleighschool/woodgate/issues/420)) ([7d419c8](https://github.com/woodleighschool/woodgate/commit/7d419c84618c3e8e5bfbafafb9dfd2ee6d0515d5))
* **go:** update module github.com/go-chi/chi/v5 (v5.3.2 → v5.4.0) ([#380](https://github.com/woodleighschool/woodgate/issues/380)) ([3301da5](https://github.com/woodleighschool/woodgate/commit/3301da56a34b7003dfc5760086099a2576f7e545))
* **go:** update module github.com/go-chi/chi/v5 (v5.4.0 → v5.5.0) ([#395](https://github.com/woodleighschool/woodgate/issues/395)) ([fe14433](https://github.com/woodleighschool/woodgate/commit/fe144334f3b5d8b2275de0456c0da16d09e9ae43))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.11.1 → v1.11.2) ([#413](https://github.com/woodleighschool/woodgate/issues/413)) ([20cb2b4](https://github.com/woodleighschool/woodgate/commit/20cb2b4bff430e588606ab8ce2a862512048c323))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.11.2 → v1.11.3) ([#429](https://github.com/woodleighschool/woodgate/issues/429)) ([3b29dc2](https://github.com/woodleighschool/woodgate/commit/3b29dc2cfb75019ac05db22641cc313739c85ebc))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.11.3 → v1.11.4) ([#443](https://github.com/woodleighschool/woodgate/issues/443)) ([d679a41](https://github.com/woodleighschool/woodgate/commit/d679a41e2adda32de2e12cc505c98bc370580ba0))
* **go:** update module github.com/pressly/goose/v3 (v3.28.0 → v3.29.0) ([#378](https://github.com/woodleighschool/woodgate/issues/378)) ([44be1c8](https://github.com/woodleighschool/woodgate/commit/44be1c8007c1ba152dba3387d68f0bb1a76cd82e))
* **go:** update module golang.org/x/term (v0.46.0 → v0.47.0) ([#359](https://github.com/woodleighschool/woodgate/issues/359)) ([a485648](https://github.com/woodleighschool/woodgate/commit/a48564865c4409c9415df5454f4c7d24dff5a6ec))
* **npm:** update dependency @base-ui/react (1.8.0 → 1.9.0) ([#368](https://github.com/woodleighschool/woodgate/issues/368)) ([1b1c734](https://github.com/woodleighschool/woodgate/commit/1b1c7344f1e519909aba172429bd8af143744b0e))
* **npm:** update dependency @tanstack/react-table (9.2.8 → 9.3.1) ([#388](https://github.com/woodleighschool/woodgate/issues/388)) ([69bf7d6](https://github.com/woodleighschool/woodgate/commit/69bf7d6af10cd2afcf6318f40b070ca3e8f17580))
* **npm:** update dependency @woodleighschool/authz (1.2.0 → 1.2.1) ([#366](https://github.com/woodleighschool/woodgate/issues/366)) ([3229763](https://github.com/woodleighschool/woodgate/commit/3229763ee1a55078e03d3e9fa53b0ab6e482d0e1))
* **npm:** update dependency cn (0.4.0 → 0.5.0) ([#421](https://github.com/woodleighschool/woodgate/issues/421)) ([3ce4509](https://github.com/woodleighschool/woodgate/commit/3ce45091373f4a43ec1bb545e830919ea9f4711d))
* **npm:** update dependency lucide-react (1.53.0 → 1.54.0) ([#367](https://github.com/woodleighschool/woodgate/issues/367)) ([bb98cc1](https://github.com/woodleighschool/woodgate/commit/bb98cc17dc9f353e5ad34abd89902630c57668c9))
* **npm:** update dependency lucide-react (1.54.0 → 1.55.0) ([#374](https://github.com/woodleighschool/woodgate/issues/374)) ([54540b5](https://github.com/woodleighschool/woodgate/commit/54540b567f6b5adf78390cea0519fc1487b020a2))
* **npm:** update dependency lucide-react (1.55.0 → 1.56.0) ([#394](https://github.com/woodleighschool/woodgate/issues/394)) ([76ff1c5](https://github.com/woodleighschool/woodgate/commit/76ff1c5840e85106d535d7a37c73bbdd5ae9ca6e))
* **npm:** update dependency lucide-react (1.56.0 → 1.57.0) ([#402](https://github.com/woodleighschool/woodgate/issues/402)) ([6c313de](https://github.com/woodleighschool/woodgate/commit/6c313de3965ef5e35de0e193bbb56a2e269a063d))
* **npm:** update dependency lucide-react (1.57.0 → 1.58.0) ([#417](https://github.com/woodleighschool/woodgate/issues/417)) ([0056428](https://github.com/woodleighschool/woodgate/commit/0056428ff7e7322443606db1fb59171a812316be))
* **npm:** update dependency lucide-react (1.58.0 → 1.59.0) ([#425](https://github.com/woodleighschool/woodgate/issues/425)) ([22d66ba](https://github.com/woodleighschool/woodgate/commit/22d66bacb5c79e0014a4e451860ce39ec7ef74bf))
* **npm:** update dependency lucide-react (1.59.0 → 1.61.0) ([#440](https://github.com/woodleighschool/woodgate/issues/440)) ([07420ba](https://github.com/woodleighschool/woodgate/commit/07420ba47f4fe9669ec7649cfc8f483d47d59640))
* **npm:** update dependency shadcn (4.21.4 → 4.21.5) ([#404](https://github.com/woodleighschool/woodgate/issues/404)) ([f43f6a8](https://github.com/woodleighschool/woodgate/commit/f43f6a87187482dc6333f377eb726a1da3691abc))
* **npm:** update dependency shadcn (4.21.5 → 4.22.0) ([#422](https://github.com/woodleighschool/woodgate/issues/422)) ([aeee711](https://github.com/woodleighschool/woodgate/commit/aeee711a8ab6f61920ef80cc8911d3d27f599632))
* **npm:** update dependency shadcn (4.22.0 → 4.22.1) ([#430](https://github.com/woodleighschool/woodgate/issues/430)) ([55035f3](https://github.com/woodleighschool/woodgate/commit/55035f3662141d7a4aa3234524ea2953b8c1b32d))
* **npm:** update dependency zod (4.6.5 → 4.6.6) ([#381](https://github.com/woodleighschool/woodgate/issues/381)) ([92e2ac8](https://github.com/woodleighschool/woodgate/commit/92e2ac81924b0cf92201727c3a2c0a3253fbec5f))
* **npm:** update dependency zod (4.6.6 → 4.6.7) ([#387](https://github.com/woodleighschool/woodgate/issues/387)) ([d1a694f](https://github.com/woodleighschool/woodgate/commit/d1a694f422a850c91a376baadb43c370b97fd175))
* **npm:** update react runtime (19.3.0 → 19.3.1) ([#405](https://github.com/woodleighschool/woodgate/issues/405)) ([6b961e8](https://github.com/woodleighschool/woodgate/commit/6b961e8f09640e8ee020cebb16e721798dc0ec37))
* **npm:** update tanstack-query monorepo (5.104.1 → 5.104.2) ([#382](https://github.com/woodleighschool/woodgate/issues/382)) ([f2354d6](https://github.com/woodleighschool/woodgate/commit/f2354d6ee12fba842d149a29e5a60f485eb6a66c))
* **npm:** update tanstack-query monorepo (5.104.2 → 5.104.3) ([#409](https://github.com/woodleighschool/woodgate/issues/409)) ([d156baf](https://github.com/woodleighschool/woodgate/commit/d156baf982acb0295b59c7a7fe63834eaa916380))
* **npm:** update tanstack-query monorepo (5.104.3 → 5.104.4) ([#426](https://github.com/woodleighschool/woodgate/issues/426)) ([dae2f9e](https://github.com/woodleighschool/woodgate/commit/dae2f9e4d94f6fe1e73cbe28a596e3080e76da1e))
* **npm:** update tanstack-query monorepo (5.104.4 → 5.104.5) ([#437](https://github.com/woodleighschool/woodgate/issues/437)) ([5a36039](https://github.com/woodleighschool/woodgate/commit/5a360391d9d81658f2299f8ec667f8ded9f6d780))
* **npm:** update tanstack-router monorepo ([#375](https://github.com/woodleighschool/woodgate/issues/375)) ([c4f6261](https://github.com/woodleighschool/woodgate/commit/c4f6261e1268f3070321fb5f415f378bb9f97c41))
* **npm:** update tanstack-router monorepo ([#389](https://github.com/woodleighschool/woodgate/issues/389)) ([b6aaae9](https://github.com/woodleighschool/woodgate/commit/b6aaae9ac0d40a2f97df5fb394ef45a359fd4954))
* **npm:** update tanstack-router monorepo ([#423](https://github.com/woodleighschool/woodgate/issues/423)) ([9b710ef](https://github.com/woodleighschool/woodgate/commit/9b710ef9bbc36463261ea34926fac58138998a4c))

## [2.3.2](https://github.com/woodleighschool/woodgate/compare/v2.3.1...v2.3.2) (2026-10-09)


### Bug Fixes

* **npm:** update dependency @tanstack/react-table (9.2.6 → 9.2.8) ([#362](https://github.com/woodleighschool/woodgate/issues/362)) ([add8594](https://github.com/woodleighschool/woodgate/commit/add8594f7176dc324915cc020b2863484b8ba922))
* **npm:** update dependency lucide-react (1.52.0 → 1.53.0) ([#356](https://github.com/woodleighschool/woodgate/issues/356)) ([b974356](https://github.com/woodleighschool/woodgate/commit/b974356c820347e959730333a9f0f6b6fb98fd7a))
* **storage:** declare upload content ([e9ab9d7](https://github.com/woodleighschool/woodgate/commit/e9ab9d7b6695c31572e147b4d7a6aa32a26c8587))

## [2.3.1](https://github.com/woodleighschool/woodgate/compare/v2.3.0...v2.3.1) (2026-10-09)


### Bug Fixes

* **storage:** update bloby to v1.3.0 ([d762e4a](https://github.com/woodleighschool/woodgate/commit/d762e4a87f51280a0c00b461dfe69f2b99117a47))

## [2.3.0](https://github.com/woodleighschool/woodgate/compare/v2.2.0...v2.3.0) (2026-10-09)


### Features

* **go:** update river monorepo (v0.47.0 → v0.48.0) ([#298](https://github.com/woodleighschool/woodgate/issues/298)) ([3d9469a](https://github.com/woodleighschool/woodgate/commit/3d9469a64286c68db57d80fdad269d2cb3dc93f3))
* **npm:** update dependency @cloudflare/workers-types (5.20260928.1 → 5.20260929.1) ([#286](https://github.com/woodleighschool/woodgate/issues/286)) ([20dd23e](https://github.com/woodleighschool/woodgate/commit/20dd23e2eacae57179d5bacbe06e0d0763418db6))
* **npm:** update dependency @cloudflare/workers-types (5.20260929.1 → 5.20260930.1) ([#295](https://github.com/woodleighschool/woodgate/issues/295)) ([0fbcf2b](https://github.com/woodleighschool/woodgate/commit/0fbcf2b0528ad5eb73a4f3f380bbf5cbf6a04aef))
* **npm:** update dependency @cloudflare/workers-types (5.20260930.2 → 5.20261001.1) ([#306](https://github.com/woodleighschool/woodgate/issues/306)) ([67b4d51](https://github.com/woodleighschool/woodgate/commit/67b4d511050d045dea61ad7b29f0c9dd56a5c2b5))
* **npm:** update dependency @cloudflare/workers-types (5.20261001.1 → 5.20261002.1) ([#313](https://github.com/woodleighschool/woodgate/issues/313)) ([a5335ee](https://github.com/woodleighschool/woodgate/commit/a5335ee0bf9bee8e2c161597ef79bc9be14b7ae8))
* **npm:** update dependency lucide-react (1.48.0 → 1.49.0) ([#292](https://github.com/woodleighschool/woodgate/issues/292)) ([e62f6ed](https://github.com/woodleighschool/woodgate/commit/e62f6ed72be945257a5a23983469e3310127e673))
* **npm:** update dependency oxlint (1.85.0 → 1.86.0) ([#281](https://github.com/woodleighschool/woodgate/issues/281)) ([5bdf45b](https://github.com/woodleighschool/woodgate/commit/5bdf45b6dce183833808b60e5bf431e2925ad1c3))
* **npm:** update dependency wrangler (4.142.0 → 4.143.0) ([#283](https://github.com/woodleighschool/woodgate/issues/283)) ([3dff689](https://github.com/woodleighschool/woodgate/commit/3dff68919efdcee8e9c242c2769d332a624fa3d6))
* **npm:** update dependency wrangler (4.143.1 → 4.144.0) ([#291](https://github.com/woodleighschool/woodgate/issues/291)) ([9b2fd55](https://github.com/woodleighschool/woodgate/commit/9b2fd557a457acd7252da770ff1e811608501d72))
* **npm:** update dependency wrangler (4.144.0 → 4.145.0) ([#303](https://github.com/woodleighschool/woodgate/issues/303)) ([1a17a01](https://github.com/woodleighschool/woodgate/commit/1a17a012fc5035ce32cb4e8bb0c20165cd905f8e))
* **npm:** update dependency wrangler (4.145.0 → 4.146.0) ([#311](https://github.com/woodleighschool/woodgate/issues/311)) ([937c3c8](https://github.com/woodleighschool/woodgate/commit/937c3c882e1244ce6b5bd7fd3765f124739eb101))
* **web:** title browser tabs from the open page ([2f52e89](https://github.com/woodleighschool/woodgate/commit/2f52e892dbfaea205637ed90220bc06b4c8f3160))


### Bug Fixes

* **build:** source Node container version from Mise ([3ad46a4](https://github.com/woodleighschool/woodgate/commit/3ad46a44463fc7ee43e843e4b524a4320a0a5f92))
* **build:** unify Go toolchain and license tool versions ([96a813e](https://github.com/woodleighschool/woodgate/commit/96a813e97ce5512f26e696ca92f5d3dbd12616d5))
* **go:** update module github.com/microsoftgraph/msgraph-sdk-go (v1.103.0 → v1.104.0) ([#337](https://github.com/woodleighschool/woodgate/issues/337)) ([84f12ac](https://github.com/woodleighschool/woodgate/commit/84f12acb3b7d6e0b08b809032874d2d18e0a0253))
* **go:** update river monorepo (v0.48.0 → v0.49.0) ([#329](https://github.com/woodleighschool/woodgate/issues/329)) ([01d32ab](https://github.com/woodleighschool/woodgate/commit/01d32ab0fe6bbdf57fb428b4fede44b1ac8e6007))
* **npm:** update dependency @cloudflare/vitest-plugin (1.3.0 → 1.3.1) ([#282](https://github.com/woodleighschool/woodgate/issues/282)) ([cba0d28](https://github.com/woodleighschool/woodgate/commit/cba0d28aed5342a83b8038581f4ad75dcc74bbca))
* **npm:** update dependency @cloudflare/vitest-plugin (1.3.1 → 1.3.2) ([#288](https://github.com/woodleighschool/woodgate/issues/288)) ([c5a906c](https://github.com/woodleighschool/woodgate/commit/c5a906c3434dba362a2d1c35c6d1de9a3fd86ff2))
* **npm:** update dependency @cloudflare/vitest-plugin (1.3.2 → 1.3.3) ([#290](https://github.com/woodleighschool/woodgate/issues/290)) ([3cb07fd](https://github.com/woodleighschool/woodgate/commit/3cb07fd07d9cd13908d1321bf2979d835205e92b))
* **npm:** update dependency @cloudflare/vitest-plugin (1.3.3 → 1.3.4) ([#302](https://github.com/woodleighschool/woodgate/issues/302)) ([213aefc](https://github.com/woodleighschool/woodgate/commit/213aefcae8988824d0c2663e8f47ec326ded5c16))
* **npm:** update dependency @cloudflare/vitest-plugin (1.3.4 → 1.3.5) ([#310](https://github.com/woodleighschool/woodgate/issues/310)) ([1fd9b41](https://github.com/woodleighschool/woodgate/commit/1fd9b417118e442d02317121c189db406cd6f456))
* **npm:** update dependency @cloudflare/workers-types (5.20260930.1 → 5.20260930.2) ([#300](https://github.com/woodleighschool/woodgate/issues/300)) ([2f51427](https://github.com/woodleighschool/woodgate/commit/2f51427c281ca1f82718dc45d5b82eb6ba96b53c))
* **npm:** update dependency @tanstack/react-store (0.11.1 → 0.11.2) ([#287](https://github.com/woodleighschool/woodgate/issues/287)) ([2090b32](https://github.com/woodleighschool/woodgate/commit/2090b324114c73326380183deabe076320f1d6e9))
* **npm:** update dependency @tanstack/react-table (9.2.4 → 9.2.5) ([#327](https://github.com/woodleighschool/woodgate/issues/327)) ([5e68601](https://github.com/woodleighschool/woodgate/commit/5e686014bd24beeb458fcad25a22586b7b7ea124))
* **npm:** update dependency @tanstack/react-table (9.2.5 → 9.2.6) ([#330](https://github.com/woodleighschool/woodgate/issues/330)) ([92e6c64](https://github.com/woodleighschool/woodgate/commit/92e6c64cce13883de37c224bd2ccb65131b183a0))
* **npm:** update dependency @types/node (26.6.3 → 26.6.4) ([#312](https://github.com/woodleighschool/woodgate/issues/312)) ([f5126c6](https://github.com/woodleighschool/woodgate/commit/f5126c675cf3bb005664bc5257b11a9f48184142))
* **npm:** update dependency lucide-react (1.49.0 → 1.50.0) ([#318](https://github.com/woodleighschool/woodgate/issues/318)) ([36263a1](https://github.com/woodleighschool/woodgate/commit/36263a16a197d7b84078ca799d9b488467f2b29d))
* **npm:** update dependency lucide-react (1.50.0 → 1.51.0) ([#323](https://github.com/woodleighschool/woodgate/issues/323)) ([47461f8](https://github.com/woodleighschool/woodgate/commit/47461f88508ae966844a0a04613d240259df872d))
* **npm:** update dependency lucide-react (1.51.0 → 1.52.0) ([#328](https://github.com/woodleighschool/woodgate/issues/328)) ([4d20f15](https://github.com/woodleighschool/woodgate/commit/4d20f15d005868b4f9edff576818b207ee3ac835))
* **npm:** update dependency react-day-picker (10.0.1 → 10.0.2) ([#299](https://github.com/woodleighschool/woodgate/issues/299)) ([c343326](https://github.com/woodleighschool/woodgate/commit/c343326ec7699ab58b601d4c92aeb30cd815f606))
* **npm:** update dependency shadcn (4.21.0 → 4.21.1) ([#307](https://github.com/woodleighschool/woodgate/issues/307)) ([380762f](https://github.com/woodleighschool/woodgate/commit/380762f3aa64053712a83b6d8e3c5a357ca1585c))
* **npm:** update dependency shadcn (4.21.1 → 4.21.2) ([#335](https://github.com/woodleighschool/woodgate/issues/335)) ([006630c](https://github.com/woodleighschool/woodgate/commit/006630cb30801a9e9f655f8b4dcfe3c85f8de6f9))
* **npm:** update dependency shadcn (4.21.2 → 4.21.3) ([#341](https://github.com/woodleighschool/woodgate/issues/341)) ([45cf2d9](https://github.com/woodleighschool/woodgate/commit/45cf2d9e316fe7afaa26a2566eb20c1edbdc2351))
* **npm:** update dependency shadcn (4.21.3 → 4.21.4) ([#349](https://github.com/woodleighschool/woodgate/issues/349)) ([60e0868](https://github.com/woodleighschool/woodgate/commit/60e0868ffe84c193322179b7d25c94c2a3438a83))
* **npm:** update dependency vite (8.3.1 → 8.3.2) ([#308](https://github.com/woodleighschool/woodgate/issues/308)) ([cfb8f0a](https://github.com/woodleighschool/woodgate/commit/cfb8f0aa0c7274397b6bcb8761326cf3aed37f1c))
* **npm:** update dependency wrangler (4.143.0 → 4.143.1) ([#289](https://github.com/woodleighschool/woodgate/issues/289)) ([513fdbe](https://github.com/woodleighschool/woodgate/commit/513fdbee6feba40d6e4602ded2e82f007749486e))
* **npm:** update tanstack-query monorepo (5.104.0 → 5.104.1) ([#316](https://github.com/woodleighschool/woodgate/issues/316)) ([fb065c9](https://github.com/woodleighschool/woodgate/commit/fb065c99fedd02db4f97d0af9bcdc46213d0c97f))
* **npm:** update tanstack-router monorepo ([#304](https://github.com/woodleighschool/woodgate/issues/304)) ([7e4201d](https://github.com/woodleighschool/woodgate/commit/7e4201dd3e972bc92ac89ab249ab6b0e19154e86))
* **renovate:** regenerate Worker types without formatting ([c94e2dc](https://github.com/woodleighschool/woodgate/commit/c94e2dc0061ac68c697820aa8bfd43ae34a31dec))
* **web:** keep a deleted record's page steady until it leaves ([5d9f99e](https://github.com/woodleighschool/woodgate/commit/5d9f99ec4d4dc9a42b44212cc91a0ac76ea41513))
* **web:** keep a page's data when a background refetch fails ([d52d752](https://github.com/woodleighschool/woodgate/commit/d52d7528f9a5fe121b0ef6de049a54da6f9a8676))
* **web:** keep the app shell on unknown URLs ([9fa58b4](https://github.com/woodleighschool/woodgate/commit/9fa58b4771e781dbfaf8e0aa0ebd401728a8b31e))
* **web:** reset page scroll on navigation ([d1628de](https://github.com/woodleighschool/woodgate/commit/d1628deac54af7ba76478323d9b352e2e9f2d93d))
* **web:** show a placeholder while a page's query loads ([066beb9](https://github.com/woodleighschool/woodgate/commit/066beb9d25374efcd0f8a807bde323f8ed9c18ef))
* **web:** show the not-found page for invalid and missing records ([f668fa5](https://github.com/woodleighschool/woodgate/commit/f668fa5f08552136e214a4e8e29895bffc0cf19a))
* **web:** stop retrying requests the server rejected ([f160b2b](https://github.com/woodleighschool/woodgate/commit/f160b2bf9b28cd79507d456f4737483ee4b1646b))

## [2.2.0](https://github.com/woodleighschool/woodgate/compare/v2.1.0...v2.2.0) (2026-09-29)


### Features

* **container:** update image node (26.8.2 → 26.9.0) ([#210](https://github.com/woodleighschool/woodgate/issues/210)) ([188cc89](https://github.com/woodleighschool/woodgate/commit/188cc8900379674919c69c0129619df38a9eee48))
* **container:** update image node (26.9.0 → 26.10.0) ([#240](https://github.com/woodleighschool/woodgate/issues/240)) ([a30befb](https://github.com/woodleighschool/woodgate/commit/a30befbe097ae3ecbec714a9385d439897aa52fc))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.10.1 → v1.11.0) ([#216](https://github.com/woodleighschool/woodgate/issues/216)) ([8bc2160](https://github.com/woodleighschool/woodgate/commit/8bc2160c65766bc3375955e0efd005d7d00591e5))
* **go:** update module github.com/microsoftgraph/msgraph-sdk-go (v1.102.0 → v1.103.0) ([#211](https://github.com/woodleighschool/woodgate/issues/211)) ([5208241](https://github.com/woodleighschool/woodgate/commit/520824110b40b046dadf6171ba669cd7d39a85a7))
* **go:** update module github.com/woodleighschool/goodies/auth (v1.0.0 → v1.1.0) ([#194](https://github.com/woodleighschool/woodgate/issues/194)) ([a90d384](https://github.com/woodleighschool/woodgate/commit/a90d384b9726d0d22f37f2e736ebb474cef8f596))
* **go:** update module github.com/woodleighschool/goodies/bloby (v1.0.0 → v1.1.0) ([#195](https://github.com/woodleighschool/woodgate/issues/195)) ([2f7a63e](https://github.com/woodleighschool/woodgate/commit/2f7a63e0a34da33bdd6c512e1f5ea14b6f1835b7))
* **go:** update module github.com/woodleighschool/goodies/bloby (v1.1.0 → v1.2.0) ([#225](https://github.com/woodleighschool/woodgate/issues/225)) ([a193687](https://github.com/woodleighschool/woodgate/commit/a193687fd8ae8102ad4d79744bbf925fd9b8e5e8))
* **npm:** update dependency @cloudflare/vitest-plugin (1.1.13 → 1.2.1) ([#235](https://github.com/woodleighschool/woodgate/issues/235)) ([3ba8695](https://github.com/woodleighschool/woodgate/commit/3ba8695189379148e2cfda6df762080fd0767203))
* **npm:** update dependency @cloudflare/vitest-plugin (1.2.8 → 1.3.0) ([#278](https://github.com/woodleighschool/woodgate/issues/278)) ([c4e026e](https://github.com/woodleighschool/woodgate/commit/c4e026ecf77c44d041312d53489132b6be1fddb3))
* **npm:** update dependency @cloudflare/workers-types (5.20260908.1 → 5.20260910.1) ([#144](https://github.com/woodleighschool/woodgate/issues/144)) ([d69280b](https://github.com/woodleighschool/woodgate/commit/d69280ba5dc2ae75d13697f88c7c181159574bbd))
* **npm:** update dependency @cloudflare/workers-types (5.20260910.1 → 5.20260914.1) ([#191](https://github.com/woodleighschool/woodgate/issues/191)) ([b459729](https://github.com/woodleighschool/woodgate/commit/b4597298eff7e68159cb4ad4c1bb038692143cfb))
* **npm:** update dependency @cloudflare/workers-types (5.20260914.1 → 5.20260917.1) ([#206](https://github.com/woodleighschool/woodgate/issues/206)) ([d8c12f8](https://github.com/woodleighschool/woodgate/commit/d8c12f878df607694dde308df3546a0f206da00b))
* **npm:** update dependency @cloudflare/workers-types (5.20260917.1 → 5.20260920.1) ([#223](https://github.com/woodleighschool/woodgate/issues/223)) ([12f4fa9](https://github.com/woodleighschool/woodgate/commit/12f4fa93076652d8c3d76b02f035ea070d15b783))
* **npm:** update dependency @cloudflare/workers-types (5.20260920.1 → 5.20260921.1) ([#232](https://github.com/woodleighschool/woodgate/issues/232)) ([39523cd](https://github.com/woodleighschool/woodgate/commit/39523cd9632b870a23b49a0d90079c649952e3e5))
* **npm:** update dependency @cloudflare/workers-types (5.20260921.1 → 5.20260923.1) ([#241](https://github.com/woodleighschool/woodgate/issues/241)) ([dcee164](https://github.com/woodleighschool/woodgate/commit/dcee1647bc3bf93ec900e79455dec223d81edb30))
* **npm:** update dependency @cloudflare/workers-types (5.20260923.1 → 5.20260924.1) ([#251](https://github.com/woodleighschool/woodgate/issues/251)) ([d6a8831](https://github.com/woodleighschool/woodgate/commit/d6a8831e0c2d3096bb98697556a9537c5d51b103))
* **npm:** update dependency @cloudflare/workers-types (5.20260924.1 → 5.20260925.1) ([#262](https://github.com/woodleighschool/woodgate/issues/262)) ([8bde249](https://github.com/woodleighschool/woodgate/commit/8bde24910f0e5d69b5576e2a59c9f768144cee2a))
* **npm:** update dependency @cloudflare/workers-types (5.20260925.2 → 5.20260926.1) ([#271](https://github.com/woodleighschool/woodgate/issues/271)) ([207da74](https://github.com/woodleighschool/woodgate/commit/207da74a5c79143b9e0e1d2ca9e784249a2f5eac))
* **npm:** update dependency @cloudflare/workers-types (5.20260926.1 → 5.20260927.1) ([#275](https://github.com/woodleighschool/woodgate/issues/275)) ([c28fbbf](https://github.com/woodleighschool/woodgate/commit/c28fbbfe1d7418cd94a15da215dd8fee7ce1ad0a))
* **npm:** update dependency @cloudflare/workers-types (5.20260927.1 → 5.20260928.1) ([#279](https://github.com/woodleighschool/woodgate/issues/279)) ([e89988b](https://github.com/woodleighschool/woodgate/commit/e89988b6249bfc13e099825349d40a92300f19b9))
* **npm:** update dependency @woodleighschool/authz (1.0.0 → 1.1.0) ([#196](https://github.com/woodleighschool/woodgate/issues/196)) ([dd6aa73](https://github.com/woodleighschool/woodgate/commit/dd6aa733a9c687e1cfa290d7e1f3fcb513ebc3da))
* **npm:** update dependency @woodleighschool/authz (1.1.0 → 1.2.0) ([#229](https://github.com/woodleighschool/woodgate/issues/229)) ([427e63b](https://github.com/woodleighschool/woodgate/commit/427e63bef6e76a11836f8ca9e544dc5503ef5f56))
* **npm:** update dependency @woodleighschool/bloby-client (1.0.0 → 1.1.0) ([#197](https://github.com/woodleighschool/woodgate/issues/197)) ([966da36](https://github.com/woodleighschool/woodgate/commit/966da36d978a5f4efe80e41aabc4cff36b5f779b))
* **npm:** update dependency @woodleighschool/bloby-client (1.1.0 → 1.2.0) ([#230](https://github.com/woodleighschool/woodgate/issues/230)) ([c9d5642](https://github.com/woodleighschool/woodgate/commit/c9d5642373046f71295a33ee5004e4863b6d5614))
* **npm:** update dependency cn (0.2.6 → 0.3.0) ([#198](https://github.com/woodleighschool/woodgate/issues/198)) ([9436888](https://github.com/woodleighschool/woodgate/commit/9436888aeae0e8cb0285e25a57f497ee6740522e))
* **npm:** update dependency cn (0.3.2 → 0.4.0) ([#252](https://github.com/woodleighschool/woodgate/issues/252)) ([c4fdff9](https://github.com/woodleighschool/woodgate/commit/c4fdff98e8d50809c97339dd7ee011b3a377a292))
* **npm:** update dependency lucide-react (1.43.0 → 1.45.0) ([#184](https://github.com/woodleighschool/woodgate/issues/184)) ([684847a](https://github.com/woodleighschool/woodgate/commit/684847a6c938fe6e9a0e8354cfa8011795cd8d4b))
* **npm:** update dependency lucide-react (1.45.0 → 1.46.0) ([#204](https://github.com/woodleighschool/woodgate/issues/204)) ([249db92](https://github.com/woodleighschool/woodgate/commit/249db92beb3a4534c69394d8df2381af373553f3))
* **npm:** update dependency lucide-react (1.46.0 → 1.47.0) ([#217](https://github.com/woodleighschool/woodgate/issues/217)) ([1fe2e19](https://github.com/woodleighschool/woodgate/commit/1fe2e19549a79661104b03182a249d54dcfea585))
* **npm:** update dependency lucide-react (1.47.0 → 1.48.0) ([#253](https://github.com/woodleighschool/woodgate/issues/253)) ([3b0f180](https://github.com/woodleighschool/woodgate/commit/3b0f180cf177dde92da9eb2382f3b02e629251c0))
* **npm:** update dependency oxlint (1.82.0 → 1.83.0) ([#205](https://github.com/woodleighschool/woodgate/issues/205)) ([01722b7](https://github.com/woodleighschool/woodgate/commit/01722b77e44c7aad0c445eb47131f88e35b0c031))
* **npm:** update dependency oxlint (1.83.0 → 1.84.0) ([#236](https://github.com/woodleighschool/woodgate/issues/236)) ([2b4d24e](https://github.com/woodleighschool/woodgate/commit/2b4d24efa9f0e110aaef869c1c16b0e4493ffa7c))
* **npm:** update dependency oxlint (1.84.0 → 1.85.0) ([#238](https://github.com/woodleighschool/woodgate/issues/238)) ([8db2dc8](https://github.com/woodleighschool/woodgate/commit/8db2dc88b9582388c2045d3ac3353372083719b6))
* **npm:** update dependency tailwind-merge (3.6.0 → 3.7.0) ([#199](https://github.com/woodleighschool/woodgate/issues/199)) ([c058b70](https://github.com/woodleighschool/woodgate/commit/c058b7043b48376fc22a28f757987a56210cabd8))
* **npm:** update dependency vite (8.2.2 → 8.3.0) ([#185](https://github.com/woodleighschool/woodgate/issues/185)) ([8330a92](https://github.com/woodleighschool/woodgate/commit/8330a92ae76c4c11853d2eceda2ab31460984450))
* **npm:** update dependency wrangler (4.130.0 → 4.131.1) ([#187](https://github.com/woodleighschool/woodgate/issues/187)) ([a89efe9](https://github.com/woodleighschool/woodgate/commit/a89efe90bcded900e160eee140a52b38032208db))
* **npm:** update dependency wrangler (4.131.1 → 4.133.0) ([#203](https://github.com/woodleighschool/woodgate/issues/203)) ([a87907b](https://github.com/woodleighschool/woodgate/commit/a87907b21791ac3fe582f1366f126e831f9cd295))
* **npm:** update dependency wrangler (4.133.0 → 4.135.0) ([#221](https://github.com/woodleighschool/woodgate/issues/221)) ([ce5a319](https://github.com/woodleighschool/woodgate/commit/ce5a31908f34907928fbecaeeb3035a44fe7713c))
* **npm:** update dependency wrangler (4.135.0 → 4.136.1) ([#237](https://github.com/woodleighschool/woodgate/issues/237)) ([b691e8d](https://github.com/woodleighschool/woodgate/commit/b691e8dbb25f99c43cf988dce4de2b8e2db82f92))
* **npm:** update dependency wrangler (4.136.1 → 4.137.0) ([#243](https://github.com/woodleighschool/woodgate/issues/243)) ([784e100](https://github.com/woodleighschool/woodgate/commit/784e100b221af13459cd4cea77072b2555cea25f))
* **npm:** update dependency wrangler (4.137.0 → 4.138.0) ([#255](https://github.com/woodleighschool/woodgate/issues/255)) ([9f4da3b](https://github.com/woodleighschool/woodgate/commit/9f4da3ba4dd9f3a6341db946b907fd4974981a64))
* **npm:** update dependency wrangler (4.138.0 → 4.139.0) ([#260](https://github.com/woodleighschool/woodgate/issues/260)) ([a07a34c](https://github.com/woodleighschool/woodgate/commit/a07a34c7ff5114f013221a8d8226c83730dd21b1))
* **npm:** update dependency wrangler (4.139.0 → 4.140.0) ([#264](https://github.com/woodleighschool/woodgate/issues/264)) ([1628025](https://github.com/woodleighschool/woodgate/commit/16280252d028ae5366e9d60f0a36c3ca2b03f831))
* **npm:** update dependency wrangler (4.140.0 → 4.141.0) ([#268](https://github.com/woodleighschool/woodgate/issues/268)) ([cbfd7dd](https://github.com/woodleighschool/woodgate/commit/cbfd7dd7bf89988ae167549e8787bfcd52fbd3f2))
* **npm:** update dependency wrangler (4.141.0 → 4.142.0) ([#276](https://github.com/woodleighschool/woodgate/issues/276)) ([ddf020c](https://github.com/woodleighschool/woodgate/commit/ddf020c569ffa38db5c2ea4602d75e58408bad83))
* **npm:** update dependency zod (4.5.4 → 4.6.1) ([#133](https://github.com/woodleighschool/woodgate/issues/133)) ([7a4e72c](https://github.com/woodleighschool/woodgate/commit/7a4e72c2b2eb2a2396123663692075162798ffb4))
* **npm:** update react monorepo (19.2.18 → 19.3.0) ([#154](https://github.com/woodleighschool/woodgate/issues/154)) ([23e72a4](https://github.com/woodleighschool/woodgate/commit/23e72a42f97dfb60f22cac419c239699a7b58a14))
* **npm:** update react runtime (19.2.8 → 19.3.0) ([#179](https://github.com/woodleighschool/woodgate/issues/179)) ([9a2893e](https://github.com/woodleighschool/woodgate/commit/9a2893e5edf66117117a5b31969f424e8e84365b))
* **npm:** update tanstack-query monorepo (5.102.8 → 5.103.1) ([#212](https://github.com/woodleighschool/woodgate/issues/212)) ([eb071c2](https://github.com/woodleighschool/woodgate/commit/eb071c2d7c147de6eb47864afa49993f2a5ad356))
* **npm:** update tanstack-query monorepo (5.103.3 → 5.104.0) ([#272](https://github.com/woodleighschool/woodgate/issues/272)) ([81158ef](https://github.com/woodleighschool/woodgate/commit/81158ef4aa0e27dd6bbdcc1efd10463df5011e62))


### Bug Fixes

* **go:** update module github.com/go-playground/validator/v10 (v10.30.4 → v10.30.5) ([#231](https://github.com/woodleighschool/woodgate/issues/231)) ([0187860](https://github.com/woodleighschool/woodgate/commit/01878607a55582ad7412fee81addf1014337bc4a))
* **go:** update module github.com/microsoft/kiota-abstractions-go (v1.11.0 → v1.11.1) ([#244](https://github.com/woodleighschool/woodgate/issues/244)) ([5570897](https://github.com/woodleighschool/woodgate/commit/557089784d95797b0b7fe05110ee4b25bfdb62e3))
* **go:** update module github.com/woodleighschool/goodies/pglock (v0.1.0 → v0.1.1) ([#193](https://github.com/woodleighschool/woodgate/issues/193)) ([51e0966](https://github.com/woodleighschool/woodgate/commit/51e09664508a23c99e6a5ae7a5295a3d86a2c6cf))
* **npm:** update dependency @cloudflare/vitest-plugin (1.1.11 → 1.1.13) ([#220](https://github.com/woodleighschool/woodgate/issues/220)) ([4f0dbb8](https://github.com/woodleighschool/woodgate/commit/4f0dbb82662d869b3f8610c06b0c9476430a54c2))
* **npm:** update dependency @cloudflare/vitest-plugin (1.1.6 → 1.1.9) ([#186](https://github.com/woodleighschool/woodgate/issues/186)) ([3a908e9](https://github.com/woodleighschool/woodgate/commit/3a908e9d593f9756836fcf772abb91c9438cb6d4))
* **npm:** update dependency @cloudflare/vitest-plugin (1.1.9 → 1.1.11) ([#209](https://github.com/woodleighschool/woodgate/issues/209)) ([65a04a3](https://github.com/woodleighschool/woodgate/commit/65a04a35a09629f4c989b03b45521b0d259df821))
* **npm:** update dependency @cloudflare/vitest-plugin (1.2.1 → 1.2.4) ([#242](https://github.com/woodleighschool/woodgate/issues/242)) ([537816d](https://github.com/woodleighschool/woodgate/commit/537816d07a3548623530dc24c3636ce0a0fabf0b))
* **npm:** update dependency @cloudflare/vitest-plugin (1.2.4 → 1.2.5) ([#254](https://github.com/woodleighschool/woodgate/issues/254)) ([79e9648](https://github.com/woodleighschool/woodgate/commit/79e96482d3cc526e9b606bb84dc04f82e6bf0d87))
* **npm:** update dependency @cloudflare/vitest-plugin (1.2.5 → 1.2.6) ([#261](https://github.com/woodleighschool/woodgate/issues/261)) ([150a285](https://github.com/woodleighschool/woodgate/commit/150a285052b77d9037cba3553b8c934001ea22d8))
* **npm:** update dependency @cloudflare/vitest-plugin (1.2.6 → 1.2.7) ([#263](https://github.com/woodleighschool/woodgate/issues/263)) ([87f30f1](https://github.com/woodleighschool/woodgate/commit/87f30f1ce542b2e48a603c0b6c8dda80ce1e8fa4))
* **npm:** update dependency @cloudflare/vitest-plugin (1.2.7 → 1.2.8) ([#267](https://github.com/woodleighschool/woodgate/issues/267)) ([0ea1a94](https://github.com/woodleighschool/woodgate/commit/0ea1a9462860974a7f162848642400360088b5be))
* **npm:** update dependency @cloudflare/workers-types (5.20260925.1 → 5.20260925.2) ([#266](https://github.com/woodleighschool/woodgate/issues/266)) ([e1610df](https://github.com/woodleighschool/woodgate/commit/e1610df6624f1bad675872529021bc3d2e548fe5))
* **npm:** update dependency @tanstack/react-router (1.170.34 → 1.170.35) ([#188](https://github.com/woodleighschool/woodgate/issues/188)) ([7d42557](https://github.com/woodleighschool/woodgate/commit/7d4255757180e67aa4557add97ee33cea2afb42a))
* **npm:** update dependency @tanstack/react-router (1.170.38 → 1.170.39) ([#249](https://github.com/woodleighschool/woodgate/issues/249)) ([e594b49](https://github.com/woodleighschool/woodgate/commit/e594b4973b3f57edf028ece84b9d3dfad247a714))
* **npm:** update dependency @types/node (26.5.0 → 26.5.1) ([#180](https://github.com/woodleighschool/woodgate/issues/180)) ([6e5c4d3](https://github.com/woodleighschool/woodgate/commit/6e5c4d3a769dae7e092603d7937fc55d07b62e54))
* **npm:** update dependency @types/node (26.6.1 → 26.6.2) ([#227](https://github.com/woodleighschool/woodgate/issues/227)) ([ed52df1](https://github.com/woodleighschool/woodgate/commit/ed52df1b0dd57682b54c231ee31af411751d1813))
* **npm:** update dependency @types/node (26.6.2 → 26.6.3) ([#269](https://github.com/woodleighschool/woodgate/issues/269)) ([888df5e](https://github.com/woodleighschool/woodgate/commit/888df5e9ba67123e6174182f648be393432cf802))
* **npm:** update dependency cn (0.3.0 → 0.3.2) ([#234](https://github.com/woodleighschool/woodgate/issues/234)) ([0f58e1d](https://github.com/woodleighschool/woodgate/commit/0f58e1d18a795f10ba141eecfa5b44b33727cea5))
* **npm:** update dependency cva (1.0.0-beta.10 → 1.0.0-beta.11) ([#208](https://github.com/woodleighschool/woodgate/issues/208)) ([036181a](https://github.com/woodleighschool/woodgate/commit/036181a660f390f9469d7cb0e71096e65f96fc23))
* **npm:** update dependency cva (1.0.0-beta.11 → 1.0.0-beta.12) ([#219](https://github.com/woodleighschool/woodgate/issues/219)) ([24a78cb](https://github.com/woodleighschool/woodgate/commit/24a78cbfda2093d2ca9962987000068530e41465))
* **npm:** update dependency cva (1.0.0-beta.9 → 1.0.0-beta.10) ([#202](https://github.com/woodleighschool/woodgate/issues/202)) ([0d36da8](https://github.com/woodleighschool/woodgate/commit/0d36da826376cbe6d9f4b5afb94970b89679e1d7))
* **npm:** update dependency oxlint-tsgolint (7.0.2001 → 7.0.2002) ([#224](https://github.com/woodleighschool/woodgate/issues/224)) ([8b6e710](https://github.com/woodleighschool/woodgate/commit/8b6e710f82ab7ebf057bfdda382bc8c32c655ee4))
* **npm:** update dependency oxlint-tsgolint (7.0.2002 → 7.0.2003) ([#258](https://github.com/woodleighschool/woodgate/issues/258)) ([a2ecb13](https://github.com/woodleighschool/woodgate/commit/a2ecb13898af1a2eba94f45c69635d8ae53d4873))
* **npm:** update dependency vite (8.3.0 → 8.3.1) ([#256](https://github.com/woodleighschool/woodgate/issues/256)) ([bc180fc](https://github.com/woodleighschool/woodgate/commit/bc180fcc301cf7b2f64828592864e2f8e2ebb6c3))
* **npm:** update dependency zod (4.6.1 → 4.6.4) ([#189](https://github.com/woodleighschool/woodgate/issues/189)) ([f7c1ae2](https://github.com/woodleighschool/woodgate/commit/f7c1ae2a353ce859eaf8fa71098b08bcf837fc6c))
* **npm:** update dependency zod (4.6.4 → 4.6.5) ([#201](https://github.com/woodleighschool/woodgate/issues/201)) ([c23f7f1](https://github.com/woodleighschool/woodgate/commit/c23f7f16f8c2b4f347d7e280c55b548364bd4e86))
* **npm:** update tanstack-query monorepo (5.103.1 → 5.103.2) ([#233](https://github.com/woodleighschool/woodgate/issues/233)) ([adb91fe](https://github.com/woodleighschool/woodgate/commit/adb91fef80ffa15afe1b1164848056b42ea1c66b))
* **npm:** update tanstack-query monorepo (5.103.2 → 5.103.3) ([#270](https://github.com/woodleighschool/woodgate/issues/270)) ([0a74d21](https://github.com/woodleighschool/woodgate/commit/0a74d2165d1edf020ae32741a67f6b87fdbc1f36))
* **npm:** update tanstack-router monorepo ([#181](https://github.com/woodleighschool/woodgate/issues/181)) ([436673b](https://github.com/woodleighschool/woodgate/commit/436673b601034f9274f876153aea89c9a1a9c1e8))
* **npm:** update tanstack-router monorepo ([#200](https://github.com/woodleighschool/woodgate/issues/200)) ([ce0dbad](https://github.com/woodleighschool/woodgate/commit/ce0dbad2225996e8162c243907f940e8005068e3))
* **npm:** update tanstack-router monorepo ([#215](https://github.com/woodleighschool/woodgate/issues/215)) ([2615125](https://github.com/woodleighschool/woodgate/commit/2615125be2241e2939993b1298d856058c981c75))
* **npm:** update tanstack-router monorepo ([#277](https://github.com/woodleighschool/woodgate/issues/277)) ([a9f71cb](https://github.com/woodleighschool/woodgate/commit/a9f71cb07b5d4457ce34bec53157eb595d62af71))


### Code Refactoring

* **postgres:** share session advisory locking ([#156](https://github.com/woodleighschool/woodgate/issues/156)) ([2f1ad1a](https://github.com/woodleighschool/woodgate/commit/2f1ad1ab1be88d3fd9cd77103a2ebc6983f8ff0f))


### Continuous Integration

* restrict release metadata ignore to the manifest ([c713674](https://github.com/woodleighschool/woodgate/commit/c713674c7c77b5056500c305627fd310c4c61968))
* skip checks for generated release commits ([2dc13a5](https://github.com/woodleighschool/woodgate/commit/2dc13a597d686dba4a75f84f128632bf3c1e59d2))


### Miscellaneous Chores

* align formatter ignores and rebuild tool locks ([ead6f6e](https://github.com/woodleighschool/woodgate/commit/ead6f6e70d5ba7a8a7badea452949494232d240d))
* **github-action:** update action cloudflare/wrangler-action (v4.0.0 → v4.1.0) ([#257](https://github.com/woodleighschool/woodgate/issues/257)) ([b6e3895](https://github.com/woodleighschool/woodgate/commit/b6e38951d33558477086a6f138d3acab438d5be5))
* **github-action:** update action cloudflare/wrangler-action (v4.1.0 → v4.1.1) ([#259](https://github.com/woodleighschool/woodgate/issues/259)) ([947e9ec](https://github.com/woodleighschool/woodgate/commit/947e9ec8ed259cef8ed672c4f1db7f39bf9e7f10))
* **github-action:** update action cloudflare/wrangler-action (v4.1.1 → v4.1.2) ([#265](https://github.com/woodleighschool/woodgate/issues/265)) ([c68d3cd](https://github.com/woodleighschool/woodgate/commit/c68d3cdd59731f247b21cc5b5540c05db5b6a41e))
* **github-action:** update action cloudflare/wrangler-action (v4.1.2 → v4.1.3) ([#274](https://github.com/woodleighschool/woodgate/issues/274)) ([8478eda](https://github.com/woodleighschool/woodgate/commit/8478edac55ee6b361a1021704afbd42d2702d4ba))
* **github-action:** Update action home-operations/.github/actions/workflow-lint (v1.0.3 → v1.0.4) ([#226](https://github.com/woodleighschool/woodgate/issues/226)) ([6cfdd33](https://github.com/woodleighschool/woodgate/commit/6cfdd33429c78a4435a7d642727b4e1e1d977fd6))
* **github-action:** update action ubuntu (24.04 → 26.04) ([#218](https://github.com/woodleighschool/woodgate/issues/218)) ([825a0ed](https://github.com/woodleighschool/woodgate/commit/825a0ed9853d5c8728204c4c175ecf1d6355b6dc))
* include dependency licenses in release artifacts ([fa5a56b](https://github.com/woodleighschool/woodgate/commit/fa5a56b8407601dd44b1087dffcb66f8fe171a3c))
* **lint:** remove obsolete receiver exclusion ([8c9c03c](https://github.com/woodleighschool/woodgate/commit/8c9c03c8f45dec4574c541450d3a79e413bb05be))
* **mise:** update tool lefthook (2.1.12 → 2.1.14) ([#213](https://github.com/woodleighschool/woodgate/issues/213)) ([6d10296](https://github.com/woodleighschool/woodgate/commit/6d102960b7e11b6a24ff98634b2d2ba35086a40b))
* **mise:** update tool node (26.8.1 → v26.8.2) ([#190](https://github.com/woodleighschool/woodgate/issues/190)) ([b0f5892](https://github.com/woodleighschool/woodgate/commit/b0f58924663549eff1bb1928fac1662b053412a7))
* **mise:** update tool node (26.8.2 → v26.9.0) ([#222](https://github.com/woodleighschool/woodgate/issues/222)) ([2b15a08](https://github.com/woodleighschool/woodgate/commit/2b15a083766a0bfd63d9e60d0c7c88f72db03ad5))
* **mise:** update tool node (26.9.0 → v26.10.0) ([#247](https://github.com/woodleighschool/woodgate/issues/247)) ([1de0447](https://github.com/woodleighschool/woodgate/commit/1de04477d5ec7f893fd575afdcac02655a7650e9))
* **mise:** update tool npm:@commitlint/cli (21.2.2 → 21.2.3) ([#239](https://github.com/woodleighschool/woodgate/issues/239)) ([cef8903](https://github.com/woodleighschool/woodgate/commit/cef89031aa61a66b55fa90b081131a1bd1844821))
* **mise:** update tool oxfmt (0.66.0 → 0.67.0) ([#178](https://github.com/woodleighschool/woodgate/issues/178)) ([23633dd](https://github.com/woodleighschool/woodgate/commit/23633dd0e98feb3f6dbb2bb5afe0d381761ee4a6))
* **mise:** update tool oxfmt (0.67.0 → 0.68.0) ([#214](https://github.com/woodleighschool/woodgate/issues/214)) ([dde7d39](https://github.com/woodleighschool/woodgate/commit/dde7d39321ff95be07ea457821eb282a0302ed8d))
* **mise:** update tool oxfmt (0.68.0 → 0.69.0) ([#248](https://github.com/woodleighschool/woodgate/issues/248)) ([8e8c53b](https://github.com/woodleighschool/woodgate/commit/8e8c53be97e9ff529ab2d16754ac2c78e27b0ce9))
* **mise:** update tool oxfmt (0.69.0 → 0.70.0) ([#250](https://github.com/woodleighschool/woodgate/issues/250)) ([be9b27f](https://github.com/woodleighschool/woodgate/commit/be9b27fbe1babe2377bcb2d8b263f7d79cfa2819))
* **mise:** update tool zizmor (1.30.0 → 1.30.1) ([#192](https://github.com/woodleighschool/woodgate/issues/192)) ([cf1aee1](https://github.com/woodleighschool/woodgate/commit/cf1aee157633499316533c1304ddcae6743328c2))
* **npm:** update dependency pnpm (12.3.4 → 12.4.1) ([#142](https://github.com/woodleighschool/woodgate/issues/142)) ([f969836](https://github.com/woodleighschool/woodgate/commit/f9698361ddf692e3d5b3ed317b56fbd33253678c))
* **npm:** update dependency pnpm (12.4.1 → 12.4.2) ([#207](https://github.com/woodleighschool/woodgate/issues/207)) ([4913884](https://github.com/woodleighschool/woodgate/commit/49138846bce24e6143e40b696c79978fabed6837))
* **npm:** update dependency pnpm (12.4.2 → 12.5.1) ([#228](https://github.com/woodleighschool/woodgate/issues/228)) ([e7aca3e](https://github.com/woodleighschool/woodgate/commit/e7aca3e63f83eea640e9da153daa32bcff75535b))
* **npm:** update dependency pnpm (12.5.1 → 12.6.0) ([#246](https://github.com/woodleighschool/woodgate/issues/246)) ([bb5607e](https://github.com/woodleighschool/woodgate/commit/bb5607e0edd4498ba5dc1a5f093a4127eabf5d8f))

## [2.1.0](https://github.com/woodleighschool/woodgate/compare/v2.0.0...v2.1.0) (2026-09-10)


### Features

* **npm:** update dependency lucide-react (1.42.0 → 1.43.0) ([#172](https://github.com/woodleighschool/woodgate/issues/172)) ([8971d9a](https://github.com/woodleighschool/woodgate/commit/8971d9a5148df38f8aba7316cfdf1b3cbe8f3c58))
* **npm:** update dependency wrangler (4.129.1 → 4.130.0) ([#174](https://github.com/woodleighschool/woodgate/issues/174)) ([35b0aee](https://github.com/woodleighschool/woodgate/commit/35b0aee00db763ad81d68036ce676a2276cb7ba9))


### Bug Fixes

* **container:** update image node (26.8.1 → 26.8.2) ([#175](https://github.com/woodleighschool/woodgate/issues/175)) ([5af8103](https://github.com/woodleighschool/woodgate/commit/5af81034504f14d01c944f51db3643e0546e04bd))
* distinguish check-in direction badges ([54b84bd](https://github.com/woodleighschool/woodgate/commit/54b84bd04449fa12a4c368ff504df69777c9cacd))
* **npm:** update dependency @cloudflare/vitest-plugin (1.1.5 → 1.1.6) ([#173](https://github.com/woodleighschool/woodgate/issues/173)) ([788119b](https://github.com/woodleighschool/woodgate/commit/788119b691ac78d0106d7c42fcb9c8829db39177))
* **release:** isolate release metadata from server changes ([06dc281](https://github.com/woodleighschool/woodgate/commit/06dc2816012c08294134af9f11463555447dfb68))


### Miscellaneous Chores

* **release:** app 2.0.1 ([#170](https://github.com/woodleighschool/woodgate/issues/170)) ([7706b70](https://github.com/woodleighschool/woodgate/commit/7706b70b88a816fa1e139317adccaaba43ec817f))

## [2.0.0](https://github.com/woodleighschool/woodgate/compare/v1.5.0...v2.0.0) (2026-09-09)


### ⚠ BREAKING CHANGES

* adopt Woodstar application foundations ([#159](https://github.com/woodleighschool/woodgate/issues/159))

### Features

* adopt Woodstar application foundations ([#159](https://github.com/woodleighschool/woodgate/issues/159)) ([bae474f](https://github.com/woodleighschool/woodgate/commit/bae474f88844f50f259047626b7514a7f61af7e3))
* **go:** update module golang.org/x/term (v0.45.0 → v0.46.0) ([#164](https://github.com/woodleighschool/woodgate/issues/164)) ([a87ceed](https://github.com/woodleighschool/woodgate/commit/a87ceed05b651b5c402eda896e82d960da8355ec))
* **mock:** add station development worker ([cbdaa41](https://github.com/woodleighschool/woodgate/commit/cbdaa4113e74563bd9e61ed824de5ac952443faa))
* **npm:** update dependency @types/node (26.4.1 → 26.5.0) ([#152](https://github.com/woodleighschool/woodgate/issues/152)) ([ceddbff](https://github.com/woodleighschool/woodgate/commit/ceddbff5bd08adb74583f28ae3ebf633a6156550))
* **npm:** update dependency oxlint to v1.82.0 ([#165](https://github.com/woodleighschool/woodgate/issues/165)) ([965b7d0](https://github.com/woodleighschool/woodgate/commit/965b7d0905a822af49f9b106c715e2d5a5f7d32a))
* **npm:** update dependency wrangler (4.127.1 → 4.129.1) ([#150](https://github.com/woodleighschool/woodgate/issues/150)) ([5fea2a9](https://github.com/woodleighschool/woodgate/commit/5fea2a96dd5d6b05f38b4487717d1a8699d02da1))


### Bug Fixes

* **container:** update image golang (1.27.0 → 1.27.1) ([#145](https://github.com/woodleighschool/woodgate/issues/145)) ([38f2223](https://github.com/woodleighschool/woodgate/commit/38f22236669f9db38e41be248cdf53b6e24b6a6c))
* **deps:** align Unicode normalization fixes ([859f922](https://github.com/woodleighschool/woodgate/commit/859f9226a790f871e027eb378b9e2ab9bf7b1365))
* **npm:** update dependency @cloudflare/vitest-plugin (1.1.2 → 1.1.5) ([#149](https://github.com/woodleighschool/woodgate/issues/149)) ([d59e3f0](https://github.com/woodleighschool/woodgate/commit/d59e3f07bd8b525a0f46ec94b40c17b1f6327a59))
* **npm:** update dependency cva (1.0.0-beta.9 → 1.0.0-beta.9) ([#163](https://github.com/woodleighschool/woodgate/issues/163)) ([6e4602d](https://github.com/woodleighschool/woodgate/commit/6e4602d11de66b54816bb7d995792c987c07b8fc))


### Continuous Integration

* **github-action:** update action jdx/mise-action (v4.2.5 → v4.3.0) ([#128](https://github.com/woodleighschool/woodgate/issues/128)) ([6d9f162](https://github.com/woodleighschool/woodgate/commit/6d9f162ea649fe2c35572e5c7492c9bef4f2ac58))
* **mock:** deploy with GitHub Actions ([b9114c5](https://github.com/woodleighschool/woodgate/commit/b9114c51416eba16835d6a39f148c0949dbaf7f7))


### Miscellaneous Chores

* **mise:** update tool go:golang.org/x/vuln/cmd/govulncheck (1.7.0 → v1.8.0) ([#153](https://github.com/woodleighschool/woodgate/issues/153)) ([5dfc04e](https://github.com/woodleighschool/woodgate/commit/5dfc04e411a5d57d2f5d921fce0face0b021aa71))
* **mise:** update tool lefthook (2.1.11 → 2.1.12) ([#141](https://github.com/woodleighschool/woodgate/issues/141)) ([c3c3fba](https://github.com/woodleighschool/woodgate/commit/c3c3fbae4c8af17832432c2437676851f89cbb3f))
* **mock:** validate runtime updates in PR CI ([4a03239](https://github.com/woodleighschool/woodgate/commit/4a03239c50a6091e48efa0a6986cf71ff1d545fc))
* **npm:** lock file maintenance dependency (npm) ([#127](https://github.com/woodleighschool/woodgate/issues/127)) ([526905e](https://github.com/woodleighschool/woodgate/commit/526905e738f632d75f74a1958ad076679df4beab))
* **npm:** lock file maintenance dependency (npm) ([#143](https://github.com/woodleighschool/woodgate/issues/143)) ([2f03dd8](https://github.com/woodleighschool/woodgate/commit/2f03dd8e1524fdd8e097875ca99b4a6746cc44c5))
* **npm:** update dependency pnpm (11.24.0 → 12.3.4) ([#158](https://github.com/woodleighschool/woodgate/issues/158)) ([1a06221](https://github.com/woodleighschool/woodgate/commit/1a06221aace91337560e5858534163aa272b0e52))
* **release:** app 2.0.0 ([#169](https://github.com/woodleighschool/woodgate/issues/169)) ([d37ffd6](https://github.com/woodleighschool/woodgate/commit/d37ffd6dc1ad5a98770aae31a72ae56bf74868fb))

## [1.5.0](https://github.com/woodleighschool/woodgate/compare/v1.4.0...v1.5.0) (2026-08-28)


### Features

* **container:** update image node (26.7.0 → 26.8.1) ([#122](https://github.com/woodleighschool/woodgate/issues/122)) ([e055f3c](https://github.com/woodleighschool/woodgate/commit/e055f3c9a533f8d9b626d67ae7cd4e9297adf094))
* **go:** update module github.com/getkin/kin-openapi (v0.135.0 → v0.144.0) [security] ([#124](https://github.com/woodleighschool/woodgate/issues/124)) ([5986ddd](https://github.com/woodleighschool/woodgate/commit/5986ddd13fe185d4aee779de042df109cae42d75))
* **go:** update module github.com/google/cel-go (v0.28.0 → v0.29.0) [security] ([#125](https://github.com/woodleighschool/woodgate/issues/125)) ([002ac7a](https://github.com/woodleighschool/woodgate/commit/002ac7a71f5c31a740c073943c54ff55329aaa8d))
* **npm:** update dependency @types/node (26.2.0 → 26.3.0) ([#119](https://github.com/woodleighschool/woodgate/issues/119)) ([7603c04](https://github.com/woodleighschool/woodgate/commit/7603c042dd4fab9254441ca3c0cd295856918c7e))
* **npm:** update dependency pnpm (11.22.0 → 11.23.0) ([#115](https://github.com/woodleighschool/woodgate/issues/115)) ([43873cd](https://github.com/woodleighschool/woodgate/commit/43873cde5bbc4c7ed6e109f1a0f4353c78dc7d06))
* **npm:** update dependency pnpm (11.23.0 → 11.24.0) ([#118](https://github.com/woodleighschool/woodgate/issues/118)) ([b0a49d8](https://github.com/woodleighschool/woodgate/commit/b0a49d8a285ffe75241920b118745bb6872d6c34))


### Bug Fixes

* **deps:** bump all deps ([28904a5](https://github.com/woodleighschool/woodgate/commit/28904a5a5c709f6f267f38b10b6edcb14019721e))
* **npm:** update dependency @types/react-dom (19.2.4 → 19.2.5) ([#116](https://github.com/woodleighschool/woodgate/issues/116)) ([c9019f6](https://github.com/woodleighschool/woodgate/commit/c9019f6c3432bec6a05007f4394b29b7abeda355))


### Continuous Integration

* **github-action:** update action docker/github-builder (v1.16.0 → v1.17.0) ([#113](https://github.com/woodleighschool/woodgate/issues/113)) ([86d000b](https://github.com/woodleighschool/woodgate/commit/86d000b7d069628281dbdfba1b9f98507ccf3748))


### Miscellaneous Chores

* **mise:** update tool node (26.7.0 → v26.8.0) ([#120](https://github.com/woodleighschool/woodgate/issues/120)) ([4332c74](https://github.com/woodleighschool/woodgate/commit/4332c749362e1a0492a1a1cc9b2aaff9a1a89d0b))
* **mise:** update tool node (26.8.0 → v26.8.1) ([#121](https://github.com/woodleighschool/woodgate/issues/121)) ([f228208](https://github.com/woodleighschool/woodgate/commit/f228208622d005d4d52aecda614d9c3d908b63cf))
* **mise:** update tool pnpm (11.22.0 → 11.23.0) ([#112](https://github.com/woodleighschool/woodgate/issues/112)) ([bbdb01b](https://github.com/woodleighschool/woodgate/commit/bbdb01bd991f3bcb949fdbc5f8f25dca4e33a750))
* **mise:** update tool pnpm (11.23.0 → 11.24.0) ([#117](https://github.com/woodleighschool/woodgate/issues/117)) ([bd4aeaa](https://github.com/woodleighschool/woodgate/commit/bd4aeaa3b548daf3af0806c041fa418d870abb23))
* **npm:** lock file maintenance dependency (npm) ([#110](https://github.com/woodleighschool/woodgate/issues/110)) ([4116c45](https://github.com/woodleighschool/woodgate/commit/4116c45483a99d6f3f0413bc502a172234a97372))
* **release:** app 1.3.2 ([#109](https://github.com/woodleighschool/woodgate/issues/109)) ([6004dfa](https://github.com/woodleighschool/woodgate/commit/6004dfaa0db1983980190e33e53f84b86900e46d))

## [1.4.0](https://github.com/woodleighschool/woodgate/compare/v1.3.0...v1.4.0) (2026-08-22)


### Features

* **container:** update image golang (1.26.6 → 1.27.0) ([#101](https://github.com/woodleighschool/woodgate/issues/101)) ([85d5b1a](https://github.com/woodleighschool/woodgate/commit/85d5b1ab00d8837bfe6a3a3b056991ac368feb62))
* **go:** update module github.com/go-pkgz/auth/v2 (v2.1.6 → v2.2.0) ([#99](https://github.com/woodleighschool/woodgate/issues/99)) ([b888c62](https://github.com/woodleighschool/woodgate/commit/b888c625db0cd0df565106541170b78546df5164))
* **go:** update module github.com/oapi-codegen/runtime (v1.6.0 → v1.7.0) ([#93](https://github.com/woodleighschool/woodgate/issues/93)) ([37bad85](https://github.com/woodleighschool/woodgate/commit/37bad85bd01d0c361d15e1fd9485ad307412f9c4))
* **npm:** update dependency @vitejs/plugin-react (6.0.5 → 6.1.0) ([#106](https://github.com/woodleighschool/woodgate/issues/106)) ([aaa3574](https://github.com/woodleighschool/woodgate/commit/aaa357425f732d6e0d39f265d5851bd782e83fb9))
* **npm:** update dependency pnpm (11.21.0 → 11.22.0) ([#84](https://github.com/woodleighschool/woodgate/issues/84)) ([adcdfb6](https://github.com/woodleighschool/woodgate/commit/adcdfb6bf0a6096f96dbed1a4a4145165624d6cd))


### Bug Fixes

* **go:** update module github.com/go-chi/chi/v5 (v5.3.1 → v5.3.2) ([#107](https://github.com/woodleighschool/woodgate/issues/107)) ([b7ff522](https://github.com/woodleighschool/woodgate/commit/b7ff522e0b2823ee6b19cb54a9cd29e575c2d2b9))
* **lefthook:** allow ignored formatter inputs ([a12ec17](https://github.com/woodleighschool/woodgate/commit/a12ec1720650456e466c36bae006ff27b490a8a1))
* **npm:** update dependency vite (8.2.1 → 8.2.2) ([#103](https://github.com/woodleighschool/woodgate/issues/103)) ([84cd75f](https://github.com/woodleighschool/woodgate/commit/84cd75f1970d5deaba9b2a184a4d856be09b9b77))
* **pnpm:** regenerate mature lockfile ([9a2ba09](https://github.com/woodleighschool/woodgate/commit/9a2ba0901bef28eb2f9bfc25a7ea619b23b6f10b))
* **tooling:** group toolchain updates ([81bdd0f](https://github.com/woodleighschool/woodgate/commit/81bdd0f3c11d8404e15fa771721635fcd3e67f28))


### Documentation

* clarify repository guidance ([0e2096f](https://github.com/woodleighschool/woodgate/commit/0e2096fb5de5eb2d63b36545fc9bcc53047b1a36))
* document companion app releases ([e311e3c](https://github.com/woodleighschool/woodgate/commit/e311e3c4bef017f49d52eea2f2d0579cf29beaa5))


### Tests

* share valid configuration setup ([5973163](https://github.com/woodleighschool/woodgate/commit/597316352f381c7b6a06fc8548892193bed9522d))


### Build System

* **app:** align the companion target ([3df2060](https://github.com/woodleighschool/woodgate/commit/3df206078e64fa22de5de919c13a832c0a051d42))


### Continuous Integration

* **github-action:** Update action home-operations/.github/actions/workflow-lint (v1.0.2 → v1.0.3) ([#102](https://github.com/woodleighschool/woodgate/issues/102)) ([9f532e7](https://github.com/woodleighschool/woodgate/commit/9f532e7c3f40123dcd0fdf6e2385171a08829434))
* **github-action:** Update action jdx/mise-action (v4.2.4 → v4.2.5) ([71d8d73](https://github.com/woodleighschool/woodgate/commit/71d8d737091b8bc7f79b576403622f833a0cfedd))
* split companion app releases ([bbdf488](https://github.com/woodleighschool/woodgate/commit/bbdf4880d367321e9f0a991e57717a5fd4593b0c))
* standardize workflows and add govulncheck ([223344c](https://github.com/woodleighschool/woodgate/commit/223344c5c81afd9e97a4824906d20a7016cec48c))
* sync shared repository tooling ([6114b3d](https://github.com/woodleighschool/woodgate/commit/6114b3db4fcf56935ab1c81e7fe3df51dd0a780b))


### Miscellaneous Chores

* align ignore rules ([8cd84cd](https://github.com/woodleighschool/woodgate/commit/8cd84cdb3e5b4d2001b6e751cacef1decb8ee519))
* align repository conventions ([78f554f](https://github.com/woodleighschool/woodgate/commit/78f554f0367350e783318cfb53bf5049757dac30))
* fix readme ([7626e02](https://github.com/woodleighschool/woodgate/commit/7626e029c8e234f11624302eaca7d4dca3d09c2b))
* **go:** update toolchain to 1.27 ([ca39139](https://github.com/woodleighschool/woodgate/commit/ca3913937f7101acfe1cf1c73c1b4d79401d9b11))
* **main:** release app 1.3.1 ([#108](https://github.com/woodleighschool/woodgate/issues/108)) ([b37d7a7](https://github.com/woodleighschool/woodgate/commit/b37d7a72c75de725131550e6adcdcf00559e3d9e))
* **mise:** update tool golangci-lint (2.13.0 → 2.13.1) ([#104](https://github.com/woodleighschool/woodgate/issues/104)) ([bb3feae](https://github.com/woodleighschool/woodgate/commit/bb3feae344f5793573078c0ad1a5313612d9dc05))
* **mise:** update tool lefthook (2.1.10 → 2.1.11) ([#105](https://github.com/woodleighschool/woodgate/issues/105)) ([f30a5a3](https://github.com/woodleighschool/woodgate/commit/f30a5a34d349590cdc4ba4abff3318160444856e))
* **pnpm:** use default release cooldown ([4b00693](https://github.com/woodleighschool/woodgate/commit/4b00693659dab0024a10d4b7dfb4a9b1267d2c78))
* post bootstrap cleanup ([4fb6176](https://github.com/woodleighschool/woodgate/commit/4fb6176a8ec20f6ae758b3dc85b59586c0f557f2))
* **release-please:** sync configuration ([b49192f](https://github.com/woodleighschool/woodgate/commit/b49192f666fb2719747433392993b93c6e18cfd6))
* remove redundant self-references ([e1ca374](https://github.com/woodleighschool/woodgate/commit/e1ca3748fe79cce8715b01dcaa33f5f0ece25ea2))
* **tooling:** sync shared configuration ([2da92c0](https://github.com/woodleighschool/woodgate/commit/2da92c02e6c7ddf7bc3bc64e13f4c872c46aa408))

## [1.3.0](https://github.com/woodleighschool/woodgate/compare/v1.2.1...v1.3.0) (2026-08-11)


### Features

* **deps:** update dependency vite (8.1.5 → 8.2.0) ([#79](https://github.com/woodleighschool/woodgate/issues/79)) ([5dcb47f](https://github.com/woodleighschool/woodgate/commit/5dcb47fe1f052b2e47bcc27723d41867075c3f82))


### Bug Fixes

* **auth:** allow anonymous login redirect ([ee6829b](https://github.com/woodleighschool/woodgate/commit/ee6829b387690e94bbcb3c6968c2a44fda2a999d))
* **ci:** disable automatic mise installs ([e381fe2](https://github.com/woodleighschool/woodgate/commit/e381fe292bc92aefb47351e65d296a1dcf635c09))
* **compose:** keep postgres internal ([1e6a8da](https://github.com/woodleighschool/woodgate/commit/1e6a8daed5afe5556f458a10fe9122299550e22c))
* **hooks:** skip pnpm lockfile formatting ([519bd1e](https://github.com/woodleighschool/woodgate/commit/519bd1ed8c4336ada0b159d831ab49fb2b07c0ec))
* **renovate:** wait for complete toolchain groups ([6d1f7ec](https://github.com/woodleighschool/woodgate/commit/6d1f7ec2a16b5942a0891db5847e1b054cf069c0))

## [1.2.1](https://github.com/woodleighschool/woodgate/compare/v1.2.0...v1.2.1) (2026-07-30)


### Bug Fixes

* **entra:** request user departments ([f355a6f](https://github.com/woodleighschool/woodgate/commit/f355a6f29635e6135466d22e57e49f43e8df06c0))

## [1.2.0](https://github.com/woodleighschool/woodgate/compare/v1.1.0...v1.2.0) (2026-07-30)


### Features

* **checkins:** add department filtering ([393c38d](https://github.com/woodleighschool/woodgate/commit/393c38d0cae4bc884cb38abaae9ce0eeec73b5a2))


### Bug Fixes

* **checkins:** label directions and fix sorting ([d600797](https://github.com/woodleighschool/woodgate/commit/d600797abdf2c57c7bd721b33303c560ce237b30))
* **ci:** commit generated web API types ([1253898](https://github.com/woodleighschool/woodgate/commit/125389812556de313663313c5baea09343ba52af))
* **ci:** limit Periphery to macOS ([1a3159c](https://github.com/woodleighschool/woodgate/commit/1a3159c34c1147dedd7e865c4e1713a8a5077652))
* **deps:** update dependency @vitejs/plugin-react (6.0.4 → 6.0.5) ([#77](https://github.com/woodleighschool/woodgate/issues/77)) ([dd451ff](https://github.com/woodleighschool/woodgate/commit/dd451ffbd9ea734af9e32ce2c15a6b71784569c6))

## [1.1.0](https://github.com/woodleighschool/woodgate/compare/v1.0.1...v1.1.0) (2026-07-30)


### Features

* **deps:** update dependency eslint-plugin-import-x (4.16.2 → 4.17.1) ([#36](https://github.com/woodleighschool/woodgate/issues/36)) ([5e1e8aa](https://github.com/woodleighschool/woodgate/commit/5e1e8aa7835a5ed58e49f8a32dda034b98ad931a))
* **deps:** update dependency eslint-plugin-sonarjs (4.0.2 → 4.2.0) ([#37](https://github.com/woodleighschool/woodgate/issues/37)) ([655f5c0](https://github.com/woodleighschool/woodgate/commit/655f5c024288ab7ddbf3c28edec32dbb96fbf7ce))
* **deps:** update dependency globals (17.4.0 → 17.7.0) ([#38](https://github.com/woodleighschool/woodgate/issues/38)) ([fcef385](https://github.com/woodleighschool/woodgate/commit/fcef3853a343524bd059b0b9c9d87bff1a49eef8))
* **deps:** update dependency prettier (3.8.1 → 3.9.5) ([#39](https://github.com/woodleighschool/woodgate/issues/39)) ([c23f9d3](https://github.com/woodleighschool/woodgate/commit/c23f9d3288bbd3b32679be3e6027148ece55e934))
* **deps:** update dependency react-admin (5.14.4 → 5.15.1) ([#40](https://github.com/woodleighschool/woodgate/issues/40)) ([ad037fd](https://github.com/woodleighschool/woodgate/commit/ad037fd40c4506f7186f6662e93ba889381ead76))
* **deps:** update dependency vite (8.0.16 → 8.1.5) ([#42](https://github.com/woodleighschool/woodgate/issues/42)) ([724028e](https://github.com/woodleighschool/woodgate/commit/724028e87be824103ab9b281e0787cbb845a0aad))
* **deps:** update dependency zod (4.3.6 → 4.4.3) ([#43](https://github.com/woodleighschool/woodgate/issues/43)) ([77040b7](https://github.com/woodleighschool/woodgate/commit/77040b7b5de0b8895cc5d6081d5706dde8f09c8a))
* **deps:** update module github.com/go-chi/chi/v5 (v5.2.5 → v5.3.1) ([#44](https://github.com/woodleighschool/woodgate/issues/44)) ([2b026ad](https://github.com/woodleighschool/woodgate/commit/2b026adb1ef772d17cbb00a99ccaaf845ee09a42))
* **deps:** update module github.com/go-pkgz/rest (v1.21.0 → v1.23.1) ([#45](https://github.com/woodleighschool/woodgate/issues/45)) ([f6bafaf](https://github.com/woodleighschool/woodgate/commit/f6bafaf91b6d4bce4dbe5eb6012c9c240db8b426))
* **deps:** update module github.com/jackc/pgx/v5 (v5.9.2 → v5.10.0) ([#59](https://github.com/woodleighschool/woodgate/issues/59)) ([fed61c2](https://github.com/woodleighschool/woodgate/commit/fed61c226d0840fb625184f03f8cbdd30065bb12))
* **deps:** update module github.com/oapi-codegen/oapi-codegen/v2 (v2.6.0 → v2.7.2) ([#46](https://github.com/woodleighschool/woodgate/issues/46)) ([5f6742c](https://github.com/woodleighschool/woodgate/commit/5f6742c7226c867f1b4db2709db08a75ab27b081))
* **deps:** update module github.com/oapi-codegen/runtime (v1.3.0 → v1.6.0) ([#47](https://github.com/woodleighschool/woodgate/issues/47)) ([80bff95](https://github.com/woodleighschool/woodgate/commit/80bff954cc9c0c2563146ccbc0db991d872dd4aa))
* **deps:** update module github.com/sqlc-dev/sqlc (v1.30.0 → v1.31.1) ([#48](https://github.com/woodleighschool/woodgate/issues/48)) ([52b976e](https://github.com/woodleighschool/woodgate/commit/52b976eb25e7761f995f3fb95aaae2ac8112a05a))
* **deps:** update module github.com/woodleighschool/go-entrasync (v0.1.0 → v0.3.0) ([#49](https://github.com/woodleighschool/woodgate/issues/49)) ([03ce7a5](https://github.com/woodleighschool/woodgate/commit/03ce7a57b8fb12c543caf098782284eb16a03df2))
* **deps:** update node.js (v25.7.0 → v25.9.0) ([#50](https://github.com/woodleighschool/woodgate/issues/50)) ([56f75b7](https://github.com/woodleighschool/woodgate/commit/56f75b70f75677350040020995fb395c43c04c16))
* **deps:** update react monorepo ([#31](https://github.com/woodleighschool/woodgate/issues/31)) ([2fc2630](https://github.com/woodleighschool/woodgate/commit/2fc26306140656639b4fb3d54dfe04a32abc3732))


### Bug Fixes

* **ci:** adopt release please ([dbe7d4b](https://github.com/woodleighschool/woodgate/commit/dbe7d4bc1381e3c83afba63d316410df8091906d))
* **deps:** update backend non-major dependencies ([ed0a62f](https://github.com/woodleighschool/woodgate/commit/ed0a62fcb3415bfb3c016b3f14fb7e868e95ddb9))
* **deps:** update backend non-major dependencies ([76ba6cc](https://github.com/woodleighschool/woodgate/commit/76ba6cced7cda6cac3d4b2aadc536c59f457b16e))
* **deps:** update dependency eslint-import-resolver-typescript (4.4.4 → 4.4.5) ([#25](https://github.com/woodleighschool/woodgate/issues/25)) ([ea709cd](https://github.com/woodleighschool/woodgate/commit/ea709cd87d3c591d2d2a63f067743d63712ed867))
* **deps:** update dependency vite (8.0.2 → 8.0.16) [security] ([#32](https://github.com/woodleighschool/woodgate/issues/32)) ([f7982e4](https://github.com/woodleighschool/woodgate/commit/f7982e412734c1c74c3aaf806e3cc990752de30a))
* **deps:** update eslint monorepo (9.39.4 → 9.39.5) ([#26](https://github.com/woodleighschool/woodgate/issues/26)) ([3947637](https://github.com/woodleighschool/woodgate/commit/39476376f272a8594614e85c79a40cc3e4f3c8b1))
* **deps:** update material-ui monorepo (7.3.9 → 7.3.11) ([#28](https://github.com/woodleighschool/woodgate/issues/28)) ([e370d72](https://github.com/woodleighschool/woodgate/commit/e370d7276f960cfe2ca60114d2a3bac1d5337f5e))
* **deps:** update module github.com/caarlos0/env/v11 (v11.4.0 → v11.4.1) ([#29](https://github.com/woodleighschool/woodgate/issues/29)) ([5166887](https://github.com/woodleighschool/woodgate/commit/5166887d6820014ac71a57c88b394b929a4a8910))
* **deps:** update module github.com/go-pkgz/auth/v2 (v2.1.2 → v2.1.5) ([#35](https://github.com/woodleighschool/woodgate/issues/35)) ([30be8ae](https://github.com/woodleighschool/woodgate/commit/30be8ae56f236b24b5cef594fa1c8ea6f3de2746))
* **deps:** update module github.com/jackc/pgx/v5 (v5.9.1 → v5.9.2) [security] ([#34](https://github.com/woodleighschool/woodgate/issues/34)) ([54c5d69](https://github.com/woodleighschool/woodgate/commit/54c5d6991c3931a532275118228570519a7b7de4))
* **deps:** update module github.com/pressly/goose/v3 (v3.27.0 → v3.27.2) ([#30](https://github.com/woodleighschool/woodgate/issues/30)) ([0cc3ba7](https://github.com/woodleighschool/woodgate/commit/0cc3ba7c999f8677d2e1e28611d8fff8571781f0))


### Code Refactoring

* flatten application layout ([5f6bad0](https://github.com/woodleighschool/woodgate/commit/5f6bad0446bb890f29d2b64eb1b13aad2928db0c))
