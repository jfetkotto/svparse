
`define MACRO_PARENT(code) \
  `define MACRO_FOOBAR 1 \
  code

`define MACRO_CHILD reg r;

module top;
`MACRO_PARENT(
  logic foobar;
  `MACRO_CHILD
);
endmodule
