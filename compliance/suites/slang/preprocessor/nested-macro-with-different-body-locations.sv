
`define DEFINER(name, value) \
    `ifndef name \
        `define name (value) \
    `endif

`DEFINER(NESTED_DEFINE, 32 * 4)

`NESTED_DEFINE
