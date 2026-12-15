
`define OUTER(n) \
  `define INNER(x) (x + n) \
  `define INNER2 `INNER(2) * `INNER(3) \
  localparam PARAM = `INNER(1) + `INNER2;

module test;
  `OUTER(4)
endmodule
