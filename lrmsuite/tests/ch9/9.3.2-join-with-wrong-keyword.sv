// lrm: 9.3.2
// expect: error
// kind: syntax
module m;
  initial fork #1; join_all
endmodule
