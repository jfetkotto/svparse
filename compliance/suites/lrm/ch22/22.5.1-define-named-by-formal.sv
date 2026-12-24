// lrm: 22.5.1
// expect: pass
// A formal argument is used in the macro text as an identifier is, so also as
// the name of a macro the text defines. A directive in macro text is ignored
// until the macro is used.
`define DEF_UNLESS(A, C) \
    `undef C \
    `ifndef A \
        `define C \
    `endif
`define DEF(NAME, VALUE) `define NAME VALUE
`define DEF_FN(NAME) `define NAME``_fn(x) ((x) + 1)
`DEF_UNLESS(NOPE, FLAG)
`DEF(SEVEN, 7)
`DEF_FN(INC)
module top;
`ifdef FLAG
  localparam int ok = 1;
`endif
  if (ok != 1) $error("FLAG is not defined");
  if (`SEVEN != 7) $error("SEVEN is %0d", `SEVEN);
  if (`INC_fn(2) != 3) $error("INC_fn(2) is %0d", `INC_fn(2));
endmodule
