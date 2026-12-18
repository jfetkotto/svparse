// lrm: 6.20.1 6.20.4
// expect: pass
module child #(int A = 1, B = 2, parameter logic [7:0] C = 3, D = 4, parameter E = 5, parameter shortint F = 6, localparam byte G = 7, H = 8) ();
  localparam int WB = $bits(B), WD = $bits(D), WF = $bits(F), WH = $bits(H);
  if (WB != 32) $error("B is an int");
  if (WD != 8) $error("D has the packed range of C");
  if (WF != 16) $error("F is a shortint");
  if (WH != 8) $error("H is a byte");
  if (A + B + C + D + E + F + G + H != 40) $error("values");
endmodule
module m;
  child #(.B(64'd9), .D(1)) c ();
endmodule
