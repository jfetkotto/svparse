// lrm: 23.2.2.2
// expect: pass
module m (input logic a, b, output logic y, z);
  assign y = a;
  assign z = b;
endmodule
