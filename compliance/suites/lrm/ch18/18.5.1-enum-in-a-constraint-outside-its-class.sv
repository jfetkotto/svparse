// lrm: 6.19 18.5.1 8.25
// expect: error
// kind: semantic
// error-line: 11
// The constraint is of each specialization, and N is 1 in this one.
class C #(int N = 2);
  rand int x;
  extern constraint k;
endclass
constraint C::k {
  x > $bits(enum {A = N, B = 1});
}
module top;
  C #(1) c = new;
  initial void'(c.randomize());
endmodule
