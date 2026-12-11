// lrm: 30.4.4.4
// expect: error
// kind: semantic
module m (input a, output y);
  specify ifnone (posedge a => y) = 1; endspecify
endmodule
