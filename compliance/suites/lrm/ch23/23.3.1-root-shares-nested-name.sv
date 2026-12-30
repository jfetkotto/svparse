// lrm: 23.3.1 23.4 20.10.1
// expect: error
// kind: semantic
// error-line: 6
module leaf;
  $error("leaf is a top-level instance");
endmodule

module outer;
  module leaf;
  endmodule
  leaf u();
endmodule
