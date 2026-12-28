// lrm: 23.4 6.16
// expect: error
// kind: semantic
// error-line: 13
// inner is ignored in elaboration. Its s is a string whatever P is; the sizes of
// q and r differ only with the default.
module top;
  int s, t;
  module inner #(parameter int P = 1) (input logic a);
    string s;
    int q [P], r [3];
    initial q = r;
    initial s = t;
  endmodule
endmodule
