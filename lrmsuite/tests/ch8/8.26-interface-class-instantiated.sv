// lrm: 8.26.1
// expect: error
// kind: semantic
module m;
  interface class I; endclass
  I i;
  initial i = new;
endmodule
