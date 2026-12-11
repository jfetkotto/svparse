// lrm: 23.4
// expect: error
// kind: semantic
module outer;
  module inner; endmodule
endmodule
module other;
  inner u ();
endmodule
