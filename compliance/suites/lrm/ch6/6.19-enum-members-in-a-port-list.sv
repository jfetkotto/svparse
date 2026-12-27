// lrm: 6.19 23.2.2.2 23.9
// expect: pass
// The names of an enum written in an ANSI port are declared in the module.
module m (input enum logic [1:0] {OFF, ON = 2} e, output logic o,
          input logic [$bits(enum logic [4:0] {A = 9, B}) - 1:0] d);
  localparam int x = ON, y = B;
  assign o = (e == ON);
  if (x != 2) $error("ON = %0d", x);
  if (y != 10) $error("B = %0d", y);
  if ($bits(d) != 5) $error("d = %0d", $bits(d));
endmodule
module top;
  logic [4:0] d;
  logic o;
  m u (.e(), .o(o), .d(d));
endmodule
