// lrm: 23.3.2.1 23.2.2.1 6.5
// expect: pass
// The null port has the first place, so b is on the input and c on the output.
module part (, i, o);
  input logic i;
  output logic o;
  assign o = i;
endmodule
module top (input logic a, output logic b, c);
  assign b = a;
  part u ( , b, c);
endmodule
