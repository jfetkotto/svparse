// lrm: 6.19 23.2.2.1 23.9
// expect: pass
// The enum is written in the body, in the declaration of the port.
module m (e, o);
  input enum logic [1:0] {OFF, ON = 2} e;
  output logic o;
  localparam int x = ON;
  assign o = (e == ON);
  if (x != 2) $error("ON = %0d", x);
endmodule
module top;
  logic o;
  m u (.e(), .o(o));
endmodule
