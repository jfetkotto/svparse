// lrm: 18.5.4
// expect: error
// kind: semantic
// error-line: 8
class pair #(type T = real);
  rand T a;
  rand real r [2];
  constraint k { unique {a, r}; }
endclass
module m;
  pair #(int) p;
endmodule
