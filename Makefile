.PHONY: all setup build test clean

# ── Go targets ──────────────────────────────────────────────

all: setup build

build: swig/build/libBox2D.a swig/swig.i
	go build ./...

test:
	go test ./...

# ── Setup (Box2D + SWIG generation) ─────────────────────────

setup: swig/build/libBox2D.a
	@if [ ! -f swig/swig.go ]; then \
		echo "==> Generating SWIG Go bindings..."; \
		swig -c++ -go -cgo -intgosize 64 -outdir swig swig/swig.i; \
	else \
		echo "==> SWIG bindings already generated (swig/swig.go exists)"; \
	fi
	@echo "==> Setup complete. Run 'make build' to compile."

swig/swig.go: swig/swig.i
	swig -c++ -go -cgo -intgosize 64 -outdir swig swig/swig.i

# ── Box2D static library ────────────────────────────────────

BOX2D_DIR   := swig/Box2D
BUILD_DIR   := swig/build
OBJ_DIR     := $(BUILD_DIR)/obj

CXX         := g++
CXXFLAGS    := -std=c++11 -O2 -fPIC
CXXFLAGS    += -Iswig -I$(BOX2D_DIR) -I$(BOX2D_DIR)/Collision
CXXFLAGS    += -I$(BOX2D_DIR)/Common -I$(BOX2D_DIR)/Dynamics -I$(BOX2D_DIR)/Collision/Shapes

SRC := $(shell find $(BOX2D_DIR) -name '*.cpp')
OBJ := $(patsubst $(BOX2D_DIR)/%.cpp,$(OBJ_DIR)/%.o,$(SRC))

swig/build/libBox2D.a: $(OBJ)
	@mkdir -p $(BUILD_DIR)
	ar rcs $@ $(OBJ)

$(OBJ_DIR)/%.o: $(BOX2D_DIR)/%.cpp
	@mkdir -p $(dir $@)
	$(CXX) $(CXXFLAGS) -c $< -o $@

# ── Cleanup ─────────────────────────────────────────────────

clean:
	rm -rf $(BUILD_DIR)