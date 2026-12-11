// lrm: 8.9 8.23
// expect: pass
module m;
  class C; static int n = 3; endclass
  localparam int X = 1;
  initial C::n = 4;
endmodule
