PYTHON ?= $(if $(wildcard .venv/bin/python),.venv/bin/python,python3)

.DEFAULT_GOAL := help
.PHONY: help build package package-source verify clean test-file

help:
	@echo "make build / package  - 构建独立 FC ZIP"
	@echo "make package-source   - 导出干净源码 ZIP"
	@echo "make verify           - 检查 FC ZIP 完整性"
	@echo "make clean            - 清理构建产物"
	@echo "make test-file FILE=path/to/dify.yaml - 本地转换为 AI Studio DSL"

build:
	./build.sh

package: build

package-source:
	$(PYTHON) scripts/package.py --source-only

verify:
	unzip -tq dist/workflow-dsl-converter-fc.zip

clean:
	rm -rf dist/
	rm -f code.zip

test-file:
ifndef FILE
	@echo "Usage: make test-file FILE=path/to/dify.yaml"
	@exit 1
else
	$(PYTHON) src/verify_conversion.py -i "$(FILE)"
endif
