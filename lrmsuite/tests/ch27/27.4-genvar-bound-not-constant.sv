// lrm: 27.4
// expect: error
// kind: semantic
module m;
  int n;
  for (genvar i = 0; i < n; i++) begin : g end
endmodule
