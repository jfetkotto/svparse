// lrm: 6.23
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic [5:0] rows[];
  var type(rows[0]) v;
  initial v = 0;
endmodule
