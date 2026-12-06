name = "landing_party"
GIT_TAG := $(shell git describe --tags --always --dirty)
LDFLAGS := -ldflags "-X github.com/mechanical-lich/landing_party/internal/buildinfo.Version=$(GIT_TAG)"

bin:
	mkdir bin
	cp -r ./assets ./bin/assets
	cp -r ./data ./bin/data

.PHONY: clean history-dump
clean:
	rm -rf ./bin

run:
	go run $(LDFLAGS) ./cmd/game/*.go

run-planet-generator:
	go run $(LDFLAGS) ./cmd/planet-generator

# Print a campaign's generated prehistory (docs/brainstorm/lore_plan.md).
# make history-dump HSEED=42 HSITES=8 HMAP=moon HFREQ=500
# make history-dump HSEED=42 HCHARTED=1      (a real charted campaign)
# make history-dump HCAMPAIGNS=300 HFREQ=0   (scenario share through charting)
# make history-dump HFIND=hazard,dormant_nest (seeds for vmtest scripts)
# make history-dump HSTATS=500               (density: events, origins, stamps per site)
# make history-dump HFACTIONS=0,1,2,3 HFSEEDS=1-5 HFDAYS=100 (rival factions over time; HFDETAIL=1 lists them, HFCOLS=0,40,100,200,300 picks the days)
HSEED ?= 1
HSITES ?= 8
HMAP ?=
HFREQ ?= 500
HCHARTED ?=
HCAMPAIGNS ?= 0
HFIND ?=
HSTATS ?=
HFACTIONS ?=
HFSEEDS ?= 1-5
HFDAYS ?= 100
HFDETAIL ?=
HFCOLS ?=
history-dump:
	go run ./cmd/history-dump -seed $(HSEED) -sites $(HSITES) -freq $(HFREQ) $(if $(HMAP),-map $(HMAP)) $(if $(HCHARTED),-charted) -campaigns $(HCAMPAIGNS) $(if $(HFIND),-find $(HFIND)) $(if $(HSTATS),-stats $(HSTATS)) $(if $(HFACTIONS),-factions $(HFACTIONS) -fseeds $(HFSEEDS) -fdays $(HFDAYS)) $(if $(HFDETAIL),-fdetail) $(if $(HFCOLS),-fcols $(HFCOLS))

run-debug:
	GODEBUG=gctrace=1 go run $(LDFLAGS) ./cmd/game/*.go

build: clean bin
	go build $(LDFLAGS) -o ./bin/$(name)

build-all: clean build-mac build-windows build-linux
	@echo "Builds for all platforms are complete."

build-mac: bin
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o ./bin/$(name)-mac

build-linux: bin
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o ./bin/$(name)-linux

build-windows: bin
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o ./bin/$(name)-windows.exe

.PHONY: update-go-deps
update-go-deps:
	@echo ">> updating Go dependencies"
	@for m in $$(go list -mod=readonly -m -f '{{ if and (not .Indirect) (not .Main)}}{{.Path}}{{end}}' all); do \
		go get $$m; \
	done
	go mod tidy
ifneq (,$(wildcard vendor))
	go mod vendor
endif

# ---- Tests. make test runs every package: the slow two (game, campaign) as
# TESTJOBS processes side by side each (scripts/test_par.sh: their tests share
# package globals, so they cannot be t.Parallel), the rest with go test.
# make test TESTFLAGS=-test.short skips the long builds; make test-game runs
# the game package alone (TESTFLAGS=-test.run=Foo narrows it).
PAR_PKGS := ./internal/game ./internal/campaign
TESTFLAGS ?=
.PHONY: test test-game
test:
	go test $(TESTFLAGS) $$(go list ./... | grep -v -e '/internal/game$$' -e '/internal/campaign$$')
	@for p in $(PAR_PKGS); do sh scripts/test_par.sh $$p $(TESTFLAGS) || exit 1; done

test-game:
	sh scripts/test_par.sh ./internal/game $(TESTFLAGS)

# ---- The soaks come in two sizes (docs/developer/factions.md, "The soaks";
# day length plan, decision 9 as changed 2026-12-06).
#
# Quick (make soak, and make soak-<doctrine> for one): about a day of play
# (a day is 18,000 ticks), run per change that touches simulation
# behaviour. The observer soak (ten seeds, the director running a landed
# party, SOAKTICKS 20,000), the expedition soak (ten seeds, the expedition
# director flying the ship from adrift, SOAKTICKS), the autonz soak (ten
# node seeds and five hub seeds, AUTONZTICKS 30,000), the hive soak
# (HIVETICKS 30,000), the greyish soak (ten scout seeds and five warship
# seeds, GREYTICKS 22,500; a row ends at lift-off) and the run soaks
# (RACETICKS 30,000 live, then Tier 1 to RACEDAYS); prints every table.
# A check that only makes sense over days (the expedition's landing, nobody
# starving over days) is the full set's alone.
#
# Full (make soak-full, and make soak-full-<doctrine>): the few days each
# needs for what takes days (a landing, a launch, a stay ending), about 45
# minutes, run before dev is merged to main: FULL_SOAKTICKS 108,000 (six
# days), FULL_HIVETICKS 90,000 (five), FULL_AUTONZTICKS 90,000 (five),
# FULL_GREYTICKS 144,000 (eight), FULL_RACETICKS 90,000 (five). The tests
# read LP_SOAK_FULL=1 for the full set's thresholds.
#
# Each soak runs its seeds as separate processes side by side (SOAKJOBS at
# once, scripts/soak_par.sh), joined into the same table and thresholds.
# make soak SOAKSEEDS=3 SOAKTICKS=6000 for a shorter run; make soak-autonz
# SOAKSEEDS=3 AUTONZTICKS=9000 for a quick tuning round (HUBSEEDS: the hub
# seeds, default half the node seeds).
SOAKSEEDS ?= 10
SOAKTICKS ?= 20000
HIVETICKS ?= 30000
RACETICKS ?= 30000
RACEDAYS ?= 150
RACEFACTIONS ?= 1
AUTONZTICKS ?= 30000
GREYTICKS ?= 22500
FULL_SOAKTICKS ?= 108000
FULL_HIVETICKS ?= 90000
FULL_RACETICKS ?= 90000
FULL_AUTONZTICKS ?= 90000
FULL_GREYTICKS ?= 144000
FULL_SOAK = LP_SOAK_FULL=1 SOAKTICKS=$(FULL_SOAKTICKS) HIVETICKS=$(FULL_HIVETICKS) RACETICKS=$(FULL_RACETICKS) AUTONZTICKS=$(FULL_AUTONZTICKS) GREYTICKS=$(FULL_GREYTICKS)
HUBSEEDS ?= $(shell echo $$(( ($(SOAKSEEDS) + 1) / 2 )))
SOAKJOBS ?= 10
# upto lists 1..N, none for 0 (BSD seq 1 0 counts down: "1 0").
upto = $(shell i=1; while [ $$i -le $(1) ]; do echo $$i; i=$$((i+1)); done)
.PHONY: soak soak-observer soak-expedition soak-autonz soak-hive soak-greyish soak-hive-run soak-autonz-run soak-grey-run soak-full
SOAK_DOCTRINES = observer expedition autonz hive greyish hive-run autonz-run grey-run
.PHONY: $(addprefix soak-full-,$(SOAK_DOCTRINES))

# The full set (before dev goes to main): every soak at its full length,
# continuing past a failure so every table prints.
soak-full:
	@fail=0; for d in $(SOAK_DOCTRINES); do $(MAKE) soak-full-$$d || fail=1; done; exit $$fail

$(addprefix soak-full-,$(SOAK_DOCTRINES)): soak-full-%:
	$(FULL_SOAK) $(MAKE) soak-$*

soak:
	$(MAKE) soak-observer
	$(MAKE) soak-expedition
	$(MAKE) soak-autonz
	$(MAKE) soak-hive
	$(MAKE) soak-greyish
	$(MAKE) soak-hive-run
	$(MAKE) soak-autonz-run
	$(MAKE) soak-grey-run

# The observer and expedition soaks, their seeds side by side like the rest.
soak-observer:
	LP_SOAK_TICKS=$(SOAKTICKS) sh scripts/soak_par.sh TestObserverSoak TestObserverSoakJoin $(SOAKJOBS) \
		$(addprefix observer:,$(call upto,$(SOAKSEEDS)))

soak-expedition:
	LP_SOAK_TICKS=$(SOAKTICKS) sh scripts/soak_par.sh TestExpeditionSoak TestExpeditionSoakJoin $(SOAKJOBS) \
		$(addprefix expedition:,$(call upto,$(SOAKSEEDS)))

soak-autonz:
	LP_SOAK_AUTONZ_TICKS=$(AUTONZTICKS) sh scripts/soak_par.sh TestAutonzSoak TestAutonzSoakJoin $(SOAKJOBS) \
		$(addprefix node:,$(call upto,$(SOAKSEEDS))) $(addprefix hub:,$(call upto,$(HUBSEEDS)))

soak-hive:
	LP_SOAK_HIVE_TICKS=$(HIVETICKS) sh scripts/soak_par.sh TestHiveSoak TestHiveSoakJoin $(SOAKJOBS) \
		$(addprefix hive:,$(call upto,$(SOAKSEEDS)))

soak-greyish:
	LP_SOAK_GREY_TICKS=$(GREYTICKS) sh scripts/soak_par.sh TestGreyishSoak TestGreyishSoakJoin $(SOAKJOBS) \
		$(addprefix scout:,$(call upto,$(SOAKSEEDS))) $(addprefix warship:,$(call upto,$(HUBSEEDS)))

# The hive run soak (phase F): a hive run with the player doing nothing,
# RACETICKS live (forty days) then Tier 1 to day RACEDAYS, at RACEFACTIONS
# rivals; a loss inside the live run fails.
soak-hive-run:
	LP_SOAK_RACE_TICKS=$(RACETICKS) LP_SOAK_RACE_DAYS=$(RACEDAYS) LP_SOAK_RACE_FACTIONS=$(RACEFACTIONS) sh scripts/soak_par.sh TestHiveRunSoak TestHiveRunSoakJoin $(SOAKJOBS) \
		$(addprefix hiverun:,$(call upto,$(SOAKSEEDS)))

# The autonz run soak (phase F step 5): the same for an autonz run.
soak-autonz-run:
	LP_SOAK_RACE_TICKS=$(RACETICKS) LP_SOAK_RACE_DAYS=$(RACEDAYS) LP_SOAK_RACE_FACTIONS=$(RACEFACTIONS) sh scripts/soak_par.sh TestAutonzRunSoak TestAutonzRunSoakJoin $(SOAKJOBS) \
		$(addprefix autonzrun:,$(call upto,$(SOAKSEEDS)))

# The grey run soak (phase F step 6e): a grey run's crew of three beamed down
# on the start system, the player doing nothing, RACETICKS live; a wiped crew
# fails.
soak-grey-run:
	LP_SOAK_GREY_RUN_TICKS=$(RACETICKS) LP_SOAK_GREY_RUN_FACTIONS=$(RACEFACTIONS) sh scripts/soak_par.sh TestGreyRunSoak TestGreyRunSoakJoin $(SOAKJOBS) \
		$(addprefix greyrun:,$(call upto,$(SOAKSEEDS)))

# ---- VM play-testing (docs/developer/vmtest.md; the host is mlge's cmd/vmtest,
# a go.mod tool, so it is built against this module's Ebiten) ----
# make vmtest SCRIPT=new_expedition LABEL=before
# make vmtest-diff SCRIPT=new_expedition A=before B=after
SCRIPT ?= new_expedition
LABEL ?=
VMTEST := go tool vmtest
VMTEST_FLAGS := $(if $(LABEL),-label $(LABEL))

.PHONY: vmtest vmtest-all vmtest-diff vmtest-targets vmtest-check trailer
vmtest:
	$(VMTEST) run $(VMTEST_FLAGS) $(SCRIPT)

vmtest-targets:
	$(VMTEST) targets $(SCRIPT)

# Every script, VMJOBS at once (scripts/vmtest_par.sh).
VMJOBS ?= 4
vmtest-all:
	@sh scripts/vmtest_par.sh $(VMJOBS) $(VMTEST_FLAGS) -- vmtest/scripts/*.jsonl

vmtest-diff:
	$(VMTEST) diff $(SCRIPT) $(A) $(B)

# The trailer shots in vmtest/trailer/, recorded frame by frame and, with
# ffmpeg, encoded and joined into vmtest/out/trailer/trailer.mp4
# (scripts/trailer.sh). make trailer SHOTS="vmtest/trailer/05_hive.jsonl"
# re-records one.
SHOTS ?=
trailer:
	@sh scripts/trailer.sh $(VMJOBS) $(SHOTS)

# Proves release builds carry no guest code (see vmtest.json's check_symbols).
# Both binaries are left in vmtest/out/.bin (gitignored).
vmtest-check:
	@$(VMTEST) check
