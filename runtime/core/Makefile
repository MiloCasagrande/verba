CC ?= clang
CFLAGS ?= -O3 -Wall -Wextra -Werror -pedantic -std=c99 -Iinclude
AR ?= ar
ARFLAGS ?= rcs

UNAME_S := $(shell uname -s)
ifeq ($(UNAME_S),Darwin)
  DYLIB_EXT := dylib
  DYLIB_FLAGS := -dynamiclib -install_name @rpath/libverba.dylib
else
  DYLIB_EXT := so
  DYLIB_FLAGS := -shared
endif

LIB_STATIC := libverba.a
LIB_DYNAMIC := libverba.$(DYLIB_EXT)
SRC := src/verba.c
OBJ := $(SRC:.c=.o)
TEST_SRC := tests/test_runtime.c
TEST_BIN := test_runtime

.PHONY: all clean test

all: $(LIB_STATIC) $(LIB_DYNAMIC)

$(LIB_STATIC): $(OBJ)
	$(AR) $(ARFLAGS) $@ $^

$(LIB_DYNAMIC): $(SRC)
	$(CC) $(CFLAGS) -fPIC $(DYLIB_FLAGS) -o $@ $^

src/verba.o: src/verba.c include/verba.h
	$(CC) $(CFLAGS) -fPIC -c $< -o $@

$(TEST_BIN): $(TEST_SRC) $(LIB_STATIC)
	$(CC) $(CFLAGS) $< -L. -lverba -o $@

test: $(TEST_BIN)
	./$(TEST_BIN) ../../testdata/fixtures/minimal.smo

clean:
	rm -f src/*.o $(LIB_STATIC) $(LIB_DYNAMIC) $(TEST_BIN)
