.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1152-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1152 demo
grafico:
	./bin/ara1152 grafico assets/grafico.svg
serve:
	./bin/ara1152 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1152 grafico /tmp/ara1152-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1152-grafico-check.svg
	./bin/ara1152 demo > /dev/null
	./bin/ara1152 diary exemplo/diario.json > /dev/null
clean:
	rm -f bin/.ara1152-bin
