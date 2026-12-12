// lrm: 27.5
// expect: error
// kind: syntax
// error-line: 8
module m;
  int x;
  if (1) begin : g
    x = 1;
  end
endmodule
