// lrm: 23.4
// expect: error
// kind: semantic
// error-line: 7
module outer;
  module inner; endmodule
  module inner; endmodule
endmodule
