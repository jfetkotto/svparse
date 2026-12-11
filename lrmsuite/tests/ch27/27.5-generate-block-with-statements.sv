// lrm: 27.5
// expect: error
// kind: syntax
module m;
  int x;
  if (1) begin : g
    x = 1;
  end
endmodule
