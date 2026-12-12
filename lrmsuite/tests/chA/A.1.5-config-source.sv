// lrm: A.1.5
// expect: pass
module top; endmodule
config c1;
  localparam int P = 3;
  design lib.top;
  default liblist lib;
  instance top use work.top;
  cell top liblist lib;
  cell lib.top use work.top;
  instance top.u liblist lib;
endconfig
