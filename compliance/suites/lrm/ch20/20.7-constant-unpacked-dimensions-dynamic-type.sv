// lrm: 20.7
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic [7:0] data[];
  localparam int N = $unpacked_dimensions(data);
endmodule
