// lrm: 11.8.4
// expect: pass
module m;
  localparam logic signed [3:0] S = 4'bx101;
  localparam logic signed [7:0] E = S;
  if (E !== 8'bxxxx_x101) $error("an x sign bit extends as x: %b", E);
endmodule
