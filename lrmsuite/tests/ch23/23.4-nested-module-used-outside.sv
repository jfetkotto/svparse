// lrm: 23.4
// expect: error
// kind: semantic
// error-line: 9
module outer;
  module inner; endmodule
endmodule
module other;
  inner u ();
endmodule
