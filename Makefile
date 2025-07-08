BIN:=$(shell grep -m1 '^module ' go.mod | awk '{print $$2}' | xargs basename)
install:
	go install
	sudo setcap cap_dac_read_search+ep $${GOBIN:-$$(go env GOPATH)/bin}/$(BIN)
