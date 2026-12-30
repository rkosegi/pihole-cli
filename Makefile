# Copyright 2026 Richard Kosegi
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

.PHONY: test clean build build-all docs

.DEFAULT_GOAL := build

clean:
	rm -fr dist

lint:
	pre-commit run --all-files

test:
	go test -v ./...

build: gen
	goreleaser build --snapshot --clean --single-target

build-all:
	goreleaser build --snapshot --clean

install:
	cp dist/cli_linux_amd64_v1/phcli $(HOME)/bin/

release:
	goreleaser release --clean

prepare:
	@test -d .cache || mkdir .cache

download-specs: prepare
	test -f .cache/specs.tgz || curl -sSLf -o .cache/specs.tgz \
		--url https://github.com/pi-hole/FTL/releases/download/v6.8/api-docs.tar.gz
	cd .cache && tar zvfx specs.tgz ./specs
	cd .cache && yq -i 'explode(.)' specs/domains.yaml
	cd .cache && yq -i 'del(.".get_path")' specs/domains.yaml
	cd .cache && yq eval-all '. as $$item ireduce ({}; . * $$item)' specs/*.yaml -oyaml > specs/merged.yaml
	cd .cache && yq -i 'del(.components.examples)' specs/merged.yaml
	cd .cache && sed -i 's/action.yaml//g' specs/merged.yaml
	cd .cache && sed -i 's/auth.yaml//g' specs/merged.yaml
	cd .cache && sed -i 's/clients.yaml//g' specs/merged.yaml
	cd .cache && sed -i 's/common.yaml//g' specs/merged.yaml
	cd .cache/specs && for file in $$(find *.yaml); do \
								echo "$$file" ; \
								sed -i 's/'$$file'//g' merged.yaml; \
								done
	cd .cache && yq -i 'del(.. | select(has("examples")).examples)' specs/merged.yaml

gen:
	go generate -v ./pkg/api/api.go

docs:
	go run ./tools/docgen/

update-go-deps:
	@for m in $$(go list -mod=readonly -m -f '{{ if and (not .Indirect) (not .Main)}}{{.Path}}{{end}}' all); do \
		go get $$m; \
	done
	@go mod tidy
