// lrm: 22.5.1 5.6.1
// expect: pass
// The use that is the actual of NAME is expanded after it is substituted, so each
// use of MAKE declares a name of its own.
`define P foo
`define Q bar
`define G(a, b) a``_``b
`define NONE
`define MAKE(NAME, VALUE) localparam int \inst_``NAME = VALUE;
`define ENDS(NAME, VALUE) localparam int \inst_``NAME``_z = VALUE;
module top;
  `MAKE(`P, 1)
  `MAKE(`Q, 2)
  `MAKE(`G(x, `P), 3)
  `ENDS(`P, 4)
  `ENDS(`NONE, 5)
  if (inst_foo != 1) $error("inst_foo is %0d", inst_foo);
  if (inst_bar != 2) $error("inst_bar is %0d", inst_bar);
  if (inst_x_foo != 3) $error("inst_x_foo is %0d", inst_x_foo);
  if (inst_foo_z != 4) $error("inst_foo_z is %0d", inst_foo_z);
  if (inst__z != 5) $error("inst__z is %0d", inst__z);
endmodule
