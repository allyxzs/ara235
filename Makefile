.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara235-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara235 demo

grafico:
	./bin/ara235 grafico assets/grafico.svg

serve:
	./bin/ara235 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara235 grafico /tmp/ara235-grafico-check.svg
	diff assets/grafico.svg /tmp/ara235-grafico-check.svg
	./bin/ara235 demo > /dev/null
	./bin/ara235 planejar exemplo/mutirao-exemplo.json > /dev/null

clean:
	rm -f bin/.ara235-bin
