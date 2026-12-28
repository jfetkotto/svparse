// lrm: 10.4, 23.6
// expect: error
// kind: semantic
// error-line: 11
module a;
  for (genvar i = 0; i < 2; i++) begin : g
    int x;
  end
  initial begin
    a.g[0].x = 1;
    a.g[0] = 1;
  end
endmodule
