// lrm: 18.4
// expect: pass
// real is a legal rand type for a variable that is not solved (it is allowed
// for rand_mode but not in constraints).
module m;
  class C; rand real r; endclass
endmodule
