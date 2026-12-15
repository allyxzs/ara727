.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara727-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara727 demo

grafico:
	./bin/ara727 grafico assets/grafico.svg

serve:
	./bin/ara727 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara727 grafico /tmp/ara727-grafico-check.svg
	diff assets/grafico.svg /tmp/ara727-grafico-check.svg
	./bin/ara727 demo > /dev/null
	./bin/ara727 csv exemplo/experimento.csv > /dev/null

clean:
	rm -f bin/.ara727-bin
