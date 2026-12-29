// lrm: 11.5.3 11.2.1 6.19.5 6.5
// expect: error
// kind: semantic
// error-line: 11
// The next value depends on that of x, so the longest static prefix is all of v.
module top (input logic d);
  typedef enum { A, B, C, D } e_t;
  e_t x;
  logic [7:0] v;
  assign v[7] = d;
  always_comb v[x.next()] = d;
endmodule
