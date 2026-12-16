.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara180-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara180 demo

grafico:
	./bin/ara180 grafico assets/grafico.svg

serve:
	./bin/ara180 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara180 grafico /tmp/ara180-grafico-check.svg
	diff assets/grafico.svg /tmp/ara180-grafico-check.svg
	./bin/ara180 demo > /dev/null
	./bin/ara180 planejar exemplo/reparo.json > /dev/null

clean:
	rm -f bin/.ara180-bin
