// lrm: 5.6.1 23.3.2.2
// expect: pass
// A port is connected by name whichever of the port and the connection is
// escaped, and an implicit named connection finds the escaped signal.
module sub(input logic \a , input logic b, output logic c);
  assign \c = a & \b ;
endmodule
module m;
  logic x, y, z1, z2, \a , b;
  sub u1(.a(x), .\b (y), .\c (z1));
  sub u2(.\a , .b, .c(z2));
endmodule
