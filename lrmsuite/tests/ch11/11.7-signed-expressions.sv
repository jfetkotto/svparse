// lrm: 11.7 11.8.1
// expect: pass
module m;
  localparam logic signed [3:0] S = -4'sd2;
  localparam logic [3:0] U = 4'd3;
  localparam logic signed [7:0] SX = S;
  localparam logic [7:0] MIX = S + U;
  localparam logic signed [7:0] SS = S + 4'sd1;
  if (SX !== 8'hFE) $error("sign extend");
  if (MIX !== 8'h11) $error("mixed signedness makes the sum unsigned: zero extended operands %h", MIX);
  if (SS !== 8'hFF) $error("all signed %h", SS);
  if ((S < U) !== 1'b0) $error("mixed compare is unsigned: 14 < 3");
  if (($signed(U) < 0) !== 1'b0) $error("$signed");
  if (($unsigned(S) < 4'd15) !== 1'b1) $error("$unsigned");
endmodule
