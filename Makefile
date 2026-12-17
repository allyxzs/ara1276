.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1276-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1276 demo
grafico:
	./bin/ara1276 grafico assets/grafico.svg
serve:
	./bin/ara1276 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1276 grafico /tmp/ara1276-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1276-grafico-check.svg
	./bin/ara1276 demo > /dev/null
	./bin/ara1276 diagnose exemplo/habilidades.json > /dev/null
clean:
	rm -f bin/.ara1276-bin
