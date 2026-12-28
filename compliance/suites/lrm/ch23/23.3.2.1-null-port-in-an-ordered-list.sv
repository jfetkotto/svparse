// lrm: 23.3.2.1 23.2.2.1
// expect: pass
// The second port of inner is null: it has its place in the list, left blank.
module inner (a, , b);
  input logic a;
  input int b [2];
endmodule
module top;
  logic x;
  int y [2];
  inner u (x, , y);
endmodule
