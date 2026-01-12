.PHONY: build pgo generate bench clean

BIN = bin/1brc
PROFILE = default.pgo

build:
	@mkdir -p bin
	go build -o $(BIN) .

pgo: build
	@echo "Generating profile..."
	@$(BIN) -generate 10000000 -o test_profile.txt
	@$(BIN) -cpuprofile=$(PROFILE) test_profile.txt > /dev/null
	@echo "Building with PGO..."
	go build -pgo=$(PROFILE) -o $(BIN) .
	@rm -f test_profile.txt
	@echo "Done. Binary at $(BIN)"

generate:
	@mkdir -p bin
	@test -f $(BIN) || $(MAKE) build
	@echo "Generating 1B rows..."
	@$(BIN) -generate 1000000000 -o measurements.txt
	@ls -lh measurements.txt

bench:
	@test -f measurements.txt || $(MAKE) generate
	@echo "Benchmarking..."
	@time $(BIN) measurements.txt > /dev/null
	@time $(BIN) measurements.txt > /dev/null
	@time $(BIN) measurements.txt > /dev/null

clean:
	rm -rf bin/
	rm -f measurements.txt test_*.txt *.pgo *.prof
