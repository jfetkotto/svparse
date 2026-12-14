// lrm: 11.8.3 11.8
// expect: pass
// The right side is extended to the target's width with its sign only when
// the right side is signed.
module m;
  localparam logic [7:0] S = 4'sb1000;
  localparam logic [7:0] U = 4'b1000;
  if (S != 8'hF8) $error("signed source gives %h", S);
  if (U != 8'h08) $error("unsigned source gives %h", U);
endmodule
