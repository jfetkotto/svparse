// lrm: 23.4
// expect: error
// kind: semantic
module outer;
  module inner; endmodule
  module inner; endmodule
endmodule
