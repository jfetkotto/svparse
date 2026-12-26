// lrm: 12.7.1 6.19 23.9
// expect: error
// kind: semantic
// error-line: 11
// The names of an enum in the header of a loop with declarations are local to
// the loop.
module top;
  int v;
  initial begin
    for (enum {A, B} s = A; s != B; s = B) v = B;
    v = B;
  end
endmodule
