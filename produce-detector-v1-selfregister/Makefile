BIN = bin

.PHONY: all clean \
	$(BIN)/detect-all \
	$(BIN)/detect-weather \
	$(BIN)/detect-moon \
	$(BIN)/detect-sysinfo \
	$(BIN)/detect-iss \
	$(BIN)/detect-neo

all: \
	$(BIN)/detect-all \
	$(BIN)/detect-weather \
	$(BIN)/detect-moon \
	$(BIN)/detect-sysinfo \
	$(BIN)/detect-iss \
	$(BIN)/detect-neo

$(BIN):
	mkdir -p $@

$(BIN)/detect-all: | $(BIN)
	go build -o $@ .

$(BIN)/detect-weather: | $(BIN)
	go build -o $@ ./cmd/detect-weather/

$(BIN)/detect-moon: | $(BIN)
	go build -o $@ ./cmd/detect-moon/

$(BIN)/detect-sysinfo: | $(BIN)
	go build -o $@ ./cmd/detect-sysinfo/

$(BIN)/detect-iss: | $(BIN)
	go build -o $@ ./cmd/detect-iss/

$(BIN)/detect-neo: | $(BIN)
	go build -o $@ ./cmd/detect-neo/

clean:
	rm -rf $(BIN)
