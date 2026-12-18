.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1896-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1896 demo
grafico:
	./bin/ara1896 grafico assets/grafico.svg
serve:
	./bin/ara1896 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1896 grafico /tmp/ara1896-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1896-grafico-check.svg
	./bin/ara1896 demo > /dev/null
	./bin/ara1896 atlas exemplo/routes.json > /dev/null
clean:
	rm -f bin/.ara1896-bin
