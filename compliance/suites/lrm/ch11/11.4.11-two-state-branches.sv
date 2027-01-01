// lrm: 11.4.11 11.3.4
// expect: pass
module top;
  localparam bit [3:0] A = 4'b1010, B = 4'b1001;
  localparam logic [3:0] P = 1'bx ? A : B;
  localparam bit [3:0] Q = 1'bx ? A : B;
  localparam logic [31:0] S = int'(1) << (1'bz ? bit'(0) : bit'(1));

  if (P !== 4'b10xx) $error("only the differing bits become unknown");
  if (Q !== 4'b1000) $error("assignment to bit clears unknown bits");
  if (S !== 'x) $error("an unknown shift count gives an unknown result");
endmodule
