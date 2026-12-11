// lrm: 5.6
// expect: pass
// Identifiers differing in case are different identifiers.
module m;
  localparam int abc = 1, ABC = 2, Abc = 3;
  if (abc != 1 || ABC != 2 || Abc != 3) $error("identifiers are case sensitive");
endmodule
