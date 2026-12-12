// lrm: 6.3
// expect: pass
module m;
  logic [3:0] a = 4'b01xz;
  bit [3:0] b = 4'b0101;
  wire w = 1'bz;
endmodule
