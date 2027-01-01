// lrm: 6.20.2 6.20.4
// expect: pass
typedef bit signed [5:8] rev_t;
typedef struct packed { bit [3:0] a; } s_t;
typedef union packed { bit [3:0] a; bit [1:0][1:0] b; } u_t;

module child #(parameter P = rev_t'(-3));
  if (type(P) != type(logic signed [3:0])) $error("sign and range");
  if (P >= 0 || $left(P) != 3 || $right(P) != 0) $error("negative value");
endmodule

module top;
  child plain();
  child #(rev_t'(-2)) overridden();
  localparam N = bit'(1);
  localparam S = s_t'(5);
  localparam U = u_t'(9);
  if (type(N) != type(logic [0:0])) $error("one bit");
  if (type(S) != type(logic [3:0]) || S != 5) $error("packed struct");
  if (type(U) != type(logic [3:0]) || U != 9) $error("packed union");
endmodule
