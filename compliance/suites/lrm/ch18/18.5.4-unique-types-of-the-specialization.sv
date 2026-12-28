// lrm: 18.5.4
// expect: pass
class pair #(type T = int);
  rand T a;
  rand T b [2];
  rand real r;
  constraint k { unique {a, b, r}; }
endclass
module m;
  pair #(real) p;
endmodule
