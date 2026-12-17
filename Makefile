.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1320-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1320 demo
grafico:
	./bin/ara1320 grafico assets/grafico.svg
serve:
	./bin/ara1320 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1320 grafico /tmp/ara1320-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1320-grafico-check.svg
	./bin/ara1320 demo > /dev/null
	./bin/ara1320 curate exemplo/fotos.json > /dev/null
clean:
	rm -f bin/.ara1320-bin
