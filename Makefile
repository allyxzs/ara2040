.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2040-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2040 demo
grafico:
	./bin/ara2040 grafico assets/grafico.svg
serve:
	./bin/ara2040 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2040 grafico /tmp/ara2040-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2040-grafico-check.svg
	./bin/ara2040 demo > /dev/null
	./bin/ara2040 plan exemplo/items.json > /dev/null
clean:
	rm -f bin/.ara2040-bin
