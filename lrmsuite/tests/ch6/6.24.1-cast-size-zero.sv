// lrm: 6.24.1
// expect: error
// kind: semantic
module m;
  localparam int Z = 0;
  localparam logic [7:0] P = Z'(8'hFF);
endmodule
