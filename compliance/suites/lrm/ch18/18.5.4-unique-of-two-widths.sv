// lrm: 18.5.4
// expect: error
// kind: semantic
// error-line: 8
class pair;
  rand int a;
  rand byte b;
  constraint k { unique {a, b}; }
endclass
module m;
  pair p;
endmodule
