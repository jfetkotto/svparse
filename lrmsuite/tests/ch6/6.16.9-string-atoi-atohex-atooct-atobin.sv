// lrm: 6.16.9 6.16
// expect: pass
// The ato* methods read leading digits and underscores in their base and stop
// at the first other character.
module m;
  localparam string D = "1_234x5", H = "fF_z", O = "178", B = "1012";
  if (D.atoi() != 1234) $error("atoi");
  if (H.atohex() != 'hff) $error("atohex");
  if (O.atooct() != 'o17) $error("atooct");
  if (B.atobin() != 'b101) $error("atobin");
  if (string'("x1").atoi() != 0) $error("no digits");
endmodule
